package registry

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHITLService_RequestAndApprove(t *testing.T) {
	svc := NewHITLService()
	agentID := uuid.New()
	reviewerID := uuid.New()

	approval := svc.RequestApproval(agentID, "production_deployment", json.RawMessage(`{"version":"v2.0"}`))
	assert.NotEqual(t, uuid.Nil, approval.ID)
	assert.Equal(t, "pending", string(approval.Status))

	pending := svc.GetPending()
	assert.Len(t, pending, 1)

	approved, err := svc.Approve(approval.ID, reviewerID)
	require.NoError(t, err)
	assert.Equal(t, "approved", string(approved.Status))
	assert.Equal(t, &reviewerID, approved.ReviewerID)
	assert.NotNil(t, approved.DecidedAt)

	pending = svc.GetPending()
	assert.Len(t, pending, 0)
}

func TestHITLService_Deny(t *testing.T) {
	svc := NewHITLService()
	agentID := uuid.New()
	reviewerID := uuid.New()

	approval := svc.RequestApproval(agentID, "credential_grant", nil)

	denied, err := svc.Deny(approval.ID, reviewerID)
	require.NoError(t, err)
	assert.Equal(t, "denied", string(denied.Status))
}

func TestHITLService_ApproveNotFound(t *testing.T) {
	svc := NewHITLService()
	_, err := svc.Approve(uuid.New(), uuid.New())
	assert.Error(t, err)
	assert.Equal(t, ErrApprovalNotFound, err)
}
