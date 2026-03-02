package proxy

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"github.com/open-governor/open-governor/internal/models"
	"github.com/google/uuid"
)

const passportMaxAge = 5 * time.Minute

func CreatePassport(agentID, teamID, projectID uuid.UUID, instanceID string, secret string) (*models.Passport, error) {
	p := &models.Passport{
		AgentID:    agentID,
		TeamID:     teamID,
		ProjectID:  projectID,
		InstanceID: instanceID,
		Timestamp:  time.Now().Unix(),
	}

	sig, err := signPassport(p, secret)
	if err != nil {
		return nil, err
	}
	p.Signature = sig
	return p, nil
}

func ValidatePassport(p *models.Passport, secret string) error {
	if time.Since(time.Unix(p.Timestamp, 0)) > passportMaxAge {
		return fmt.Errorf("passport expired")
	}

	expectedSig, err := signPassport(p, secret)
	if err != nil {
		return err
	}

	if !hmac.Equal([]byte(p.Signature), []byte(expectedSig)) {
		return ErrInvalidSignature
	}
	return nil
}

func signPassport(p *models.Passport, secret string) (string, error) {
	data := fmt.Sprintf("%s:%s:%s:%s:%d",
		p.AgentID.String(),
		p.TeamID.String(),
		p.ProjectID.String(),
		p.InstanceID,
		p.Timestamp,
	)

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(data))
	return hex.EncodeToString(mac.Sum(nil)), nil
}

func SerializePassport(p *models.Passport) (string, error) {
	data, err := json.Marshal(p)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func DeserializePassport(data string) (*models.Passport, error) {
	var p models.Passport
	if err := json.Unmarshal([]byte(data), &p); err != nil {
		return nil, err
	}
	return &p, nil
}
