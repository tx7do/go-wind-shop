package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	catalogV1 "go-wind-shop/api/gen/go/catalog/service/v1"
	couponV1 "go-wind-shop/api/gen/go/coupon/service/v1"
	"go-wind-shop/app/core/service/internal/data"
	"go-wind-shop/pkg/constants"
)

type stubProductSearchBackend struct {
	engine string
}

func (s *stubProductSearchBackend) Engine() string                           { return s.engine }
func (s *stubProductSearchBackend) EnsureIndex(context.Context) error        { return nil }
func (s *stubProductSearchBackend) IndexProduct(context.Context, *data.ProductDocument) error {
	return nil
}
func (s *stubProductSearchBackend) DeleteProduct(context.Context, int64, []string) error { return nil }
func (s *stubProductSearchBackend) IndexExists(context.Context) (bool, error)            { return true, nil }
func (s *stubProductSearchBackend) SearchProducts(_ context.Context, _, _, lang string, _, _ int) (*data.ProductSearchResult, error) {
	return &data.ProductSearchResult{
		Total: 2,
		Hits: []data.ProductSearchHit{
			{ProductID: "123", Language: lang, Name: "Sneaker", ImageURL: "https://img/1.png"},
			{ProductID: "not-a-number", Language: lang, Name: "Bad"},
		},
	}, nil
}
func (s *stubProductSearchBackend) ListAllProductDocRefs(context.Context) ([]data.ProductDocRef, error) {
	return nil, nil
}
func (s *stubProductSearchBackend) SuggestProductNames(_ context.Context, _, _, _ string, _ int) ([]data.ProductSuggestion, error) {
	return []data.ProductSuggestion{{ProductId: 123, Name: "Sneaker", ImageUrl: "https://img/1.png"}}, nil
}

func TestProductService_CRUDTranslationsAndSearch(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()
	pRepo := data.NewProductRepo(bCtx, env.entClient, data.NewProductTranslationRepo(bCtx, env.entClient))
	psRepo := data.NewProductSearchRepo(bCtx, &stubProductSearchBackend{engine: "stub"})
	searchSvc := NewProductSearchService(bCtx, psRepo, pRepo)
	svc := NewProductService(bCtx, pRepo, searchSvc, nil)

	// Nil guards
	_, err := svc.Create(env.ctx, nil)
	assert.Error(t, err)
	_, err = svc.Update(env.ctx, nil)
	assert.Error(t, err)

	// BatchCreate empty + with nil + with valid item
	_, err = svc.BatchCreate(env.ctx, nil)
	require.NoError(t, err)
	_, err = svc.BatchCreate(env.ctx, &catalogV1.BatchCreateProductsRequest{
		Items: []*catalogV1.Product{
			nil,
			{
				Status: trans.Ptr(catalogV1.Product_PRODUCT_STATUS_ACTIVE),
				Translations: []*catalogV1.ProductTranslation{
					{LanguageCode: trans.Ptr("en-US"), Name: trans.Ptr("Running Shoe")},
				},
			},
		},
	})
	require.NoError(t, err)

	// Count & List
	cntResp, err := svc.Count(env.ctx, nil)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, cntResp.GetCount(), int64(1))

	listResp, err := svc.List(env.ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	require.NotEmpty(t, listResp.GetItems())
	pid := listResp.GetItems()[0].GetId()

	// Get & Update
	got, err := svc.Get(env.ctx, &catalogV1.GetProductRequest{QueryBy: &catalogV1.GetProductRequest_Id{Id: pid}})
	require.NoError(t, err)
	assert.Equal(t, pid, got.GetId())

	_, err = svc.Update(env.ctx, &catalogV1.UpdateProductRequest{
		Id:         pid,
		Data:       &catalogV1.Product{Status: trans.Ptr(catalogV1.Product_PRODUCT_STATUS_DRAFT)},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"status"}},
	})
	require.NoError(t, err)

	// Translations: create, exists, get, update, delete
	tr, err := svc.CreateTranslation(env.ctx, &catalogV1.CreateProductTranslationRequest{
		Data: &catalogV1.ProductTranslation{
			ProductId:    trans.Ptr(pid),
			LanguageCode: trans.Ptr("zh-CN"),
			Name:         trans.Ptr("运动鞋"),
		},
	})
	require.NoError(t, err)

	exResp, err := svc.TranslationExists(env.ctx, &catalogV1.ProductTranslationExistsRequest{
		ProductId:    pid,
		LanguageCode: "zh-CN",
	})
	require.NoError(t, err)
	assert.True(t, exResp.GetExists())

	_, err = svc.UpdateTranslation(env.ctx, &catalogV1.UpdateProductTranslationRequest{
		Id: tr.GetId(),
		Data: &catalogV1.ProductTranslation{
			ProductId:    trans.Ptr(pid),
			LanguageCode: trans.Ptr("zh-CN"),
			Name:         trans.Ptr("跑步鞋"),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)

	_, err = svc.GetTranslation(env.ctx, &catalogV1.GetProductRequest{
		QueryBy: &catalogV1.GetProductRequest_Id{Id: pid},
		Locale:  trans.Ptr("zh-CN"),
	})
	_ = err

	_, err = svc.DeleteTranslation(env.ctx, &catalogV1.DeleteProductTranslationRequest{
		QueryBy: &catalogV1.DeleteProductTranslationRequest_Identifier{
			Identifier: &catalogV1.ProductTranslationIdentifier{
				ProductId:    pid,
				LanguageCode: "zh-CN",
			},
		},
	})
	require.NoError(t, err)

	// SearchProducts & SearchProductSuggestions
	sResp, err := svc.SearchProducts(env.ctx, &catalogV1.SearchProductsRequest{
		Query:    "sneaker",
		Page:     1,
		PageSize: 10,
	})
	require.NoError(t, err)
	assert.Len(t, sResp.GetItems(), 1)
	assert.Equal(t, int64(123), sResp.GetItems()[0].GetProductId())

	sugResp, err := svc.SearchProductSuggestions(env.ctx, &catalogV1.SearchProductSuggestionsRequest{
		Query: "sn",
		Size:  trans.Ptr(int32(5)),
	})
	require.NoError(t, err)
	assert.Len(t, sugResp.GetItems(), 1)

	// Delete
	_, err = svc.Delete(env.ctx, &catalogV1.DeleteProductRequest{QueryBy: &catalogV1.DeleteProductRequest_Id{Id: pid}})
	require.NoError(t, err)
}

func TestStockAlertScannerService_WithAdminNotification(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()

	// Seed product + low-stock SKU + platform admin user
	prod := env.client.Product.Create().SaveX(env.ctx)
	env.client.Sku.Create().SetProductID(prod.ID).SetSkuCode("LOW-1").SetStockQty(2).SaveX(env.ctx)
	role := env.client.Role.Create().SetName("Admin").SetCode(constants.PlatformAdminRoleCode).SaveX(env.ctx)
	adm := env.client.User.Create().SetUsername("ops_admin").SetTenantID(0).SaveX(env.ctx)
	env.client.UserRole.Create().SetUserID(adm.ID).SetRoleID(role.ID).SaveX(env.ctx)

	msgSvc := NewInternalMessageService(
		bCtx,
		data.NewInternalMessageRepo(bCtx, env.entClient),
		data.NewInternalMessageCategoryRepo(bCtx, env.entClient),
		data.NewInternalMessageRecipientRepo(bCtx, env.entClient),
		newTestUserRepo(bCtx, env),
	)
	scanner := NewStockAlertScannerService(
		bCtx,
		data.NewSkuRepo(bCtx, env.entClient),
		msgSvc,
		data.NewStockAlertRepo(bCtx, env.entClient),
	)
	require.NoError(t, scanner.HandleStockAlert("stock_alert", nil))
}

func TestCouponTemplateService_FullPaths(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()
	svc := NewCouponTemplateService(bCtx, data.NewCouponTemplateRepo(bCtx, env.entClient))

	// Nil guards
	_, err := svc.Create(env.ctx, nil)
	assert.Error(t, err)
	_, err = svc.Update(env.ctx, nil)
	assert.Error(t, err)

	now := time.Now()
	// Create active claimable + expired claimable
	require.NoError(t, func() error {
		_, e := svc.Create(env.ctx, &couponV1.CreateCouponTemplateRequest{Data: &couponV1.CouponTemplate{
			DiscountType:  trans.Ptr(couponV1.CouponTemplate_FIXED_AMOUNT),
			DiscountValue: trans.Ptr(int64(500)),
			Currency:      trans.Ptr("CNY"),
			Status:        trans.Ptr(couponV1.CouponTemplate_ACTIVE),
			Claimable:     trans.Ptr(true),
			ValidFrom:     timestamppb.New(now.Add(-time.Hour)),
			ValidUntil:    timestamppb.New(now.Add(time.Hour)),
		}})
		return e
	}())
	_, err = svc.Create(env.ctx, &couponV1.CreateCouponTemplateRequest{Data: &couponV1.CouponTemplate{
		DiscountType:  trans.Ptr(couponV1.CouponTemplate_FIXED_AMOUNT),
		DiscountValue: trans.Ptr(int64(300)),
		Currency:      trans.Ptr("CNY"),
		Status:        trans.Ptr(couponV1.CouponTemplate_ACTIVE),
		Claimable:     trans.Ptr(true),
		ValidFrom:     timestamppb.New(now.Add(-48 * time.Hour)),
		ValidUntil:    timestamppb.New(now.Add(-24 * time.Hour)),
	}})
	require.NoError(t, err)

	// Platform list returns both
	pList, err := svc.List(env.ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.Len(t, pList.GetItems(), 2)

	// Non-platform user list calls ListClaimable + window filter
	uList, err := svc.List(newUserCtx(9, 1), &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.Empty(t, uList.GetItems())

	cnt, err := svc.Count(env.ctx, nil)
	require.NoError(t, err)
	assert.Equal(t, int64(2), cnt.GetCount())

	id := pList.GetItems()[0].GetId()
	got, err := svc.Get(env.ctx, &couponV1.GetCouponTemplateRequest{QueryBy: &couponV1.GetCouponTemplateRequest_Id{Id: id}})
	require.NoError(t, err)
	assert.Equal(t, id, got.GetId())

	_, err = svc.Update(env.ctx, &couponV1.UpdateCouponTemplateRequest{
		Id:         id,
		Data:       &couponV1.CouponTemplate{Status: trans.Ptr(couponV1.CouponTemplate_INACTIVE)},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"status"}},
	})
	require.NoError(t, err)

	_, err = svc.Delete(env.ctx, &couponV1.DeleteCouponTemplateRequest{QueryBy: &couponV1.DeleteCouponTemplateRequest_Id{Id: id}})
	require.NoError(t, err)
}
