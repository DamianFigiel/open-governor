package audit

import (
	"testing"
	"time"

	"github.com/open-governor/open-governor/internal/models"
	"github.com/stretchr/testify/assert"
)

func TestRecorder_GetEvents(t *testing.T) {
	r := &Recorder{
		events: []models.AuditEvent{
			{EventID: "e1", AgentID: "agent-1", EventType: "request", Timestamp: time.Now()},
			{EventID: "e2", AgentID: "agent-2", EventType: "request", Timestamp: time.Now()},
			{EventID: "e3", AgentID: "agent-1", EventType: "response", Timestamp: time.Now()},
		},
	}

	all := r.GetEvents("", 10)
	assert.Len(t, all, 3)

	agent1 := r.GetEvents("agent-1", 10)
	assert.Len(t, agent1, 2)

	limited := r.GetEvents("", 1)
	assert.Len(t, limited, 1)
}

func TestHashContent(t *testing.T) {
	h1 := hashContent("hello world")
	h2 := hashContent("hello world")
	h3 := hashContent("different content")

	assert.Equal(t, h1, h2)
	assert.NotEqual(t, h1, h3)
	assert.Len(t, h1, 64)

	empty := hashContent("")
	assert.Equal(t, "", empty)
}
