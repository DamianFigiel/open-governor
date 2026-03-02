package registry

type ScoringFactors struct {
	ModelCapabilityLevel int
	WriteAccessScope     int
	DataSensitivity      int
	HistoricalErrorRate  float64
	CostVolatility       float64
}

func CalculateRiskScore(factors ScoringFactors) int {
	score := 0.0

	score += float64(factors.ModelCapabilityLevel) * 0.25
	score += float64(factors.WriteAccessScope) * 0.25
	score += float64(factors.DataSensitivity) * 0.20
	score += factors.HistoricalErrorRate * 0.15 * 100
	score += factors.CostVolatility * 0.15 * 100

	if score > 100 {
		score = 100
	}
	if score < 0 {
		score = 0
	}

	return int(score)
}

func IsHighRisk(riskScore int) bool {
	return riskScore > 70
}

func RequiresHITL(riskScore int, actionType string) bool {
	if riskScore <= 70 {
		return false
	}

	criticalActions := map[string]bool{
		"production_deployment": true,
		"budget_increase":      true,
		"credential_grant":     true,
		"policy_override":      true,
		"data_export":          true,
	}

	return criticalActions[actionType]
}
