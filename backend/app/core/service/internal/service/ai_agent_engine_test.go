package service

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAgentEngine_ParseAndValidateGraph(t *testing.T) {
	// Parse errors
	_, err := parseAgentGraph("")
	assert.Error(t, err)
	_, err = parseAgentGraph("   ")
	assert.Error(t, err)
	_, err = parseAgentGraph("{not-json")
	assert.Error(t, err)

	// Empty graph
	assert.Error(t, validateAgentGraph(&agentGraph{}))

	// Valid graph with all node types
	validJSON := `{
		"nodes": [
			{"id": "start1", "type": "start", "data": {"inputVars": [{"name": "q", "required": true}]}},
			{"id": "kb1", "type": "knowledge", "data": {"query": "{{start1.q}}", "baseId": 1, "topK": 3}},
			{"id": "llm1", "type": "llm", "data": {"systemPrompt": "sys", "userPrompt": "{{kb1.context}}"}},
			{"id": "http1", "type": "http", "data": {"method": "POST", "url": "https://example.com", "body": "{{llm1.output}}"}},
			{"id": "loop1", "type": "loop", "data": {"items": "a|b", "itemTemplate": "{{index}}:{{item}}"}},
			{"id": "appr1", "type": "approval", "data": {"note": "check"}},
			{"id": "cond1", "type": "condition", "data": {"expression": "appr1.approved == \"true\""}},
			{"id": "end_ok", "type": "end", "data": {"output": "OK {{loop1.output}}"}},
			{"id": "end_no", "type": "end", "data": {"output": "NO"}}
		],
		"edges": [
			{"id": "e1", "source": "start1", "target": "kb1"},
			{"id": "e2", "source": "kb1", "target": "llm1"},
			{"id": "e3", "source": "llm1", "target": "http1"},
			{"id": "e4", "source": "http1", "target": "loop1"},
			{"id": "e5", "source": "loop1", "target": "appr1"},
			{"id": "e6", "source": "appr1", "target": "cond1"},
			{"id": "e7", "source": "cond1", "target": "end_ok", "branch": "true"},
			{"id": "e8", "source": "cond1", "target": "end_no", "branch": "false"}
		]
	}`
	g, err := parseAgentGraph(validJSON)
	require.NoError(t, err)
	require.NoError(t, validateAgentGraph(g))

	// Invalid cases
	invalidGraphs := []struct {
		name string
		raw  string
		want string
	}{
		{"unknown type", `{"nodes":[{"id":"a","type":"bogus"}],"edges":[]}`, "unknown type"},
		{"bad id starts with digit", `{"nodes":[{"id":"1a","type":"start"}],"edges":[]}`, "invalid"},
		{"empty id", `{"nodes":[{"id":"","type":"start"}],"edges":[]}`, "invalid"},
		{"duplicate id", `{"nodes":[{"id":"s","type":"start"},{"id":"s","type":"end"}],"edges":[]}`, "duplicate node id"},
		{"http missing url", `{"nodes":[{"id":"s","type":"start"},{"id":"h","type":"http","data":{}},{"id":"e","type":"end"}],"edges":[{"id":"1","source":"s","target":"h"},{"id":"2","source":"h","target":"e"}]}`, "requires url"},
		{"http bad method", `{"nodes":[{"id":"s","type":"start"},{"id":"h","type":"http","data":{"url":"http://x","method":"DELETE"}},{"id":"e","type":"end"}],"edges":[{"id":"1","source":"s","target":"h"},{"id":"2","source":"h","target":"e"}]}`, "GET or POST"},
		{"loop missing items", `{"nodes":[{"id":"s","type":"start"},{"id":"l","type":"loop","data":{"itemTemplate":"{{item}}"}},{"id":"e","type":"end"}],"edges":[]}`, "requires items"},
		{"loop missing itemTemplate", `{"nodes":[{"id":"s","type":"start"},{"id":"l","type":"loop","data":{"items":"a|b"}},{"id":"e","type":"end"}],"edges":[]}`, "requires itemTemplate"},
		{"no start", `{"nodes":[{"id":"e","type":"end"}],"edges":[]}`, "exactly one start"},
		{"two starts", `{"nodes":[{"id":"s1","type":"start"},{"id":"s2","type":"start"},{"id":"e","type":"end"}],"edges":[]}`, "exactly one start"},
		{"no end", `{"nodes":[{"id":"s","type":"start"}],"edges":[]}`, "at least one end"},
		{"self loop", `{"nodes":[{"id":"s","type":"start"},{"id":"e","type":"end"}],"edges":[{"id":"1","source":"s","target":"s"}]}`, "self-loop"},
		{"unknown source", `{"nodes":[{"id":"s","type":"start"},{"id":"e","type":"end"}],"edges":[{"id":"1","source":"x","target":"e"}]}`, "unknown source"},
		{"unknown target", `{"nodes":[{"id":"s","type":"start"},{"id":"e","type":"end"}],"edges":[{"id":"1","source":"s","target":"x"}]}`, "unknown target"},
		{"duplicate edge", `{"nodes":[{"id":"s","type":"start"},{"id":"e","type":"end"}],"edges":[{"id":"1","source":"s","target":"e"},{"id":"2","source":"s","target":"e"}]}`, "duplicate edge"},
		{"end outgoing", `{"nodes":[{"id":"s","type":"start"},{"id":"e","type":"end"}],"edges":[{"id":"1","source":"s","target":"e"},{"id":"2","source":"e","target":"s"}]}`, "must not have outgoing"},
		{"condition wrong edge count", `{"nodes":[{"id":"s","type":"start"},{"id":"c","type":"condition"},{"id":"e","type":"end"}],"edges":[{"id":"1","source":"s","target":"c"},{"id":"2","source":"c","target":"e","branch":"true"}]}`, "exactly two outgoing"},
		{"condition bad branch", `{"nodes":[{"id":"s","type":"start"},{"id":"c","type":"condition"},{"id":"e1","type":"end"},{"id":"e2","type":"end"}],"edges":[{"id":"1","source":"s","target":"c"},{"id":"2","source":"c","target":"e1","branch":"yes"},{"id":"3","source":"c","target":"e2","branch":"no"}]}`, "branch=true|false"},
		{"condition missing false", `{"nodes":[{"id":"s","type":"start"},{"id":"c","type":"condition"},{"id":"e1","type":"end"},{"id":"e2","type":"end"}],"edges":[{"id":"1","source":"s","target":"c"},{"id":"2","source":"c","target":"e1","branch":"true"},{"id":"3","source":"c","target":"e2","branch":"true"}]}`, "one true and one false"},
		{"multiple outgoing on start", `{"nodes":[{"id":"s","type":"start"},{"id":"e1","type":"end"},{"id":"e2","type":"end"}],"edges":[{"id":"1","source":"s","target":"e1"},{"id":"2","source":"s","target":"e2"}]}`, "at most one outgoing"},
		{"unreachable node", `{"nodes":[{"id":"s","type":"start"},{"id":"e","type":"end"},{"id":"u","type":"end"}],"edges":[{"id":"1","source":"s","target":"e"}]}`, "not reachable"},
	}

	for _, tc := range invalidGraphs {
		t.Run(tc.name, func(t *testing.T) {
			gr, err := parseAgentGraph(tc.raw)
			require.NoError(t, err)
			err = validateAgentGraph(gr)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.want)
		})
	}
}

func TestAgentEngine_TemplatesConditionsAndLoopItems(t *testing.T) {
	vars := map[string]map[string]string{
		"s": {"q": "hello", "n": "3"},
	}

	out, err := renderAgentTemplate("ask: {{s.q}} ({{s.n}})", vars)
	require.NoError(t, err)
	assert.Equal(t, "ask: hello (3)", out)

	// Unclosed braces passed through literally
	out, err = renderAgentTemplate("plain {{unclosed", vars)
	require.NoError(t, err)
	assert.Equal(t, "plain {{unclosed", out)

	// Extras (bare placeholders)
	out, err = renderAgentTemplate("[{{index}}]={{item}} for {{s.q}}", vars, map[string]string{"item": "x", "index": "0"})
	require.NoError(t, err)
	assert.Equal(t, "[0]=x for hello", out)

	// Errors
	_, err = renderAgentTemplate("{{bad}}", vars)
	assert.Error(t, err)
	_, err = renderAgentTemplate("{{unknown.x}}", vars)
	assert.Error(t, err)
	_, err = renderAgentTemplate("{{s.missing}}", vars)
	assert.Error(t, err)

	// Condition eval
	ok, err := evalAgentCondition(`s.q == "hello"`, vars)
	require.NoError(t, err)
	assert.True(t, ok)

	ok, err = evalAgentCondition(`s.q == "nope"`, vars)
	require.NoError(t, err)
	assert.False(t, ok)

	_, err = evalAgentCondition("", vars)
	assert.Error(t, err)
	_, err = evalAgentCondition("s.q", vars) // not bool
	assert.Error(t, err)
	_, err = evalAgentCondition("invalid syntax ===", vars)
	assert.Error(t, err)

	// Loop items
	assert.Nil(t, parseAgentLoopItems("   "))
	assert.Equal(t, []string{"a", "b"}, parseAgentLoopItems(`["a", "", "b"]`))
	assert.Equal(t, []string{"x", "y", "z"}, parseAgentLoopItems(" x | | y | z "))

	// Data helpers
	assert.Equal(t, "", agentDataString(nil, "k"))
	assert.Equal(t, int64(0), agentDataUint32(nil, "k"))
	assert.Equal(t, int64(5), agentDataUint32(map[string]any{"k": float64(5)}, "k"))
	assert.Equal(t, int64(0), agentDataUint32(map[string]any{"k": float64(-1)}, "k"))
	assert.Equal(t, int64(42), agentDataUint32(map[string]any{"k": "42"}, "k"))
	assert.Equal(t, int64(0), agentDataUint32(map[string]any{"k": true}, "k"))
	assert.Equal(t, 7, agentDataInt(nil, "k", 7))
	assert.Equal(t, 3, agentDataInt(map[string]any{"k": float64(3)}, "k", 7))
	assert.Equal(t, 7, agentDataInt(map[string]any{"k": float64(0)}, "k", 7))
	_, ok = agentDataFloat(nil, "k")
	assert.False(t, ok)
	f, ok := agentDataFloat(map[string]any{"k": float64(0.5)}, "k")
	assert.True(t, ok)
	assert.Equal(t, 0.5, f)
	assert.Nil(t, agentDataSlice(nil, "k"))
	assert.Len(t, agentDataSlice(map[string]any{"k": []any{1, 2}}, "k"), 2)
}

func TestAgentEngine_ExecuteAndResumeFullGraph(t *testing.T) {
	raw := `{
		"nodes": [
			{"id": "s", "type": "start", "data": {"inputVars": [{"name": "q", "required": true}, {"name": ""}]}},
			{"id": "kb", "type": "knowledge", "data": {"query": "{{s.q}}"}},
			{"id": "l", "type": "llm", "data": {"systemPrompt": "sys", "userPrompt": "{{kb.context}}"}},
			{"id": "h", "type": "http", "data": {"url": "https://example.com/hook", "headers": {"X-Test": "1"}, "body": "{{l.output}}"}},
			{"id": "lp", "type": "loop", "data": {"items": "[\"one\",\"two\"]", "itemTemplate": "{{index}}:{{item}}"}},
			{"id": "a1", "type": "approval", "data": {}},
			{"id": "c", "type": "condition", "data": {"expression": "a1.approved == \"true\""}},
			{"id": "l2", "type": "llm", "data": {"systemPrompt": "sys2", "userPrompt": "after {{lp.output}}"}},
			{"id": "end_ok", "type": "end", "data": {"output": "{{l2.output}}"}},
			{"id": "end_no", "type": "end", "data": {"output": "denied"}}
		],
		"edges": [
			{"id": "e1", "source": "s", "target": "kb"},
			{"id": "e2", "source": "kb", "target": "l"},
			{"id": "e3", "source": "l", "target": "h"},
			{"id": "e4", "source": "h", "target": "lp"},
			{"id": "e5", "source": "lp", "target": "a1"},
			{"id": "e6", "source": "a1", "target": "c"},
			{"id": "e7", "source": "c", "target": "l2", "branch": "true"},
			{"id": "e8", "source": "c", "target": "end_no", "branch": "false"},
			{"id": "e9", "source": "l2", "target": "end_ok"}
		]
	}`
	g, err := parseAgentGraph(raw)
	require.NoError(t, err)

	var phases []string
	deps := &agentEngineDeps{
		searchKnowledge: func(_ context.Context, _ *agentGraphNode, query string) (string, int, error) {
			return "ctx:" + query, 2, nil
		},
		runLLM: func(_ context.Context, node *agentGraphNode, _, user string) (string, agentUsage, error) {
			return "ans:" + node.ID + ":" + user, agentUsage{Prompt: 1, Completion: 2, Total: 3}, nil
		},
		doHTTP: func(_ context.Context, _ *agentGraphNode, method, url string, headers map[string]string, body string) (int, string, error) {
			assert.Equal(t, "POST", method)
			assert.Equal(t, "1", headers["X-Test"])
			return 200, "ok", nil
		},
		onStep: func(phase, nodeID, _, _ string) {
			phases = append(phases, phase+":"+nodeID)
		},
	}

	// Missing required input
	_, _, _, err = executeAgentGraph(context.Background(), g, map[string]string{}, deps)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "missing required input variable")

	// Execute until approval suspension
	_, trace, usage, err := executeAgentGraph(context.Background(), g, map[string]string{"q": "hi"}, deps)
	var sig *agentApprovalSignal
	require.True(t, errors.As(err, &sig))
	assert.Equal(t, "a1", sig.NodeID)
	assert.Contains(t, sig.Error(), "a1")
	assert.Equal(t, int64(3), usage.Total)
	assert.NotEmpty(t, trace)
	assert.Contains(t, phases, "approval_required:a1")

	// Unmarshal snapshot and resume (true branch)
	var snap struct {
		Vars map[string]map[string]string `json:"vars"`
	}
	require.NoError(t, json.Unmarshal(sig.varsJSON, &snap))
	snap.Vars["a1"] = map[string]string{"approved": "true", "note": "lgtm"}

	out, rTrace, rUsage, err := ResumeAgentGraphFrom(context.Background(), g, snap.Vars, "a1", nil, deps)
	require.NoError(t, err)
	assert.Contains(t, out, "ans:l2:after 0:one")
	assert.Equal(t, int64(3), rUsage.Total)
	assert.Len(t, rTrace, 3)

	// Resume false branch
	snap.Vars["a1"] = map[string]string{"approved": "false"}
	out, _, _, err = ResumeAgentGraphFrom(context.Background(), g, snap.Vars, "a1", nil, deps)
	require.NoError(t, err)
	assert.Equal(t, "denied", out)

	// Invalid resume node
	_, _, _, err = ResumeAgentGraphFrom(context.Background(), g, snap.Vars, "s", nil, deps)
	assert.Error(t, err)
}

func TestAgentEngine_ResumeAllNodeTypesAndErrors(t *testing.T) {
	raw := `{
		"nodes": [
			{"id": "s", "type": "start"},
			{"id": "a1", "type": "approval"},
			{"id": "kb", "type": "knowledge", "data": {"query": "q"}},
			{"id": "h", "type": "http", "data": {"url": "https://example.com", "headers": {"A": "1"}, "body": "b"}},
			{"id": "lp", "type": "loop", "data": {"items": "p|q", "itemTemplate": "{{item}}"}},
			{"id": "a2", "type": "approval"},
			{"id": "end", "type": "end", "data": {"output": "{{lp.output}}"}}
		],
		"edges": [
			{"id": "1", "source": "s", "target": "a1"},
			{"id": "2", "source": "a1", "target": "kb"},
			{"id": "3", "source": "kb", "target": "h"},
			{"id": "4", "source": "h", "target": "lp"},
			{"id": "5", "source": "lp", "target": "a2"},
			{"id": "6", "source": "a2", "target": "end"}
		]
	}`
	g, err := parseAgentGraph(raw)
	require.NoError(t, err)

	deps := &agentEngineDeps{
		searchKnowledge: func(_ context.Context, _ *agentGraphNode, _ string) (string, int, error) { return "k", 1, nil },
		doHTTP:          func(_ context.Context, _ *agentGraphNode, _, _ string, _ map[string]string, _ string) (int, string, error) { return 200, "ok", nil },
	}
	vars := map[string]map[string]string{"s": {}}
	_, _, _, err = ResumeAgentGraphFrom(context.Background(), g, vars, "a1", nil, deps)
	var sig2 *agentApprovalSignal
	require.True(t, errors.As(err, &sig2))
	assert.Equal(t, "a2", sig2.NodeID)

	out, _, _, err := ResumeAgentGraphFrom(context.Background(), g, vars, "a2", nil, deps)
	require.NoError(t, err)
	assert.Equal(t, "p\nq", out)

	// Error cases in executeAgentGraph
	badHTTP := &agentGraph{
		Nodes: []agentGraphNode{
			{ID: "s", Type: "start"},
			{ID: "h", Type: "http", Data: map[string]any{"url": "http://x", "method": "PATCH"}},
			{ID: "e", Type: "end"},
		},
		Edges: []agentGraphEdge{{Source: "s", Target: "h"}, {Source: "h", Target: "e"}},
	}
	_, _, _, err = executeAgentGraph(context.Background(), badHTTP, nil, &agentEngineDeps{})
	assert.Error(t, err)

	nilHTTPDeps := &agentGraph{
		Nodes: []agentGraphNode{
			{ID: "s", Type: "start"},
			{ID: "h", Type: "http", Data: map[string]any{"url": "http://x"}},
			{ID: "e", Type: "end"},
		},
		Edges: []agentGraphEdge{{Source: "s", Target: "h"}, {Source: "h", Target: "e"}},
	}
	_, _, _, err = executeAgentGraph(context.Background(), nilHTTPDeps, nil, &agentEngineDeps{})
	assert.Error(t, err)

	emptyLoop := &agentGraph{
		Nodes: []agentGraphNode{
			{ID: "s", Type: "start"},
			{ID: "l", Type: "loop", Data: map[string]any{"items": "   ", "itemTemplate": "{{item}}"}},
			{ID: "e", Type: "end"},
		},
		Edges: []agentGraphEdge{{Source: "s", Target: "l"}, {Source: "l", Target: "e"}},
	}
	_, _, _, err = executeAgentGraph(context.Background(), emptyLoop, nil, &agentEngineDeps{})
	assert.Error(t, err)

	emptyLLM := &agentGraph{
		Nodes: []agentGraphNode{
			{ID: "s", Type: "start"},
			{ID: "l", Type: "llm", Data: map[string]any{"userPrompt": "   "}},
			{ID: "e", Type: "end"},
		},
		Edges: []agentGraphEdge{{Source: "s", Target: "l"}, {Source: "l", Target: "e"}},
	}
	_, _, _, err = executeAgentGraph(context.Background(), emptyLLM, nil, &agentEngineDeps{})
	assert.Error(t, err)
}
