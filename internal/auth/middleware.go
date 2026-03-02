package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"strings"
)

type claimsKey struct{}

func JWTMiddleware(secret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
				http.Error(w, `{"error":"missing or invalid authorization header"}`, http.StatusUnauthorized)
				return
			}

			token := authHeader[7:]
			claims, err := ValidateToken(token, secret)
			if err != nil {
				http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusUnauthorized)
				return
			}

			ctx := context.WithValue(r.Context(), claimsKey{}, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func OptionalJWTMiddleware(secret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader != "" && strings.HasPrefix(authHeader, "Bearer ") {
				token := authHeader[7:]
				claims, err := ValidateToken(token, secret)
				if err == nil {
					ctx := context.WithValue(r.Context(), claimsKey{}, claims)
					r = r.WithContext(ctx)
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

func ClaimsFromContext(ctx context.Context) *Claims {
	c, ok := ctx.Value(claimsKey{}).(*Claims)
	if !ok {
		return nil
	}
	return c
}

func APIKeyMiddleware(apiGatewayURL string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodGet || r.Method == http.MethodOptions {
				next.ServeHTTP(w, r)
				return
			}
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer gov_") {
				http.Error(w, `{"error":"API key required for this operation. Use: Authorization: Bearer gov_..."}`, http.StatusUnauthorized)
				return
			}
			apiKey := authHeader[7:]
			valid := validateAPIKey(apiGatewayURL, apiKey)
			if !valid {
				http.Error(w, `{"error":"invalid or revoked API key"}`, http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func OptionalAPIKeyMiddleware(apiGatewayURL string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(w, r)
		})
	}
}

func validateAPIKey(apiGatewayURL, apiKey string) bool {
	payload, _ := json.Marshal(map[string]string{"key": apiKey})
	resp, err := http.Post(apiGatewayURL+"/api/v1/api-keys/validate", "application/json", bytes.NewReader(payload))
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	var result struct {
		Valid bool `json:"valid"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return false
	}
	return result.Valid
}
