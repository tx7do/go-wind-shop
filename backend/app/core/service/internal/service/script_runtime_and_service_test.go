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
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	scriptV1 "go-wind-shop/api/gen/go/script/service/v1"
	"go-wind-shop/app/core/service/internal/data"
	"go-wind-shop/app/core/service/internal/data/ent"
	"go-wind-shop/app/core/service/internal/data/ent/aiprovider"
	"go-wind-shop/pkg/task"
)

func TestScriptRuntimeAndService_Lifecycle(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()
	scriptRepo := data.NewScriptRepo(bCtx, env.entClient)
	scriptLogRepo := data.NewScriptLogRepo(bCtx, env.entClient)
	provRepo := data.NewAiProviderRepo(bCtx, env.entClient)
	usageRepo := data.NewAiUsageLogRepo(bCtx, env.entClient)

	rt := NewScriptRuntime(bCtx, scriptRepo, nil, nil, scriptLogRepo, provRepo, usageRepo)
	defer rt.Close()

	// Languages & HookPoints & Handlers
	langs := rt.Languages()
	assert.NotEmpty(t, langs)
	assert.NotNil(t, rt.EngineFor("lua"))
	assert.Nil(t, rt.EngineFor("nonexistent"))
	_ = rt.HookPoints()
	_ = rt.ScriptTaskHandlers()

	// NotifyResync / StartResyncListener / StopResyncListener with nil redis are safe no-ops
	rt.NotifyResync(env.ctx)
	rt.StartResyncListener(env.ctx)
	rt.StopResyncListener()

	// Attach task registrar & register subscriber
	var registeredType string
	require.NoError(t, rt.AttachScriptTaskRegistrar(func(taskType string, fn func(string, *task.ScriptTaskData) error) error {
		registeredType = taskType
		return nil
	}))
	rt.RegisterScriptTaskSubscriber()
	assert.Equal(t, task.ScriptTaskDispatchType, registeredType)

	// Missing handler returns error
	assert.Error(t, rt.RunScriptTaskHandler(env.ctx, "missing_handler", nil))

	// Entity hook with no script mounted returns nil
	assert.NoError(t, rt.InvokeEntityHook("user.after_create", map[string]any{"id": 1}))
	assert.NoError(t, rt.InvokeEntityHookVeto("user.before_create", map[string]any{"id": 1}))

	// TestRun Lua script in isolated sandbox
	out, err := rt.TestRun(env.ctx, "lua", "sample", `return true`, map[string]any{"foo": "bar"})
	require.NoError(t, err)
	assert.Equal(t, "bar", out["foo"])

	// Unsupported language rejected
	_, err = rt.TestRun(env.ctx, "cobol", "bad", "x", nil)
	assert.Error(t, err)

	// ChatForScript with mock OpenAI server
	llmSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id":      "chatcmpl-s1",
			"object":  "chat.completion",
			"created": time.Now().Unix(),
			"model":   "gpt-4o-mini",
			"choices": []map[string]any{
				{"index": 0, "message": map[string]any{"role": "assistant", "content": "script-ai-ok"}, "finish_reason": "stop"},
			},
			"usage": map[string]any{"prompt_tokens": 2, "completion_tokens": 3, "total_tokens": 5},
		})
	}))
	defer llmSrv.Close()

	prov := env.client.AiProvider.Create().
		SetName("ScriptProv").
		SetModelType(aiprovider.ModelTypeCLOUD).
		SetAPIKey("sk-test").
		SetBaseURL(llmSrv.URL).
		SetModelName("gpt-4o-mini").
		SetIsDefault(true).
		SetIsEnabled(true).
		SaveX(env.ctx)

	reply, err := rt.ChatForScript(env.ctx, prov.ID, "system", "hi")
	require.NoError(t, err)
	assert.Equal(t, "script-ai-ok", reply)

	replyDefault, err := rt.ChatForScript(env.ctx, 0, "", "hi default")
	require.NoError(t, err)
	assert.Equal(t, "script-ai-ok", replyDefault)

	// Nil aiProviderRepo fails cleanly
	rtNoAI := &ScriptRuntime{}
	_, err = rtNoAI.ChatForScript(env.ctx, 0, "", "hi")
	assert.Error(t, err)

	// ScriptService CRUD + TestRun + ListHookPoints
	svc := NewScriptService(bCtx, scriptRepo, rt)
	_, err = svc.Create(env.ctx, nil)
	assert.Error(t, err)
	_, err = svc.Update(env.ctx, nil)
	assert.Error(t, err)
	_, err = svc.Delete(env.ctx, nil)
	assert.Error(t, err)
	_, err = svc.TestRun(env.ctx, nil)
	assert.Error(t, err)
	_, err = svc.TestRun(env.ctx, &scriptV1.TestRunScriptRequest{})
	assert.Error(t, err)

	// Draft validation errors
	assert.Error(t, svc.validateDraft(nil))
	assert.Error(t, svc.validateDraft(&scriptV1.Script{}))
	assert.Error(t, svc.validateDraft(&scriptV1.Script{Name: trans.Ptr("a")}))
	assert.Error(t, svc.validateDraft(&scriptV1.Script{
		Name:     trans.Ptr("a"),
		Source:   trans.Ptr("return true"),
		Language: scriptV1.Language(99).Enum(),
	}))

	// TestRun via draft
	trDraft, err := svc.TestRun(env.ctx, &scriptV1.TestRunScriptRequest{
		Target: &scriptV1.TestRunScriptRequest_Draft{
			Draft: &scriptV1.Script{
				Name:     trans.Ptr("draft1"),
				Source:   trans.Ptr("return true"),
				Language: scriptV1.Language_LUA.Enum(),
			},
		},
		Input: map[string]string{"num": "123", "raw": "not-json"},
	})
	require.NoError(t, err)
	assert.True(t, trDraft.GetSuccess())
	assert.Equal(t, "123", trDraft.GetContext()["num"])

	// Auth context for Create/Update
	authCtx := newAuthTestCtx(1, 0)
	require.NoError(t, func() error {
		_, err := svc.Create(authCtx, &scriptV1.CreateScriptRequest{
			Data: &scriptV1.Script{
				Name:      trans.Ptr("hook_demo"),
				Source:    trans.Ptr("return true"),
				Language:  scriptV1.Language_LUA.Enum(),
				HookPoint: trans.Ptr("user.after_create"),
				IsEnabled: trans.Ptr(true),
			},
		})
		return err
	}())

	// Duplicate name conflict
	_, err = svc.Create(authCtx, &scriptV1.CreateScriptRequest{
		Data: &scriptV1.Script{
			Name:     trans.Ptr("hook_demo"),
			Source:   trans.Ptr("return true"),
			Language: scriptV1.Language_LUA.Enum(),
		},
	})
	assert.Error(t, err)

	// List / Count / Get / ListHookPoints
	listResp, err := svc.List(env.ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	require.Len(t, listResp.GetItems(), 1)
	scriptID := listResp.GetItems()[0].GetId()

	cntResp, err := svc.Count(env.ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Equal(t, int64(1), cntResp.GetCount())

	got, err := svc.Get(env.ctx, &scriptV1.GetScriptRequest{QueryBy: &scriptV1.GetScriptRequest_Id{Id: scriptID}})
	require.NoError(t, err)
	assert.Equal(t, "hook_demo", got.GetName())

	hpResp, err := svc.ListHookPoints(env.ctx, &emptypb.Empty{})
	require.NoError(t, err)
	assert.NotEmpty(t, hpResp.GetLanguages())

	// TestRun via saved ID
	trID, err := svc.TestRun(env.ctx, &scriptV1.TestRunScriptRequest{
		Target: &scriptV1.TestRunScriptRequest_Id{Id: scriptID},
	})
	require.NoError(t, err)
	assert.True(t, trID.GetSuccess())

	// Invoke hooked entity hook
	assert.NoError(t, rt.InvokeEntityHook("user.after_create", map[string]any{"id": 1}))
	assert.NoError(t, rt.InvokeEntityHookVeto("user.after_create", map[string]any{"id": 1}))

	// Update
	_, err = svc.Update(authCtx, &scriptV1.UpdateScriptRequest{
		Id: scriptID,
		Data: &scriptV1.Script{
			Name:     trans.Ptr("hook_demo_v2"),
			Source:   trans.Ptr("return true"),
			Language: scriptV1.Language_LUA.Enum(),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name", "source", "language"}},
	})
	require.NoError(t, err)

	// Delete
	_, err = svc.Delete(authCtx, &scriptV1.DeleteScriptRequest{Ids: []int64{scriptID}})
	require.NoError(t, err)
}

func TestEntityHooks_MutationOpAndAttach(t *testing.T) {
	assert.Equal(t, "create", mutationOpName(ent.OpCreate))
	assert.Equal(t, "update", mutationOpName(ent.OpUpdate|ent.OpUpdateOne))
	assert.Equal(t, "delete", mutationOpName(ent.OpDelete))
	assert.Equal(t, "delete", mutationOpName(ent.OpDeleteOne))
	assert.NotEmpty(t, mutationOpName(ent.Op(0)))

	env := newTestEntEnv(t)
	afterCalled := make(chan string, 1)
	AttachEntityHooks(
		env.client,
		func(_ context.Context, hookPoint string, _ map[string]any) {
			afterCalled <- hookPoint
		},
		func(_ context.Context, hookPoint string, _ map[string]any) error {
			if hookPoint == "role.before_create" {
				return assert.AnError
			}
			return nil
		},
	)

	// Vetoed create
	_, err := env.client.Role.Create().SetName("Blocked").SetCode("blocked").SetTenantID(0).Save(env.ctx)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "role.before_create")

	// Allowed create triggers after hook asynchronously
	_, err = env.client.Tenant.Create().SetName("HookTenant").SetCode("hook_tenant").Save(env.ctx)
	require.NoError(t, err)
	select {
	case hp := <-afterCalled:
		assert.Equal(t, "tenant.after_create", hp)
	case <-time.After(2 * time.Second):
		t.Fatal("expected tenant.after_create hook to be called")
	}
}
