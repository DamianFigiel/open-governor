package auth

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateAndValidateToken(t *testing.T) {
	secret := "test-jwt-secret"
	claims := Claims{
		Sub:       "user-123",
		TeamID:    "team-456",
		ProjectID: "proj-789",
		Role:      "admin",
		Exp:       time.Now().Add(1 * time.Hour).Unix(),
	}

	token, err := GenerateToken(claims, secret)
	require.NoError(t, err)
	assert.NotEmpty(t, token)

	validated, err := ValidateToken(token, secret)
	require.NoError(t, err)
	assert.Equal(t, "user-123", validated.Sub)
	assert.Equal(t, "team-456", validated.TeamID)
	assert.Equal(t, "admin", validated.Role)
}

func TestValidateToken_InvalidSignature(t *testing.T) {
	claims := Claims{
		Sub: "user-123",
		Exp: time.Now().Add(1 * time.Hour).Unix(),
	}

	token, err := GenerateToken(claims, "secret-1")
	require.NoError(t, err)

	_, err = ValidateToken(token, "secret-2")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid signature")
}

func TestValidateToken_Expired(t *testing.T) {
	secret := "test-secret"
	claims := Claims{
		Sub: "user-123",
		Exp: time.Now().Add(-1 * time.Hour).Unix(),
	}

	token, err := GenerateToken(claims, secret)
	require.NoError(t, err)

	_, err = ValidateToken(token, secret)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "expired")
}

func TestValidateToken_InvalidFormat(t *testing.T) {
	_, err := ValidateToken("not.a.valid.token.at.all", "secret")
	assert.Error(t, err)
}
