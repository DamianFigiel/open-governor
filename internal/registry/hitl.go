package registry

import (
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/open-governor/open-governor/internal/models"
	"github.com/google/uuid"
)

type HITLService struct {
	mu        sync.RWMutex
	approvals map[uuid.UUID]*models.HITLApproval
}

func NewHITLService() *HITLService {
	return &HITLService{
		approvals: make(map[uuid.UUID]*models.HITLApproval),
	}
}

func (s *HITLService) RequestApproval(agentID uuid.UUID, actionType string, payload json.RawMessage) *models.HITLApproval {
	approval := &models.HITLApproval{
		ID:          uuid.New(),
		AgentID:     agentID,
		ActionType:  actionType,
		PayloadJSON: payload,
		Status:      models.HITLPending,
		CreatedAt:   time.Now(),
	}

	s.mu.Lock()
	s.approvals[approval.ID] = approval
	s.mu.Unlock()

	return approval
}

func (s *HITLService) Approve(approvalID uuid.UUID, reviewerID uuid.UUID) (*models.HITLApproval, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	approval, ok := s.approvals[approvalID]
	if !ok {
		return nil, ErrApprovalNotFound
	}

	now := time.Now()
	approval.Status = models.HITLApproved
	approval.ReviewerID = &reviewerID
	approval.DecidedAt = &now

	return approval, nil
}

func (s *HITLService) Deny(approvalID uuid.UUID, reviewerID uuid.UUID) (*models.HITLApproval, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	approval, ok := s.approvals[approvalID]
	if !ok {
		return nil, ErrApprovalNotFound
	}

	now := time.Now()
	approval.Status = models.HITLDenied
	approval.ReviewerID = &reviewerID
	approval.DecidedAt = &now

	return approval, nil
}

func (s *HITLService) GetPending() []*models.HITLApproval {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var pending []*models.HITLApproval
	for _, a := range s.approvals {
		if a.Status == models.HITLPending {
			pending = append(pending, a)
		}
	}
	return pending
}

func (s *HITLService) ListApprovalsHandler(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")

	s.mu.RLock()
	var result []*models.HITLApproval
	for _, a := range s.approvals {
		if status == "" || string(a.Status) == status {
			result = append(result, a)
		}
	}
	s.mu.RUnlock()

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"approvals": result,
		"total":     len(result),
	})
}
