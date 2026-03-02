package main

import (
	"context"
	crand "crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/open-governor/open-governor/internal/auth"
	"github.com/open-governor/open-governor/internal/config"
	"github.com/open-governor/open-governor/internal/db"
	"github.com/open-governor/open-governor/internal/logger"
	"go.uber.org/zap"
)

type Policy struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	RegoContent string `json:"rego_content"`
	Scope       string `json:"scope"`
	Priority    int    `json:"priority"`
	Enabled     bool   `json:"enabled"`
	CreatedAt   string `json:"created_at"`
}

type PolicyStore struct {
	mu       sync.RWMutex
	policies map[string]*Policy
	pool     *pgxpool.Pool
	logger   *zap.Logger
}

func NewPolicyStore(pool *pgxpool.Pool, log *zap.Logger) *PolicyStore {
	ps := &PolicyStore{
		policies: make(map[string]*Policy),
		pool:     pool,
		logger:   log,
	}
	if pool != nil {
		ps.loadFromDB()
	} else {
		ps.seedDefaults()
	}
	return ps
}

func (ps *PolicyStore) seedDefaults() {
	defaults := []Policy{
		{Name: "SQL Injection Prevention", Scope: "global", Priority: 100, Enabled: true,
			RegoContent: "package governor.sql_injection\ndefault allow = true\ndeny[msg] { contains(input.body, \"DROP TABLE\"); msg := \"dangerous SQL detected\" }"},
		{Name: "PII Detection", Scope: "global", Priority: 90, Enabled: true,
			RegoContent: "package governor.pii\ndefault allow = true\ndeny[msg] { re_match(`\\d{3}-\\d{2}-\\d{4}`, input.body); msg := \"SSN pattern detected\" }"},
		{Name: "Rate Limiting", Scope: "global", Priority: 80, Enabled: true,
			RegoContent: "package governor.rate_limit\ndefault allow = true\ndeny[msg] { input.requests_last_hour > 1000; msg := \"rate limit exceeded\" }"},
	}
	for _, p := range defaults {
		p.ID = uuid.New().String()
		p.CreatedAt = time.Now().Format(time.RFC3339)
		ps.policies[p.ID] = &p
	}
}

func (ps *PolicyStore) loadFromDB() {
	rows, err := ps.pool.Query(context.Background(),
		`SELECT id, name, rego_content, scope, priority, enabled, created_at FROM policies ORDER BY priority DESC`)
	if err != nil {
		ps.logger.Warn("failed to load policies from DB, seeding defaults", zap.Error(err))
		ps.seedDefaults()
		return
	}
	defer rows.Close()

	for rows.Next() {
		p := &Policy{}
		var createdAt time.Time
		if err := rows.Scan(&p.ID, &p.Name, &p.RegoContent, &p.Scope, &p.Priority, &p.Enabled, &createdAt); err != nil {
			ps.logger.Error("failed to scan policy row", zap.Error(err))
			continue
		}
		p.CreatedAt = createdAt.Format(time.RFC3339)
		ps.policies[p.ID] = p
	}

	if len(ps.policies) == 0 {
		ps.seedDefaults()
		for _, p := range ps.policies {
			ps.pool.Exec(context.Background(),
				`INSERT INTO policies (id, name, rego_content, scope, priority, enabled) VALUES ($1, $2, $3, $4, $5, $6) ON CONFLICT DO NOTHING`,
				p.ID, p.Name, p.RegoContent, p.Scope, p.Priority, p.Enabled)
		}
	}
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func sha256Hash(input string) string {
	h := sha256.Sum256([]byte(input))
	return hex.EncodeToString(h[:])
}

func main() {
	cfg := config.Load()
	log := logger.New(cfg.LogLevel)
	defer log.Sync()

	ctx := context.Background()
	var pool *pgxpool.Pool
	pgPool, err := db.NewPostgresPool(ctx, cfg.PostgresDSN, log)
	if err != nil {
		log.Warn("PostgreSQL not available, using in-memory store", zap.Error(err))
	} else {
		pool = pgPool
		defer pool.Close()
	}

	ps := NewPolicyStore(pool, log)

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:3000", "http://dashboard:3000"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	})

	r.Route("/api/v1", func(r chi.Router) {
		if cfg.Env == "production" || cfg.Env == "prod" {
			r.Use(auth.JWTMiddleware(cfg.JWTSecret))
		} else {
			r.Use(auth.OptionalJWTMiddleware(cfg.JWTSecret))
		}
		r.Route("/policies", func(r chi.Router) {
			r.Get("/", ps.listHandler)
			r.Post("/", ps.createHandler)
			r.Put("/{id}", ps.updateHandler)
			r.Delete("/{id}", ps.deleteHandler)
		})
		r.Route("/costs", func(r chi.Router) {
			r.Get("/summary", costSummaryHandler)
			r.Get("/by-agent", costByAgentHandler)
		})
		r.Route("/audit", func(r chi.Router) {
			r.Get("/events", listAuditEventsHandler)
			r.Get("/trace/{correlationId}", getTraceHandler)
		})
		ks := NewKillSwitchStore(pool, log)
		r.Route("/killswitch", func(r chi.Router) {
			r.Get("/rules", ks.listHandler)
			r.Post("/rules", ks.createHandler)
			r.Put("/rules/{id}", ks.updateHandler)
			r.Delete("/rules/{id}", ks.deleteHandler)
		})
		ts := NewTeamStore(pool, log)
		r.Route("/teams", func(r chi.Router) {
			r.Get("/", ts.listTeams)
			r.Post("/", ts.createTeam)
			r.Get("/{id}", ts.getTeam)
			r.Put("/{id}", ts.updateTeam)
			r.Delete("/{id}", ts.deleteTeam)
			r.Get("/{id}/projects", ts.listProjects)
			r.Post("/{id}/projects", ts.createProject)
		})
		r.Route("/projects", func(r chi.Router) {
			r.Get("/", ts.listAllProjects)
			r.Get("/{id}", ts.getProject)
			r.Put("/{id}", ts.updateProject)
			r.Delete("/{id}", ts.deleteProject)
		})
		aks := NewAPIKeyStore(pool, log)
		r.Route("/api-keys", func(r chi.Router) {
			r.Get("/", aks.listKeys)
			r.Post("/", aks.createKey)
			r.Delete("/{id}", aks.deleteKey)
		})
		r.Post("/api-keys/validate", aks.validateKey)
		pr := NewPricingStore(pool, log)
		r.Route("/pricing", func(r chi.Router) {
			r.Get("/", pr.listPricing)
			r.Post("/refresh", pr.refreshPricing)
			r.Put("/{id}", pr.updatePricing)
		})
	})

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.APIPort),
		Handler:      r,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	go func() {
		log.Info("API server starting", zap.Int("port", cfg.APIPort))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("API server failed", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("shutting down API server")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	srv.Shutdown(shutdownCtx)
}

func (ps *PolicyStore) listHandler(w http.ResponseWriter, r *http.Request) {
	ps.mu.RLock()
	defer ps.mu.RUnlock()

	list := make([]*Policy, 0, len(ps.policies))
	for _, p := range ps.policies {
		list = append(list, p)
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"policies": list})
}

func (ps *PolicyStore) createHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name        string `json:"name"`
		RegoContent string `json:"rego_content"`
		Scope       string `json:"scope"`
		Priority    int    `json:"priority"`
		Enabled     bool   `json:"enabled"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}

	p := &Policy{
		ID:          uuid.New().String(),
		Name:        req.Name,
		RegoContent: req.RegoContent,
		Scope:       req.Scope,
		Priority:    req.Priority,
		Enabled:     req.Enabled,
		CreatedAt:   time.Now().Format(time.RFC3339),
	}

	ps.mu.Lock()
	ps.policies[p.ID] = p
	ps.mu.Unlock()

	if ps.pool != nil {
		ps.pool.Exec(r.Context(),
			`INSERT INTO policies (id, name, rego_content, scope, priority, enabled) VALUES ($1, $2, $3, $4, $5, $6)`,
			p.ID, p.Name, p.RegoContent, p.Scope, p.Priority, p.Enabled)
	}

	writeJSON(w, http.StatusCreated, p)
}

func (ps *PolicyStore) updateHandler(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req struct {
		Name        string `json:"name"`
		RegoContent string `json:"rego_content"`
		Scope       string `json:"scope"`
		Priority    int    `json:"priority"`
		Enabled     *bool  `json:"enabled"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}

	ps.mu.Lock()
	defer ps.mu.Unlock()

	p, ok := ps.policies[id]
	if !ok {
		http.Error(w, `{"error":"policy not found"}`, http.StatusNotFound)
		return
	}
	if req.Name != "" {
		p.Name = req.Name
	}
	if req.RegoContent != "" {
		p.RegoContent = req.RegoContent
	}
	if req.Scope != "" {
		p.Scope = req.Scope
	}
	if req.Priority > 0 {
		p.Priority = req.Priority
	}
	if req.Enabled != nil {
		p.Enabled = *req.Enabled
	}

	if ps.pool != nil {
		ps.pool.Exec(r.Context(),
			`UPDATE policies SET name=$2, rego_content=$3, scope=$4, priority=$5, enabled=$6, updated_at=NOW() WHERE id=$1`,
			p.ID, p.Name, p.RegoContent, p.Scope, p.Priority, p.Enabled)
	}

	writeJSON(w, http.StatusOK, p)
}

func (ps *PolicyStore) deleteHandler(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	ps.mu.Lock()
	delete(ps.policies, id)
	ps.mu.Unlock()

	if ps.pool != nil {
		ps.pool.Exec(r.Context(), `DELETE FROM policies WHERE id=$1`, id)
	}

	w.WriteHeader(http.StatusNoContent)
}

func costSummaryHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"total_cost": 0, "total_tokens": 0, "request_count": 0,
	})
}

func costByAgentHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]interface{}{"agents": []interface{}{}})
}

func listAuditEventsHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]interface{}{"events": []interface{}{}, "total": 0})
}

func getTraceHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]interface{}{"nodes": []interface{}{}})
}

type APIKeyStore struct {
	pool   *pgxpool.Pool
	logger *zap.Logger
}

func NewAPIKeyStore(pool *pgxpool.Pool, log *zap.Logger) *APIKeyStore {
	return &APIKeyStore{pool: pool, logger: log}
}

func (aks *APIKeyStore) listKeys(w http.ResponseWriter, r *http.Request) {
	if aks.pool == nil {
		writeJSON(w, http.StatusOK, map[string]interface{}{"api_keys": []interface{}{}})
		return
	}
	rows, err := aks.pool.Query(r.Context(),
		`SELECT id, name, key_prefix, created_at, expires_at, revoked FROM api_keys ORDER BY created_at DESC`)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]interface{}{"api_keys": []interface{}{}})
		return
	}
	defer rows.Close()
	type keyRow struct {
		ID        string  `json:"id"`
		Name      string  `json:"name"`
		KeyPrefix string  `json:"key_prefix"`
		CreatedAt string  `json:"created_at"`
		ExpiresAt *string `json:"expires_at"`
		Revoked   bool    `json:"revoked"`
	}
	var keys []keyRow
	for rows.Next() {
		var k keyRow
		var createdAt time.Time
		var expiresAt *time.Time
		if err := rows.Scan(&k.ID, &k.Name, &k.KeyPrefix, &createdAt, &expiresAt, &k.Revoked); err != nil {
			continue
		}
		k.CreatedAt = createdAt.Format(time.RFC3339)
		if expiresAt != nil {
			s := expiresAt.Format(time.RFC3339)
			k.ExpiresAt = &s
		}
		keys = append(keys, k)
	}
	if keys == nil {
		keys = []keyRow{}
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"api_keys": keys})
}

func (aks *APIKeyStore) createKey(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}
	if req.Name == "" {
		http.Error(w, `{"error":"name is required"}`, http.StatusBadRequest)
		return
	}

	rawBytes := make([]byte, 32)
	crand.Read(rawBytes)
	rawKey := "gov_" + hex.EncodeToString(rawBytes)
	keyPrefix := rawKey[:12]

	hash := sha256Hash(rawKey)
	id := uuid.New().String()
	now := time.Now().Format(time.RFC3339)

	if aks.pool != nil {
		aks.pool.Exec(r.Context(),
			`INSERT INTO api_keys (id, name, key_hash, key_prefix, created_at) VALUES ($1, $2, $3, $4, NOW())`,
			id, req.Name, hash, keyPrefix)
	}

	writeJSON(w, http.StatusCreated, map[string]interface{}{
		"id":         id,
		"name":       req.Name,
		"key":        rawKey,
		"key_prefix": keyPrefix,
		"created_at": now,
		"revoked":    false,
	})
}

func (aks *APIKeyStore) deleteKey(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if aks.pool != nil {
		aks.pool.Exec(r.Context(), `UPDATE api_keys SET revoked=true WHERE id=$1`, id)
	}
	w.WriteHeader(http.StatusNoContent)
}

func (aks *APIKeyStore) validateKey(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Key string `json:"key"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}
	if aks.pool == nil {
		writeJSON(w, http.StatusOK, map[string]interface{}{"valid": true})
		return
	}
	hash := sha256Hash(req.Key)
	var id string
	err := aks.pool.QueryRow(r.Context(),
		`SELECT id FROM api_keys WHERE key_hash=$1 AND revoked=false`, hash).Scan(&id)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]interface{}{"valid": false})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"valid": true})
}

type TeamStore struct {
	pool   *pgxpool.Pool
	logger *zap.Logger
}

func NewTeamStore(pool *pgxpool.Pool, log *zap.Logger) *TeamStore {
	return &TeamStore{pool: pool, logger: log}
}

func (ts *TeamStore) listTeams(w http.ResponseWriter, r *http.Request) {
	if ts.pool == nil {
		writeJSON(w, http.StatusOK, map[string]interface{}{"teams": []interface{}{}})
		return
	}
	rows, err := ts.pool.Query(r.Context(), `SELECT id, name, org_id, budget_limit_monthly, created_at, COALESCE(updated_at, created_at) FROM teams ORDER BY name`)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]interface{}{"teams": []interface{}{}})
		return
	}
	defer rows.Close()
	type teamRow struct {
		ID        string  `json:"id"`
		Name      string  `json:"name"`
		OrgID     string  `json:"org_id"`
		Budget    float64 `json:"budget_limit_monthly"`
		CreatedAt string  `json:"created_at"`
		UpdatedAt string  `json:"updated_at"`
	}
	var teams []teamRow
	for rows.Next() {
		var t teamRow
		var createdAt, updatedAt time.Time
		if err := rows.Scan(&t.ID, &t.Name, &t.OrgID, &t.Budget, &createdAt, &updatedAt); err != nil {
			continue
		}
		t.CreatedAt = createdAt.Format(time.RFC3339)
		t.UpdatedAt = updatedAt.Format(time.RFC3339)
		teams = append(teams, t)
	}
	if teams == nil {
		teams = []teamRow{}
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"teams": teams})
}

func (ts *TeamStore) createTeam(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name   string  `json:"name"`
		OrgID  string  `json:"org_id"`
		Budget float64 `json:"budget_limit_monthly"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}
	if req.Name == "" {
		http.Error(w, `{"error":"name is required"}`, http.StatusBadRequest)
		return
	}
	if req.OrgID == "" {
		req.OrgID = "00000000-0000-0000-0000-000000000001"
	}
	id := uuid.New().String()
	now := time.Now().Format(time.RFC3339)
	if ts.pool != nil {
		ts.pool.Exec(r.Context(),
			`INSERT INTO teams (id, name, org_id, budget_limit_monthly) VALUES ($1, $2, $3, $4)`,
			id, req.Name, req.OrgID, req.Budget)
	}
	writeJSON(w, http.StatusCreated, map[string]interface{}{
		"id": id, "name": req.Name, "org_id": req.OrgID,
		"budget_limit_monthly": req.Budget, "created_at": now, "updated_at": now,
	})
}

func (ts *TeamStore) getTeam(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if ts.pool == nil {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}
	var name, orgID string
	var budget float64
	var createdAt, updatedAt time.Time
	err := ts.pool.QueryRow(r.Context(),
		`SELECT name, org_id, budget_limit_monthly, created_at, COALESCE(updated_at, created_at) FROM teams WHERE id=$1`, id).
		Scan(&name, &orgID, &budget, &createdAt, &updatedAt)
	if err != nil {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"id": id, "name": name, "org_id": orgID,
		"budget_limit_monthly": budget,
		"created_at":           createdAt.Format(time.RFC3339),
		"updated_at":           updatedAt.Format(time.RFC3339),
	})
}

func (ts *TeamStore) updateTeam(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req struct {
		Name   string   `json:"name"`
		Budget *float64 `json:"budget_limit_monthly"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}
	if ts.pool != nil {
		if req.Name != "" {
			ts.pool.Exec(r.Context(), `UPDATE teams SET name=$2, updated_at=NOW() WHERE id=$1`, id, req.Name)
		}
		if req.Budget != nil {
			ts.pool.Exec(r.Context(), `UPDATE teams SET budget_limit_monthly=$2, updated_at=NOW() WHERE id=$1`, id, *req.Budget)
		}
	}
	ts.getTeam(w, r)
}

func (ts *TeamStore) deleteTeam(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if ts.pool != nil {
		ts.pool.Exec(r.Context(), `DELETE FROM teams WHERE id=$1`, id)
	}
	w.WriteHeader(http.StatusNoContent)
}

func (ts *TeamStore) listProjects(w http.ResponseWriter, r *http.Request) {
	teamID := chi.URLParam(r, "id")
	if ts.pool == nil {
		writeJSON(w, http.StatusOK, map[string]interface{}{"projects": []interface{}{}})
		return
	}
	rows, err := ts.pool.Query(r.Context(),
		`SELECT id, name, team_id, budget_limit_monthly, created_at, COALESCE(updated_at, created_at) FROM projects WHERE team_id=$1 ORDER BY name`, teamID)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]interface{}{"projects": []interface{}{}})
		return
	}
	defer rows.Close()
	type projRow struct {
		ID        string  `json:"id"`
		Name      string  `json:"name"`
		TeamID    string  `json:"team_id"`
		Budget    float64 `json:"budget_limit_monthly"`
		CreatedAt string  `json:"created_at"`
		UpdatedAt string  `json:"updated_at"`
	}
	var projects []projRow
	for rows.Next() {
		var p projRow
		var createdAt, updatedAt time.Time
		if err := rows.Scan(&p.ID, &p.Name, &p.TeamID, &p.Budget, &createdAt, &updatedAt); err != nil {
			continue
		}
		p.CreatedAt = createdAt.Format(time.RFC3339)
		p.UpdatedAt = updatedAt.Format(time.RFC3339)
		projects = append(projects, p)
	}
	if projects == nil {
		projects = []projRow{}
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"projects": projects})
}

func (ts *TeamStore) createProject(w http.ResponseWriter, r *http.Request) {
	teamID := chi.URLParam(r, "id")
	var req struct {
		Name   string  `json:"name"`
		Budget float64 `json:"budget_limit_monthly"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}
	if req.Name == "" {
		http.Error(w, `{"error":"name is required"}`, http.StatusBadRequest)
		return
	}
	id := uuid.New().String()
	now := time.Now().Format(time.RFC3339)
	if ts.pool != nil {
		ts.pool.Exec(r.Context(),
			`INSERT INTO projects (id, name, team_id, budget_limit_monthly) VALUES ($1, $2, $3, $4)`,
			id, req.Name, teamID, req.Budget)
	}
	writeJSON(w, http.StatusCreated, map[string]interface{}{
		"id": id, "name": req.Name, "team_id": teamID,
		"budget_limit_monthly": req.Budget, "created_at": now, "updated_at": now,
	})
}

func (ts *TeamStore) listAllProjects(w http.ResponseWriter, r *http.Request) {
	if ts.pool == nil {
		writeJSON(w, http.StatusOK, map[string]interface{}{"projects": []interface{}{}})
		return
	}
	rows, err := ts.pool.Query(r.Context(),
		`SELECT p.id, p.name, p.team_id, p.budget_limit_monthly, p.created_at, COALESCE(p.updated_at, p.created_at) FROM projects p ORDER BY p.name`)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]interface{}{"projects": []interface{}{}})
		return
	}
	defer rows.Close()
	type projRow struct {
		ID        string  `json:"id"`
		Name      string  `json:"name"`
		TeamID    string  `json:"team_id"`
		Budget    float64 `json:"budget_limit_monthly"`
		CreatedAt string  `json:"created_at"`
		UpdatedAt string  `json:"updated_at"`
	}
	var projects []projRow
	for rows.Next() {
		var p projRow
		var createdAt, updatedAt time.Time
		if err := rows.Scan(&p.ID, &p.Name, &p.TeamID, &p.Budget, &createdAt, &updatedAt); err != nil {
			continue
		}
		p.CreatedAt = createdAt.Format(time.RFC3339)
		p.UpdatedAt = updatedAt.Format(time.RFC3339)
		projects = append(projects, p)
	}
	if projects == nil {
		projects = []projRow{}
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"projects": projects})
}

func (ts *TeamStore) getProject(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if ts.pool == nil {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}
	var name, teamID string
	var budget float64
	var createdAt, updatedAt time.Time
	err := ts.pool.QueryRow(r.Context(),
		`SELECT name, team_id, budget_limit_monthly, created_at, COALESCE(updated_at, created_at) FROM projects WHERE id=$1`, id).
		Scan(&name, &teamID, &budget, &createdAt, &updatedAt)
	if err != nil {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"id": id, "name": name, "team_id": teamID,
		"budget_limit_monthly": budget,
		"created_at":           createdAt.Format(time.RFC3339),
		"updated_at":           updatedAt.Format(time.RFC3339),
	})
}

func (ts *TeamStore) updateProject(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req struct {
		Name   string   `json:"name"`
		Budget *float64 `json:"budget_limit_monthly"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}
	if ts.pool != nil {
		if req.Name != "" {
			ts.pool.Exec(r.Context(), `UPDATE projects SET name=$2, updated_at=NOW() WHERE id=$1`, id, req.Name)
		}
		if req.Budget != nil {
			ts.pool.Exec(r.Context(), `UPDATE projects SET budget_limit_monthly=$2, updated_at=NOW() WHERE id=$1`, id, *req.Budget)
		}
	}
	ts.getProject(w, r)
}

func (ts *TeamStore) deleteProject(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if ts.pool != nil {
		ts.pool.Exec(r.Context(), `DELETE FROM projects WHERE id=$1`, id)
	}
	w.WriteHeader(http.StatusNoContent)
}

type KillSwitchRule struct {
	ID              string  `json:"id"`
	Name            string  `json:"name"`
	Scope           string  `json:"scope"`
	ScopeID         string  `json:"scope_id"`
	ThresholdAmount float64 `json:"threshold_amount"`
	ThresholdWindow string  `json:"threshold_window"`
	Action          string  `json:"action"`
	Enabled         bool    `json:"enabled"`
	CreatedAt       string  `json:"created_at"`
}

type KillSwitchStore struct {
	mu     sync.RWMutex
	rules  map[string]*KillSwitchRule
	pool   *pgxpool.Pool
	logger *zap.Logger
}

func NewKillSwitchStore(pool *pgxpool.Pool, log *zap.Logger) *KillSwitchStore {
	ks := &KillSwitchStore{
		rules:  make(map[string]*KillSwitchRule),
		pool:   pool,
		logger: log,
	}
	if pool != nil {
		ks.loadFromDB()
	}
	return ks
}

func (ks *KillSwitchStore) loadFromDB() {
	rows, err := ks.pool.Query(context.Background(),
		`SELECT id, COALESCE(name, ''), COALESCE(scope, 'agent'), COALESCE(scope_id, '00000000-0000-0000-0000-000000000000'), threshold_amount, COALESCE(threshold_window, '1d'), COALESCE(action, 'suspend'), enabled, created_at FROM kill_switch_rules ORDER BY created_at DESC`)
	if err != nil {
		ks.logger.Warn("failed to load kill switch rules from DB", zap.Error(err))
		return
	}
	defer rows.Close()

	for rows.Next() {
		r := &KillSwitchRule{}
		var createdAt time.Time
		if err := rows.Scan(&r.ID, &r.Name, &r.Scope, &r.ScopeID, &r.ThresholdAmount, &r.ThresholdWindow, &r.Action, &r.Enabled, &createdAt); err != nil {
			ks.logger.Error("failed to scan kill switch rule", zap.Error(err))
			continue
		}
		r.CreatedAt = createdAt.Format(time.RFC3339)
		ks.rules[r.ID] = r
	}
}

func (ks *KillSwitchStore) listHandler(w http.ResponseWriter, r *http.Request) {
	ks.mu.RLock()
	defer ks.mu.RUnlock()

	list := make([]*KillSwitchRule, 0, len(ks.rules))
	for _, r := range ks.rules {
		list = append(list, r)
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"rules": list})
}

func (ks *KillSwitchStore) createHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name            string  `json:"name"`
		Scope           string  `json:"scope"`
		ScopeID         string  `json:"scope_id"`
		ThresholdAmount float64 `json:"threshold_amount"`
		ThresholdWindow string  `json:"threshold_window"`
		Action          string  `json:"action"`
		Enabled         bool    `json:"enabled"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}
	if req.Scope == "" {
		req.Scope = "agent"
	}
	if req.ThresholdWindow == "" {
		req.ThresholdWindow = "1d"
	}
	if req.Action == "" {
		req.Action = "suspend"
	}
	if req.ScopeID == "" {
		req.ScopeID = "00000000-0000-0000-0000-000000000000"
	}

	rule := &KillSwitchRule{
		ID:              uuid.New().String(),
		Name:            req.Name,
		Scope:           req.Scope,
		ScopeID:         req.ScopeID,
		ThresholdAmount: req.ThresholdAmount,
		ThresholdWindow: req.ThresholdWindow,
		Action:          req.Action,
		Enabled:         req.Enabled,
		CreatedAt:       time.Now().Format(time.RFC3339),
	}

	ks.mu.Lock()
	ks.rules[rule.ID] = rule
	ks.mu.Unlock()

	if ks.pool != nil {
		ks.pool.Exec(r.Context(),
			`INSERT INTO kill_switch_rules (id, name, scope, scope_id, threshold_amount, threshold_window, action, enabled) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
			rule.ID, rule.Name, rule.Scope, rule.ScopeID, rule.ThresholdAmount, rule.ThresholdWindow, rule.Action, rule.Enabled)
	}

	writeJSON(w, http.StatusCreated, rule)
}

func (ks *KillSwitchStore) updateHandler(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req struct {
		Enabled *bool `json:"enabled"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}

	ks.mu.Lock()
	defer ks.mu.Unlock()

	rule, ok := ks.rules[id]
	if !ok {
		http.Error(w, `{"error":"rule not found"}`, http.StatusNotFound)
		return
	}
	if req.Enabled != nil {
		rule.Enabled = *req.Enabled
	}

	if ks.pool != nil {
		ks.pool.Exec(r.Context(), `UPDATE kill_switch_rules SET enabled=$2 WHERE id=$1`, rule.ID, rule.Enabled)
	}

	writeJSON(w, http.StatusOK, rule)
}

func (ks *KillSwitchStore) deleteHandler(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	ks.mu.Lock()
	delete(ks.rules, id)
	ks.mu.Unlock()

	if ks.pool != nil {
		ks.pool.Exec(r.Context(), `DELETE FROM kill_switch_rules WHERE id=$1`, id)
	}

	w.WriteHeader(http.StatusNoContent)
}

type PricingStore struct {
	pool   *pgxpool.Pool
	logger *zap.Logger
}

func NewPricingStore(pool *pgxpool.Pool, log *zap.Logger) *PricingStore {
	ps := &PricingStore{pool: pool, logger: log}
	if pool != nil {
		go ps.seedDefaultPricing()
	}
	return ps
}

func (ps *PricingStore) seedDefaultPricing() {
	defaults := []struct {
		Provider string
		Model    string
		Input    float64
		Output   float64
	}{
		{"openai", "gpt-4o", 0.0000025, 0.00001},
		{"openai", "gpt-4o-mini", 0.00000015, 0.0000006},
		{"openai", "gpt-4-turbo", 0.00001, 0.00003},
		{"openai", "gpt-3.5-turbo", 0.0000005, 0.0000015},
		{"anthropic", "claude-sonnet-4-20250514", 0.000003, 0.000015},
		{"anthropic", "claude-3-5-haiku-20241022", 0.0000008, 0.000004},
		{"anthropic", "claude-3-opus-20240229", 0.000015, 0.000075},
		{"xai", "grok-3-mini-fast", 0.0000003, 0.0000005},
		{"xai", "grok-3", 0.000003, 0.000015},
		{"google", "gemini-2.0-flash", 0.0000001, 0.0000004},
		{"google", "gemini-1.5-pro", 0.00000125, 0.000005},
	}
	for _, d := range defaults {
		ps.pool.Exec(context.Background(),
			`INSERT INTO model_pricing (provider, model, input_cost_per_token, output_cost_per_token)
			 VALUES ($1, $2, $3, $4) ON CONFLICT (provider, model) DO NOTHING`,
			d.Provider, d.Model, d.Input, d.Output)
	}
}

func (ps *PricingStore) listPricing(w http.ResponseWriter, r *http.Request) {
	if ps.pool == nil {
		writeJSON(w, http.StatusOK, map[string]interface{}{"pricing": []interface{}{}})
		return
	}
	rows, err := ps.pool.Query(r.Context(),
		`SELECT id, provider, model, input_cost_per_token, output_cost_per_token, updated_at FROM model_pricing ORDER BY provider, model`)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]interface{}{"pricing": []interface{}{}})
		return
	}
	defer rows.Close()
	type pricingRow struct {
		ID         string  `json:"id"`
		Provider   string  `json:"provider"`
		Model      string  `json:"model"`
		InputCost  float64 `json:"input_cost_per_token"`
		OutputCost float64 `json:"output_cost_per_token"`
		UpdatedAt  string  `json:"updated_at"`
	}
	var pricing []pricingRow
	for rows.Next() {
		var p pricingRow
		var updatedAt time.Time
		if err := rows.Scan(&p.ID, &p.Provider, &p.Model, &p.InputCost, &p.OutputCost, &updatedAt); err != nil {
			continue
		}
		p.UpdatedAt = updatedAt.Format(time.RFC3339)
		pricing = append(pricing, p)
	}
	if pricing == nil {
		pricing = []pricingRow{}
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"pricing": pricing})
}

func (ps *PricingStore) refreshPricing(w http.ResponseWriter, r *http.Request) {
	if ps.pool == nil {
		writeJSON(w, http.StatusOK, map[string]interface{}{"message": "no database"})
		return
	}
	go ps.fetchExternalPricing()
	writeJSON(w, http.StatusOK, map[string]interface{}{"message": "refresh started"})
}

func (ps *PricingStore) fetchExternalPricing() {
	resp, err := http.Get("https://raw.githubusercontent.com/BerriAI/litellm/main/model_prices_and_context_window.json")
	if err != nil {
		ps.logger.Warn("failed to fetch external pricing", zap.Error(err))
		return
	}
	defer resp.Body.Close()

	var data map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		ps.logger.Warn("failed to decode external pricing", zap.Error(err))
		return
	}

	count := 0
	for modelName, v := range data {
		info, ok := v.(map[string]interface{})
		if !ok {
			continue
		}
		provider := ""
		if p, ok := info["litellm_provider"].(string); ok {
			switch {
			case strings.HasPrefix(p, "openai"):
				provider = "openai"
			case strings.HasPrefix(p, "anthropic") || strings.HasPrefix(p, "claude"):
				provider = "anthropic"
			case strings.HasPrefix(p, "vertex_ai") || strings.HasPrefix(p, "gemini"):
				provider = "google"
			case strings.HasPrefix(p, "xai"):
				provider = "xai"
			default:
				continue
			}
		} else {
			continue
		}

		inputCost, _ := info["input_cost_per_token"].(float64)
		outputCost, _ := info["output_cost_per_token"].(float64)
		if inputCost == 0 && outputCost == 0 {
			continue
		}

		ps.pool.Exec(context.Background(),
			`INSERT INTO model_pricing (provider, model, input_cost_per_token, output_cost_per_token, updated_at)
			 VALUES ($1, $2, $3, $4, NOW())
			 ON CONFLICT (provider, model) DO UPDATE SET input_cost_per_token=$3, output_cost_per_token=$4, updated_at=NOW()`,
			provider, modelName, inputCost, outputCost)
		count++
	}
	ps.logger.Info("external pricing refreshed", zap.Int("models_updated", count))
}

func (ps *PricingStore) updatePricing(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req struct {
		InputCost  *float64 `json:"input_cost_per_token"`
		OutputCost *float64 `json:"output_cost_per_token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}
	if ps.pool != nil {
		if req.InputCost != nil {
			ps.pool.Exec(r.Context(), `UPDATE model_pricing SET input_cost_per_token=$2, updated_at=NOW() WHERE id=$1`, id, *req.InputCost)
		}
		if req.OutputCost != nil {
			ps.pool.Exec(r.Context(), `UPDATE model_pricing SET output_cost_per_token=$2, updated_at=NOW() WHERE id=$1`, id, *req.OutputCost)
		}
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"message": "updated"})
}
