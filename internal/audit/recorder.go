package audit

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sync"
	"time"

	chdb "github.com/open-governor/open-governor/internal/db"
	"github.com/open-governor/open-governor/internal/models"
	governornats "github.com/open-governor/open-governor/internal/nats"
	"github.com/google/uuid"
	"github.com/nats-io/nats.go/jetstream"
	"go.uber.org/zap"
)

type Recorder struct {
	mu     sync.RWMutex
	nats   *governornats.Client
	ch     *chdb.ClickHouseClient
	logger *zap.Logger
	events []models.AuditEvent
}

func NewRecorder(nc *governornats.Client, logger *zap.Logger) *Recorder {
	return &Recorder{
		nats:   nc,
		logger: logger,
	}
}

func NewRecorderWithClickHouse(nc *governornats.Client, ch *chdb.ClickHouseClient, logger *zap.Logger) *Recorder {
	return &Recorder{
		nats:   nc,
		ch:     ch,
		logger: logger,
	}
}

func (r *Recorder) RecordEvent(ctx context.Context, event models.AuditEvent) error {
	if event.EventID == "" {
		event.EventID = uuid.New().String()
	}
	if event.Timestamp.IsZero() {
		event.Timestamp = time.Now()
	}

	r.mu.Lock()
	r.events = append(r.events, event)
	r.mu.Unlock()

	if r.ch != nil {
		if err := r.ch.InsertJSON(ctx, "audit_events", event); err != nil {
			r.logger.Error("failed to insert audit event into ClickHouse", zap.Error(err))
		}
	}

	return r.nats.Publish(ctx, governornats.SubjectAudit, event)
}

func (r *Recorder) RecordProxyRequest(ctx context.Context, agentID string, action string, prompt string, response string, decision string, correlationID string) error {
	event := models.AuditEvent{
		Timestamp:      time.Now(),
		EventID:        uuid.New().String(),
		AgentID:        agentID,
		EventType:      "proxy_request",
		Action:         action,
		Resource:       "llm",
		Decision:       decision,
		PromptHash:     hashContent(prompt),
		ResponseHash:   hashContent(response),
		CorrelationID:  correlationID,
		ReasoningChain: "",
	}

	return r.RecordEvent(ctx, event)
}

func (r *Recorder) RecordAgentRequest(ctx context.Context, req models.AgentRequest) error {
	if r.ch != nil {
		if err := r.ch.InsertJSON(ctx, "agent_requests", req); err != nil {
			r.logger.Error("failed to insert agent request into ClickHouse", zap.Error(err))
		}
	}
	return nil
}

func (r *Recorder) StartConsumer(ctx context.Context) error {
	return r.nats.Subscribe(ctx, governornats.SubjectAudit, "audit-recorder", func(msg jetstream.Msg) {
		var event models.AuditEvent
		if err := json.Unmarshal(msg.Data(), &event); err != nil {
			r.logger.Error("failed to unmarshal audit event", zap.Error(err))
			msg.Nak()
			return
		}

		r.mu.Lock()
		r.events = append(r.events, event)
		r.mu.Unlock()

		if r.ch != nil {
			if err := r.ch.InsertJSON(ctx, "audit_events", event); err != nil {
				r.logger.Error("failed to persist audit event", zap.Error(err))
			}
		}

		r.logger.Debug("audit event recorded",
			zap.String("event_id", event.EventID),
			zap.String("agent_id", event.AgentID),
			zap.String("event_type", event.EventType),
		)
		msg.Ack()
	})
}

func (r *Recorder) StartRequestConsumer(ctx context.Context) error {
	return r.nats.Subscribe(ctx, governornats.SubjectRequests, "audit-request-recorder", func(msg jetstream.Msg) {
		var req models.AgentRequest
		if err := json.Unmarshal(msg.Data(), &req); err != nil {
			r.logger.Error("failed to unmarshal agent request", zap.Error(err))
			msg.Nak()
			return
		}

		if r.ch != nil {
			if err := r.ch.InsertJSON(ctx, "agent_requests", req); err != nil {
				r.logger.Error("failed to persist agent request", zap.Error(err))
			}
		}

		event := models.AuditEvent{
			Timestamp:     req.Timestamp,
			EventID:       req.RequestID,
			AgentID:       req.AgentID,
			EventType:     "proxy_request",
			Action:        req.Model,
			Resource:      req.Provider,
			Decision:      req.PolicyDecision,
			CorrelationID: req.RequestID,
		}

		r.mu.Lock()
		r.events = append(r.events, event)
		r.mu.Unlock()

		if r.ch != nil {
			if err := r.ch.InsertJSON(ctx, "audit_events", event); err != nil {
				r.logger.Error("failed to persist audit event from request", zap.Error(err))
			}
		}

		r.logger.Debug("agent request recorded",
			zap.String("request_id", req.RequestID),
			zap.String("agent_id", req.AgentID),
			zap.Int("tokens", req.TotalTokens),
			zap.Float64("cost", req.CostUSD),
		)
		msg.Ack()
	})
}

func (r *Recorder) GetEvents(agentID string, limit int) []models.AuditEvent {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var filtered []models.AuditEvent
	for i := len(r.events) - 1; i >= 0 && len(filtered) < limit; i-- {
		if agentID == "" || r.events[i].AgentID == agentID {
			filtered = append(filtered, r.events[i])
		}
	}
	return filtered
}

func hashContent(content string) string {
	if content == "" {
		return ""
	}
	h := sha256.Sum256([]byte(content))
	return hex.EncodeToString(h[:])
}
