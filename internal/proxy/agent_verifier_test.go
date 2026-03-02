package proxy

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

func TestAgentVerifier_RegisteredAgent(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"abc-123","name":"test-agent","status":"active"}`))
	}))
	defer srv.Close()

	v := NewAgentVerifier(srv.URL, zap.NewNop())
	ok, err := v.IsRegistered(context.Background(), "abc-123")
	assert.True(t, ok)
	assert.NoError(t, err)
}

func TestAgentVerifier_UnregisteredAgent(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"not found"}`))
	}))
	defer srv.Close()

	v := NewAgentVerifier(srv.URL, zap.NewNop())
	ok, err := v.IsRegistered(context.Background(), "unknown-id")
	assert.False(t, ok)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not found in registry")
}

func TestAgentVerifier_EmptyAgentID(t *testing.T) {
	v := NewAgentVerifier("http://localhost:9999", zap.NewNop())
	ok, err := v.IsRegistered(context.Background(), "")
	assert.False(t, ok)
	assert.Error(t, err)
}

func TestAgentVerifier_NilUUID(t *testing.T) {
	v := NewAgentVerifier("http://localhost:9999", zap.NewNop())
	ok, err := v.IsRegistered(context.Background(), "00000000-0000-0000-0000-000000000000")
	assert.False(t, ok)
	assert.Error(t, err)
}

func TestAgentVerifier_CachesResult(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"cached-id"}`))
	}))
	defer srv.Close()

	v := NewAgentVerifier(srv.URL, zap.NewNop())

	ok1, _ := v.IsRegistered(context.Background(), "cached-id")
	ok2, _ := v.IsRegistered(context.Background(), "cached-id")

	assert.True(t, ok1)
	assert.True(t, ok2)
	assert.Equal(t, 1, calls)
}

func TestAgentVerifier_RegistryUnavailable_AllowsThrough(t *testing.T) {
	v := NewAgentVerifier("http://localhost:1", zap.NewNop())
	ok, err := v.IsRegistered(context.Background(), "some-agent-id")
	assert.True(t, ok)
	assert.NoError(t, err)
}
