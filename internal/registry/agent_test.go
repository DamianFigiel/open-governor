package registry

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func setupRouter(svc *Service) *chi.Mux {
	r := chi.NewRouter()
	r.Route("/agents", func(r chi.Router) {
		r.Get("/", svc.ListAgents)
		r.Post("/", svc.CreateAgent)
		r.Get("/{id}", svc.GetAgent)
		r.Put("/{id}", svc.UpdateAgent)
		r.Delete("/{id}", svc.DeleteAgent)
		r.Get("/{id}/versions", svc.ListVersions)
		r.Post("/{id}/rollback", svc.RollbackAgent)
	})
	return r
}

func TestListAgents_Empty(t *testing.T) {
	svc := NewService(zap.NewNop())
	r := setupRouter(svc)

	req := httptest.NewRequest(http.MethodGet, "/agents", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, float64(0), resp["total"])
}

func TestCreateAndGetAgent(t *testing.T) {
	svc := NewService(zap.NewNop())
	r := setupRouter(svc)

	body := `{"name":"test-agent","team_id":"00000000-0000-0000-0000-000000000001","project_id":"00000000-0000-0000-0000-000000000002","model_provider":"openai","model_name":"gpt-4o"}`
	req := httptest.NewRequest(http.MethodPost, "/agents", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var agent map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &agent)
	require.NoError(t, err)
	assert.Equal(t, "test-agent", agent["name"])
	assert.Equal(t, "openai", agent["model_provider"])
	assert.Equal(t, "v1.0", agent["version"])

	agentID := agent["id"].(string)
	req2 := httptest.NewRequest(http.MethodGet, "/agents/"+agentID, nil)
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)

	assert.Equal(t, http.StatusOK, w2.Code)
}

func TestUpdateAgent(t *testing.T) {
	svc := NewService(zap.NewNop())
	r := setupRouter(svc)

	createBody := `{"name":"agent-v1","team_id":"00000000-0000-0000-0000-000000000001","project_id":"00000000-0000-0000-0000-000000000002","model_provider":"openai","model_name":"gpt-4o"}`
	req := httptest.NewRequest(http.MethodPost, "/agents", bytes.NewBufferString(createBody))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	var agent map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &agent)
	agentID := agent["id"].(string)

	updateBody := `{"name":"agent-v2","model_name":"gpt-4o-mini"}`
	req2 := httptest.NewRequest(http.MethodPut, "/agents/"+agentID, bytes.NewBufferString(updateBody))
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)

	assert.Equal(t, http.StatusOK, w2.Code)

	var updated map[string]interface{}
	json.Unmarshal(w2.Body.Bytes(), &updated)
	assert.Equal(t, "agent-v2", updated["name"])
	assert.Equal(t, "v1.1", updated["version"])
}

func TestDeleteAgent(t *testing.T) {
	svc := NewService(zap.NewNop())
	r := setupRouter(svc)

	createBody := `{"name":"to-delete","team_id":"00000000-0000-0000-0000-000000000001","project_id":"00000000-0000-0000-0000-000000000002","model_provider":"openai","model_name":"gpt-4o"}`
	req := httptest.NewRequest(http.MethodPost, "/agents", bytes.NewBufferString(createBody))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	var agent map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &agent)
	agentID := agent["id"].(string)

	req2 := httptest.NewRequest(http.MethodDelete, "/agents/"+agentID, nil)
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	assert.Equal(t, http.StatusNoContent, w2.Code)

	req3 := httptest.NewRequest(http.MethodGet, "/agents/"+agentID, nil)
	w3 := httptest.NewRecorder()
	r.ServeHTTP(w3, req3)
	assert.Equal(t, http.StatusNotFound, w3.Code)
}

func TestListVersions(t *testing.T) {
	svc := NewService(zap.NewNop())
	r := setupRouter(svc)

	createBody := `{"name":"versioned-agent","team_id":"00000000-0000-0000-0000-000000000001","project_id":"00000000-0000-0000-0000-000000000002","model_provider":"openai","model_name":"gpt-4o"}`
	req := httptest.NewRequest(http.MethodPost, "/agents", bytes.NewBufferString(createBody))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	var agent map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &agent)
	agentID := agent["id"].(string)

	updateBody := `{"model_name":"gpt-4o-mini"}`
	req2 := httptest.NewRequest(http.MethodPut, "/agents/"+agentID, bytes.NewBufferString(updateBody))
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)

	req3 := httptest.NewRequest(http.MethodGet, "/agents/"+agentID+"/versions", nil)
	w3 := httptest.NewRecorder()
	r.ServeHTTP(w3, req3)

	assert.Equal(t, http.StatusOK, w3.Code)

	var versions map[string]interface{}
	json.Unmarshal(w3.Body.Bytes(), &versions)
	vList := versions["versions"].([]interface{})
	assert.Len(t, vList, 2)
}

func TestGetAgent_NotFound(t *testing.T) {
	svc := NewService(zap.NewNop())
	r := setupRouter(svc)

	req := httptest.NewRequest(http.MethodGet, "/agents/00000000-0000-0000-0000-000000000099", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}
