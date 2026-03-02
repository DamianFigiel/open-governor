package registry

import (
	"encoding/json"
	"net/http"
	"sync"
	"time"

	authpkg "github.com/open-governor/open-governor/internal/auth"
	"github.com/open-governor/open-governor/internal/models"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type Service struct {
	mu        sync.RWMutex
	store     Store
	logger    *zap.Logger
	jwtSecret string
}

func NewService(logger *zap.Logger) *Service {
	return &Service{
		store:  NewMemoryStore(),
		logger: logger,
	}
}

func NewServiceWithStore(store Store, logger *zap.Logger) *Service {
	return &Service{
		store:  store,
		logger: logger,
	}
}

func (s *Service) SetJWTSecret(secret string) {
	s.jwtSecret = secret
}

func (s *Service) ListAgents(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	agents, err := s.store.ListAgents(r.Context())
	if err != nil {
		s.logger.Error("failed to list agents", zap.Error(err))
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}
	if agents == nil {
		agents = []*models.Agent{}
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"agents": agents,
		"total":  len(agents),
	})
}

func (s *Service) CreateAgent(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name          string          `json:"name"`
		TeamID        string          `json:"team_id"`
		ProjectID     string          `json:"project_id"`
		ModelProvider string          `json:"model_provider"`
		ModelName     string          `json:"model_name"`
		ConfigJSON    json.RawMessage `json:"config_json"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}

	teamID, _ := uuid.Parse(req.TeamID)
	projectID, _ := uuid.Parse(req.ProjectID)

	agent := &models.Agent{
		ID:            uuid.New(),
		Name:          req.Name,
		Version:       "v1.0",
		TeamID:        teamID,
		ProjectID:     projectID,
		ModelProvider: req.ModelProvider,
		ModelName:     req.ModelName,
		RiskScore:     0,
		Status:        models.AgentStatusActive,
		ConfigJSON:    req.ConfigJSON,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	version := &models.AgentVersion{
		ID:              uuid.New(),
		AgentID:         agent.ID,
		VersionTag:      "v1.0",
		ModelConfig:     req.ModelProvider + "/" + req.ModelName,
		BehavioralScore: 0,
		DeployedAt:      time.Now(),
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if err := s.store.CreateAgent(r.Context(), agent); err != nil {
		s.logger.Error("failed to create agent", zap.Error(err))
		http.Error(w, `{"error":"failed to create agent"}`, http.StatusInternalServerError)
		return
	}
	if err := s.store.CreateVersion(r.Context(), version); err != nil {
		s.logger.Error("failed to create version", zap.Error(err))
	}

	s.logger.Info("agent created",
		zap.String("id", agent.ID.String()),
		zap.String("name", agent.Name),
	)

	response := map[string]interface{}{
		"id":             agent.ID,
		"name":           agent.Name,
		"version":        agent.Version,
		"team_id":        agent.TeamID,
		"project_id":     agent.ProjectID,
		"model_provider": agent.ModelProvider,
		"model_name":     agent.ModelName,
		"risk_score":     agent.RiskScore,
		"status":         agent.Status,
		"config_json":    agent.ConfigJSON,
		"created_at":     agent.CreatedAt,
		"updated_at":     agent.UpdatedAt,
	}

	if s.jwtSecret != "" {
		agentToken := s.generateAgentToken(agent)
		response["agent_token"] = agentToken
	}

	writeJSON(w, http.StatusCreated, response)
}

func (s *Service) GetAgent(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, `{"error":"invalid agent id"}`, http.StatusBadRequest)
		return
	}

	s.mu.RLock()
	agent, err := s.store.GetAgent(r.Context(), id)
	s.mu.RUnlock()

	if err != nil {
		http.Error(w, `{"error":"agent not found"}`, http.StatusNotFound)
		return
	}

	writeJSON(w, http.StatusOK, agent)
}

func (s *Service) UpdateAgent(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, `{"error":"invalid agent id"}`, http.StatusBadRequest)
		return
	}

	var req struct {
		Name          string          `json:"name"`
		ModelProvider string          `json:"model_provider"`
		ModelName     string          `json:"model_name"`
		ConfigJSON    json.RawMessage `json:"config_json"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	agent, err := s.store.GetAgent(r.Context(), id)
	if err != nil {
		http.Error(w, `{"error":"agent not found"}`, http.StatusNotFound)
		return
	}

	if req.Name != "" {
		agent.Name = req.Name
	}
	if req.ModelProvider != "" {
		agent.ModelProvider = req.ModelProvider
	}
	if req.ModelName != "" {
		agent.ModelName = req.ModelName
	}
	if req.ConfigJSON != nil {
		agent.ConfigJSON = req.ConfigJSON
	}

	prevVersion := agent.Version
	agent.Version = incrementVersion(prevVersion)
	agent.UpdatedAt = time.Now()

	if err := s.store.UpdateAgent(r.Context(), agent); err != nil {
		http.Error(w, `{"error":"failed to update agent"}`, http.StatusInternalServerError)
		return
	}

	version := &models.AgentVersion{
		ID:              uuid.New(),
		AgentID:         agent.ID,
		VersionTag:      agent.Version,
		ModelConfig:     agent.ModelProvider + "/" + agent.ModelName,
		BehavioralScore: agent.RiskScore,
		DeployedAt:      time.Now(),
	}
	if err := s.store.CreateVersion(r.Context(), version); err != nil {
		s.logger.Error("failed to create version", zap.Error(err))
	}

	writeJSON(w, http.StatusOK, agent)
}

func (s *Service) DeleteAgent(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, `{"error":"invalid agent id"}`, http.StatusBadRequest)
		return
	}

	s.mu.Lock()
	if err := s.store.DeleteAgent(r.Context(), id); err != nil {
		s.mu.Unlock()
		http.Error(w, `{"error":"failed to delete agent"}`, http.StatusInternalServerError)
		return
	}
	s.mu.Unlock()

	w.WriteHeader(http.StatusNoContent)
}

func (s *Service) ListVersions(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, `{"error":"invalid agent id"}`, http.StatusBadRequest)
		return
	}

	s.mu.RLock()
	versions, err := s.store.ListVersions(r.Context(), id)
	s.mu.RUnlock()

	if err != nil {
		http.Error(w, `{"error":"agent not found"}`, http.StatusNotFound)
		return
	}
	if versions == nil {
		versions = []*models.AgentVersion{}
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"versions": versions,
	})
}

func (s *Service) RollbackAgent(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, `{"error":"invalid agent id"}`, http.StatusBadRequest)
		return
	}

	var req struct {
		VersionID string `json:"version_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}

	targetVersionID, err := uuid.Parse(req.VersionID)
	if err != nil {
		http.Error(w, `{"error":"invalid version id"}`, http.StatusBadRequest)
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	agent, err := s.store.GetAgent(r.Context(), id)
	if err != nil {
		http.Error(w, `{"error":"agent not found"}`, http.StatusNotFound)
		return
	}

	versions, err := s.store.ListVersions(r.Context(), id)
	if err != nil {
		http.Error(w, `{"error":"failed to list versions"}`, http.StatusInternalServerError)
		return
	}

	var targetVersion *models.AgentVersion
	for _, v := range versions {
		if v.ID == targetVersionID {
			targetVersion = v
			break
		}
	}
	if targetVersion == nil {
		http.Error(w, `{"error":"version not found"}`, http.StatusNotFound)
		return
	}

	now := time.Now()
	targetVersion.RolledBackAt = &now
	agent.Version = targetVersion.VersionTag
	agent.Status = models.AgentStatusRollback
	agent.UpdatedAt = now

	if err := s.store.UpdateAgent(r.Context(), agent); err != nil {
		http.Error(w, `{"error":"failed to rollback"}`, http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, agent)
}

func (s *Service) generateAgentToken(agent *models.Agent) string {
	claims := authpkg.Claims{
		Sub:       agent.ID.String(),
		TeamID:    agent.TeamID.String(),
		ProjectID: agent.ProjectID.String(),
		Role:      "agent",
		Exp:       time.Now().Add(365 * 24 * time.Hour).Unix(),
		Iat:       time.Now().Unix(),
	}
	token, err := authpkg.GenerateToken(claims, s.jwtSecret)
	if err != nil {
		s.logger.Error("failed to generate agent token", zap.Error(err))
		return ""
	}
	return token
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func incrementVersion(v string) string {
	if len(v) < 2 {
		return "v1.1"
	}
	parts := []byte(v)
	last := parts[len(parts)-1]
	if last >= '0' && last < '9' {
		parts[len(parts)-1] = last + 1
		return string(parts)
	}
	return v + ".1"
}
