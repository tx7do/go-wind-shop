package sseevent

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSSEEventConstantsAndJSON(t *testing.T) {
	assert.Equal(t, "notification", EventNotification)
	assert.Equal(t, "go-wind-shop:notify:v1", RedisChannelNotify)
	assert.Equal(t, "ai_agent_run", EventAgentRun)
	assert.Equal(t, "go-wind-shop:agent-run:v1", RedisChannelAgentRun)

	n := NotifyEvent{UserID: 42, Title: "hello", Content: "world"}
	raw, err := json.Marshal(n)
	require.NoError(t, err)
	var n2 NotifyEvent
	require.NoError(t, json.Unmarshal(raw, &n2))
	assert.Equal(t, n, n2)

	a := AgentRunEvent{UserID: 7, Frame: json.RawMessage(`{"runId":"r1"}`)}
	rawA, err := json.Marshal(a)
	require.NoError(t, err)
	var a2 AgentRunEvent
	require.NoError(t, json.Unmarshal(rawA, &a2))
	assert.Equal(t, a.UserID, a2.UserID)
	assert.JSONEq(t, string(a.Frame), string(a2.Frame))
}
