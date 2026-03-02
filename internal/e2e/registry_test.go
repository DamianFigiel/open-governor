package e2e

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/open-governor/open-governor/internal/models"
	"github.com/open-governor/open-governor/internal/registry"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func newTestRegistryRouter(t *testing.T) *httptest.Server {
	t.Helper()
	logger, _ := zap.NewDevelopment()
	svc := registry.NewService(logger)

	r := chi.NewRouter()
	r.Route("/api/v1/registry", func(r chi.Router) {
		r.Get("/agents", svc.ListAgents)
		r.Post("/agents", svc.CreateAgent)
		r.Get("/agents/{id}", svc.GetAgent)
		r.Put("/agents/{id}", svc.UpdateAgent)
		r.Delete("/agents/{id}", svc.DeleteAgent)
		r.Get("/agents/{id}/versions", svc.ListVersions)
		r.Post("/agents/{id}/rollback", svc.RollbackAgent)
	})

	return httptest.NewServer(r)
}

func createTestAgent(t *testing.T, baseURL string) *models.Agent {
	t.Helper()
	payload, _ := json.Marshal(map[string]interface{}{
		"name":           "test-agent",
		"team_id":        "00000000-0000-0000-0000-000000000001",
		"project_id":     "00000000-0000-0000-0000-000000000002",
		"model_provider": "openai",
		"model_name":     "gpt-4",
		"config_json":    map[string]string{"mode": "standard"},
	})

	resp, err := http.Post(baseURL+"/api/v1/registry/agents", "application/json", bytes.NewReader(payload))
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusCreated, resp.StatusCode)

	var agent models.Agent
	err = json.NewDecoder(resp.Body).Decode(&agent)
	require.NoError(t, err)
	return &agent
}

func TestRegistryCreateListGetDeleteFlow(t *testing.T) {
	srv := newTestRegistryRouter(t)
	defer srv.Close()

	agent := createTestAgent(t, srv.URL)
	assert.NotEmpty(t, agent.ID)
	assert.Equal(t, "test-agent", agent.Name)

	resp, err := http.Get(srv.URL + "/api/v1/registry/agents")
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var listResp map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&listResp)
	require.NoError(t, err)
	assert.Equal(t, float64(1), listResp["total"])

	resp2, err := http.Get(srv.URL + "/api/v1/registry/agents/" + agent.ID.String())
	require.NoError(t, err)
	defer resp2.Body.Close()
	assert.Equal(t, http.StatusOK, resp2.StatusCode)

	var fetched models.Agent
	err = json.NewDecoder(resp2.Body).Decode(&fetched)
	require.NoError(t, err)
	assert.Equal(t, agent.ID, fetched.ID)
	assert.Equal(t, "test-agent", fetched.Name)

	delReq, _ := http.NewRequest(http.MethodDelete, srv.URL+"/api/v1/registry/agents/"+agent.ID.String(), nil)
	resp3, err := http.DefaultClient.Do(delReq)
	require.NoError(t, err)
	defer resp3.Body.Close()
	assert.Equal(t, http.StatusNoContent, resp3.StatusCode)

	resp4, err := http.Get(srv.URL + "/api/v1/registry/agents/" + agent.ID.String())
	require.NoError(t, err)
	defer resp4.Body.Close()
	assert.Equal(t, http.StatusNotFound, resp4.StatusCode)
}

func TestRegistryVersioning(t *testing.T) {
	srv := newTestRegistryRouter(t)
	defer srv.Close()

	agent := createTestAgent(t, srv.URL)

	for i := 0; i < 2; i++ {
		payload, _ := json.Marshal(map[string]interface{}{
			"name":           "test-agent-updated",
			"model_provider": "anthropic",
			"model_name":     "claude-3",
		})
		req, _ := http.NewRequest(http.MethodPut, srv.URL+"/api/v1/registry/agents/"+agent.ID.String(), bytes.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		resp.Body.Close()
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	}

	resp, err := http.Get(srv.URL + "/api/v1/registry/agents/" + agent.ID.String() + "/versions")
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var versResp map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&versResp)
	require.NoError(t, err)

	versions, ok := versResp["versions"].([]interface{})
	require.True(t, ok)
	assert.Equal(t, 3, len(versions))
}

func TestRegistryRollback(t *testing.T) {
	srv := newTestRegistryRouter(t)
	defer srv.Close()

	agent := createTestAgent(t, srv.URL)

	updatePayload, _ := json.Marshal(map[string]interface{}{
		"name": "updated-agent",
	})
	updateReq, _ := http.NewRequest(http.MethodPut, srv.URL+"/api/v1/registry/agents/"+agent.ID.String(), bytes.NewReader(updatePayload))
	updateReq.Header.Set("Content-Type", "application/json")
	updateResp, err := http.DefaultClient.Do(updateReq)
	require.NoError(t, err)
	updateResp.Body.Close()

	versResp, err := http.Get(srv.URL + "/api/v1/registry/agents/" + agent.ID.String() + "/versions")
	require.NoError(t, err)

	var versData map[string]interface{}
	err = json.NewDecoder(versResp.Body).Decode(&versData)
	versResp.Body.Close()
	require.NoError(t, err)

	versions := versData["versions"].([]interface{})
	require.Len(t, versions, 2)

	firstVersion := versions[0].(map[string]interface{})
	firstVersionID := firstVersion["id"].(string)
	firstVersionTag := firstVersion["version_tag"].(string)

	rollbackPayload, _ := json.Marshal(map[string]interface{}{
		"version_id": firstVersionID,
	})
	rollbackReq, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/v1/registry/agents/"+agent.ID.String()+"/rollback", bytes.NewReader(rollbackPayload))
	rollbackReq.Header.Set("Content-Type", "application/json")
	rollbackResp, err := http.DefaultClient.Do(rollbackReq)
	require.NoError(t, err)
	defer rollbackResp.Body.Close()
	assert.Equal(t, http.StatusOK, rollbackResp.StatusCode)

	var rolledBack models.Agent
	err = json.NewDecoder(rollbackResp.Body).Decode(&rolledBack)
	require.NoError(t, err)
	assert.Equal(t, firstVersionTag, rolledBack.Version)
	assert.Equal(t, models.AgentStatusRollback, rolledBack.Status)
}
