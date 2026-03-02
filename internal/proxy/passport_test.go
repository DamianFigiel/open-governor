package proxy

import (
	"testing"
	"time"

	"github.com/open-governor/open-governor/internal/models"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateAndValidatePassport(t *testing.T) {
	agentID := uuid.New()
	teamID := uuid.New()
	projectID := uuid.New()
	secret := "test-secret-key"

	passport, err := CreatePassport(agentID, teamID, projectID, "instance-1", secret)
	require.NoError(t, err)
	assert.Equal(t, agentID, passport.AgentID)
	assert.Equal(t, teamID, passport.TeamID)
	assert.Equal(t, projectID, passport.ProjectID)
	assert.NotEmpty(t, passport.Signature)

	err = ValidatePassport(passport, secret)
	assert.NoError(t, err)
}

func TestValidatePassport_InvalidSignature(t *testing.T) {
	agentID := uuid.New()
	teamID := uuid.New()
	projectID := uuid.New()

	passport, err := CreatePassport(agentID, teamID, projectID, "instance-1", "secret-1")
	require.NoError(t, err)

	err = ValidatePassport(passport, "different-secret")
	assert.Error(t, err)
	assert.Equal(t, ErrInvalidSignature, err)
}

func TestValidatePassport_Expired(t *testing.T) {
	passport := &models.Passport{
		AgentID:    uuid.New(),
		TeamID:     uuid.New(),
		ProjectID:  uuid.New(),
		InstanceID: "instance-1",
		Timestamp:  time.Now().Add(-10 * time.Minute).Unix(),
		Signature:  "dummy",
	}

	err := ValidatePassport(passport, "any-secret")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "expired")
}

func TestSerializeDeserializePassport(t *testing.T) {
	original, err := CreatePassport(uuid.New(), uuid.New(), uuid.New(), "inst-1", "secret")
	require.NoError(t, err)

	serialized, err := SerializePassport(original)
	require.NoError(t, err)
	assert.NotEmpty(t, serialized)

	deserialized, err := DeserializePassport(serialized)
	require.NoError(t, err)
	assert.Equal(t, original.AgentID, deserialized.AgentID)
	assert.Equal(t, original.TeamID, deserialized.TeamID)
	assert.Equal(t, original.Signature, deserialized.Signature)
}
