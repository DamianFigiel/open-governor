package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type AgentStatus string

const (
	AgentStatusActive    AgentStatus = "active"
	AgentStatusSuspended AgentStatus = "suspended"
	AgentStatusRollback  AgentStatus = "rollback"
)

type Agent struct {
	ID            uuid.UUID       `json:"id" db:"id"`
	Name          string          `json:"name" db:"name"`
	Version       string          `json:"version" db:"version"`
	TeamID        uuid.UUID       `json:"team_id" db:"team_id"`
	ProjectID     uuid.UUID       `json:"project_id" db:"project_id"`
	ModelProvider string          `json:"model_provider" db:"model_provider"`
	ModelName     string          `json:"model_name" db:"model_name"`
	RiskScore     int             `json:"risk_score" db:"risk_score"`
	Status        AgentStatus     `json:"status" db:"status"`
	ConfigJSON    json.RawMessage `json:"config_json" db:"config_json"`
	CreatedAt     time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at" db:"updated_at"`
}

type AgentVersion struct {
	ID                 uuid.UUID `json:"id" db:"id"`
	AgentID            uuid.UUID `json:"agent_id" db:"agent_id"`
	VersionTag         string    `json:"version_tag" db:"version_tag"`
	ModelConfig        string    `json:"model_config" db:"model_config"`
	PromptTemplateHash string    `json:"prompt_template_hash" db:"prompt_template_hash"`
	BehavioralScore    int       `json:"behavioral_score" db:"behavioral_score"`
	DeployedAt         time.Time `json:"deployed_at" db:"deployed_at"`
	RolledBackAt       *time.Time `json:"rolled_back_at,omitempty" db:"rolled_back_at"`
}

type Team struct {
	ID                 uuid.UUID `json:"id" db:"id"`
	Name               string    `json:"name" db:"name"`
	OrgID              uuid.UUID `json:"org_id" db:"org_id"`
	BudgetLimitMonthly float64   `json:"budget_limit_monthly" db:"budget_limit_monthly"`
	CreatedAt          time.Time `json:"created_at" db:"created_at"`
	UpdatedAt          time.Time `json:"updated_at" db:"updated_at"`
}

type Project struct {
	ID                 uuid.UUID `json:"id" db:"id"`
	Name               string    `json:"name" db:"name"`
	TeamID             uuid.UUID `json:"team_id" db:"team_id"`
	BudgetLimitMonthly float64   `json:"budget_limit_monthly" db:"budget_limit_monthly"`
	CreatedAt          time.Time `json:"created_at" db:"created_at"`
	UpdatedAt          time.Time `json:"updated_at" db:"updated_at"`
}

type Policy struct {
	ID          uuid.UUID `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	RegoContent string    `json:"rego_content" db:"rego_content"`
	Scope       string    `json:"scope" db:"scope"`
	Priority    int       `json:"priority" db:"priority"`
	Enabled     bool      `json:"enabled" db:"enabled"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

type Credential struct {
	ID               uuid.UUID `json:"id" db:"id"`
	AgentID          uuid.UUID `json:"agent_id" db:"agent_id"`
	Provider         string    `json:"provider" db:"provider"`
	EncryptedKey     []byte    `json:"-" db:"encrypted_key"`
	RotationInterval string    `json:"rotation_interval" db:"rotation_interval"`
	LastRotatedAt    time.Time `json:"last_rotated_at" db:"last_rotated_at"`
	ExpiresAt        time.Time `json:"expires_at" db:"expires_at"`
}

type HITLApprovalStatus string

const (
	HITLPending  HITLApprovalStatus = "pending"
	HITLApproved HITLApprovalStatus = "approved"
	HITLDenied   HITLApprovalStatus = "denied"
)

type HITLApproval struct {
	ID          uuid.UUID          `json:"id" db:"id"`
	AgentID     uuid.UUID          `json:"agent_id" db:"agent_id"`
	ActionType  string             `json:"action_type" db:"action_type"`
	PayloadJSON json.RawMessage    `json:"payload_json" db:"payload_json"`
	Status      HITLApprovalStatus `json:"status" db:"status"`
	ReviewerID  *uuid.UUID         `json:"reviewer_id,omitempty" db:"reviewer_id"`
	DecidedAt   *time.Time         `json:"decided_at,omitempty" db:"decided_at"`
	CreatedAt   time.Time          `json:"created_at" db:"created_at"`
}

type KillSwitchAction string

const (
	KillSwitchSuspend  KillSwitchAction = "suspend"
	KillSwitchThrottle KillSwitchAction = "throttle"
	KillSwitchAlert    KillSwitchAction = "alert"
)

type KillSwitchRule struct {
	ID              uuid.UUID        `json:"id" db:"id"`
	Scope           string           `json:"scope" db:"scope"`
	ScopeID         uuid.UUID        `json:"scope_id" db:"scope_id"`
	ThresholdAmount float64          `json:"threshold_amount" db:"threshold_amount"`
	ThresholdWindow string           `json:"threshold_window" db:"threshold_window"`
	Action          KillSwitchAction `json:"action" db:"action"`
	Enabled         bool             `json:"enabled" db:"enabled"`
}

type Passport struct {
	AgentID    uuid.UUID `json:"agent_id"`
	TeamID     uuid.UUID `json:"team_id"`
	ProjectID  uuid.UUID `json:"project_id"`
	InstanceID string    `json:"instance_id"`
	Timestamp  int64     `json:"timestamp"`
	Signature  string    `json:"signature"`
}

type AgentRequest struct {
	Timestamp        time.Time `json:"timestamp"`
	RequestID        string    `json:"request_id"`
	AgentID          string    `json:"agent_id"`
	TeamID           string    `json:"team_id"`
	ProjectID        string    `json:"project_id"`
	Provider         string    `json:"provider"`
	Model            string    `json:"model"`
	PromptTokens     int       `json:"prompt_tokens"`
	CompletionTokens int       `json:"completion_tokens"`
	TotalTokens      int       `json:"total_tokens"`
	CostUSD          float64   `json:"cost_usd"`
	LatencyMs        int64     `json:"latency_ms"`
	Status           string    `json:"status"`
	PolicyDecision   string    `json:"policy_decision"`
	PromptText       string    `json:"prompt_text,omitempty"`
	ResponseText     string    `json:"response_text,omitempty"`
}

type AuditEvent struct {
	Timestamp      time.Time       `json:"timestamp"`
	EventID        string          `json:"event_id"`
	AgentID        string          `json:"agent_id"`
	EventType      string          `json:"event_type"`
	Action         string          `json:"action"`
	Resource       string          `json:"resource"`
	Decision       string          `json:"decision"`
	ReasoningChain string          `json:"reasoning_chain"`
	PromptHash     string          `json:"prompt_hash"`
	ResponseHash   string          `json:"response_hash"`
	CorrelationID  string          `json:"correlation_id"`
	MetadataJSON   json.RawMessage `json:"metadata_json"`
}
