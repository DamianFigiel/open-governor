package auth

import (
	"context"
	"net/http"
)

type TenantContext struct {
	TenantID string
	OrgID    string
	Plan     string
}

type PlanLimit struct {
	MaxAgents         int
	MaxRequestsPerDay int
	MaxBudget         float64
	Features          []string
}

type contextKey string

const tenantContextKey contextKey = "tenant"

var PlanLimits = map[string]PlanLimit{
	"free": {
		MaxAgents:         5,
		MaxRequestsPerDay: 1000,
		MaxBudget:         10.0,
		Features:          []string{"basic_proxy", "basic_audit"},
	},
	"pro": {
		MaxAgents:         50,
		MaxRequestsPerDay: 50000,
		MaxBudget:         500.0,
		Features:          []string{"basic_proxy", "basic_audit", "advanced_policies", "finops", "custom_credentials"},
	},
	"enterprise": {
		MaxAgents:         -1,
		MaxRequestsPerDay: -1,
		MaxBudget:         -1,
		Features:          []string{"basic_proxy", "basic_audit", "advanced_policies", "finops", "custom_credentials", "sso", "dedicated_support", "sla"},
	},
}

func TenantMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tenantID := r.Header.Get("X-Tenant-ID")
		orgID := r.Header.Get("X-Org-ID")
		plan := r.Header.Get("X-Plan")

		if tenantID == "" {
			authHeader := r.Header.Get("Authorization")
			if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
				tokenStr := authHeader[7:]
				claims, err := ValidateToken(tokenStr, "")
				if err == nil {
					tenantID = claims.TeamID
					orgID = claims.ProjectID
				}
			}
		}

		if tenantID == "" {
			http.Error(w, "tenant identification required", http.StatusUnauthorized)
			return
		}

		if plan == "" {
			plan = "free"
		}

		tc := &TenantContext{
			TenantID: tenantID,
			OrgID:    orgID,
			Plan:     plan,
		}

		ctx := context.WithValue(r.Context(), tenantContextKey, tc)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func TenantFromContext(ctx context.Context) *TenantContext {
	tc, ok := ctx.Value(tenantContextKey).(*TenantContext)
	if !ok {
		return nil
	}
	return tc
}
