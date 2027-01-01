package service

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	tspb "google.golang.org/protobuf/types/known/timestamppb"

	aiV1 "go-wind-shop/api/gen/go/ai/service/v1"
	catalogV1 "go-wind-shop/api/gen/go/catalog/service/v1"
	commentV1 "go-wind-shop/api/gen/go/comment/service/v1"
	configV1 "go-wind-shop/api/gen/go/config/service/v1"
	permissionV1 "go-wind-shop/api/gen/go/permission/service/v1"
	"go-wind-shop/app/core/service/internal/data"
	"go-wind-shop/app/core/service/internal/data/ent"
	"go-wind-shop/app/core/service/internal/data/ent/aiprovider"
	"go-wind-shop/app/core/service/internal/data/ent/comment"
	"google.golang.org/protobuf/types/known/emptypb"
)

func TestBatch16_ValidationBranches_And_Guards(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()
	now := time.Now()
	past := now.Add(-time.Hour)

	// PromotionService.validatePromotion all branches
	promoSvc := NewPromotionService(bCtx, data.NewPromotionRepo(bCtx, env.entClient), env.entClient)
	assert.Error(t, promoSvc.validatePromotion(&catalogV1.Promotion{PromoType: trans.Ptr(catalogV1.Promotion_SPECIAL_PRICE)}))
	assert.Error(t, promoSvc.validatePromotion(&catalogV1.Promotion{PromoType: trans.Ptr(catalogV1.Promotion_SPECIAL_PRICE), ProductId: trans.Ptr(int64(1))}))
	assert.Error(t, promoSvc.validatePromotion(&catalogV1.Promotion{PromoType: trans.Ptr(catalogV1.Promotion_FULL_REDUCTION)}))
	assert.Error(t, promoSvc.validatePromotion(&catalogV1.Promotion{PromoType: trans.Ptr(catalogV1.Promotion_FULL_REDUCTION), ThresholdAmount: trans.Ptr(int64(100)), ReductionAmount: trans.Ptr(int64(200))}))
	assert.Error(t, promoSvc.validatePromotion(&catalogV1.Promotion{ValidFrom: tspb.New(now), ValidUntil: tspb.New(past)}))
	assert.NoError(t, promoSvc.validatePromotion(&catalogV1.Promotion{PromoType: trans.Ptr(catalogV1.Promotion_FULL_REDUCTION), ThresholdAmount: trans.Ptr(int64(200)), ReductionAmount: trans.Ptr(int64(50)), ValidFrom: tspb.New(past), ValidUntil: tspb.New(now)}))

	// SeckillActivityService.validateSeckill all branches
	skSvc := NewSeckillActivityService(bCtx, data.NewSeckillActivityRepo(bCtx, env.entClient), env.entClient)
	assert.Error(t, skSvc.validateSeckill(&catalogV1.SeckillActivity{}))
	assert.Error(t, skSvc.validateSeckill(&catalogV1.SeckillActivity{SkuId: trans.Ptr(int64(1))}))
	assert.Error(t, skSvc.validateSeckill(&catalogV1.SeckillActivity{SkuId: trans.Ptr(int64(1)), SeckillPrice: trans.Ptr(int64(100))}))
	assert.Error(t, skSvc.validateSeckill(&catalogV1.SeckillActivity{SkuId: trans.Ptr(int64(1)), SeckillPrice: trans.Ptr(int64(100)), TotalStock: trans.Ptr(int32(5)), ValidFrom: tspb.New(now), ValidUntil: tspb.New(past)}))

	// GrouponService.validate all branches
	grSvc := NewGrouponService(bCtx, data.NewGrouponActivityRepo(bCtx, env.entClient), env.entClient)
	assert.Error(t, grSvc.validate(&catalogV1.GrouponActivity{}))
	assert.Error(t, grSvc.validate(&catalogV1.GrouponActivity{SkuId: trans.Ptr(int64(1))}))
	assert.Error(t, grSvc.validate(&catalogV1.GrouponActivity{SkuId: trans.Ptr(int64(1)), GroupPrice: trans.Ptr(int64(100)), ValidFrom: tspb.New(now), ValidUntil: tspb.New(past)}))
	_, err := grSvc.Count(env.ctx, nil)
	_ = err
	_, err = skSvc.Count(env.ctx, nil)
	_ = err

	// comment_moderation enabled (fail-open when aiDeps is nil or no provider)
	cfgRepo := data.NewConfigRepo(bCtx, env.entClient, nil)
	require.NoError(t, cfgRepo.Create(env.ctx, &configV1.CreateConfigRequest{Data: &configV1.Config{
		Key: trans.Ptr(configKeyCommentAIModeration), Value: trans.Ptr("true"), ValueType: trans.Ptr(configV1.Config_BOOL),
	}}))
	cmtSvc := NewCommentService(bCtx, data.NewCommentRepo(bCtx, env.entClient), cfgRepo, &CommentAIModerationDeps{
		ProviderRepo: data.NewAiProviderRepo(bCtx, env.entClient),
	})
	require.NoError(t, cmtSvc.moderateCommentAI(env.ctx, "buy cheap stuff"))

	// RoleService.validateParentBinding
	roleRepo := newTestRoleRepo(bCtx, env)
	rSvc := NewRoleService(bCtx, roleRepo, data.NewTenantRepo(bCtx, env.entClient), data.NewUserRoleRepo(bCtx, env.entClient))
	assert.NoError(t, rSvc.validateParentBinding(env.ctx, 0, 0, 0, nil))
	assert.Error(t, rSvc.validateParentBinding(env.ctx, 1, 1, 0, nil))
	assert.Error(t, rSvc.validateParentBinding(env.ctx, 1, 99999, 0, nil))

	// PermissionService.ListPermissionResources
	permSvc := NewPermissionService(
		bCtx,
		newTestPermissionRepo(bCtx, env),
		data.NewPermissionGroupRepo(bCtx, env.entClient),
		data.NewMenuRepo(bCtx, env.entClient),
		data.NewApiRepo(bCtx, env.entClient),
		roleRepo,
	)
	_, err = permSvc.ListPermissionResources(env.ctx, &permissionV1.ListPermissionResourcesRequest{})
	_ = err

	// MemberTierService.Create with PointsMultiplier < 1
	mtSvc := NewMemberTierService(bCtx, data.NewMemberTierRepo(bCtx, env.entClient), env.entClient)
	_, err = mtSvc.Create(env.ctx, &catalogV1.CreateMemberTierRequest{Data: &catalogV1.MemberTier{
		Name: trans.Ptr("Silver"), Level: trans.Ptr(int32(0)), MinSpend: trans.Ptr(int64(0)),
		PointsMultiplier: trans.Ptr(int32(0)), Status: trans.Ptr(catalogV1.MemberTier_ACTIVE),
	}})
	require.NoError(t, err)

	// AiAgentService.publishAgentFrame with nil event / nil redis
	agSvc := &AiAgentService{}
	agSvc.publishAgentFrame(env.ctx, 1, nil)
}

func TestBatch16_FakeOpenAI_CommentModeration_And_Summary(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()

	var replyContent string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id":    "chatcmpl-test",
			"model": "gpt-test",
			"choices": []map[string]any{
				{"index": 0, "message": map[string]any{"role": "assistant", "content": replyContent}, "finish_reason": "stop"},
			},
			"usage": map[string]any{"prompt_tokens": 10, "completion_tokens": 5, "total_tokens": 15},
		})
	}))
	defer srv.Close()

	u, err := url.Parse(srv.URL)
	require.NoError(t, err)
	port, err := strconv.Atoi(u.Port())
	require.NoError(t, err)

	_, err = env.client.AiProvider.Create().
		SetName("fake-local").
		SetModelType(aiprovider.ModelTypeLOCAL).
		SetLocalHost(u.Hostname()).
		SetLocalPort(port).
		SetModelName("gpt-test").
		SetIsEnabled(true).
		SetIsDefault(true).
		Save(env.ctx)
	require.NoError(t, err)

	cfgRepo := data.NewConfigRepo(bCtx, env.entClient, nil)
	require.NoError(t, cfgRepo.Create(env.ctx, &configV1.CreateConfigRequest{Data: &configV1.Config{
		Key: trans.Ptr(configKeyCommentAIModeration), Value: trans.Ptr("true"), ValueType: trans.Ptr(configV1.Config_BOOL),
	}}))

	cmtRepo := data.NewCommentRepo(bCtx, env.entClient)
	cmtSvc := NewCommentService(bCtx, cmtRepo, cfgRepo, &CommentAIModerationDeps{
		ProviderRepo: data.NewAiProviderRepo(bCtx, env.entClient),
		UsageLogRepo: data.NewAiUsageLogRepo(bCtx, env.entClient),
	})

	// Moderation: not spam -> allowed
	replyContent = `{"spam":false,"reason":"ok"}`
	require.NoError(t, cmtSvc.moderateCommentAI(env.ctx, "great quality"))

	// Moderation: spam -> rejected
	replyContent = `{"spam":true,"reason":"seo spam"}`
	assert.Error(t, cmtSvc.moderateCommentAI(env.ctx, "visit scam.example"))

	// Review summary: seed enough approved comments, generate + cache hit
	const prodID int64 = 88881
	for i := 0; i < 6; i++ {
		_, err = env.client.Comment.Create().
			SetContentType(comment.ContentTypeCommentContentTypeProduct).
			SetObjectID(prodID).
			SetContent("Great battery life and fast shipping!").
			SetRating(5).
			SetStatus(comment.Status("STATUS_APPROVED")).
			Save(env.ctx)
		require.NoError(t, err)
	}
	replyContent = "Users praise the battery life and fast shipping."
	sum1, err := cmtSvc.GetProductReviewSummary(env.ctx, &commentV1.GetProductReviewSummaryRequest{ProductId: prodID})
	require.NoError(t, err)
	assert.True(t, sum1.GetAvailable())
	assert.Contains(t, sum1.GetSummary(), "battery life")

	// Second call hits in-memory cache
	sum2, err := cmtSvc.GetProductReviewSummary(env.ctx, &commentV1.GetProductReviewSummaryRequest{ProductId: prodID})
	require.NoError(t, err)
	assert.Equal(t, sum1.GetSummary(), sum2.GetSummary())

	// Exercise AiUsageLogService.GetUsageSummary breakdown loop with real usage rows
	usageSvc := NewAiUsageLogService(bCtx, data.NewAiUsageLogRepo(bCtx, env.entClient), data.NewAiProviderRepo(bCtx, env.entClient))
	uSum, err := usageSvc.GetUsageSummary(env.ctx, &emptypb.Empty{})
	require.NoError(t, err)
	assert.Greater(t, uSum.GetMonthTokens(), uint32(0))
	assert.NotEmpty(t, uSum.GetBreakdown())
	assert.Equal(t, "fake-local", uSum.GetBreakdown()[0].GetProviderName())

	// Exercise AiChatService.productContextSummary (zero + nonexistent + real product + translation)
	chatSvc := &AiChatService{entClient: env.entClient}
	assert.Empty(t, chatSvc.productContextSummary(env.ctx, 0))
	assert.Empty(t, chatSvc.productContextSummary(env.ctx, 99999))
	prodEnt, err := env.client.Product.Create().Save(env.ctx)
	require.NoError(t, err)
	_, err = env.client.ProductTranslation.Create().SetProductID(prodEnt.ID).SetLanguageCode("zh-CN").SetName("测试商品").Save(env.ctx)
	require.NoError(t, err)
	_ = chatSvc.productContextSummary(env.ctx, prodEnt.ID)
	skuEnt, err := env.client.Sku.Create().SetProductID(prodEnt.ID).SetSkuCode("CHAT-SKU-1").SetStockQty(10).Save(env.ctx)
	require.NoError(t, err)
	_, err = env.client.SkuPrice.Create().SetSkuID(skuEnt.ID).SetCurrency("CNY").SetAmount("1999").Save(env.ctx)
	require.NoError(t, err)
	_ = chatSvc.productContextSummary(env.ctx, prodEnt.ID)

	// Exercise AiUsageLogService.List
	_, err = usageSvc.List(env.ctx, nil)
	_ = err
	// Exercise AiContentService.operatorIds
	aiCSvc := &AiContentService{}
	uid, tid := aiCSvc.operatorIds(newUserCtx(12, 3))
	assert.Equal(t, int64(12), uid)
	assert.Equal(t, int64(3), tid)
	// Exercise CommentService.Create hitting spam moderation gate
	replyContent = `{"spam":true,"reason":"ad"}`
	_, err = cmtSvc.Create(env.ctx, &commentV1.CreateCommentRequest{Data: &commentV1.Comment{
		ObjectId: trans.Ptr(prodID), Content: trans.Ptr("spam ad"), Rating: trans.Ptr(uint32(1)),
	}})
	assert.Error(t, err)
	// Exercise MonitorAlertService.localeOf
	assert.NotEmpty(t, localeOf(nil))
	assert.NotEmpty(t, localeOf(&ent.User{}))

	// Exercise AiAgentService.publishAgentFrame with miniredis
	_, rdb := newTestMiniRedis(t)
	agSvc := &AiAgentService{rdb: rdb, log: NewCommentService(bCtx, cmtRepo, cfgRepo, nil).log}
	agSvc.publishAgentFrame(env.ctx, 1, &aiV1.AgentRunEvent{})
	// Exercise AiContentService.operatorIds nil ctx
	uid0, tid0 := aiCSvc.operatorIds(env.ctx)
	assert.Equal(t, int64(0), uid0)
	assert.Equal(t, int64(0), tid0)
	// Exercise OrderService.scheduleOrderTimeout with nil scheduler
	orderSvc := newTestOrderService(env)
	orderSvc.scheduleOrderTimeout(1)
}
