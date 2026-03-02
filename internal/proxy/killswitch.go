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

type killSwitchRule struct {
	ID              string  `json:"id"`
	Scope           string  `json:"scope"`
	ScopeID         string  `json:"scope_id"`
	ThresholdAmount float64 `json:"threshold_amount"`
	ThresholdWindow string  `json:"threshold_window"`
	Action          string  `json:"action"`
	Enabled         bool    `json:"enabled"`
}

type costSummary struct {
	TotalCost    float64 `json:"total_cost"`
	RequestCount int     `json:"request_count"`
}

type KillSwitchChecker struct {
	apiURL   string
	auditURL string
	client   *http.Client
	logger   *zap.Logger

	mu         sync.RWMutex
	rules      []killSwitchRule
	lastFetch  time.Time
	cacheTTL   time.Duration
}

func NewKillSwitchChecker(apiURL, auditURL string, logger *zap.Logger) *KillSwitchChecker {
	return &KillSwitchChecker{
		apiURL:   apiURL,
		auditURL: auditURL,
		client:   &http.Client{Timeout: 3 * time.Second},
		logger:   logger,
		cacheTTL: 10 * time.Second,
	}
}

func (k *KillSwitchChecker) fetchRules(ctx context.Context) []killSwitchRule {
	k.mu.RLock()
	if time.Since(k.lastFetch) < k.cacheTTL && k.rules != nil {
		rules := k.rules
		k.mu.RUnlock()
		return rules
	}
	k.mu.RUnlock()

	url := k.apiURL + "/api/v1/killswitch/rules"
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil
	}

	resp, err := k.client.Do(req)
	if err != nil {
		k.logger.Debug("failed to fetch kill switch rules", zap.Error(err))
		return nil
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var result struct {
		Rules []killSwitchRule `json:"rules"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil
	}

	k.mu.Lock()
	k.rules = result.Rules
	k.lastFetch = time.Now()
	k.mu.Unlock()

	return result.Rules
}

func (k *KillSwitchChecker) getSpend(ctx context.Context, agentID string) float64 {
	url := k.auditURL + "/api/v1/audit/costs"
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return 0
	}

	resp, err := k.client.Do(req)
	if err != nil {
		return 0
	}
	defer resp.Body.Close()

	var result struct {
		TotalCost float64 `json:"total_cost"`
		ByAgent   []struct {
			AgentID   string  `json:"agent_id"`
			TotalCost float64 `json:"total_cost"`
		} `json:"by_agent"`
	}
	body, _ := io.ReadAll(resp.Body)
	if err := json.Unmarshal(body, &result); err != nil {
		return 0
	}

	if agentID == "" {
		return result.TotalCost
	}

	for _, a := range result.ByAgent {
		if a.AgentID == agentID {
			return a.TotalCost
		}
	}
	return 0
}

func (k *KillSwitchChecker) Check(ctx context.Context, agentID, teamID string) (bool, string) {
	rules := k.fetchRules(ctx)
	if len(rules) == 0 {
		return true, ""
	}

	for _, rule := range rules {
		if !rule.Enabled {
			continue
		}
		if rule.Action == "alert" {
			continue
		}

		var spend float64
		matched := false

		switch rule.Scope {
		case "agent":
			if rule.ScopeID == agentID {
				spend = k.getSpend(ctx, agentID)
				matched = true
			}
		case "team":
			if rule.ScopeID == "00000000-0000-0000-0000-000000000000" || rule.ScopeID == teamID {
				spend = k.getSpend(ctx, "")
				matched = true
			}
		case "project":
			spend = k.getSpend(ctx, "")
			matched = true
		}

		if matched && spend >= rule.ThresholdAmount {
			k.logger.Warn("kill switch triggered",
				zap.String("rule_id", rule.ID),
				zap.String("action", rule.Action),
				zap.Float64("spend", spend),
				zap.Float64("threshold", rule.ThresholdAmount),
				zap.String("agent_id", agentID),
			)
			return false, fmt.Sprintf("kill switch: spending $%.4f exceeds $%.2f threshold (%s)",
				spend, rule.ThresholdAmount, rule.Action)
		}
	}

	return true, ""
}
