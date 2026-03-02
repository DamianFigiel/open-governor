package proxy

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/open-governor/open-governor/internal/auth"
	"github.com/open-governor/open-governor/internal/config"
	"github.com/open-governor/open-governor/internal/models"
	governornats "github.com/open-governor/open-governor/internal/nats"
	"github.com/open-governor/open-governor/internal/policy"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type Handler struct {
	cfg             *config.Config
	nats            *governornats.Client
	policyEngine    *policy.Engine
	credMgr         *CredentialManager
	circuitBreakers *ProviderCircuitBreakers
	killSwitch      *KillSwitchChecker
	agentVerifier   *AgentVerifier
	pricingCache    *PricingCache
	logger          *zap.Logger
	mux             *http.ServeMux
}

func NewHandler(cfg *config.Config, nc *governornats.Client, logger *zap.Logger) http.Handler {
	pe := policy.NewEngine(logger)
	policy.LoadPoliciesFromDir(pe, "policies/base", logger)

	apiURL := fmt.Sprintf("http://localhost:%d", cfg.APIPort)
	auditURL := fmt.Sprintf("http://localhost:%d", cfg.AuditPort)
	registryURL := fmt.Sprintf("http://localhost:%d", cfg.RegistryPort)
	if os.Getenv("API_HOST") != "" {
		apiURL = fmt.Sprintf("http://%s:%d", os.Getenv("API_HOST"), cfg.APIPort)
	}
	if os.Getenv("AUDIT_HOST") != "" {
		auditURL = fmt.Sprintf("http://%s:%d", os.Getenv("AUDIT_HOST"), cfg.AuditPort)
	}
	if os.Getenv("REGISTRY_HOST") != "" {
		registryURL = fmt.Sprintf("http://%s:%d", os.Getenv("REGISTRY_HOST"), cfg.RegistryPort)
	}

	h := &Handler{
		cfg:             cfg,
		nats:            nc,
		policyEngine:    pe,
		credMgr:         NewCredentialManager(cfg.CredentialEncryptKey, logger),
		circuitBreakers: NewProviderCircuitBreakers(logger),
		killSwitch:      NewKillSwitchChecker(apiURL, auditURL, logger),
		agentVerifier:   NewAgentVerifier(registryURL, logger),
		pricingCache:    NewPricingCache(apiURL, logger),
		logger:          logger,
		mux:             http.NewServeMux(),
	}

	h.mux.HandleFunc("/health", h.healthCheck)
	h.mux.HandleFunc("/v1/proxy/", h.proxyRequest)
	h.mux.HandleFunc("/v1/token", h.issueToken)

	return h
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Accept, Authorization, Content-Type, X-Governor-Passport, X-Governor-Provider, X-Governor-Model, X-Governor-Target, X-Governor-Dry-Run")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	h.mux.ServeHTTP(w, r)
}

func (h *Handler) healthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"status":"ok","service":"proxy"}`))
}

func (h *Handler) proxyRequest(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	requestID := uuid.New().String()

	passport, err := h.extractPassport(r)
	if err != nil {
		h.logger.Warn("invalid passport", zap.Error(err))
		http.Error(w, `{"error":"invalid or missing passport"}`, http.StatusUnauthorized)
		return
	}

	if ok, verifyErr := h.agentVerifier.IsRegistered(r.Context(), passport.AgentID.String()); !ok {
		h.logger.Warn("unregistered agent rejected",
			zap.String("agent_id", passport.AgentID.String()),
			zap.Error(verifyErr),
		)
		resp, _ := json.Marshal(map[string]interface{}{
			"error": "agent not registered - register via the registry API before making requests",
		})
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		w.Write(resp)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, `{"error":"failed to read request body"}`, http.StatusBadRequest)
		return
	}
	r.Body = io.NopCloser(bytes.NewReader(body))

	provider := r.Header.Get("X-Governor-Provider")
	model := r.Header.Get("X-Governor-Model")

	decision, violations := h.evaluatePolicy(passport, r.URL.Path, body)
	if decision != "allow" {
		h.logger.Warn("policy denied request",
			zap.String("agent_id", passport.AgentID.String()),
			zap.Strings("violations", violations),
		)
		go h.recordBlockedRequest(context.Background(), requestID, passport, provider, model, "policy_denied", violations, string(body))
		resp, _ := json.Marshal(map[string]interface{}{
			"error":      "request denied by policy",
			"violations": violations,
		})
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		w.Write(resp)
		return
	}

	if allowed, reason := h.killSwitch.Check(r.Context(), passport.AgentID.String(), passport.TeamID.String()); !allowed {
		h.logger.Warn("kill switch blocked request",
			zap.String("agent_id", passport.AgentID.String()),
			zap.String("reason", reason),
		)
		go h.recordBlockedRequest(context.Background(), requestID, passport, provider, model, "kill_switch", []string{reason}, string(body))
		resp, _ := json.Marshal(map[string]interface{}{
			"error":      "request blocked by kill switch",
			"violations": []string{reason},
		})
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusTooManyRequests)
		w.Write(resp)
		return
	}

	if r.Header.Get("X-Governor-Dry-Run") == "true" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"dry_run":true,"policy_decision":"allow","message":"request would be forwarded to provider"}`))
		return
	}

	targetURL := h.resolveTarget(r, provider)
	if targetURL == nil {
		http.Error(w, `{"error":"unknown target or provider"}`, http.StatusBadGateway)
		return
	}

	if provider != "" {
		cb := h.circuitBreakers.Get(provider)
		if !cb.Allow() {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)
			w.Write([]byte(`{"error":"provider temporarily unavailable (circuit breaker open)"}`))
			return
		}
	}

	apiKey := h.cfg.GetProviderKey(provider)
	tc := GetProviderTimeout(provider)

	proxy := httputil.NewSingleHostReverseProxy(targetURL)
	proxy.Transport = &http.Transport{
		ResponseHeaderTimeout: tc.RequestTimeout,
	}
	originalDirector := proxy.Director
	proxy.Director = func(req *http.Request) {
		originalDirector(req)
		req.URL.Path = targetURL.Path
		req.URL.RawQuery = targetURL.RawQuery
		req.Host = targetURL.Host

		if apiKey != "" {
			InjectProviderAuth(req, provider, apiKey)
		}

		req.Header.Set("X-Governor-Request-ID", requestID)
		req.Header.Set("X-Governor-Agent-ID", passport.AgentID.String())
		req.Header.Set("X-Governor-Team-ID", passport.TeamID.String())
		req.Header.Set("X-Governor-Project-ID", passport.ProjectID.String())
	}

	proxy.ModifyResponse = func(resp *http.Response) error {
		resp.Header.Del("Access-Control-Allow-Origin")
		resp.Header.Del("Access-Control-Allow-Methods")
		resp.Header.Del("Access-Control-Allow-Headers")
		resp.Header.Del("Access-Control-Allow-Credentials")

		latency := time.Since(start).Milliseconds()
		usage := h.extractUsage(resp, provider, model)

		if provider != "" {
			cb := h.circuitBreakers.Get(provider)
			if isRetryableStatus(resp.StatusCode) {
				cb.RecordFailure()
			} else {
				cb.RecordSuccess()
			}
		}

		go h.recordRequest(context.Background(), requestID, passport, r, resp, latency, usage, string(body))
		return nil
	}

	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		h.logger.Error("proxy error", zap.Error(err), zap.String("target", targetURL.String()))
		if provider != "" {
			h.circuitBreakers.Get(provider).RecordFailure()
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadGateway)
		w.Write([]byte(`{"error":"failed to reach downstream provider"}`))
	}

	proxy.ServeHTTP(w, r)
}

func (h *Handler) issueToken(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		AgentID    string `json:"agent_id"`
		Provider   string `json:"provider"`
		TTLSeconds int    `json:"ttl_seconds"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
		return
	}

	token := uuid.New().String()
	expiresAt := time.Now().Add(time.Duration(req.TTLSeconds) * time.Second)

	resp, _ := json.Marshal(map[string]interface{}{
		"token":      token,
		"expires_at": expiresAt.Unix(),
	})
	w.Header().Set("Content-Type", "application/json")
	w.Write(resp)
}

func (h *Handler) extractPassport(r *http.Request) (*models.Passport, error) {
	authHeader := r.Header.Get("Authorization")
	if authHeader != "" && strings.HasPrefix(authHeader, "Bearer ") {
		token := authHeader[7:]
		if !strings.HasPrefix(token, "gov_") {
			claims, err := auth.ValidateToken(token, h.cfg.JWTSecret)
			if err != nil {
				return nil, fmt.Errorf("invalid agent token: %w", err)
			}
			agentID, _ := uuid.Parse(claims.Sub)
			teamID, _ := uuid.Parse(claims.TeamID)
			projectID, _ := uuid.Parse(claims.ProjectID)
			return &models.Passport{
				AgentID:    agentID,
				TeamID:     teamID,
				ProjectID:  projectID,
				InstanceID: "jwt",
				Timestamp:  time.Now().Unix(),
			}, nil
		}
	}

	passportHeader := r.Header.Get("X-Governor-Passport")
	if passportHeader != "" {
		var passport models.Passport
		if err := json.Unmarshal([]byte(passportHeader), &passport); err != nil {
			return nil, err
		}
		return &passport, nil
	}

	return nil, ErrMissingPassport
}

func (h *Handler) evaluatePolicy(passport *models.Passport, path string, body []byte) (string, []string) {
	interceptResult := InterceptRequest(path, body)
	if !interceptResult.Allowed {
		return "deny", interceptResult.Violations
	}

	input := map[string]interface{}{
		"agent_id":   passport.AgentID.String(),
		"team_id":    passport.TeamID.String(),
		"project_id": passport.ProjectID.String(),
		"path":       path,
		"body":       string(body),
		"query":      string(body),
	}

	decision, err := h.policyEngine.EvaluateAll(context.Background(), input)
	if err != nil {
		h.logger.Error("policy evaluation error", zap.Error(err))
		return "allow", nil
	}

	if !decision.Allowed {
		return "deny", decision.Violations
	}

	return "allow", nil
}

func (h *Handler) resolveTarget(r *http.Request, provider string) *url.URL {
	if target := r.Header.Get("X-Governor-Target"); target != "" {
		u, err := url.Parse(target)
		if err != nil {
			return nil
		}
		return u
	}

	if provider != "" {
		u, err := ResolveProviderURL(provider, r.URL.Path)
		if err != nil {
			h.logger.Warn("failed to resolve provider", zap.String("provider", provider), zap.Error(err))
			return nil
		}
		return u
	}

	return nil
}

type usageInfo struct {
	PromptTokens     int
	CompletionTokens int
	TotalTokens      int
	CostUSD          float64
	ResponseBody     string
}

func (h *Handler) extractUsage(resp *http.Response, provider, model string) usageInfo {
	if resp.Body == nil {
		return usageInfo{}
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return usageInfo{}
	}
	resp.Body = io.NopCloser(bytes.NewReader(bodyBytes))

	var result struct {
		Usage struct {
			PromptTokens     int `json:"prompt_tokens"`
			CompletionTokens int `json:"completion_tokens"`
			TotalTokens      int `json:"total_tokens"`
			InputTokens      int `json:"input_tokens"`
			OutputTokens     int `json:"output_tokens"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(bodyBytes, &result); err != nil {
		return usageInfo{ResponseBody: string(bodyBytes)}
	}

	u := usageInfo{
		PromptTokens:     result.Usage.PromptTokens,
		CompletionTokens: result.Usage.CompletionTokens,
		TotalTokens:      result.Usage.TotalTokens,
		ResponseBody:     string(bodyBytes),
	}

	if u.PromptTokens == 0 && result.Usage.InputTokens > 0 {
		u.PromptTokens = result.Usage.InputTokens
	}
	if u.CompletionTokens == 0 && result.Usage.OutputTokens > 0 {
		u.CompletionTokens = result.Usage.OutputTokens
	}
	if u.TotalTokens == 0 {
		u.TotalTokens = u.PromptTokens + u.CompletionTokens
	}

	if h.pricingCache != nil {
		u.CostUSD = h.pricingCache.GetCost(provider, model, u.PromptTokens, u.CompletionTokens)
	} else {
		u.CostUSD = estimateCost(provider, u.PromptTokens, u.CompletionTokens)
	}
	return u
}

func estimateCost(provider string, promptTokens, completionTokens int) float64 {
	switch provider {
	case "openai":
		return float64(promptTokens)*0.000005 + float64(completionTokens)*0.000015
	case "anthropic":
		return float64(promptTokens)*0.000003 + float64(completionTokens)*0.000015
	default:
		return float64(promptTokens+completionTokens) * 0.00001
	}
}

func (h *Handler) recordRequest(ctx context.Context, requestID string, passport *models.Passport, r *http.Request, resp *http.Response, latencyMs int64, usage usageInfo, promptText string) {
	event := models.AgentRequest{
		Timestamp:        time.Now(),
		RequestID:        requestID,
		AgentID:          passport.AgentID.String(),
		TeamID:           passport.TeamID.String(),
		ProjectID:        passport.ProjectID.String(),
		Provider:         r.Header.Get("X-Governor-Provider"),
		Model:            r.Header.Get("X-Governor-Model"),
		PromptTokens:     usage.PromptTokens,
		CompletionTokens: usage.CompletionTokens,
		TotalTokens:      usage.TotalTokens,
		CostUSD:          usage.CostUSD,
		LatencyMs:        latencyMs,
		Status:           http.StatusText(resp.StatusCode),
		PolicyDecision:   "allow",
		PromptText:       promptText,
		ResponseText:     usage.ResponseBody,
	}

	if h.nats == nil {
		return
	}
	if err := h.nats.Publish(ctx, governornats.SubjectRequests, event); err != nil {
		h.logger.Error("failed to publish request event", zap.Error(err))
	}
}

func (h *Handler) recordBlockedRequest(ctx context.Context, requestID string, passport *models.Passport, provider, model, decision string, violations []string, promptText string) {
	event := models.AgentRequest{
		Timestamp:      time.Now(),
		RequestID:      requestID,
		AgentID:        passport.AgentID.String(),
		TeamID:         passport.TeamID.String(),
		ProjectID:      passport.ProjectID.String(),
		Provider:       provider,
		Model:          model,
		Status:         "Blocked",
		PolicyDecision: decision + ": " + strings.Join(violations, "; "),
		PromptText:     promptText,
	}

	if h.nats == nil {
		return
	}
	if err := h.nats.Publish(ctx, governornats.SubjectRequests, event); err != nil {
		h.logger.Error("failed to publish blocked request event", zap.Error(err))
	}
}
