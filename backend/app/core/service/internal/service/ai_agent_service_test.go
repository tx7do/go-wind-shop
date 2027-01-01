package service

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	aiV1 "go-wind-shop/api/gen/go/ai/service/v1"
	"go-wind-shop/app/core/service/internal/data"
	"go-wind-shop/app/core/service/internal/data/ent/aiprovider"
)

func newTestAiAgentService(t *testing.T) (*testEntEnv, *AiAgentService) {
	t.Helper()
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()
	svc := NewAiAgentService(
		bCtx,
		data.NewAiAgentAppRepo(bCtx, env.entClient),
		data.NewAiAgentRunRepo(bCtx, env.entClient),
		data.NewAiProviderRepo(bCtx, env.entClient),
		data.NewAiKnowledgeRepo(bCtx, env.entClient),
		data.NewAiUsageLogRepo(bCtx, env.entClient),
		nil,
	)
	return env, svc
}

func TestAiAgentService_CRUDRunAndApprove(t *testing.T) {
	env, svc := newTestAiAgentService(t)
	ctx := env.ctx

	// Mock external HTTP endpoint for http node
	httpSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	}))
	defer httpSrv.Close()

	// Mock OpenAI SSE stream server for llm node (aiToolLoop uses CreateChatCompletionStream)
	llmSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		chunk1, _ := json.Marshal(map[string]any{
			"id":      "chatcmpl-1",
			"object":  "chat.completion.chunk",
			"created": time.Now().Unix(),
			"model":   "gpt-4o-mini",
			"choices": []map[string]any{
				{"index": 0, "delta": map[string]any{"role": "assistant", "content": "mocked-answer"}, "finish_reason": nil},
			},
		})
		chunk2, _ := json.Marshal(map[string]any{
			"id":      "chatcmpl-1",
			"object":  "chat.completion.chunk",
			"created": time.Now().Unix(),
			"model":   "gpt-4o-mini",
			"choices": []map[string]any{
				{"index": 0, "delta": map[string]any{}, "finish_reason": "stop"},
			},
			"usage": map[string]any{"prompt_tokens": 5, "completion_tokens": 7, "total_tokens": 12},
		})
		_, _ = w.Write([]byte("data: " + string(chunk1) + "\n\ndata: " + string(chunk2) + "\n\ndata: [DONE]\n\n"))
	}))
	defer llmSrv.Close()

	// Seed default AI provider
	prov := env.client.AiProvider.Create().
		SetName("TestProvider").
		SetModelType(aiprovider.ModelTypeCLOUD).
		SetAPIKey("sk-test").
		SetBaseURL(llmSrv.URL).
		SetModelName("gpt-4o-mini").
		SetIsDefault(true).
		SetIsEnabled(true).
		SaveX(ctx)

	// Guard checks
	_, err := svc.Get(ctx, nil)
	assert.Error(t, err)
	_, err = svc.Create(ctx, nil)
	assert.Error(t, err)
	_, err = svc.Update(ctx, nil)
	assert.Error(t, err)
	_, err = svc.Update(ctx, &aiV1.UpdateAiAgentAppRequest{Data: &aiV1.AiAgentApp{}})
	assert.Error(t, err)
	_, err = svc.Delete(ctx, nil)
	assert.Error(t, err)
	_, err = svc.GetRun(ctx, nil)
	assert.Error(t, err)
	_, err = svc.Run(ctx, nil)
	assert.Error(t, err)
	_, err = svc.ApproveRun(ctx, nil)
	assert.Error(t, err)

	// Invalid graph rejected on create
	_, err = svc.Create(ctx, &aiV1.CreateAiAgentAppRequest{
		Data: &aiV1.AiAgentApp{Name: trans.Ptr("bad"), Graph: trans.Ptr("{bad")},
	})
	assert.Error(t, err)

	// Create valid app (http + llm + approval + end)
	graphJSON := `{
		"nodes": [
			{"id": "s", "type": "start", "data": {"inputVars": [{"name": "q", "required": true}]}},
			{"id": "h", "type": "http", "data": {"method": "POST", "url": "` + httpSrv.URL + `", "headers": {"Host": "ignored", "X-Custom": "1"}, "body": "{\"q\":\"{{s.q}}\"}"}},
			{"id": "l", "type": "llm", "data": {"providerId": ` + jsonNumber(prov.ID) + `, "systemPrompt": "sys", "userPrompt": "{{h.body}}", "temperature": 0.2}},
			{"id": "a", "type": "approval", "data": {}},
			{"id": "e", "type": "end", "data": {"output": "{{l.output}}|{{a.approved}}"}}
		],
		"edges": [
			{"id": "e1", "source": "s", "target": "h"},
			{"id": "e2", "source": "h", "target": "l"},
			{"id": "e3", "source": "l", "target": "a"},
			{"id": "e4", "source": "a", "target": "e"}
		]
	}`
	app, err := svc.Create(ctx, &aiV1.CreateAiAgentAppRequest{
		Data: &aiV1.AiAgentApp{
			Name:    trans.Ptr("Demo Agent"),
			Enabled: trans.Ptr(true),
			Graph:   trans.Ptr(graphJSON),
		},
	})
	require.NoError(t, err)
	require.NotZero(t, app.GetId())

	// List / Get / Update
	listResp, err := svc.List(ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.Len(t, listResp.GetItems(), 1)

	got, err := svc.Get(ctx, &aiV1.GetAiAgentAppRequest{Id: app.GetId()})
	require.NoError(t, err)
	assert.Equal(t, "Demo Agent", got.GetName())

	_, err = svc.Update(ctx, &aiV1.UpdateAiAgentAppRequest{
		Id:         app.GetId(),
		Data:       &aiV1.AiAgentApp{Name: trans.Ptr("Demo Agent v2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)

	// Run -> suspends at approval
	run1, err := svc.Run(ctx, &aiV1.RunAiAgentAppRequest{
		Id:    app.GetId(),
		Input: map[string]string{"q": "hello"},
	})
	require.NoError(t, err)
	assert.Equal(t, aiV1.AiAgentRun_WAITING_APPROVAL, run1.GetStatus())

	// Approve run1 -> completes
	approved, err := svc.ApproveRun(ctx, &aiV1.ApproveAgentRunRequest{
		RunId:    run1.GetId(),
		Approved: true,
		Note:     "ship it",
	})
	require.NoError(t, err)
	assert.Equal(t, aiV1.AiAgentRun_SUCCEEDED, approved.GetStatus())
	assert.Equal(t, "mocked-answer|true", approved.GetOutput())

	// Re-approving a completed run fails
	_, err = svc.ApproveRun(ctx, &aiV1.ApproveAgentRunRequest{RunId: run1.GetId(), Approved: true})
	assert.Error(t, err)

	// Run again -> reject
	run2, err := svc.Run(ctx, &aiV1.RunAiAgentAppRequest{
		Id:    app.GetId(),
		Input: map[string]string{"q": "reject-me"},
	})
	require.NoError(t, err)
	rejected, err := svc.ApproveRun(ctx, &aiV1.ApproveAgentRunRequest{
		RunId:    run2.GetId(),
		Approved: false,
		Note:     "not safe",
	})
	require.NoError(t, err)
	assert.Equal(t, aiV1.AiAgentRun_FAILED, rejected.GetStatus())
	assert.Contains(t, rejected.GetError(), "not safe")

	// ListRuns / GetRun
	runsResp, err := svc.ListRuns(ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.Len(t, runsResp.GetItems(), 2)
	gotRun, err := svc.GetRun(ctx, &aiV1.GetAiAgentRunRequest{Id: run1.GetId()})
	require.NoError(t, err)
	assert.Equal(t, run1.GetId(), gotRun.GetId())

	// Disable app -> Run fails
	_, err = svc.Update(ctx, &aiV1.UpdateAiAgentAppRequest{
		Id:         app.GetId(),
		Data:       &aiV1.AiAgentApp{Enabled: trans.Ptr(false)},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"enabled"}},
	})
	require.NoError(t, err)
	_, err = svc.Run(ctx, &aiV1.RunAiAgentAppRequest{Id: app.GetId(), Input: map[string]string{"q": "x"}})
	assert.Error(t, err)

	// Helper coverage
	assert.Equal(t, int64(0), derefAgentUint(nil))
	assert.Equal(t, int64(0), derefAgentUint32(nil))
	assert.Equal(t, "", derefAgentStr(nil))

	// Delete app
	_, err = svc.Delete(ctx, &aiV1.DeleteAiAgentAppRequest{Id: app.GetId()})
	require.NoError(t, err)

	// Ensure context helper isn't unused
	_ = context.Background()
}

func jsonNumber(v int64) string {
	b, _ := json.Marshal(v)
	return string(b)
}
