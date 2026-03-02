package e2e

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/open-governor/open-governor/internal/config"
	"github.com/open-governor/open-governor/internal/proxy"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func newTestProxyHandler(t *testing.T, backendURL string) http.Handler {
	t.Helper()
	cfg := &config.Config{
		CredentialEncryptKey: "test-key-32-bytes-for-aes256!!!",
	}
	logger, _ := zap.NewDevelopment()
	return proxy.NewHandler(cfg, nil, logger)
}

func TestProxyHealthCheck(t *testing.T) {
	handler := newTestProxyHandler(t, "")
	srv := httptest.NewServer(handler)
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/health")
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var body map[string]string
	err = json.NewDecoder(resp.Body).Decode(&body)
	require.NoError(t, err)
	assert.Equal(t, "ok", body["status"])
	assert.Equal(t, "proxy", body["service"])
}

func TestProxyDeniesDropTable(t *testing.T) {
	handler := newTestProxyHandler(t, "")
	srv := httptest.NewServer(handler)
	defer srv.Close()

	passport := buildTestPassport(t)
	body := bytes.NewBufferString("DROP TABLE users")

	req, err := http.NewRequest(http.MethodPost, srv.URL+"/v1/proxy/query", body)
	require.NoError(t, err)
	req.Header.Set("X-Governor-Passport", passport)
	req.Header.Set("X-Governor-Target", "http://localhost:9999")

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusForbidden, resp.StatusCode)

	var result map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&result)
	require.NoError(t, err)
	assert.Contains(t, result["error"], "denied")
}

func TestProxyAllowsSafeRequest(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"result":"success"}`))
	}))
	defer backend.Close()

	handler := newTestProxyHandler(t, backend.URL)
	srv := httptest.NewServer(handler)
	defer srv.Close()

	passport := buildTestPassport(t)
	body := bytes.NewBufferString(`{"prompt":"Tell me about Go programming"}`)

	req, err := http.NewRequest(http.MethodPost, srv.URL+"/v1/proxy/chat", body)
	require.NoError(t, err)
	req.Header.Set("X-Governor-Passport", passport)
	req.Header.Set("X-Governor-Target", backend.URL)

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	respBody, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	assert.Contains(t, string(respBody), "success")
}

func TestTokenIssuance(t *testing.T) {
	handler := newTestProxyHandler(t, "")
	srv := httptest.NewServer(handler)
	defer srv.Close()

	payload, _ := json.Marshal(map[string]interface{}{
		"agent_id":    uuid.New().String(),
		"provider":    "openai",
		"ttl_seconds": 3600,
	})

	resp, err := http.Post(srv.URL+"/v1/token", "application/json", bytes.NewReader(payload))
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var result map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&result)
	require.NoError(t, err)
	assert.NotEmpty(t, result["token"])
	assert.NotZero(t, result["expires_at"])
}

func TestPassportInjection(t *testing.T) {
	var capturedHeaders http.Header
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedHeaders = r.Header.Clone()
		w.WriteHeader(http.StatusOK)
	}))
	defer backend.Close()

	handler := newTestProxyHandler(t, backend.URL)
	srv := httptest.NewServer(handler)
	defer srv.Close()

	passport := buildTestPassport(t)
	body := bytes.NewBufferString(`{"prompt":"safe request"}`)

	req, err := http.NewRequest(http.MethodPost, srv.URL+"/v1/proxy/chat", body)
	require.NoError(t, err)
	req.Header.Set("X-Governor-Passport", passport)
	req.Header.Set("X-Governor-Target", backend.URL)

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.NotEmpty(t, capturedHeaders.Get("X-Governor-Request-ID"))
	assert.NotEmpty(t, capturedHeaders.Get("X-Governor-Agent-ID"))
	assert.NotEmpty(t, capturedHeaders.Get("X-Governor-Team-ID"))
	assert.NotEmpty(t, capturedHeaders.Get("X-Governor-Project-ID"))
}

func buildTestPassport(t *testing.T) string {
	t.Helper()
	p := map[string]interface{}{
		"agent_id":    uuid.New().String(),
		"team_id":     uuid.New().String(),
		"project_id":  uuid.New().String(),
		"instance_id": "test-instance",
		"timestamp":   float64(9999999999),
		"signature":   "test-sig",
	}
	data, err := json.Marshal(p)
	require.NoError(t, err)
	return string(data)
}
