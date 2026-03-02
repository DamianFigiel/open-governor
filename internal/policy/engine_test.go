package policy

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

const testSQLPolicy = `
package governor.sql_injection

import rego.v1

deny contains msg if {
	input.query != null
	contains(lower(input.query), "drop table")
	msg := "DROP TABLE detected"
}

deny contains msg if {
	input.query != null
	contains(lower(input.query), "truncate table")
	msg := "TRUNCATE TABLE detected"
}
`

const testRateLimitPolicy = `
package governor.rate_limit

import rego.v1

deny contains msg if {
	input.requests_in_window > input.max_requests_per_window
	msg := sprintf("rate limit exceeded: %d > %d", [input.requests_in_window, input.max_requests_per_window])
}
`

func TestEngine_LoadAndEvaluatePolicy(t *testing.T) {
	engine := NewEngine(zap.NewNop())
	err := engine.LoadPolicy("sql_injection.rego", testSQLPolicy)
	require.NoError(t, err)

	ctx := context.Background()

	decision, err := engine.Evaluate(ctx, "data.governor.sql_injection.deny", map[string]interface{}{
		"query": "DROP TABLE users",
	})
	require.NoError(t, err)
	assert.False(t, decision.Allowed)
	assert.Contains(t, decision.Violations[0], "DROP TABLE")
}

func TestEngine_AllowsSafeQuery(t *testing.T) {
	engine := NewEngine(zap.NewNop())
	err := engine.LoadPolicy("sql_injection.rego", testSQLPolicy)
	require.NoError(t, err)

	ctx := context.Background()

	decision, err := engine.Evaluate(ctx, "data.governor.sql_injection.deny", map[string]interface{}{
		"query": "SELECT * FROM users WHERE id = 1",
	})
	require.NoError(t, err)
	assert.True(t, decision.Allowed)
}

func TestEngine_RateLimitPolicy(t *testing.T) {
	engine := NewEngine(zap.NewNop())
	err := engine.LoadPolicy("rate_limit.rego", testRateLimitPolicy)
	require.NoError(t, err)

	ctx := context.Background()

	decision, err := engine.Evaluate(ctx, "data.governor.rate_limit.deny", map[string]interface{}{
		"requests_in_window":      150,
		"max_requests_per_window": 100,
	})
	require.NoError(t, err)
	assert.False(t, decision.Allowed)
	assert.NotEmpty(t, decision.Violations)
}

func TestEngine_RateLimitAllowed(t *testing.T) {
	engine := NewEngine(zap.NewNop())
	err := engine.LoadPolicy("rate_limit.rego", testRateLimitPolicy)
	require.NoError(t, err)

	ctx := context.Background()

	decision, err := engine.Evaluate(ctx, "data.governor.rate_limit.deny", map[string]interface{}{
		"requests_in_window":      50,
		"max_requests_per_window": 100,
	})
	require.NoError(t, err)
	assert.True(t, decision.Allowed)
}

func TestEngine_EvaluateAll(t *testing.T) {
	engine := NewEngine(zap.NewNop())
	require.NoError(t, engine.LoadPolicy("sql_injection.rego", testSQLPolicy))
	require.NoError(t, engine.LoadPolicy("rate_limit.rego", testRateLimitPolicy))

	ctx := context.Background()

	decision, err := engine.EvaluateAll(ctx, map[string]interface{}{
		"query":                   "DROP TABLE users",
		"requests_in_window":      150,
		"max_requests_per_window": 100,
	})
	require.NoError(t, err)
	assert.False(t, decision.Allowed)
	assert.Len(t, decision.Violations, 2)
}

func TestEngine_NoPoliciesLoaded(t *testing.T) {
	engine := NewEngine(zap.NewNop())

	ctx := context.Background()
	decision, err := engine.EvaluateAll(ctx, map[string]interface{}{
		"query": "DROP TABLE users",
	})
	require.NoError(t, err)
	assert.True(t, decision.Allowed)
}

func TestEngine_RemovePolicy(t *testing.T) {
	engine := NewEngine(zap.NewNop())
	require.NoError(t, engine.LoadPolicy("sql_injection.rego", testSQLPolicy))

	err := engine.RemovePolicy("sql_injection.rego")
	require.NoError(t, err)

	ctx := context.Background()
	decision, err := engine.EvaluateAll(ctx, map[string]interface{}{
		"query": "DROP TABLE users",
	})
	require.NoError(t, err)
	assert.True(t, decision.Allowed)
}
