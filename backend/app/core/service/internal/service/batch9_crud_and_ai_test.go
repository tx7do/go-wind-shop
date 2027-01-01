package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
	tspb "google.golang.org/protobuf/types/known/timestamppb"

	aiV1 "go-wind-shop/api/gen/go/ai/service/v1"
	authenticationV1 "go-wind-shop/api/gen/go/authentication/service/v1"
	catalogV1 "go-wind-shop/api/gen/go/catalog/service/v1"
	commentV1 "go-wind-shop/api/gen/go/comment/service/v1"
	configV1 "go-wind-shop/api/gen/go/config/service/v1"
	dictV1 "go-wind-shop/api/gen/go/dict/service/v1"
	identityV1 "go-wind-shop/api/gen/go/identity/service/v1"
	orderV1 "go-wind-shop/api/gen/go/order/service/v1"
	paymentV1 "go-wind-shop/api/gen/go/payment/service/v1"
	storageV1 "go-wind-shop/api/gen/go/storage/service/v1"
	"go-wind-shop/app/core/service/internal/data"
	"go-wind-shop/app/core/service/internal/data/ent/aimessage"
	"go-wind-shop/app/core/service/internal/data/ent/loginpolicy"
)

func TestBatch9_MemberTier_Points_Plans(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()
	noPage := &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)}
	authCtx := newAuthTestCtx(1, 0)

	// MemberTierService
	mtSvc := NewMemberTierService(bCtx, data.NewMemberTierRepo(bCtx, env.entClient), env.entClient)
	_, err := mtSvc.Create(env.ctx, nil)
	assert.Error(t, err)
	_, err = mtSvc.Create(env.ctx, &catalogV1.CreateMemberTierRequest{Data: &catalogV1.MemberTier{}})
	assert.Error(t, err)
	_, err = mtSvc.Create(env.ctx, &catalogV1.CreateMemberTierRequest{Data: &catalogV1.MemberTier{Name: trans.Ptr("Gold"), MinSpend: trans.Ptr(int64(-1))}})
	assert.Error(t, err)
	_, err = mtSvc.Create(env.ctx, &catalogV1.CreateMemberTierRequest{Data: &catalogV1.MemberTier{
		Name: trans.Ptr("Gold"), Level: trans.Ptr(int32(1)), MinSpend: trans.Ptr(int64(1000)),
		Status: trans.Ptr(catalogV1.MemberTier_ACTIVE),
	}})
	require.NoError(t, err)
	mtList, err := mtSvc.List(env.ctx, noPage)
	require.NoError(t, err)
	require.Len(t, mtList.GetItems(), 1)
	mtID := mtList.GetItems()[0].GetId()
	mtCnt, err := mtSvc.Count(env.ctx, noPage)
	require.NoError(t, err)
	assert.Equal(t, int64(1), mtCnt.GetCount())
	_, err = mtSvc.Get(env.ctx, &catalogV1.GetMemberTierRequest{Id: mtID})
	require.NoError(t, err)
	activeTiers, err := mtSvc.ListActiveMemberTiers(env.ctx, &catalogV1.ListActiveMemberTiersRequest{})
	require.NoError(t, err)
	assert.Len(t, activeTiers.GetItems(), 1)
	_, err = mtSvc.Update(env.ctx, nil)
	assert.Error(t, err)
	_, err = mtSvc.Update(env.ctx, &catalogV1.UpdateMemberTierRequest{Id: mtID, Data: &catalogV1.MemberTier{Name: trans.Ptr("Platinum")}})
	require.NoError(t, err)
	_, err = mtSvc.Delete(env.ctx, &catalogV1.DeleteMemberTierRequest{Id: mtID})
	require.NoError(t, err)

	// PointsLedgerService
	plSvc := NewPointsLedgerService(bCtx, data.NewPointsLedgerRepo(bCtx, env.entClient), env.entClient, data.NewCouponTemplateRepo(bCtx, env.entClient), nil)
	plSvc.RegisterMemberTierService(mtSvc)
	_, err = plSvc.CheckIn(env.ctx, &catalogV1.CheckInRequest{UserId: 10})
	require.NoError(t, err)
	plList, err := plSvc.List(env.ctx, noPage)
	require.NoError(t, err)
	require.Len(t, plList.GetItems(), 1)
	plCnt, err := plSvc.Count(env.ctx, noPage)
	require.NoError(t, err)
	assert.Equal(t, int64(1), plCnt.GetCount())
	_, err = plSvc.Get(env.ctx, &catalogV1.GetPointsLedgerRequest{Id: plList.GetItems()[0].GetId()})
	require.NoError(t, err)

	// PlanService
	planSvc := NewPlanService(bCtx, data.NewPlanRepo(bCtx, env.entClient))
	_, err = planSvc.Create(env.ctx, nil)
	assert.Error(t, err)
	_, err = planSvc.Create(env.ctx, &identityV1.CreatePlanRequest{Data: &identityV1.Plan{Name: trans.Ptr("Pro")}})
	assert.Error(t, err)
	_, err = planSvc.Create(authCtx, &identityV1.CreatePlanRequest{Data: &identityV1.Plan{Name: trans.Ptr("Pro")}})
	require.NoError(t, err)
	pList, err := planSvc.List(env.ctx, noPage)
	require.NoError(t, err)
	require.Len(t, pList.GetItems(), 1)
	pID := pList.GetItems()[0].GetId()
	_, err = planSvc.Get(env.ctx, &identityV1.GetPlanRequest{QueryBy: &identityV1.GetPlanRequest_Id{Id: pID}})
	require.NoError(t, err)
	_, err = planSvc.Update(env.ctx, nil)
	assert.Error(t, err)
	_, err = planSvc.Update(env.ctx, &identityV1.UpdatePlanRequest{Id: pID, Data: &identityV1.Plan{Name: trans.Ptr("Pro2")}})
	assert.Error(t, err)
	_, err = planSvc.Update(authCtx, &identityV1.UpdatePlanRequest{Id: pID, Data: &identityV1.Plan{Name: trans.Ptr("Pro2")}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}}})
	require.NoError(t, err)

	// PlanModuleService
	pmSvc := NewPlanModuleService(bCtx, data.NewPlanModuleRepo(bCtx, env.entClient))
	_, err = pmSvc.Create(env.ctx, nil)
	assert.Error(t, err)
	_, err = pmSvc.Create(env.ctx, &identityV1.CreatePlanModuleRequest{Data: &identityV1.PlanModule{PlanId: trans.Ptr(pID)}})
	assert.Error(t, err)
	_, err = pmSvc.Create(authCtx, &identityV1.CreatePlanModuleRequest{Data: &identityV1.PlanModule{PlanId: trans.Ptr(pID)}})
	require.NoError(t, err)
	pmList, err := pmSvc.List(env.ctx, noPage)
	require.NoError(t, err)
	require.Len(t, pmList.GetItems(), 1)
	pmID := pmList.GetItems()[0].GetId()
	_, err = pmSvc.Get(env.ctx, &identityV1.GetPlanModuleRequest{QueryBy: &identityV1.GetPlanModuleRequest_Id{Id: pmID}})
	require.NoError(t, err)
	_, err = pmSvc.Update(env.ctx, nil)
	assert.Error(t, err)
	_, err = pmSvc.Update(env.ctx, &identityV1.UpdatePlanModuleRequest{Id: pmID, Data: &identityV1.PlanModule{PlanId: trans.Ptr(pID)}})
	assert.Error(t, err)
	_, err = pmSvc.Update(authCtx, &identityV1.UpdatePlanModuleRequest{Id: pmID, Data: &identityV1.PlanModule{PlanId: trans.Ptr(pID)}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"plan_id"}}})
	require.NoError(t, err)
	_, err = pmSvc.Delete(env.ctx, &identityV1.DeletePlanModuleRequest{QueryBy: &identityV1.DeletePlanModuleRequest_Id{Id: pmID}})
	require.NoError(t, err)

	// PlanQuotaService
	pqSvc := NewPlanQuotaService(bCtx, data.NewPlanQuotaRepo(bCtx, env.entClient))
	_, err = pqSvc.Create(env.ctx, nil)
	assert.Error(t, err)
	_, err = pqSvc.Create(env.ctx, &identityV1.CreatePlanQuotaRequest{Data: &identityV1.PlanQuota{PlanId: trans.Ptr(pID)}})
	assert.Error(t, err)
	_, err = pqSvc.Create(authCtx, &identityV1.CreatePlanQuotaRequest{Data: &identityV1.PlanQuota{PlanId: trans.Ptr(pID), QuotaValue: trans.Ptr(uint64(100))}})
	require.NoError(t, err)
	pqList, err := pqSvc.List(env.ctx, noPage)
	require.NoError(t, err)
	require.Len(t, pqList.GetItems(), 1)
	pqID := pqList.GetItems()[0].GetId()
	_, err = pqSvc.Get(env.ctx, &identityV1.GetPlanQuotaRequest{QueryBy: &identityV1.GetPlanQuotaRequest_Id{Id: pqID}})
	require.NoError(t, err)
	_, err = pqSvc.Update(env.ctx, nil)
	assert.Error(t, err)
	_, err = pqSvc.Update(env.ctx, &identityV1.UpdatePlanQuotaRequest{Id: pqID, Data: &identityV1.PlanQuota{QuotaValue: trans.Ptr(uint64(200))}})
	assert.Error(t, err)
	_, err = pqSvc.Update(authCtx, &identityV1.UpdatePlanQuotaRequest{Id: pqID, Data: &identityV1.PlanQuota{QuotaValue: trans.Ptr(uint64(200))}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"quota_value"}}})
	require.NoError(t, err)
	_, err = pqSvc.Delete(env.ctx, &identityV1.DeletePlanQuotaRequest{QueryBy: &identityV1.DeletePlanQuotaRequest_Id{Id: pqID}})
	require.NoError(t, err)

	_, err = planSvc.Delete(env.ctx, &identityV1.DeletePlanRequest{QueryBy: &identityV1.DeletePlanRequest_Id{Id: pID}})
	require.NoError(t, err)
}

func TestBatch9_Comment_Config_Language_LoginPolicy_OrderItem(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()
	noPage := &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)}
	userCtx := newUserCtx(42, 0)

	// CommentService
	cfgRepo := data.NewConfigRepo(bCtx, env.entClient, nil)
	cmtSvc := NewCommentService(bCtx, data.NewCommentRepo(bCtx, env.entClient), cfgRepo, nil)
	_, err := cmtSvc.Create(env.ctx, nil)
	assert.Error(t, err)
	_, err = cmtSvc.Create(env.ctx, &commentV1.CreateCommentRequest{Data: &commentV1.Comment{
		ObjectId: trans.Ptr(int64(101)), Content: trans.Ptr("great product"), Rating: trans.Ptr(uint32(5)),
	}})
	require.NoError(t, err)
	cmtList, err := cmtSvc.List(env.ctx, noPage)
	require.NoError(t, err)
	require.Len(t, cmtList.GetItems(), 1)
	cmtID := cmtList.GetItems()[0].GetId()
	cmtCnt, err := cmtSvc.Count(env.ctx, noPage)
	require.NoError(t, err)
	assert.Equal(t, int64(1), cmtCnt.GetCount())
	_, err = cmtSvc.Get(env.ctx, &commentV1.GetCommentRequest{QueryBy: &commentV1.GetCommentRequest_Id{Id: cmtID}})
	require.NoError(t, err)
	_, err = cmtSvc.GetProductRating(env.ctx, &commentV1.GetProductRatingRequest{ProductId: 101})
	require.NoError(t, err)
	_, err = cmtSvc.Update(env.ctx, nil)
	assert.Error(t, err)
	_, err = cmtSvc.Update(env.ctx, &commentV1.UpdateCommentRequest{Id: cmtID, Data: &commentV1.Comment{Content: trans.Ptr("updated")}})
	require.NoError(t, err)
	_, err = cmtSvc.Delete(env.ctx, &commentV1.DeleteCommentRequest{QueryBy: &commentV1.DeleteCommentRequest_Id{Id: cmtID}})
	require.NoError(t, err)

	// ConfigService
	cfgSvc := NewConfigService(bCtx, cfgRepo)
	_, err = cfgSvc.Create(userCtx, nil)
	assert.Error(t, err)
	_, err = cfgSvc.Create(userCtx, &configV1.CreateConfigRequest{Data: &configV1.Config{Key: trans.Ptr(" ")}})
	assert.Error(t, err)
	_, err = cfgSvc.Create(userCtx, &configV1.CreateConfigRequest{Data: &configV1.Config{Key: trans.Ptr("custom.k"), Value: trans.Ptr("v1")}})
	require.NoError(t, err)
	cfgList, err := cfgSvc.List(env.ctx, noPage)
	require.NoError(t, err)
	var customID int64
	for _, it := range cfgList.GetItems() {
		if it.GetKey() == "custom.k" {
			customID = it.GetId()
		}
	}
	require.NotZero(t, customID)
	_, err = cfgSvc.Get(env.ctx, &configV1.GetConfigRequest{QueryBy: &configV1.GetConfigRequest_Id{Id: customID}})
	require.NoError(t, err)
	_, err = cfgSvc.Update(userCtx, nil)
	assert.Error(t, err)
	_, err = cfgSvc.Update(userCtx, &configV1.UpdateConfigRequest{Id: customID, Data: &configV1.Config{Value: trans.Ptr("v2")}})
	require.NoError(t, err)
	_, err = cfgSvc.Delete(userCtx, &configV1.DeleteConfigRequest{})
	assert.Error(t, err)
	_, err = cfgSvc.Delete(userCtx, &configV1.DeleteConfigRequest{QueryBy: &configV1.DeleteConfigRequest_Id{Id: customID}})
	require.NoError(t, err)

	// LanguageService
	langSvc := NewLanguageService(bCtx, data.NewLanguageRepo(bCtx, env.entClient))
	_, err = langSvc.Create(env.ctx, &dictV1.CreateLanguageRequest{})
	assert.Error(t, err)
	_, err = langSvc.Create(env.ctx, &dictV1.CreateLanguageRequest{Data: &dictV1.Language{LanguageCode: trans.Ptr("xx-XX"), LanguageName: trans.Ptr("TestLang"), NativeName: trans.Ptr("TestLang")}})
	require.NoError(t, err)
	langList, err := langSvc.List(env.ctx, noPage)
	require.NoError(t, err)
	var frID int64
	for _, it := range langList.GetItems() {
		if it.GetLanguageCode() == "xx-XX" {
			frID = it.GetId()
		}
	}
	require.NotZero(t, frID)
	_, err = langSvc.Get(env.ctx, &dictV1.GetLanguageRequest{QueryBy: &dictV1.GetLanguageRequest_Id{Id: frID}})
	require.NoError(t, err)
	_, err = langSvc.Update(env.ctx, &dictV1.UpdateLanguageRequest{Id: frID})
	assert.Error(t, err)
	_, err = langSvc.Update(env.ctx, &dictV1.UpdateLanguageRequest{Id: frID, Data: &dictV1.Language{LanguageName: trans.Ptr("TestLang2"), NativeName: trans.Ptr("TestLang2")}})
	require.NoError(t, err)
	_, err = langSvc.Delete(env.ctx, &dictV1.DeleteLanguageRequest{QueryBy: &dictV1.DeleteLanguageRequest_Id{Id: frID}})
	require.NoError(t, err)

	// LoginPolicyService
	lpSvc := NewLoginPolicyService(bCtx, data.NewLoginPolicyRepo(bCtx, env.entClient))
	_, err = lpSvc.Create(env.ctx, nil)
	assert.Error(t, err)
	lpEnt, err := env.client.LoginPolicy.Create().
		SetTargetID(1).SetType(loginpolicy.TypeBlacklist).SetMethod(loginpolicy.MethodIp).SetValue("1.2.3.4").Save(env.ctx)
	require.NoError(t, err)
	lpID := lpEnt.ID
	_, err = lpSvc.List(env.ctx, noPage)
	require.NoError(t, err)
	_, err = lpSvc.Get(env.ctx, &authenticationV1.GetLoginPolicyRequest{QueryBy: &authenticationV1.GetLoginPolicyRequest_Id{Id: lpID}})
	require.NoError(t, err)
	_, err = lpSvc.Update(env.ctx, nil)
	assert.Error(t, err)
	_, err = lpSvc.Update(env.ctx, &authenticationV1.UpdateLoginPolicyRequest{Id: lpID, Data: &authenticationV1.LoginPolicy{Value: trans.Ptr("5.6.7.8")}})
	require.NoError(t, err)
	_, err = lpSvc.Delete(env.ctx, nil)
	assert.Error(t, err)
	_, err = lpSvc.Delete(env.ctx, &authenticationV1.DeleteLoginPolicyRequest{QueryBy: &authenticationV1.DeleteLoginPolicyRequest_Id{Id: lpID}})
	require.NoError(t, err)

	// OrderItemService
	ord, err := env.client.Order.Create().SetUserID(1).SetTotalAmount(100).Save(env.ctx)
	require.NoError(t, err)
	oiSvc := NewOrderItemService(bCtx, data.NewOrderItemRepo(bCtx, env.entClient))
	_, err = oiSvc.Create(env.ctx, nil)
	assert.Error(t, err)
	_, err = oiSvc.Create(env.ctx, &orderV1.CreateOrderItemRequest{Data: &orderV1.OrderItem{
		OrderId: trans.Ptr(ord.ID), SkuId: trans.Ptr(int64(1)), Quantity: trans.Ptr(int32(2)), UnitPrice: trans.Ptr(int64(50)), Subtotal: trans.Ptr(int64(100)),
	}})
	require.NoError(t, err)
	oiList, err := oiSvc.List(env.ctx, noPage)
	require.NoError(t, err)
	require.Len(t, oiList.GetItems(), 1)
	oiID := oiList.GetItems()[0].GetId()
	oiCnt, err := oiSvc.Count(env.ctx, noPage)
	require.NoError(t, err)
	assert.Equal(t, int64(1), oiCnt.GetCount())
	_, err = oiSvc.Get(env.ctx, &orderV1.GetOrderItemRequest{QueryBy: &orderV1.GetOrderItemRequest_Id{Id: oiID}})
	require.NoError(t, err)
	_, err = oiSvc.Update(env.ctx, nil)
	assert.Error(t, err)
	_, err = oiSvc.Update(env.ctx, &orderV1.UpdateOrderItemRequest{Id: oiID, Data: &orderV1.OrderItem{Quantity: trans.Ptr(int32(3))}})
	require.NoError(t, err)
	_, err = oiSvc.Delete(env.ctx, &orderV1.DeleteOrderItemRequest{QueryBy: &orderV1.DeleteOrderItemRequest_Id{Id: oiID}})
	require.NoError(t, err)
}

func TestBatch9_Promotions_Seckill_Groupon_File_PaymentChannel(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()
	noPage := &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)}
	now := time.Now()
	later := now.Add(24 * time.Hour)

	// PromotionService
	promoSvc := NewPromotionService(bCtx, data.NewPromotionRepo(bCtx, env.entClient), env.entClient)
	_, err := promoSvc.Create(env.ctx, nil)
	assert.Error(t, err)
	_, err = promoSvc.Create(env.ctx, &catalogV1.CreatePromotionRequest{Data: &catalogV1.Promotion{
		Name: trans.Ptr("Special"), PromoType: trans.Ptr(catalogV1.Promotion_SPECIAL_PRICE),
		ProductId: trans.Ptr(int64(10)), SpecialPrice: trans.Ptr(int64(500)),
		ValidFrom: tspb.New(now.Add(-time.Hour)), ValidUntil: tspb.New(later), Status: trans.Ptr(catalogV1.Promotion_ACTIVE),
	}})
	require.NoError(t, err)
	promoList, err := promoSvc.List(env.ctx, noPage)
	require.NoError(t, err)
	require.Len(t, promoList.GetItems(), 1)
	promoID := promoList.GetItems()[0].GetId()
	promoCnt, err := promoSvc.Count(env.ctx, noPage)
	require.NoError(t, err)
	assert.Equal(t, int64(1), promoCnt.GetCount())
	_, err = promoSvc.Get(env.ctx, &catalogV1.GetPromotionRequest{QueryBy: &catalogV1.GetPromotionRequest_Id{Id: promoID}})
	require.NoError(t, err)
	activePromos, err := promoSvc.ListActivePromotions(env.ctx, &catalogV1.ListActivePromotionsRequest{ProductIds: []int64{10}})
	require.NoError(t, err)
	assert.Len(t, activePromos.GetItems(), 1)
	activePromosNone, err := promoSvc.ListActivePromotions(env.ctx, &catalogV1.ListActivePromotionsRequest{ProductIds: []int64{999}})
	require.NoError(t, err)
	assert.Empty(t, activePromosNone.GetItems())
	_, err = promoSvc.Update(env.ctx, nil)
	assert.Error(t, err)
	_, err = promoSvc.Update(env.ctx, &catalogV1.UpdatePromotionRequest{Id: promoID, Data: &catalogV1.Promotion{
		PromoType: trans.Ptr(catalogV1.Promotion_SPECIAL_PRICE), ProductId: trans.Ptr(int64(10)), SpecialPrice: trans.Ptr(int64(450)),
	}})
	require.NoError(t, err)
	_, err = promoSvc.Delete(env.ctx, &catalogV1.DeletePromotionRequest{QueryBy: &catalogV1.DeletePromotionRequest_Id{Id: promoID}})
	require.NoError(t, err)

	// SeckillActivityService
	skSvc := NewSeckillActivityService(bCtx, data.NewSeckillActivityRepo(bCtx, env.entClient), env.entClient)
	_, err = skSvc.Create(env.ctx, nil)
	assert.Error(t, err)
	_, err = skSvc.Create(env.ctx, &catalogV1.CreateSeckillActivityRequest{Data: &catalogV1.SeckillActivity{
		Name: trans.Ptr("SK"), SkuId: trans.Ptr(int64(1)), SeckillPrice: trans.Ptr(int64(100)), TotalStock: trans.Ptr(int32(10)),
		ValidFrom: tspb.New(now), ValidUntil: tspb.New(later),
	}})
	require.NoError(t, err)
	skList, err := skSvc.List(env.ctx, noPage)
	require.NoError(t, err)
	require.Len(t, skList.GetItems(), 1)
	skID := skList.GetItems()[0].GetId()
	_, err = skSvc.Update(env.ctx, nil)
	assert.Error(t, err)
	_, err = skSvc.Update(env.ctx, &catalogV1.UpdateSeckillActivityRequest{Id: skID, Data: &catalogV1.SeckillActivity{
		SkuId: trans.Ptr(int64(1)), SeckillPrice: trans.Ptr(int64(90)), TotalStock: trans.Ptr(int32(10)),
	}})
	require.NoError(t, err)
	_, err = skSvc.Delete(env.ctx, &catalogV1.DeleteSeckillActivityRequest{Id: skID})
	require.NoError(t, err)

	// GrouponService
	grSvc := NewGrouponService(bCtx, data.NewGrouponActivityRepo(bCtx, env.entClient), env.entClient)
	grSvc.RegisterTaskScheduler(nil)
	_, err = grSvc.Create(env.ctx, nil)
	assert.Error(t, err)
	_, err = grSvc.Create(env.ctx, &catalogV1.CreateGrouponActivityRequest{Data: &catalogV1.GrouponActivity{
		Name: trans.Ptr("GR"), SkuId: trans.Ptr(int64(1)), GroupPrice: trans.Ptr(int64(200)), GroupSize: trans.Ptr(int32(3)),
		ValidFrom: tspb.New(now), ValidUntil: tspb.New(later),
	}})
	require.NoError(t, err)
	grList, err := grSvc.List(env.ctx, noPage)
	require.NoError(t, err)
	require.Len(t, grList.GetItems(), 1)
	grID := grList.GetItems()[0].GetId()
	_, err = grSvc.Update(env.ctx, nil)
	assert.Error(t, err)
	_, err = grSvc.Update(env.ctx, &catalogV1.UpdateGrouponActivityRequest{Id: grID, Data: &catalogV1.GrouponActivity{
		SkuId: trans.Ptr(int64(1)), GroupPrice: trans.Ptr(int64(180)), GroupSize: trans.Ptr(int32(3)),
	}})
	require.NoError(t, err)
	_, err = grSvc.Delete(env.ctx, &catalogV1.DeleteGrouponActivityRequest{Id: grID})
	require.NoError(t, err)

	// FileService (mc=nil skips MinIO delete)
	fileSvc := NewFileService(bCtx, data.NewFileRepo(bCtx, env.entClient), nil)
	_, err = fileSvc.Create(env.ctx, nil)
	assert.Error(t, err)
	fCreated, err := fileSvc.Create(env.ctx, &storageV1.CreateFileRequest{Data: &storageV1.File{
		FileName: trans.Ptr("test.txt"), BucketName: trans.Ptr("should-be-stripped"),
	}})
	require.NoError(t, err)
	fID := fCreated.GetId()
	assert.Empty(t, fCreated.GetBucketName())
	fList, err := fileSvc.List(env.ctx, noPage)
	require.NoError(t, err)
	require.Len(t, fList.GetItems(), 1)
	_, err = fileSvc.Get(env.ctx, &storageV1.GetFileRequest{QueryBy: &storageV1.GetFileRequest_Id{Id: fID}})
	require.NoError(t, err)
	_, err = fileSvc.Update(env.ctx, nil)
	assert.Error(t, err)
	_, err = fileSvc.Update(env.ctx, &storageV1.UpdateFileRequest{Id: fID, Data: &storageV1.File{FileName: trans.Ptr("renamed.txt")}})
	require.NoError(t, err)
	_, err = fileSvc.Delete(env.ctx, nil)
	assert.Error(t, err)
	_, err = fileSvc.Delete(env.ctx, &storageV1.DeleteFileRequest{QueryBy: &storageV1.DeleteFileRequest_Id{Id: fID}})
	require.NoError(t, err)

	// PaymentChannelConfigService (MOCK channel + encrypted channel)
	t.Setenv(envPaymentCredentialKey, "test-secret-key-for-unit-tests-123456")
	pccSvc := NewPaymentChannelConfigService(bCtx, data.NewPaymentChannelConfigRepo(bCtx, env.entClient))
	_, err = pccSvc.Create(env.ctx, nil)
	assert.Error(t, err)
	_, err = pccSvc.Create(env.ctx, &paymentV1.CreatePaymentChannelConfigRequest{Data: &paymentV1.PaymentChannelConfig{
		Name: trans.Ptr("MockPay"), Channel: trans.Ptr(paymentV1.PaymentChannelType_PAYMENT_CHANNEL_MOCK),
		Enabled: trans.Ptr(true), Credentials: trans.Ptr(`{}`),
	}})
	require.NoError(t, err)
	pccList, err := pccSvc.List(env.ctx, noPage)
	require.NoError(t, err)
	require.Len(t, pccList.GetItems(), 1)
	pccID := pccList.GetItems()[0].GetId()
	pccCnt, err := pccSvc.Count(env.ctx, noPage)
	require.NoError(t, err)
	assert.Equal(t, int64(1), pccCnt.GetCount())
	gotPcc, err := pccSvc.Get(env.ctx, &paymentV1.GetPaymentChannelConfigRequest{Id: pccID})
	require.NoError(t, err)
	assert.Empty(t, gotPcc.GetCredentials())
	enabledList, err := pccSvc.ListEnabledChannels(env.ctx, &paymentV1.ListEnabledChannelsRequest{})
	require.NoError(t, err)
	assert.Len(t, enabledList.GetItems(), 1)
	resolved, err := pccSvc.ResolveEnabledChannel(env.ctx, &paymentV1.ResolveEnabledChannelRequest{Channel: paymentV1.PaymentChannelType_PAYMENT_CHANNEL_MOCK})
	require.NoError(t, err)
	assert.Equal(t, pccID, resolved.GetId())
	_, _, err = pccSvc.GetDecryptedCredentials(env.ctx, pccID)
	require.NoError(t, err)
	_, err = pccSvc.Update(env.ctx, nil)
	assert.Error(t, err)
	_, err = pccSvc.Update(env.ctx, &paymentV1.UpdatePaymentChannelConfigRequest{Data: &paymentV1.PaymentChannelConfig{}})
	assert.Error(t, err)
	_, err = pccSvc.Update(env.ctx, &paymentV1.UpdatePaymentChannelConfigRequest{
		Id: pccID, Data: &paymentV1.PaymentChannelConfig{Name: trans.Ptr("MockPay2"), Credentials: trans.Ptr(`{"a":1}`)},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	assert.Error(t, err)
	_, err = pccSvc.Update(env.ctx, &paymentV1.UpdatePaymentChannelConfigRequest{
		Id: pccID, Data: &paymentV1.PaymentChannelConfig{Name: trans.Ptr("MockPay3")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)
	_, err = pccSvc.Delete(env.ctx, &paymentV1.DeletePaymentChannelConfigRequest{Id: pccID})
	require.NoError(t, err)
}

func TestBatch9_UserCredential_And_AI_CRUD(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()
	noPage := &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)}
	userCtx := newUserCtx(7, 0)

	// UserCredentialService
	u, err := env.client.User.Create().SetUsername("cred_u").Save(env.ctx)
	require.NoError(t, err)
	ucSvc := NewUserCredentialService(bCtx, newTestUserCredentialRepo(bCtx, env))
	_, err = ucSvc.Create(env.ctx, &authenticationV1.CreateUserCredentialRequest{Data: &authenticationV1.UserCredential{
		UserId: trans.Ptr(u.ID), IdentityType: trans.Ptr(authenticationV1.UserCredential_USERNAME),
		Identifier: trans.Ptr("cred_u"), CredentialType: trans.Ptr(authenticationV1.UserCredential_PASSWORD_HASH),
		Credential: trans.Ptr("OldPass!123"), Status: trans.Ptr(authenticationV1.UserCredential_ENABLED),
	}})
	require.NoError(t, err)
	ucList, err := ucSvc.List(env.ctx, noPage)
	require.NoError(t, err)
	require.Len(t, ucList.GetItems(), 1)
	ucID := ucList.GetItems()[0].GetId()
	_, err = ucSvc.Get(env.ctx, &authenticationV1.GetUserCredentialRequest{QueryBy: &authenticationV1.GetUserCredentialRequest_Id{Id: ucID}})
	require.NoError(t, err)
	_, err = ucSvc.GetByIdentifier(env.ctx, &authenticationV1.GetUserCredentialByIdentifierRequest{
		IdentityType: authenticationV1.UserCredential_USERNAME, Identifier: "cred_u",
	})
	require.NoError(t, err)
	vResp, err := ucSvc.VerifyCredential(env.ctx, &authenticationV1.VerifyCredentialRequest{
		IdentityType: authenticationV1.UserCredential_USERNAME, Identifier: "cred_u", Credential: "OldPass!123",
	})
	require.NoError(t, err)
	assert.True(t, vResp.GetSuccess())
	_, err = ucSvc.ChangeCredential(env.ctx, &authenticationV1.ChangeCredentialRequest{
		IdentityType: authenticationV1.UserCredential_USERNAME, Identifier: "cred_u",
		OldCredential: "OldPass!123", NewCredential: "NewPass!456",
	})
	require.NoError(t, err)
	_, err = ucSvc.ResetCredential(env.ctx, &authenticationV1.ResetCredentialRequest{
		IdentityType: authenticationV1.UserCredential_USERNAME, Identifier: "cred_u", NewCredential: "ResetPass!789",
	})
	require.NoError(t, err)
	_, err = ucSvc.Update(env.ctx, &authenticationV1.UpdateUserCredentialRequest{
		Id: ucID, Data: &authenticationV1.UserCredential{Status: trans.Ptr(authenticationV1.UserCredential_ENABLED)},
	})
	require.NoError(t, err)
	_, err = ucSvc.Delete(env.ctx, &authenticationV1.DeleteUserCredentialRequest{QueryBy: &authenticationV1.DeleteUserCredentialRequest_Id{Id: ucID}})
	require.NoError(t, err)

	// AI Conversation / Message / Provider / UsageLog
	conv, err := env.client.AiConversation.Create().SetUserID(7).SetTitle("hello").Save(env.ctx)
	require.NoError(t, err)
	convSvc := NewAiConversationService(bCtx, data.NewAiConversationRepo(bCtx, env.entClient))
	_, err = convSvc.Count(userCtx, noPage)
	require.NoError(t, err)
	_, err = convSvc.Get(userCtx, &aiV1.GetAiConversationRequest{QueryBy: &aiV1.GetAiConversationRequest_Id{Id: conv.ID}})
	require.NoError(t, err)
	_, err = convSvc.Get(newUserCtx(999, 0), &aiV1.GetAiConversationRequest{QueryBy: &aiV1.GetAiConversationRequest_Id{Id: conv.ID}})
	assert.Error(t, err)
	_, err = convSvc.Update(userCtx, &aiV1.UpdateAiConversationRequest{Id: conv.ID})
	assert.Error(t, err)
	_, err = convSvc.Update(newUserCtx(999, 0), &aiV1.UpdateAiConversationRequest{Id: conv.ID, Data: &aiV1.AiConversation{Title: trans.Ptr("hack")}})
	assert.Error(t, err)
	_, err = convSvc.Update(userCtx, &aiV1.UpdateAiConversationRequest{Id: conv.ID, Data: &aiV1.AiConversation{Title: trans.Ptr("world")}})
	require.NoError(t, err)

	msg, err := env.client.AiMessage.Create().SetConversationID(conv.ID).SetUserID(7).SetRole(aimessage.RoleUSER).SetContent("hi").Save(env.ctx)
	require.NoError(t, err)
	msgSvc := NewAiMessageService(bCtx, data.NewAiMessageRepo(bCtx, env.entClient))
	_, err = msgSvc.Count(userCtx, noPage)
	require.NoError(t, err)
	_, err = msgSvc.Delete(newUserCtx(999, 0), &aiV1.DeleteAiMessageRequest{QueryBy: &aiV1.DeleteAiMessageRequest_Id{Id: msg.ID}})
	assert.Error(t, err)
	_, err = msgSvc.Delete(userCtx, &aiV1.DeleteAiMessageRequest{QueryBy: &aiV1.DeleteAiMessageRequest_Id{Id: msg.ID}})
	require.NoError(t, err)

	_, err = convSvc.Delete(newUserCtx(999, 0), &aiV1.DeleteAiConversationRequest{QueryBy: &aiV1.DeleteAiConversationRequest_Id{Id: conv.ID}})
	assert.Error(t, err)
	_, err = convSvc.Delete(userCtx, &aiV1.DeleteAiConversationRequest{QueryBy: &aiV1.DeleteAiConversationRequest_Id{Id: conv.ID}})
	require.NoError(t, err)

	provRepo := data.NewAiProviderRepo(bCtx, env.entClient)
	provSvc := NewAiProviderService(bCtx, provRepo)
	_, err = provSvc.Count(env.ctx, noPage)
	require.NoError(t, err)

	usageSvc := NewAiUsageLogService(bCtx, data.NewAiUsageLogRepo(bCtx, env.entClient), provRepo)
	_, err = usageSvc.Count(userCtx, noPage)
	require.NoError(t, err)
	_, err = usageSvc.GetUsageSummary(userCtx, &emptypb.Empty{})
	require.NoError(t, err)
	_, err = usageSvc.GetUsageSummary(context.Background(), &emptypb.Empty{})
	assert.Error(t, err)
}
