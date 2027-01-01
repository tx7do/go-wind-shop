package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	tspb "google.golang.org/protobuf/types/known/timestamppb"

	catalogV1 "go-wind-shop/api/gen/go/catalog/service/v1"
	commentV1 "go-wind-shop/api/gen/go/comment/service/v1"
	couponV1 "go-wind-shop/api/gen/go/coupon/service/v1"
	dictV1 "go-wind-shop/api/gen/go/dict/service/v1"
	onlineSessionV1 "go-wind-shop/api/gen/go/online_session/service/v1"
	scriptV1 "go-wind-shop/api/gen/go/script/service/v1"
	"go-wind-shop/app/core/service/internal/data"
	appViewer "go-wind-shop/pkg/entgo/viewer"
	"go-wind-shop/pkg/task"
)

func TestBatch11_Brand_Category_PAV_Sku(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()
	noPage := &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)}

	// Language for translations
	_, err := env.client.Language.Create().SetLanguageCode("en").SetLanguageName("English").SetNativeName("English").Save(env.ctx)
	require.NoError(t, err)

	// BrandService
	bSvc := NewBrandService(bCtx, data.NewBrandRepo(bCtx, env.entClient, data.NewBrandTranslationRepo(bCtx, env.entClient)))
	_, err = bSvc.Create(env.ctx, &catalogV1.CreateBrandRequest{Data: &catalogV1.Brand{
		SortOrder:    trans.Ptr(uint32(1)),
		Translations: []*catalogV1.BrandTranslation{{LanguageCode: trans.Ptr("en"), Name: trans.Ptr("Nike")}},
	}})
	require.NoError(t, err)
	bList, err := bSvc.List(env.ctx, noPage)
	require.NoError(t, err)
	require.Len(t, bList.GetItems(), 1)
	bID := bList.GetItems()[0].GetId()
	_, _ = bSvc.GetTranslation(env.ctx, &catalogV1.GetBrandRequest{QueryBy: &catalogV1.GetBrandRequest_Id{Id: bID}, Locale: trans.Ptr("en")})
	_, _ = bSvc.TranslationExists(env.ctx, &catalogV1.BrandTranslationExistsRequest{BrandId: bID, LanguageCode: "en"})

	// CategoryService
	cSvc := NewCategoryService(bCtx, data.NewCategoryRepo(bCtx, env.entClient, data.NewCategoryTranslationRepo(bCtx, env.entClient)))
	_, err = cSvc.Create(env.ctx, &catalogV1.CreateCategoryRequest{Data: &catalogV1.Category{
		SortOrder:    trans.Ptr(uint32(1)),
		Translations: []*catalogV1.CategoryTranslation{{LanguageCode: trans.Ptr("en"), Name: trans.Ptr("Shoes")}},
	}})
	require.NoError(t, err)
	cList, err := cSvc.List(env.ctx, noPage)
	require.NoError(t, err)
	require.Len(t, cList.GetItems(), 1)
	cID := cList.GetItems()[0].GetId()
	_, _ = cSvc.GetTranslation(env.ctx, &catalogV1.GetCategoryRequest{QueryBy: &catalogV1.GetCategoryRequest_Id{Id: cID}, Locale: trans.Ptr("en")})
	_, _ = cSvc.TranslationExists(env.ctx, &catalogV1.CategoryTranslationExistsRequest{CategoryId: cID, LanguageCode: "en"})

	// ProductAttributeValueService
	paEnt, err := env.client.ProductAttribute.Create().SetSortOrder(1).Save(env.ctx)
	require.NoError(t, err)
	pavSvc := NewProductAttributeValueService(bCtx, data.NewProductAttributeValueRepo(bCtx, env.entClient, data.NewProductAttributeValueTranslationRepo(bCtx, env.entClient)))
	_, err = pavSvc.Create(env.ctx, &catalogV1.CreateProductAttributeValueRequest{Data: &catalogV1.ProductAttributeValue{
		AttributeId:  trans.Ptr(paEnt.ID),
		Translations: []*catalogV1.ProductAttributeValueTranslation{{LanguageCode: trans.Ptr("en"), DisplayName: trans.Ptr("Red")}},
	}})
	require.NoError(t, err)
	pavList, err := pavSvc.List(env.ctx, noPage)
	require.NoError(t, err)
	require.Len(t, pavList.GetItems(), 1)
	pavID := pavList.GetItems()[0].GetId()
	_, err = pavSvc.Get(env.ctx, &catalogV1.GetProductAttributeValueRequest{QueryBy: &catalogV1.GetProductAttributeValueRequest_Id{Id: pavID}})
	require.NoError(t, err)
	_, err = pavSvc.Update(env.ctx, &catalogV1.UpdateProductAttributeValueRequest{})
	assert.Error(t, err)
	_, err = pavSvc.Update(env.ctx, &catalogV1.UpdateProductAttributeValueRequest{Id: pavID, Data: &catalogV1.ProductAttributeValue{SortOrder: trans.Ptr(uint32(2))}})
	require.NoError(t, err)
	_, err = pavSvc.TranslationExists(env.ctx, &catalogV1.ProductAttributeValueTranslationExistsRequest{ValueId: pavID, LanguageCode: "en"})
	require.NoError(t, err)

	// SkuService
	skuSvc := NewSkuService(bCtx, data.NewSkuRepo(bCtx, env.entClient), env.entClient)
	_, err = skuSvc.Create(env.ctx, nil)
	assert.Error(t, err)
	_, err = skuSvc.Create(env.ctx, &catalogV1.CreateSkuRequest{Data: &catalogV1.Sku{ProductId: trans.Ptr(int64(1)), SkuCode: trans.Ptr("B11-SKU-1"), StockQty: trans.Ptr(int32(5))}})
	require.NoError(t, err)
	sList, err := skuSvc.List(env.ctx, noPage)
	require.NoError(t, err)
	require.Len(t, sList.GetItems(), 1)
	_, err = skuSvc.Delete(env.ctx, &catalogV1.DeleteSkuRequest{QueryBy: &catalogV1.DeleteSkuRequest_Id{Id: sList.GetItems()[0].GetId()}})
	require.NoError(t, err)
}

func TestBatch11_Counts_CouponTemplate_Dict_ScriptLog_Misc(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()
	noPage := &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)}
	sysCtx := appViewer.NewSystemViewerContext(context.Background())

	// Counts on ShippingAddress, Invoice, StockOpLog
	saSvc := NewShippingAddressService(bCtx, data.NewShippingAddressRepo(bCtx, env.entClient))
	_, err := saSvc.Count(env.ctx, noPage)
	require.NoError(t, err)

	invSvc := NewInvoiceService(bCtx, data.NewInvoiceRepo(bCtx, env.entClient))
	_, err = invSvc.Count(env.ctx, noPage)
	require.NoError(t, err)

	solSvc := NewStockOpLogService(bCtx, data.NewStockOpLogRepo(bCtx, env.entClient))
	_, err = solSvc.Count(env.ctx, noPage)
	require.NoError(t, err)
	solEnt, err := env.client.StockOpLog.Create().SetSkuID(1).SetDelta(5).SetStockBefore(0).SetStockAfter(5).Save(env.ctx)
	require.NoError(t, err)
	_, err = solSvc.Get(env.ctx, &catalogV1.GetStockOpLogRequest{QueryBy: &catalogV1.GetStockOpLogRequest_Id{Id: solEnt.ID}})
	require.NoError(t, err)

	// DictEntryService.ListByTypeCode
	deSvc := NewDictEntryService(bCtx, data.NewDictEntryRepo(bCtx, env.entClient, data.NewDictEntryI18nRepo(bCtx, env.entClient)))
	_, err = deSvc.ListByTypeCode(env.ctx, &dictV1.ListDictEntryByTypeCodeRequest{})
	assert.Error(t, err)
	_, err = deSvc.ListByTypeCode(env.ctx, &dictV1.ListDictEntryByTypeCodeRequest{TypeCode: "nonexistent"})
	require.NoError(t, err)

	// CouponTemplateService (platform + app paths + Update + Delete)
	now := time.Now()
	ctSvc := NewCouponTemplateService(bCtx, data.NewCouponTemplateRepo(bCtx, env.entClient))
	_, err = ctSvc.Create(env.ctx, &couponV1.CreateCouponTemplateRequest{Data: &couponV1.CouponTemplate{
		Claimable: trans.Ptr(true), Status: trans.Ptr(couponV1.CouponTemplate_ACTIVE),
		DiscountType: trans.Ptr(couponV1.CouponTemplate_FIXED_AMOUNT), DiscountValue: trans.Ptr(int64(100)),
		ValidFrom: tspb.New(now.Add(-time.Hour)), ValidUntil: tspb.New(now.Add(time.Hour)),
	}})
	require.NoError(t, err)
	ctPlat, err := ctSvc.List(sysCtx, noPage)
	require.NoError(t, err)
	require.Len(t, ctPlat.GetItems(), 1)
	ctApp, err := ctSvc.List(newUserCtx(5, 2), noPage)
	require.NoError(t, err)
	assert.NotNil(t, ctApp)
	ctID := ctPlat.GetItems()[0].GetId()
	_, err = ctSvc.Update(env.ctx, nil)
	assert.Error(t, err)
	_, err = ctSvc.Update(env.ctx, &couponV1.UpdateCouponTemplateRequest{Id: ctID, Data: &couponV1.CouponTemplate{DiscountValue: trans.Ptr(int64(200))}})
	require.NoError(t, err)
	_, err = ctSvc.Delete(env.ctx, &couponV1.DeleteCouponTemplateRequest{QueryBy: &couponV1.DeleteCouponTemplateRequest_Id{Id: ctID}})
	require.NoError(t, err)

	// CommentService review summary (bad request + unavailable)
	cmtSvc := &CommentService{}
	_, err = cmtSvc.GetProductReviewSummary(env.ctx, &commentV1.GetProductReviewSummaryRequest{})
	assert.Error(t, err)
	sum, err := cmtSvc.GetProductReviewSummary(env.ctx, &commentV1.GetProductReviewSummaryRequest{ProductId: 999})
	require.NoError(t, err)
	assert.False(t, sum.GetAvailable())

	// ScriptLogService.Purge
	slSvc := NewScriptLogService(bCtx, data.NewScriptLogRepo(bCtx, env.entClient))
	_, err = slSvc.Purge(env.ctx, nil)
	assert.Error(t, err)
	_, err = slSvc.Purge(env.ctx, &scriptV1.PurgeScriptLogsRequest{})
	require.NoError(t, err)
	_, err = slSvc.Purge(env.ctx, &scriptV1.PurgeScriptLogsRequest{Before: tspb.New(now)})
	require.NoError(t, err)

	// generateVCode
	code := generateVCode()
	assert.Len(t, code, 6)

	// tenantIDFromContext
	assert.Equal(t, int64(2), tenantIDFromContext(newUserCtx(1, 2)))
	assert.Equal(t, int64(0), tenantIDFromContext(context.Background()))

	// OnlineSessionService guards
	osSvc := NewOnlineSessionService(bCtx, nil)
	_, err = osSvc.List(context.Background(), &onlineSessionV1.ListOnlineSessionRequest{})
	assert.Error(t, err)
	_, err = osSvc.ForceLogout(context.Background(), &onlineSessionV1.ForceLogoutSessionRequest{})
	assert.Error(t, err)
	_, err = osSvc.ForceLogout(sysCtx, &onlineSessionV1.ForceLogoutSessionRequest{})
	assert.Error(t, err)
	_, err = osSvc.ListMy(env.ctx, &onlineSessionV1.ListMyOnlineSessionRequest{})
	assert.Error(t, err)
	_, err = osSvc.RevokeMy(env.ctx, &onlineSessionV1.RevokeMyOnlineSessionRequest{})
	assert.Error(t, err)

	// ProductSearchService guards
	psSvc := NewProductSearchService(bCtx, nil, nil)
	require.NoError(t, psSvc.ReindexProduct("search.reindex", nil))
	require.NoError(t, psSvc.ReindexProduct("search.reindex", &task.SearchReindexPayload{Entity: "other"}))
	require.NoError(t, psSvc.ReindexProduct("search.reindex", &task.SearchReindexPayload{Entity: "product", Op: "unknown"}))
}
