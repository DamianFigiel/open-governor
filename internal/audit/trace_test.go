package audit

import (
	"testing"
	"time"

	"github.com/open-governor/open-governor/internal/models"
	"github.com/stretchr/testify/assert"
)

func TestBuildTraceGraph(t *testing.T) {
	now := time.Now()
	events := []models.AuditEvent{
		{EventID: "e1", AgentID: "agent-1", EventType: "request", Action: "chat", Decision: "allow", CorrelationID: "corr-1", Timestamp: now},
		{EventID: "e2", AgentID: "agent-1", EventType: "policy_check", Action: "evaluate", Decision: "allow", CorrelationID: "corr-1", Timestamp: now.Add(1 * time.Millisecond)},
		{EventID: "e3", AgentID: "agent-1", EventType: "response", Action: "chat", Decision: "allow", CorrelationID: "corr-1", Timestamp: now.Add(2 * time.Millisecond)},
		{EventID: "e4", AgentID: "agent-2", EventType: "request", Action: "chat", Decision: "allow", CorrelationID: "corr-2", Timestamp: now},
	}

	graph := BuildTraceGraph(events, "corr-1")
	assert.Equal(t, "corr-1", graph.CorrelationID)
	assert.Equal(t, 3, graph.TotalEvents)
	assert.Len(t, graph.Nodes, 3)

	assert.Empty(t, graph.Nodes[0].ParentEventID)
	assert.Equal(t, "e1", graph.Nodes[1].ParentEventID)
	assert.Equal(t, "e2", graph.Nodes[2].ParentEventID)
}

func TestBuildTraceGraph_NoEvents(t *testing.T) {
	graph := BuildTraceGraph(nil, "nonexistent")
	assert.Equal(t, 0, graph.TotalEvents)
	assert.Empty(t, graph.Nodes)
}

func TestBuildTraceGraph_SortsByTimestamp(t *testing.T) {
	now := time.Now()
	events := []models.AuditEvent{
		{EventID: "e3", AgentID: "a", CorrelationID: "c1", Timestamp: now.Add(2 * time.Second)},
		{EventID: "e1", AgentID: "a", CorrelationID: "c1", Timestamp: now},
		{EventID: "e2", AgentID: "a", CorrelationID: "c1", Timestamp: now.Add(1 * time.Second)},
	}

	graph := BuildTraceGraph(events, "c1")
	assert.Equal(t, "e1", graph.Nodes[0].EventID)
	assert.Equal(t, "e2", graph.Nodes[1].EventID)
	assert.Equal(t, "e3", graph.Nodes[2].EventID)
}
