package proxy

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"go.uber.org/zap"
)

type AgentVerifier struct {
	registryURL string
	client      *http.Client
	logger      *zap.Logger

	mu       sync.RWMutex
	cache    map[string]agentCacheEntry
	cacheTTL time.Duration
}

type agentCacheEntry struct {
	valid     bool
	fetchedAt time.Time
}

func NewAgentVerifier(registryURL string, logger *zap.Logger) *AgentVerifier {
	return &AgentVerifier{
		registryURL: registryURL,
		client:      &http.Client{Timeout: 3 * time.Second},
		logger:      logger,
		cache:       make(map[string]agentCacheEntry),
		cacheTTL:    30 * time.Second,
	}
}

func (v *AgentVerifier) IsRegistered(ctx context.Context, agentID string) (bool, error) {
	if agentID == "" || agentID == "00000000-0000-0000-0000-000000000000" {
		return false, fmt.Errorf("empty agent_id")
	}

	v.mu.RLock()
	entry, ok := v.cache[agentID]
	v.mu.RUnlock()

	if ok && time.Since(entry.fetchedAt) < v.cacheTTL {
		return entry.valid, nil
	}

	url := v.registryURL + "/api/v1/registry/agents/" + agentID
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return false, err
	}

	resp, err := v.client.Do(req)
	if err != nil {
		v.logger.Debug("registry unreachable, allowing request", zap.Error(err))
		return true, nil
	}
	defer func() {
		io.ReadAll(resp.Body)
		resp.Body.Close()
	}()

	valid := resp.StatusCode == http.StatusOK

	v.mu.Lock()
	v.cache[agentID] = agentCacheEntry{valid: valid, fetchedAt: time.Now()}
	v.mu.Unlock()

	if !valid {
		return false, fmt.Errorf("agent %s not found in registry (status %d)", agentID, resp.StatusCode)
	}

	return true, nil
}

func (v *AgentVerifier) GetAgentStatus(ctx context.Context, agentID string) (string, error) {
	url := v.registryURL + "/api/v1/registry/agents/" + agentID
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return "", err
	}

	resp, err := v.client.Do(req)
	if err != nil {
		return "unknown", nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "unregistered", nil
	}

	body, _ := io.ReadAll(resp.Body)
	var agent struct {
		Status string `json:"status"`
	}
	json.Unmarshal(body, &agent)
	if agent.Status == "" {
		return "active", nil
	}
	return agent.Status, nil
}
