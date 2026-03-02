package proxy

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestCredentialManager_IssueAndValidateToken(t *testing.T) {
	cm := NewCredentialManager("test-key-32-bytes-for-encryption!", zap.NewNop())

	agentID := uuid.New()
	token, err := cm.IssueToken(agentID, "openai", 5*time.Minute)
	require.NoError(t, err)
	assert.NotEmpty(t, token.Token)
	assert.Equal(t, "openai", token.Provider)
	assert.Equal(t, agentID, token.AgentID)

	validated, err := cm.ValidateToken(token.Token)
	require.NoError(t, err)
	assert.Equal(t, token.Token, validated.Token)
}

func TestCredentialManager_ExpiredToken(t *testing.T) {
	cm := NewCredentialManager("test-key-32-bytes-for-encryption!", zap.NewNop())

	agentID := uuid.New()
	token, err := cm.IssueToken(agentID, "openai", -1*time.Minute)
	require.NoError(t, err)

	_, err = cm.ValidateToken(token.Token)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "expired")
}

func TestCredentialManager_InvalidToken(t *testing.T) {
	cm := NewCredentialManager("test-key-32-bytes-for-encryption!", zap.NewNop())

	_, err := cm.ValidateToken("nonexistent-token")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}

func TestCredentialManager_RevokeAgentTokens(t *testing.T) {
	cm := NewCredentialManager("test-key-32-bytes-for-encryption!", zap.NewNop())

	agentID := uuid.New()
	token1, _ := cm.IssueToken(agentID, "openai", 5*time.Minute)
	token2, _ := cm.IssueToken(agentID, "anthropic", 5*time.Minute)

	otherAgentID := uuid.New()
	token3, _ := cm.IssueToken(otherAgentID, "openai", 5*time.Minute)

	cm.RevokeAgentTokens(agentID)

	_, err := cm.ValidateToken(token1.Token)
	assert.Error(t, err)
	_, err = cm.ValidateToken(token2.Token)
	assert.Error(t, err)

	_, err = cm.ValidateToken(token3.Token)
	assert.NoError(t, err)
}

func TestCredentialManager_EncryptDecrypt(t *testing.T) {
	cm := NewCredentialManager("test-key-32-bytes-for-encryption!", zap.NewNop())

	plaintext := []byte("sk-supersecretapikey123456789")
	encrypted, err := cm.Encrypt(plaintext)
	require.NoError(t, err)
	assert.NotEqual(t, string(plaintext), encrypted)

	decrypted, err := cm.Decrypt(encrypted)
	require.NoError(t, err)
	assert.Equal(t, plaintext, decrypted)
}
