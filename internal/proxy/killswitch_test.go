package proxy

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

func TestKillSwitch_NoRules_Allows(t *testing.T) {
	apiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{"rules": []interface{}{}})
	}))
	defer apiSrv.Close()

	ks := NewKillSwitchChecker(apiSrv.URL, "http://unused", zap.NewNop())
	ok, reason := ks.Check(context.Background(), "agent-1", "team-1")
	assert.True(t, ok)
	assert.Empty(t, reason)
}

func TestKillSwitch_UnderThreshold_Allows(t *testing.T) {
	apiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"rules": []killSwitchRule{
				{ID: "r1", Scope: "team", ScopeID: "00000000-0000-0000-0000-000000000000", ThresholdAmount: 100, Action: "suspend", Enabled: true},
			},
		})
	}))
	defer apiSrv.Close()

	auditSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{"total_cost": 5.0, "by_agent": []interface{}{}})
	}))
	defer auditSrv.Close()

	ks := NewKillSwitchChecker(apiSrv.URL, auditSrv.URL, zap.NewNop())
	ok, reason := ks.Check(context.Background(), "agent-1", "team-1")
	assert.True(t, ok)
	assert.Empty(t, reason)
}

func TestKillSwitch_OverThreshold_Blocks(t *testing.T) {
	apiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"rules": []killSwitchRule{
				{ID: "r1", Scope: "team", ScopeID: "00000000-0000-0000-0000-000000000000", ThresholdAmount: 1.0, Action: "suspend", Enabled: true},
			},
		})
	}))
	defer apiSrv.Close()

	auditSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{"total_cost": 5.0, "by_agent": []interface{}{}})
	}))
	defer auditSrv.Close()

	ks := NewKillSwitchChecker(apiSrv.URL, auditSrv.URL, zap.NewNop())
	ok, reason := ks.Check(context.Background(), "agent-1", "team-1")
	assert.False(t, ok)
	assert.Contains(t, reason, "kill switch")
}

func TestKillSwitch_DisabledRule_Allows(t *testing.T) {
	apiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"rules": []killSwitchRule{
				{ID: "r1", Scope: "team", ScopeID: "00000000-0000-0000-0000-000000000000", ThresholdAmount: 0.01, Action: "suspend", Enabled: false},
			},
		})
	}))
	defer apiSrv.Close()

	ks := NewKillSwitchChecker(apiSrv.URL, "http://unused", zap.NewNop())
	ok, reason := ks.Check(context.Background(), "agent-1", "team-1")
	assert.True(t, ok)
	assert.Empty(t, reason)
}

func TestKillSwitch_AlertOnly_Allows(t *testing.T) {
	apiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"rules": []killSwitchRule{
				{ID: "r1", Scope: "team", ScopeID: "00000000-0000-0000-0000-000000000000", ThresholdAmount: 0.01, Action: "alert", Enabled: true},
			},
		})
	}))
	defer apiSrv.Close()

	ks := NewKillSwitchChecker(apiSrv.URL, "http://unused", zap.NewNop())
	ok, reason := ks.Check(context.Background(), "agent-1", "team-1")
	assert.True(t, ok)
	assert.Empty(t, reason)
}
