package service

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/sashabaranov/go-openai"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	aiV1 "go-wind-shop/api/gen/go/ai/service/v1"
	permissionV1 "go-wind-shop/api/gen/go/permission/service/v1"
	"go-wind-shop/app/core/service/internal/data"
	"go-wind-shop/app/core/service/internal/data/ent/aiprovider"
	"go-wind-shop/app/core/service/internal/data/ent/aimessage"
)

func newMockOpenAIServer(t *testing.T, reply string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/embeddings" || r.URL.Path == "/v1/embeddings" {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"object": "list",
				"data": []map[string]any{
					{"object": "embedding", "index": 0, "embedding": []float32{0.1, 0.2, 0.3}},
				},
				"model": "text-embedding-3-small",
				"usage": map[string]any{"prompt_tokens": 2, "total_tokens": 2},
			})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id":      "chatcmpl-mock",
			"object":  "chat.completion",
			"created": time.Now().Unix(),
			"model":   "gpt-4o-mini",
			"choices": []map[string]any{
				{"index": 0, "message": map[string]any{"role": "assistant", "content": reply}, "finish_reason": "stop"},
			},
			"usage": map[string]any{"prompt_tokens": 4, "completion_tokens": 6, "total_tokens": 10},
		})
	}))
}

func seedCloudProvider(t *testing.T, env *testEntEnv, baseURL string) int64 {
	t.Helper()
	p := env.client.AiProvider.Create().
		SetName("MockCloud").
		SetModelType(aiprovider.ModelTypeCLOUD).
		SetAPIKey("sk-mock").
		SetBaseURL(baseURL).
		SetModelName("gpt-4o-mini").
		SetIsDefault(true).
		SetIsEnabled(true).
		SaveX(env.ctx)
	return p.ID
}

func TestAiContentService_GenerateAndHelpers(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()
	srv := newMockOpenAIServer(t, "generated content")
	defer srv.Close()
	seedCloudProvider(t, env, srv.URL)

	svc := NewAiContentService(
		bCtx,
		data.NewAiProviderRepo(bCtx, env.entClient),
		data.NewAiUsageLogRepo(bCtx, env.entClient),
		data.NewAiKnowledgeRepo(bCtx, env.entClient),
		env.entClient,
		data.NewMenuRepo(bCtx, env.entClient),
		newTestRoleRepo(bCtx, env),
		newTestUserRepo(bCtx, env),
	)

	// Empty topic rejected
	_, err := svc.GenerateContent(env.ctx, &aiV1.GenerateContentRequest{Topic: "   "})
	assert.Error(t, err)

	resp, err := svc.GenerateContent(env.ctx, &aiV1.GenerateContentRequest{
		Scene:     aiV1.ContentScene_DESCRIPTION,
		Topic:     "wireless mouse",
		Lang:      trans.Ptr("en-US"),
		Context:   trans.Ptr("concise"),
		MaxLength: trans.Ptr(uint32(80)),
	})
	require.NoError(t, err)
	assert.Equal(t, "generated content", resp.GetContent())
	assert.Equal(t, uint32(10), resp.GetTotalTokens())

	// Helpers
	assert.Equal(t, "English", langName("en-US"))
	assert.Equal(t, "中文", langName("zh-CN"))
	assert.Equal(t, "def", ptrStrOr(nil, "def"))
	assert.Equal(t, 5, ptrIntOr(nil, 5))
	assert.Equal(t, int32(aiV1.AiProvider_MODEL_TYPE_UNSPECIFIED), modelTypeToProtoInt(nil))
	lt := aiprovider.ModelTypeLOCAL
	assert.Equal(t, int32(aiV1.AiProvider_LOCAL), modelTypeToProtoInt(&lt))
	ct := aiprovider.ModelTypeCLOUD
	assert.Equal(t, int32(aiV1.AiProvider_CLOUD), modelTypeToProtoInt(&ct))
	assert.True(t, paginationV1PagingNoLimit().GetNoPaging())

	// collectMenuIndexDocs
	docs := collectMenuIndexDocs([]*permissionV1.Menu{
		{Id: trans.Ptr(int64(0)), Path: trans.Ptr("/skip")},
		{Id: trans.Ptr(int64(1)), Path: trans.Ptr("/a"), Name: trans.Ptr("MenuA")},
		{Id: trans.Ptr(int64(2)), Path: trans.Ptr("/b"), Meta: &permissionV1.MenuMeta{Title: trans.Ptr("TitleB")}},
		{Id: trans.Ptr(int64(3)), Path: trans.Ptr("/c")},
	})
	assert.Len(t, docs, 2)

	// placeEmbeddingBatch
	vecs := make([]string, 2)
	require.NoError(t, placeEmbeddingBatch(0, []openai.Embedding{{Index: 0, Embedding: []float32{1, 2}}}, vecs))
	assert.Equal(t, "[1,2]", vecs[0])
	assert.Error(t, placeEmbeddingBatch(0, []openai.Embedding{{Index: 5, Embedding: []float32{1}}}, vecs))

	// visibleMenuIDs for platform user (tenant 0)
	ids, err := svc.visibleMenuIDs(env.ctx, 1, 0)
	require.NoError(t, err)
	assert.Nil(t, ids)
	_, _ = svc.operatorIds(newUserCtx(7, 2))
}

func TestAiKnowledgeService_CRUDAndHelpers(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()
	srv := newMockOpenAIServer(t, "ok")
	defer srv.Close()
	provID := seedCloudProvider(t, env, srv.URL)

	provRepo := data.NewAiProviderRepo(bCtx, env.entClient)
	usageRepo := data.NewAiUsageLogRepo(bCtx, env.entClient)
	kbRepo := data.NewAiKnowledgeRepo(bCtx, env.entClient)
	svc := NewAiKnowledgeService(bCtx, kbRepo, provRepo, usageRepo, nil)

	// Validation guards
	_, err := svc.Create(env.ctx, &aiV1.CreateAiKnowledgeBaseRequest{})
	assert.Error(t, err)
	_, err = svc.Create(env.ctx, &aiV1.CreateAiKnowledgeBaseRequest{Data: &aiV1.AiKnowledgeBase{Name: trans.Ptr("kb")}})
	assert.Error(t, err)
	_, err = svc.Update(env.ctx, &aiV1.UpdateAiKnowledgeBaseRequest{})
	assert.Error(t, err)
	_, err = svc.UploadDoc(env.ctx, &aiV1.UploadAiDocRequest{})
	assert.Error(t, err)
	_, err = svc.UploadDocFile(env.ctx, &aiV1.UploadAiDocFileRequest{})
	assert.Error(t, err)
	_, err = svc.ListDocs(env.ctx, &aiV1.ListAiDocsRequest{})
	assert.Error(t, err)
	_, err = svc.Search(env.ctx, &aiV1.SearchAiKnowledgeRequest{})
	assert.Error(t, err)
	_, err = svc.ReindexDocs(env.ctx, &aiV1.ReindexDocsRequest{})
	assert.Error(t, err)

	// Create KB
	_, err = svc.Create(env.ctx, &aiV1.CreateAiKnowledgeBaseRequest{
		Data: &aiV1.AiKnowledgeBase{
			Name:           trans.Ptr("FAQ"),
			ProviderId:     trans.Ptr(provID),
			EmbeddingModel: trans.Ptr("text-embedding-3-small"),
		},
	})
	require.NoError(t, err)

	listResp, err := svc.List(env.ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	require.Len(t, listResp.GetItems(), 1)
	kbID := listResp.GetItems()[0].GetId()

	got, err := svc.Get(env.ctx, &aiV1.GetAiKnowledgeBaseRequest{QueryBy: &aiV1.GetAiKnowledgeBaseRequest_Id{Id: kbID}})
	require.NoError(t, err)
	assert.Equal(t, "FAQ", got.GetName())

	_, err = svc.Update(env.ctx, &aiV1.UpdateAiKnowledgeBaseRequest{
		Id:         kbID,
		Data:       &aiV1.AiKnowledgeBase{Name: trans.Ptr("FAQ v2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)

	// ListDocs (empty)
	docsResp, err := svc.ListDocs(env.ctx, &aiV1.ListAiDocsRequest{BaseId: kbID})
	require.NoError(t, err)
	assert.Empty(t, docsResp.GetItems())

	// UploadDocFile with invalid base64 / unsupported ext fails cleanly
	_, err = svc.UploadDocFile(env.ctx, &aiV1.UploadAiDocFileRequest{
		BaseId:        kbID,
		FileName:      "test.xyz",
		ContentBase64: []byte("hello"),
	})
	assert.Error(t, err)

	// embedTextsForBase via mock OpenAI server
	baseEnt, err := kbRepo.GetEntityByID(env.ctx, kbID)
	require.NoError(t, err)
	lits, err := embedTextsForBase(env.ctx, provRepo, usageRepo, svc.log, 1, 0, baseEnt, []string{"hello"})
	require.NoError(t, err)
	assert.Equal(t, []string{"[0.1,0.2,0.3]"}, lits)

	// Helpers
	assert.Equal(t, "[0.1,0.5]", vectorToLiteral([]float32{0.1, 0.5}))
	assert.Nil(t, splitIntoChunks("", 10, 2))
	assert.Len(t, splitIntoChunks("abcdefghij", 4, 1), 3)
	assert.Equal(t, int64(0), derefUint32(nil))

	_, err = svc.Delete(env.ctx, &aiV1.DeleteAiKnowledgeBaseRequest{QueryBy: &aiV1.DeleteAiKnowledgeBaseRequest_Id{Id: kbID}})
	require.NoError(t, err)
}

func TestAiChatService_GenerateAndHelpers(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()
	srv := newMockOpenAIServer(t, "chat reply")
	defer srv.Close()
	provID := seedCloudProvider(t, env, srv.URL)

	provRepo := data.NewAiProviderRepo(bCtx, env.entClient)
	convRepo := data.NewAiConversationRepo(bCtx, env.entClient)
	msgRepo := data.NewAiMessageRepo(bCtx, env.entClient)
	usageRepo := data.NewAiUsageLogRepo(bCtx, env.entClient)
	kbRepo := data.NewAiKnowledgeRepo(bCtx, env.entClient)
	cfgRepo := data.NewConfigRepo(bCtx, env.entClient, nil)

	svc := NewAiChatService(bCtx, convRepo, msgRepo, provRepo, usageRepo, kbRepo, cfgRepo, env.entClient)

	// Empty prompt rejected
	_, err := svc.Generate(env.ctx, &aiV1.GenerateRequest{})
	assert.Error(t, err)

	// Generate success
	gen, err := svc.Generate(env.ctx, &aiV1.GenerateRequest{
		System:    trans.Ptr("be brief"),
		Prompt:    trans.Ptr("hi"),
		MaxTokens: trans.Ptr(uint32(50)),
	})
	require.NoError(t, err)
	assert.Equal(t, "chat reply", gen.GetText())
	assert.Equal(t, uint32(10), gen.GetTotalTokens())

	// resolveProvider
	prov, err := svc.resolveProvider(env.ctx, provID)
	require.NoError(t, err)
	assert.Equal(t, provID, prov.ID)

	// resolveConversation (new + reuse + wrong user)
	conv, err := svc.resolveConversation(env.ctx, 5, 0, 0, prov, "first question here")
	require.NoError(t, err)
	reused, err := svc.resolveConversation(env.ctx, 5, 0, conv.ID, prov, "follow up")
	require.NoError(t, err)
	assert.Equal(t, conv.ID, reused.ID)
	_, err = svc.resolveConversation(env.ctx, 99, 0, conv.ID, prov, "steal")
	assert.Error(t, err)

	// enforceDailyTokenLimit (default no block)
	assert.NoError(t, svc.enforceDailyTokenLimit(env.ctx, 5))

	// Helpers
	assert.Equal(t, openai.ChatMessageRoleUser, aiRoleToOpenAI(aimessage.RoleUSER))
	assert.Equal(t, openai.ChatMessageRoleAssistant, aiRoleToOpenAI(aimessage.RoleASSISTANT))
	assert.Equal(t, openai.ChatMessageRoleSystem, aiRoleToOpenAI(aimessage.RoleSYSTEM))
	assert.Equal(t, openai.ChatMessageRoleUser, aiRoleToOpenAI(aimessage.Role("UNKNOWN")))
	assert.Equal(t, "你好", truncateRunes("你好世界", 2))
	assert.Equal(t, "", ptrStr(nil))
	assert.Equal(t, "", svc.productContextSummary(env.ctx, 999))
}

func TestAiQueryService_AskAndHelpers(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()

	callCount := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		content := "SELECT COUNT(*) AS cnt FROM mall_orders LIMIT 10"
		if callCount == 2 {
			content = "There are 0 orders."
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id":      "chatcmpl-q",
			"object":  "chat.completion",
			"created": time.Now().Unix(),
			"model":   "gpt-4o-mini",
			"choices": []map[string]any{
				{"index": 0, "message": map[string]any{"role": "assistant", "content": content}, "finish_reason": "stop"},
			},
			"usage": map[string]any{"prompt_tokens": 5, "completion_tokens": 5, "total_tokens": 10},
		})
	}))
	defer srv.Close()
	seedCloudProvider(t, env, srv.URL)

	svc := NewAiQueryService(
		bCtx,
		data.NewAiProviderRepo(bCtx, env.entClient),
		data.NewAiUsageLogRepo(bCtx, env.entClient),
		env.entClient,
		nil,
		nil,
	)

	// Empty question rejected
	_, err := svc.Ask(env.ctx, &aiV1.AskAiQueryRequest{Question: "   "})
	assert.Error(t, err)

	// Ask full flow (SQLite read-only tx executes SELECT COUNT(*) FROM mall_orders)
	resp, err := svc.Ask(env.ctx, &aiV1.AskAiQueryRequest{
		Question:   "how many orders?",
		WithAnswer: trans.Ptr(true),
		Lang:       trans.Ptr("en-US"),
	})
	require.NoError(t, err)
	assert.Contains(t, resp.GetSql(), "mall_orders")
	assert.Equal(t, uint32(1), resp.GetRowCount())
	assert.Equal(t, "There are 0 orders.", resp.GetAnswer())

	// RunScheduledQuery
	callCount = 0
	text, err := svc.RunScheduledQuery(env.ctx, "order count", "zh-CN")
	require.NoError(t, err)
	assert.Contains(t, text, "mall_orders")

	// Helpers
	assert.Equal(t, "SELECT id FROM mall_orders", extractSQL("```sql\nSELECT id FROM mall_orders; -- comment\n```"))
	assert.Equal(t, "", extractSQL("no query here"))
	assert.Equal(t, "", stringifyCellValue(nil))
	assert.Equal(t, "abc", stringifyCellValue([]byte("abc")))
	assert.NotEmpty(t, stringifyCellValue(time.Now()))
	assert.Equal(t, "42", stringifyCellValue(42))

	fixed, ok := correctTableName("order", map[string]string{"mall_orders": ""})
	assert.False(t, ok)
	assert.Equal(t, "", fixed)
	fixed, ok = correctTableName("users", map[string]string{"sys_users": ""})
	assert.True(t, ok)
	assert.Equal(t, "sys_users", fixed)

	// validateTenantSQLFilter
	assert.NoError(t, validateTenantSQLFilter("SELECT * FROM mall_orders WHERE tenant_id = 3", 3))
	assert.Error(t, validateTenantSQLFilter("SELECT * FROM mall_orders", 3))
	assert.Error(t, validateTenantSQLFilter("SELECT * FROM mall_orders WHERE tenant_id = 4", 3))
	assert.Error(t, validateTenantSQLFilter("SELECT * FROM mall_orders WHERE tenant_id != 3", 3))
	assert.Error(t, validateTenantSQLFilter("SELECT * FROM mall_orders WHERE tenant_id = 3 OR 1=1", 3))

	_ = context.Background()
}
