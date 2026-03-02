package proxy

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type ShortLivedToken struct {
	Token     string
	Provider  string
	AgentID   uuid.UUID
	ExpiresAt time.Time
}

type CredentialManager struct {
	mu            sync.RWMutex
	tokens        map[string]*ShortLivedToken
	encryptionKey []byte
	logger        *zap.Logger
}

func NewCredentialManager(encryptionKey string, logger *zap.Logger) *CredentialManager {
	key := []byte(encryptionKey)
	if len(key) < 32 {
		padded := make([]byte, 32)
		copy(padded, key)
		key = padded
	}

	cm := &CredentialManager{
		tokens:        make(map[string]*ShortLivedToken),
		encryptionKey: key[:32],
		logger:        logger,
	}

	go cm.rotationLoop(context.Background())
	return cm
}

func (cm *CredentialManager) IssueToken(agentID uuid.UUID, provider string, ttl time.Duration) (*ShortLivedToken, error) {
	token := uuid.New().String()
	slt := &ShortLivedToken{
		Token:     token,
		Provider:  provider,
		AgentID:   agentID,
		ExpiresAt: time.Now().Add(ttl),
	}

	cm.mu.Lock()
	cm.tokens[token] = slt
	cm.mu.Unlock()

	return slt, nil
}

func (cm *CredentialManager) ValidateToken(token string) (*ShortLivedToken, error) {
	cm.mu.RLock()
	slt, ok := cm.tokens[token]
	cm.mu.RUnlock()

	if !ok {
		return nil, fmt.Errorf("token not found")
	}
	if time.Now().After(slt.ExpiresAt) {
		cm.mu.Lock()
		delete(cm.tokens, token)
		cm.mu.Unlock()
		return nil, fmt.Errorf("token expired")
	}
	return slt, nil
}

func (cm *CredentialManager) RevokeAgentTokens(agentID uuid.UUID) {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	for k, v := range cm.tokens {
		if v.AgentID == agentID {
			delete(cm.tokens, k)
		}
	}
}

func (cm *CredentialManager) Encrypt(plaintext []byte) (string, error) {
	block, err := aes.NewCipher(cm.encryptionKey)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	ciphertext := gcm.Seal(nonce, nonce, plaintext, nil)
	return hex.EncodeToString(ciphertext), nil
}

func (cm *CredentialManager) Decrypt(ciphertextHex string) ([]byte, error) {
	ciphertext, err := hex.DecodeString(ciphertextHex)
	if err != nil {
		return nil, err
	}

	block, err := aes.NewCipher(cm.encryptionKey)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return nil, fmt.Errorf("ciphertext too short")
	}

	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
	return gcm.Open(nil, nonce, ciphertext, nil)
}

func (cm *CredentialManager) rotationLoop(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			cm.cleanExpired()
		}
	}
}

func (cm *CredentialManager) cleanExpired() {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	now := time.Now()
	for k, v := range cm.tokens {
		if now.After(v.ExpiresAt) {
			delete(cm.tokens, k)
		}
	}
}
