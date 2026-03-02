package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTenantMiddleware_ExtractsFromHeader(t *testing.T) {
	handler := TenantMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tc := TenantFromContext(r.Context())
		require.NotNil(t, tc)
		assert.Equal(t, "tenant-123", tc.TenantID)
		assert.Equal(t, "org-456", tc.OrgID)
		assert.Equal(t, "pro", tc.Plan)
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Tenant-ID", "tenant-123")
	req.Header.Set("X-Org-ID", "org-456")
	req.Header.Set("X-Plan", "pro")

	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
}

func TestTenantMiddleware_DefaultsPlanToFree(t *testing.T) {
	handler := TenantMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tc := TenantFromContext(r.Context())
		require.NotNil(t, tc)
		assert.Equal(t, "free", tc.Plan)
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Tenant-ID", "tenant-789")

	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
}

func TestTenantMiddleware_MissingTenantReturnsError(t *testing.T) {
	handler := TenantMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)

	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusUnauthorized, rr.Code)
	assert.Contains(t, rr.Body.String(), "tenant identification required")
}

func TestPlanLimits_DifferPerTier(t *testing.T) {
	free := PlanLimits["free"]
	pro := PlanLimits["pro"]
	enterprise := PlanLimits["enterprise"]

	assert.Equal(t, 5, free.MaxAgents)
	assert.Equal(t, 1000, free.MaxRequestsPerDay)
	assert.Equal(t, 10.0, free.MaxBudget)
	assert.Len(t, free.Features, 2)

	assert.Equal(t, 50, pro.MaxAgents)
	assert.Equal(t, 50000, pro.MaxRequestsPerDay)
	assert.Equal(t, 500.0, pro.MaxBudget)
	assert.Greater(t, len(pro.Features), len(free.Features))

	assert.Equal(t, -1, enterprise.MaxAgents)
	assert.Equal(t, -1, enterprise.MaxRequestsPerDay)
	assert.Equal(t, -1.0, enterprise.MaxBudget)
	assert.Greater(t, len(enterprise.Features), len(pro.Features))
}

func TestTenantFromContext_ReturnsNilForMissingContext(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	tc := TenantFromContext(req.Context())
	assert.Nil(t, tc)
}
