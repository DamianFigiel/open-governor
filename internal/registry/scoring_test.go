package registry

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCalculateRiskScore_LowRisk(t *testing.T) {
	score := CalculateRiskScore(ScoringFactors{
		ModelCapabilityLevel: 20,
		WriteAccessScope:     10,
		DataSensitivity:      15,
		HistoricalErrorRate:  0.01,
		CostVolatility:       0.05,
	})
	assert.Less(t, score, 30)
}

func TestCalculateRiskScore_HighRisk(t *testing.T) {
	score := CalculateRiskScore(ScoringFactors{
		ModelCapabilityLevel: 95,
		WriteAccessScope:     90,
		DataSensitivity:      90,
		HistoricalErrorRate:  0.40,
		CostVolatility:       0.50,
	})
	assert.Greater(t, score, 70)
}

func TestCalculateRiskScore_Capped(t *testing.T) {
	score := CalculateRiskScore(ScoringFactors{
		ModelCapabilityLevel: 100,
		WriteAccessScope:     100,
		DataSensitivity:      100,
		HistoricalErrorRate:  1.0,
		CostVolatility:       1.0,
	})
	assert.LessOrEqual(t, score, 100)
}

func TestIsHighRisk(t *testing.T) {
	assert.True(t, IsHighRisk(71))
	assert.True(t, IsHighRisk(100))
	assert.False(t, IsHighRisk(70))
	assert.False(t, IsHighRisk(0))
}

func TestRequiresHITL(t *testing.T) {
	assert.True(t, RequiresHITL(80, "production_deployment"))
	assert.True(t, RequiresHITL(80, "credential_grant"))
	assert.False(t, RequiresHITL(50, "production_deployment"))
	assert.False(t, RequiresHITL(80, "view_logs"))
}
