package audit

import (
	"sort"

	"github.com/open-governor/open-governor/internal/models"
)

type TraceNode struct {
	EventID       string          `json:"event_id"`
	AgentID       string          `json:"agent_id"`
	EventType     string          `json:"event_type"`
	Action        string          `json:"action"`
	Decision      string          `json:"decision"`
	Timestamp     int64           `json:"timestamp"`
	PromptHash    string          `json:"prompt_hash,omitempty"`
	ResponseHash  string          `json:"response_hash,omitempty"`
	ParentEventID string          `json:"parent_event_id,omitempty"`
	Children      []*TraceNode    `json:"children,omitempty"`
}

type TraceGraph struct {
	CorrelationID string       `json:"correlation_id"`
	Nodes         []*TraceNode `json:"nodes"`
	TotalEvents   int          `json:"total_events"`
}

func BuildTraceGraph(events []models.AuditEvent, correlationID string) *TraceGraph {
	var filtered []models.AuditEvent
	for _, e := range events {
		if e.CorrelationID == correlationID {
			filtered = append(filtered, e)
		}
	}

	sort.Slice(filtered, func(i, j int) bool {
		return filtered[i].Timestamp.Before(filtered[j].Timestamp)
	})

	nodes := make([]*TraceNode, 0, len(filtered))
	for i, e := range filtered {
		node := &TraceNode{
			EventID:      e.EventID,
			AgentID:      e.AgentID,
			EventType:    e.EventType,
			Action:       e.Action,
			Decision:     e.Decision,
			Timestamp:    e.Timestamp.UnixMilli(),
			PromptHash:   e.PromptHash,
			ResponseHash: e.ResponseHash,
		}
		if i > 0 {
			node.ParentEventID = filtered[i-1].EventID
		}
		nodes = append(nodes, node)
	}

	return &TraceGraph{
		CorrelationID: correlationID,
		Nodes:         nodes,
		TotalEvents:   len(nodes),
	}
}

func BuildTraceGraphFromRecorder(recorder *Recorder, correlationID string) *TraceGraph {
	return BuildTraceGraph(recorder.events, correlationID)
}
