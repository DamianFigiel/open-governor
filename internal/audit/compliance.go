package audit

import (
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
)

type ComplianceFlag struct {
	FlagID      string    `json:"flag_id"`
	AgentID     string    `json:"agent_id"`
	RuleID      string    `json:"rule_id"`
	Severity    string    `json:"severity"`
	Description string    `json:"description"`
	Resolved    bool      `json:"resolved"`
	Timestamp   time.Time `json:"timestamp"`
}

type ComplianceChecker struct {
	flags []ComplianceFlag
}

func NewComplianceChecker() *ComplianceChecker {
	return &ComplianceChecker{}
}

var piiPatterns = map[string]*regexp.Regexp{
	"ssn":         regexp.MustCompile(`\b\d{3}-\d{2}-\d{4}\b`),
	"credit_card": regexp.MustCompile(`\b(?:\d{4}[-\s]?){3}\d{4}\b`),
	"email":       regexp.MustCompile(`\b[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Z|a-z]{2,}\b`),
	"phone_us":    regexp.MustCompile(`\b\(?[0-9]{3}\)?[-.\s]?[0-9]{3}[-.\s]?[0-9]{4}\b`),
	"ip_address":  regexp.MustCompile(`\b(?:\d{1,3}\.){3}\d{1,3}\b`),
}

func (cc *ComplianceChecker) CheckPII(agentID string, content string) []ComplianceFlag {
	var flags []ComplianceFlag

	for piiType, pattern := range piiPatterns {
		if pattern.MatchString(content) {
			flag := ComplianceFlag{
				FlagID:      uuid.New().String(),
				AgentID:     agentID,
				RuleID:      "pii_detection_" + piiType,
				Severity:    categorizePIISeverity(piiType),
				Description: piiType + " detected in agent content",
				Timestamp:   time.Now(),
			}
			flags = append(flags, flag)
			cc.flags = append(cc.flags, flag)
		}
	}

	return flags
}

func (cc *ComplianceChecker) CheckEUAIAct(agentID string, metadata map[string]interface{}) []ComplianceFlag {
	var flags []ComplianceFlag

	if _, ok := metadata["risk_classification"]; !ok {
		flags = append(flags, ComplianceFlag{
			FlagID:      uuid.New().String(),
			AgentID:     agentID,
			RuleID:      "eu_ai_act_risk_classification",
			Severity:    "high",
			Description: "missing risk classification as required by EU AI Act",
			Timestamp:   time.Now(),
		})
	}

	riskClass, _ := metadata["risk_classification"].(string)
	if strings.EqualFold(riskClass, "high") {
		if oversight, ok := metadata["human_oversight"].(bool); !ok || !oversight {
			flags = append(flags, ComplianceFlag{
				FlagID:      uuid.New().String(),
				AgentID:     agentID,
				RuleID:      "eu_ai_act_human_oversight",
				Severity:    "critical",
				Description: "high-risk AI system requires human oversight per EU AI Act",
				Timestamp:   time.Now(),
			})
		}
	}

	if _, ok := metadata["transparency_disclosure"]; !ok {
		flags = append(flags, ComplianceFlag{
			FlagID:      uuid.New().String(),
			AgentID:     agentID,
			RuleID:      "eu_ai_act_transparency",
			Severity:    "medium",
			Description: "missing transparency disclosure per EU AI Act Article 52",
			Timestamp:   time.Now(),
		})
	}

	cc.flags = append(cc.flags, flags...)
	return flags
}

func (cc *ComplianceChecker) CheckHIPAA(agentID string, metadata map[string]interface{}) []ComplianceFlag {
	var flags []ComplianceFlag

	if encrypted, ok := metadata["phi_encrypted"].(bool); !ok || !encrypted {
		flags = append(flags, ComplianceFlag{
			FlagID:      uuid.New().String(),
			AgentID:     agentID,
			RuleID:      "hipaa_encryption",
			Severity:    "critical",
			Description: "PHI must be encrypted at rest and in transit per HIPAA",
			Timestamp:   time.Now(),
		})
	}

	if logged, ok := metadata["access_logged"].(bool); !ok || !logged {
		flags = append(flags, ComplianceFlag{
			FlagID:      uuid.New().String(),
			AgentID:     agentID,
			RuleID:      "hipaa_access_logging",
			Severity:    "high",
			Description: "all PHI access must be logged per HIPAA audit requirements",
			Timestamp:   time.Now(),
		})
	}

	cc.flags = append(cc.flags, flags...)
	return flags
}

func (cc *ComplianceChecker) GetFlags(agentID string) []ComplianceFlag {
	if agentID == "" {
		return cc.flags
	}
	var filtered []ComplianceFlag
	for _, f := range cc.flags {
		if f.AgentID == agentID {
			filtered = append(filtered, f)
		}
	}
	return filtered
}

func (cc *ComplianceChecker) ResolveFlag(flagID string) bool {
	for i, f := range cc.flags {
		if f.FlagID == flagID {
			cc.flags[i].Resolved = true
			return true
		}
	}
	return false
}

func categorizePIISeverity(piiType string) string {
	switch piiType {
	case "ssn", "credit_card":
		return "critical"
	case "email", "phone_us":
		return "medium"
	case "ip_address":
		return "low"
	default:
		return "medium"
	}
}
