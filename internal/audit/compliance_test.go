package audit

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCheckPII_DetectsSSN(t *testing.T) {
	cc := NewComplianceChecker()
	flags := cc.CheckPII("agent-1", "My SSN is 123-45-6789")
	assert.NotEmpty(t, flags)

	var found bool
	for _, f := range flags {
		if f.RuleID == "pii_detection_ssn" {
			found = true
			assert.Equal(t, "critical", f.Severity)
		}
	}
	assert.True(t, found)
}

func TestCheckPII_DetectsEmail(t *testing.T) {
	cc := NewComplianceChecker()
	flags := cc.CheckPII("agent-1", "Contact john@example.com for details")
	assert.NotEmpty(t, flags)

	var found bool
	for _, f := range flags {
		if f.RuleID == "pii_detection_email" {
			found = true
		}
	}
	assert.True(t, found)
}

func TestCheckPII_DetectsCreditCard(t *testing.T) {
	cc := NewComplianceChecker()
	flags := cc.CheckPII("agent-1", "Card number: 4111-1111-1111-1111")
	assert.NotEmpty(t, flags)

	var found bool
	for _, f := range flags {
		if f.RuleID == "pii_detection_credit_card" {
			found = true
			assert.Equal(t, "critical", f.Severity)
		}
	}
	assert.True(t, found)
}

func TestCheckPII_NoPII(t *testing.T) {
	cc := NewComplianceChecker()
	flags := cc.CheckPII("agent-1", "This is a normal conversation about databases")
	assert.Empty(t, flags)
}

func TestCheckEUAIAct_MissingRiskClassification(t *testing.T) {
	cc := NewComplianceChecker()
	flags := cc.CheckEUAIAct("agent-1", map[string]interface{}{})
	assert.NotEmpty(t, flags)

	var found bool
	for _, f := range flags {
		if f.RuleID == "eu_ai_act_risk_classification" {
			found = true
		}
	}
	assert.True(t, found)
}

func TestCheckEUAIAct_HighRiskWithoutOversight(t *testing.T) {
	cc := NewComplianceChecker()
	flags := cc.CheckEUAIAct("agent-1", map[string]interface{}{
		"risk_classification": "high",
	})

	var found bool
	for _, f := range flags {
		if f.RuleID == "eu_ai_act_human_oversight" {
			found = true
			assert.Equal(t, "critical", f.Severity)
		}
	}
	assert.True(t, found)
}

func TestCheckEUAIAct_Compliant(t *testing.T) {
	cc := NewComplianceChecker()
	flags := cc.CheckEUAIAct("agent-1", map[string]interface{}{
		"risk_classification":    "low",
		"human_oversight":        true,
		"transparency_disclosure": true,
	})
	assert.Empty(t, flags)
}

func TestCheckHIPAA_MissingEncryption(t *testing.T) {
	cc := NewComplianceChecker()
	flags := cc.CheckHIPAA("agent-1", map[string]interface{}{})
	assert.NotEmpty(t, flags)

	var found bool
	for _, f := range flags {
		if f.RuleID == "hipaa_encryption" {
			found = true
			assert.Equal(t, "critical", f.Severity)
		}
	}
	assert.True(t, found)
}

func TestCheckHIPAA_Compliant(t *testing.T) {
	cc := NewComplianceChecker()
	flags := cc.CheckHIPAA("agent-1", map[string]interface{}{
		"phi_encrypted": true,
		"access_logged": true,
	})
	assert.Empty(t, flags)
}

func TestResolveFlag(t *testing.T) {
	cc := NewComplianceChecker()
	flags := cc.CheckPII("agent-1", "SSN: 123-45-6789")
	assert.NotEmpty(t, flags)

	resolved := cc.ResolveFlag(flags[0].FlagID)
	assert.True(t, resolved)

	allFlags := cc.GetFlags("agent-1")
	for _, f := range allFlags {
		if f.FlagID == flags[0].FlagID {
			assert.True(t, f.Resolved)
		}
	}
}
