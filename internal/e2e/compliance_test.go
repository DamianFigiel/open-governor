package e2e

import (
	"testing"

	"github.com/open-governor/open-governor/internal/audit"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFullComplianceWorkflow(t *testing.T) {
	cc := audit.NewComplianceChecker()
	agentID := "workflow-agent-1"

	piiFlags := cc.CheckPII(agentID, "User SSN is 123-45-6789 and email is test@example.com")
	assert.GreaterOrEqual(t, len(piiFlags), 2)

	euFlags := cc.CheckEUAIAct(agentID, map[string]interface{}{
		"risk_classification": "high",
	})
	assert.NotEmpty(t, euFlags)

	hipaaFlags := cc.CheckHIPAA(agentID, map[string]interface{}{
		"phi_encrypted": false,
	})
	assert.NotEmpty(t, hipaaFlags)

	allFlags := cc.GetFlags(agentID)
	expectedMin := len(piiFlags) + len(euFlags) + len(hipaaFlags)
	assert.GreaterOrEqual(t, len(allFlags), expectedMin)

	for _, f := range allFlags {
		assert.Equal(t, agentID, f.AgentID)
		assert.NotEmpty(t, f.FlagID)
		assert.NotEmpty(t, f.RuleID)
		assert.NotEmpty(t, f.Severity)
		assert.False(t, f.Resolved)
	}
}

func TestPIIDetectionAcrossMultipleAgents(t *testing.T) {
	cc := audit.NewComplianceChecker()

	agent1 := "pii-agent-1"
	agent2 := "pii-agent-2"
	agent3 := "pii-agent-3"

	cc.CheckPII(agent1, "SSN: 111-22-3333")
	cc.CheckPII(agent2, "Email: user@corp.com and card 4111-1111-1111-1111")
	cc.CheckPII(agent3, "This is clean content with no PII")

	agent1Flags := cc.GetFlags(agent1)
	assert.NotEmpty(t, agent1Flags)
	for _, f := range agent1Flags {
		assert.Equal(t, agent1, f.AgentID)
	}

	agent2Flags := cc.GetFlags(agent2)
	assert.GreaterOrEqual(t, len(agent2Flags), 2)
	for _, f := range agent2Flags {
		assert.Equal(t, agent2, f.AgentID)
	}

	agent3Flags := cc.GetFlags(agent3)
	assert.Empty(t, agent3Flags)

	allFlags := cc.GetFlags("")
	assert.Equal(t, len(agent1Flags)+len(agent2Flags), len(allFlags))
}

func TestResolveAndGetFlags(t *testing.T) {
	cc := audit.NewComplianceChecker()
	agentID := "resolve-agent"

	flags := cc.CheckPII(agentID, "SSN: 999-88-7777, email: admin@test.com")
	require.GreaterOrEqual(t, len(flags), 2)

	targetFlagID := flags[0].FlagID
	resolved := cc.ResolveFlag(targetFlagID)
	assert.True(t, resolved)

	notFound := cc.ResolveFlag("nonexistent-flag-id")
	assert.False(t, notFound)

	allFlags := cc.GetFlags(agentID)
	var resolvedCount, unresolvedCount int
	for _, f := range allFlags {
		if f.FlagID == targetFlagID {
			assert.True(t, f.Resolved)
			resolvedCount++
		} else {
			assert.False(t, f.Resolved)
			unresolvedCount++
		}
	}
	assert.Equal(t, 1, resolvedCount)
	assert.GreaterOrEqual(t, unresolvedCount, 1)
}
