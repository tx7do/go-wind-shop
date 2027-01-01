package data

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	catalogV1 "go-wind-shop/api/gen/go/catalog/service/v1"
	paymentV1 "go-wind-shop/api/gen/go/payment/service/v1"
	permissionV1 "go-wind-shop/api/gen/go/permission/service/v1"
	scriptV1 "go-wind-shop/api/gen/go/script/service/v1"
)

func TestCatalogProductCategoryBrand_FullLifecycle(t *testing.T) {
	env := newSQLiteNativeEnv(t)
	ctx := env.ctx
	paging := &paginationV1.PagingRequest{NoPaging: trans.Bool(true)}

	// --- BrandRepo ---
	brandTransRepo := NewBrandTranslationRepo(env.bctx, env.entClient)
	brandRepo := NewBrandRepo(env.bctx, env.entClient, brandTransRepo)

	_, err := brandRepo.List(ctx, nil)
	assert.Error(t, err)
	_, err = brandRepo.Get(ctx, nil)
	assert.Error(t, err)
	_, err = brandRepo.Create(ctx, nil)
	assert.Error(t, err)
	_, err = brandRepo.Create(ctx, &catalogV1.CreateBrandRequest{Data: &catalogV1.Brand{}})
	assert.Error(t, err)
	_, err = brandRepo.Update(ctx, nil)
	assert.Error(t, err)

	b, err := brandRepo.Create(ctx, &catalogV1.CreateBrandRequest{
		Data: &catalogV1.Brand{
			SortOrder: trans.Ptr(uint32(1)),
			Translations: []*catalogV1.BrandTranslation{
				{LanguageCode: trans.String("en-US"), Name: trans.String("Acme")},
			},
		},
	})
	require.NoError(t, err)
	bID := b.GetId()

	bc, err := brandRepo.Count(ctx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, bc)
	bl, err := brandRepo.List(ctx, paging)
	require.NoError(t, err)
	assert.Equal(t, int64(1), bl.GetTotal())
	bg, err := brandRepo.Get(ctx, &catalogV1.GetBrandRequest{QueryBy: &catalogV1.GetBrandRequest_Id{Id: bID}, Locale: trans.String("en-US")})
	require.NoError(t, err)
	assert.Len(t, bg.GetTranslations(), 1)
	_, err = brandRepo.Get(ctx, &catalogV1.GetBrandRequest{QueryBy: &catalogV1.GetBrandRequest_Id{Id: bID}, Locale: trans.String("de-DE")})
	require.NoError(t, err)
	_, err = brandRepo.Update(ctx, &catalogV1.UpdateBrandRequest{
		Id: bID,
		Data: &catalogV1.Brand{
			SortOrder: trans.Ptr(uint32(2)),
			Translations: []*catalogV1.BrandTranslation{
				{LanguageCode: trans.String("en-US"), Name: trans.String("Acme V2")},
			},
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"sort_order"}},
	})
	require.NoError(t, err)

	btr, err := brandRepo.CreateTranslation(ctx, &catalogV1.CreateBrandTranslationRequest{
		Data: &catalogV1.BrandTranslation{BrandId: trans.Ptr(bID), LanguageCode: trans.String("zh-CN"), Name: trans.String("艾克米")},
	})
	require.NoError(t, err)
	_, err = brandRepo.UpdateTranslation(ctx, &catalogV1.UpdateBrandTranslationRequest{
		Id: btr.GetId(), Data: &catalogV1.BrandTranslation{BrandId: trans.Ptr(bID), LanguageCode: trans.String("zh-CN"), Name: trans.String("艾克米2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)
	_, err = brandRepo.GetTranslation(ctx, &catalogV1.GetBrandRequest{QueryBy: &catalogV1.GetBrandRequest_Id{Id: bID}, Locale: trans.String("zh-CN")})
	require.NoError(t, err)
	btrs, err := brandRepo.ListTranslations(ctx, bID)
	require.NoError(t, err)
	assert.Len(t, btrs, 2)
	require.NoError(t, brandRepo.DeleteTranslation(ctx, &catalogV1.DeleteBrandTranslationRequest{QueryBy: &catalogV1.DeleteBrandTranslationRequest_Id{Id: btr.GetId()}}))

	// --- CategoryRepo (skip Delete: deadlocks single-conn SQLite) ---
	catTransRepo := NewCategoryTranslationRepo(env.bctx, env.entClient)
	catRepo := NewCategoryRepo(env.bctx, env.entClient, catTransRepo)

	_, err = catRepo.List(ctx, nil)
	assert.Error(t, err)
	_, err = catRepo.Get(ctx, nil)
	assert.Error(t, err)
	_, err = catRepo.Create(ctx, nil)
	assert.Error(t, err)
	_, err = catRepo.Create(ctx, &catalogV1.CreateCategoryRequest{Data: &catalogV1.Category{}})
	assert.Error(t, err)
	_, err = catRepo.Update(ctx, nil)
	assert.Error(t, err)

	cat, err := catRepo.Create(ctx, &catalogV1.CreateCategoryRequest{
		Data: &catalogV1.Category{
			SortOrder: trans.Ptr(uint32(1)),
			Translations: []*catalogV1.CategoryTranslation{
				{LanguageCode: trans.String("en-US"), Name: trans.String("Phones")},
			},
		},
	})
	require.NoError(t, err)
	catID := cat.GetId()

	cc, err := catRepo.Count(ctx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, cc)
	cl, err := catRepo.List(ctx, paging)
	require.NoError(t, err)
	assert.Equal(t, int64(1), cl.GetTotal())
	_, err = catRepo.Get(ctx, &catalogV1.GetCategoryRequest{QueryBy: &catalogV1.GetCategoryRequest_Id{Id: catID}, Locale: trans.String("en-US")})
	require.NoError(t, err)
	_, err = catRepo.Get(ctx, &catalogV1.GetCategoryRequest{QueryBy: &catalogV1.GetCategoryRequest_Id{Id: catID}, Locale: trans.String("fr-FR")})
	require.NoError(t, err)
	_, err = catRepo.Update(ctx, &catalogV1.UpdateCategoryRequest{
		Id: catID,
		Data: &catalogV1.Category{
			SortOrder: trans.Ptr(uint32(2)),
			Translations: []*catalogV1.CategoryTranslation{
				{LanguageCode: trans.String("en-US"), Name: trans.String("Smartphones")},
			},
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"sort_order"}},
	})
	require.NoError(t, err)

	ctr, err := catRepo.CreateTranslation(ctx, &catalogV1.CreateCategoryTranslationRequest{
		Data: &catalogV1.CategoryTranslation{CategoryId: trans.Ptr(catID), LanguageCode: trans.String("zh-CN"), Name: trans.String("手机")},
	})
	require.NoError(t, err)
	_, err = catRepo.UpdateTranslation(ctx, &catalogV1.UpdateCategoryTranslationRequest{
		Id: ctr.GetId(), Data: &catalogV1.CategoryTranslation{CategoryId: trans.Ptr(catID), LanguageCode: trans.String("zh-CN"), Name: trans.String("智能手机")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)
	_, err = catRepo.GetTranslation(ctx, &catalogV1.GetCategoryRequest{QueryBy: &catalogV1.GetCategoryRequest_Id{Id: catID}, Locale: trans.String("zh-CN")})
	require.NoError(t, err)
	ctrs, err := catRepo.ListTranslations(ctx, catID)
	require.NoError(t, err)
	assert.Len(t, ctrs, 2)
	require.NoError(t, catRepo.DeleteTranslation(ctx, &catalogV1.DeleteCategoryTranslationRequest{QueryBy: &catalogV1.DeleteCategoryTranslationRequest_Id{Id: ctr.GetId()}}))

	// --- ProductRepo (skip Delete: deadlocks single-conn SQLite) ---
	prodTransRepo := NewProductTranslationRepo(env.bctx, env.entClient)
	prodRepo := NewProductRepo(env.bctx, env.entClient, prodTransRepo)

	_, err = prodRepo.List(ctx, nil)
	assert.Error(t, err)
	_, err = prodRepo.Get(ctx, nil)
	assert.Error(t, err)
	_, err = prodRepo.Create(ctx, nil)
	assert.Error(t, err)
	_, err = prodRepo.Create(ctx, &catalogV1.CreateProductRequest{Data: &catalogV1.Product{}})
	assert.Error(t, err)
	_, err = prodRepo.Update(ctx, nil)
	assert.Error(t, err)

	prod, err := prodRepo.Create(ctx, &catalogV1.CreateProductRequest{
		Data: &catalogV1.Product{
			BrandId:    trans.Ptr(bID),
			CategoryId: trans.Ptr(catID),
			Status:     catalogV1.Product_PRODUCT_STATUS_ACTIVE.Enum(),
			Translations: []*catalogV1.ProductTranslation{
				{LanguageCode: trans.String("en-US"), Name: trans.String("iPhone 16")},
			},
		},
	})
	require.NoError(t, err)
	pID := prod.GetId()

	pc, err := prodRepo.Count(ctx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, pc)
	pl, err := prodRepo.List(ctx, paging)
	require.NoError(t, err)
	assert.Equal(t, int64(1), pl.GetTotal())
	plKW, err := prodRepo.List(ctx, &paginationV1.PagingRequest{
		NoPaging:      trans.Bool(true),
		FilteringType: &paginationV1.PagingRequest_Query{Query: `{"name":"iPhone"}`},
	})
	require.NoError(t, err)
	assert.NotNil(t, plKW)

	_, err = prodRepo.Get(ctx, &catalogV1.GetProductRequest{QueryBy: &catalogV1.GetProductRequest_Id{Id: pID}, Locale: trans.String("en-US")})
	require.NoError(t, err)
	_, err = prodRepo.Get(ctx, &catalogV1.GetProductRequest{QueryBy: &catalogV1.GetProductRequest_Id{Id: pID}, Locale: trans.String("ja-JP")})
	require.NoError(t, err)
	_, err = prodRepo.Update(ctx, &catalogV1.UpdateProductRequest{
		Id: pID,
		Data: &catalogV1.Product{
			Translations: []*catalogV1.ProductTranslation{
				{LanguageCode: trans.String("en-US"), Name: trans.String("iPhone 16 Pro")},
			},
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"brand_id"}},
	})
	require.NoError(t, err)

	ptr, err := prodRepo.CreateTranslation(ctx, &catalogV1.CreateProductTranslationRequest{
		Data: &catalogV1.ProductTranslation{ProductId: trans.Ptr(pID), LanguageCode: trans.String("zh-CN"), Name: trans.String("苹果16")},
	})
	require.NoError(t, err)
	_, err = prodRepo.UpdateTranslation(ctx, &catalogV1.UpdateProductTranslationRequest{
		Id: ptr.GetId(), Data: &catalogV1.ProductTranslation{ProductId: trans.Ptr(pID), LanguageCode: trans.String("zh-CN"), Name: trans.String("苹果16Pro")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)
	_, err = prodRepo.GetTranslation(ctx, &catalogV1.GetProductRequest{QueryBy: &catalogV1.GetProductRequest_Id{Id: pID}, Locale: trans.String("zh-CN")})
	require.NoError(t, err)
	ptrs, err := prodRepo.ListTranslations(ctx, pID)
	require.NoError(t, err)
	assert.Len(t, ptrs, 2)
	require.NoError(t, prodRepo.DeleteTranslation(ctx, &catalogV1.DeleteProductTranslationRequest{QueryBy: &catalogV1.DeleteProductTranslationRequest_Id{Id: ptr.GetId()}}))
}

func TestMenuRepo_PaymentRepos_ScriptLogRepo(t *testing.T) {
	env := newSQLiteNativeEnv(t)
	ctx := env.ctx
	paging := &paginationV1.PagingRequest{NoPaging: trans.Bool(true)}

	// --- MenuRepo ---
	menuRepo := NewMenuRepo(env.bctx, env.entClient)
	_, err := menuRepo.List(ctx, nil, false)
	assert.Error(t, err)
	_, err = menuRepo.Get(ctx, nil)
	assert.Error(t, err)
	assert.Error(t, menuRepo.Create(ctx, nil))
	assert.Error(t, menuRepo.Update(ctx, nil))
	assert.Error(t, menuRepo.Delete(ctx, nil))

	require.NoError(t, menuRepo.Create(ctx, &permissionV1.CreateMenuRequest{
		Data: &permissionV1.Menu{
			Name:   trans.String("Dashboard"),
			Path:   trans.String("/dashboard"),
			Type:   permissionV1.Menu_CATALOG.Enum(),
			Status: permissionV1.Menu_ON.Enum(),
			Meta:   &permissionV1.MenuMeta{Title: trans.String("Dash"), Order: trans.Ptr(int32(1))},
		},
	}))
	mc, err := menuRepo.Count(ctx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, mc)
	ml, err := menuRepo.List(ctx, paging, false)
	require.NoError(t, err)
	mID := ml.GetItems()[0].GetId()
	_, err = menuRepo.List(ctx, paging, true)
	require.NoError(t, err)
	_, err = menuRepo.Get(ctx, &permissionV1.GetMenuRequest{QueryBy: &permissionV1.GetMenuRequest_Id{Id: mID}})
	require.NoError(t, err)
	require.NoError(t, menuRepo.Update(ctx, &permissionV1.UpdateMenuRequest{
		Id:         mID,
		Data:       &permissionV1.Menu{Name: trans.String("Dashboard V2"), Meta: &permissionV1.MenuMeta{Title: trans.String("Dash2")}},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name", "meta"}},
	}))
	require.NoError(t, menuRepo.Delete(ctx, &permissionV1.DeleteMenuRequest{QueryBy: &permissionV1.DeleteMenuRequest_Id{Id: mID}}))

	// --- PaymentTransactionRepo ---
	ptRepo := NewPaymentTransactionRepo(env.bctx, env.entClient)
	_, err = ptRepo.List(ctx, nil)
	assert.Error(t, err)
	_, err = ptRepo.Get(ctx, nil)
	assert.Error(t, err)
	assert.Error(t, ptRepo.Create(ctx, nil))
	assert.Error(t, ptRepo.Update(ctx, nil))
	assert.Error(t, ptRepo.Delete(ctx, nil))

	require.NoError(t, ptRepo.Create(ctx, &paymentV1.CreatePaymentTransactionRequest{
		Data: &paymentV1.PaymentTransaction{OrderId: trans.Ptr(int64(1)), Amount: trans.Ptr(int64(100))},
	}))
	ptc, err := ptRepo.Count(ctx, paging)
	require.NoError(t, err)
	assert.Equal(t, 1, ptc)
	ptl, err := ptRepo.List(ctx, paging)
	require.NoError(t, err)
	ptID := ptl.GetItems()[0].GetId()
	_, err = ptRepo.Get(ctx, &paymentV1.GetPaymentTransactionRequest{QueryBy: &paymentV1.GetPaymentTransactionRequest_Id{Id: ptID}})
	require.NoError(t, err)
	require.NoError(t, ptRepo.Update(ctx, &paymentV1.UpdatePaymentTransactionRequest{
		Id: ptID, Data: &paymentV1.PaymentTransaction{Amount: trans.Ptr(int64(200))}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"amount"}},
	}))
	require.NoError(t, ptRepo.Delete(ctx, &paymentV1.DeletePaymentTransactionRequest{QueryBy: &paymentV1.DeletePaymentTransactionRequest_Id{Id: ptID}}))

	// --- PaymentRefundRepo ---
	prRepo := NewPaymentRefundRepo(env.bctx, env.entClient)
	_, err = prRepo.List(ctx, nil)
	assert.Error(t, err)
	_, err = prRepo.Get(ctx, nil)
	assert.Error(t, err)
	assert.Error(t, prRepo.Create(ctx, nil))
	assert.Error(t, prRepo.Update(ctx, nil))
	assert.Error(t, prRepo.Delete(ctx, nil))

	require.NoError(t, prRepo.Create(ctx, &paymentV1.CreatePaymentRefundRequest{
		Data: &paymentV1.PaymentRefund{TransactionId: trans.Ptr(int64(1)), Amount: trans.Ptr(int64(50))},
	}))
	prc, err := prRepo.Count(ctx, paging)
	require.NoError(t, err)
	assert.Equal(t, 1, prc)
	prl, err := prRepo.List(ctx, paging)
	require.NoError(t, err)
	prID := prl.GetItems()[0].GetId()
	_, err = prRepo.Get(ctx, &paymentV1.GetPaymentRefundRequest{QueryBy: &paymentV1.GetPaymentRefundRequest_Id{Id: prID}})
	require.NoError(t, err)
	require.NoError(t, prRepo.Update(ctx, &paymentV1.UpdatePaymentRefundRequest{
		Id: prID, Data: &paymentV1.PaymentRefund{Amount: trans.Ptr(int64(60))}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"amount"}},
	}))
	require.NoError(t, prRepo.Delete(ctx, &paymentV1.DeletePaymentRefundRequest{QueryBy: &paymentV1.DeletePaymentRefundRequest_Id{Id: prID}}))

	// --- ScriptLogRepo ---
	slRepo := NewScriptLogRepo(env.bctx, env.entClient)
	_, err = slRepo.List(ctx, nil)
	assert.Error(t, err)
	_, err = slRepo.List(ctx, &paginationV1.PagingRequest{NoPaging: trans.Bool(true)})
	require.NoError(t, err)
	_ = scriptV1.ScriptLog{}
}
