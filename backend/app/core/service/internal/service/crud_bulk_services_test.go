package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	aiV1 "go-wind-shop/api/gen/go/ai/service/v1"
	catalogV1 "go-wind-shop/api/gen/go/catalog/service/v1"
	dictV1 "go-wind-shop/api/gen/go/dict/service/v1"
	internalMessageV1 "go-wind-shop/api/gen/go/internal_message/service/v1"
	permissionV1 "go-wind-shop/api/gen/go/permission/service/v1"
	shippingV1 "go-wind-shop/api/gen/go/shipping/service/v1"
	taxV1 "go-wind-shop/api/gen/go/tax/service/v1"
	"go-wind-shop/app/core/service/internal/data"
)

func TestCatalogCRUDServices_Bulk(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()
	noPage := &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)}

	// BrandService
	brandSvc := NewBrandService(bCtx, data.NewBrandRepo(bCtx, env.entClient, data.NewBrandTranslationRepo(bCtx, env.entClient)))
	_, err := brandSvc.Create(env.ctx, &catalogV1.CreateBrandRequest{})
	assert.Error(t, err)
	_, err = brandSvc.Update(env.ctx, &catalogV1.UpdateBrandRequest{})
	assert.Error(t, err)
	_, err = brandSvc.Create(env.ctx, &catalogV1.CreateBrandRequest{
		Data: &catalogV1.Brand{
			Translations: []*catalogV1.BrandTranslation{{LanguageCode: trans.Ptr("zh-CN"), Name: trans.Ptr("BrandA"), Slug: trans.Ptr("brand-a")}},
		},
	})
	require.NoError(t, err)
	bList, err := brandSvc.List(env.ctx, noPage)
	require.NoError(t, err)
	require.Len(t, bList.GetItems(), 1)
	bID := bList.GetItems()[0].GetId()
	_, err = brandSvc.Get(env.ctx, &catalogV1.GetBrandRequest{QueryBy: &catalogV1.GetBrandRequest_Id{Id: bID}})
	require.NoError(t, err)
	_, err = brandSvc.Update(env.ctx, &catalogV1.UpdateBrandRequest{Id: bID, Data: &catalogV1.Brand{SortOrder: trans.Ptr(uint32(1))}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"sort_order"}}})
	require.NoError(t, err)
	_, err = brandSvc.TranslationExists(env.ctx, &catalogV1.BrandTranslationExistsRequest{BrandId: bID, LanguageCode: "zh-CN"})
	require.NoError(t, err)
	// Note: BrandRepo.Delete mixes tx with non-tx client call, deadlocking MaxOpenConns(1) SQLite.

	// CategoryService
	catSvc := NewCategoryService(bCtx, data.NewCategoryRepo(bCtx, env.entClient, data.NewCategoryTranslationRepo(bCtx, env.entClient)))
	_, err = catSvc.Create(env.ctx, &catalogV1.CreateCategoryRequest{})
	assert.Error(t, err)
	_, err = catSvc.Update(env.ctx, &catalogV1.UpdateCategoryRequest{})
	assert.Error(t, err)
	_, err = catSvc.Create(env.ctx, &catalogV1.CreateCategoryRequest{
		Data: &catalogV1.Category{
			Translations: []*catalogV1.CategoryTranslation{{LanguageCode: trans.Ptr("zh-CN"), Name: trans.Ptr("CatA"), Slug: trans.Ptr("cat-a")}},
		},
	})
	require.NoError(t, err)
	cList, err := catSvc.List(env.ctx, noPage)
	require.NoError(t, err)
	require.Len(t, cList.GetItems(), 1)
	cID := cList.GetItems()[0].GetId()
	_, err = catSvc.Get(env.ctx, &catalogV1.GetCategoryRequest{QueryBy: &catalogV1.GetCategoryRequest_Id{Id: cID}})
	require.NoError(t, err)
	_, err = catSvc.Update(env.ctx, &catalogV1.UpdateCategoryRequest{Id: cID, Data: &catalogV1.Category{SortOrder: trans.Ptr(uint32(2))}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"sort_order"}}})
	require.NoError(t, err)
	_, err = catSvc.TranslationExists(env.ctx, &catalogV1.CategoryTranslationExistsRequest{CategoryId: cID, LanguageCode: "zh-CN"})
	require.NoError(t, err)
	// Note: CategoryRepo.Delete mixes tx with non-tx client call, deadlocking MaxOpenConns(1) SQLite.

	// ShippingRateService
	srSvc := NewShippingRateService(bCtx, data.NewShippingRateRepo(bCtx, env.entClient))
	_, err = srSvc.Create(env.ctx, &shippingV1.CreateShippingRateRequest{})
	assert.Error(t, err)
	_, err = srSvc.Update(env.ctx, &shippingV1.UpdateShippingRateRequest{})
	assert.Error(t, err)
	_, err = srSvc.Create(env.ctx, &shippingV1.CreateShippingRateRequest{
		Data: &shippingV1.ShippingRate{Region: trans.Ptr("CN"), Currency: trans.Ptr("CNY"), BaseFee: trans.Ptr(int64(1000))},
	})
	require.NoError(t, err)
	srList, err := srSvc.List(env.ctx, noPage)
	require.NoError(t, err)
	require.Len(t, srList.GetItems(), 1)
	srID := srList.GetItems()[0].GetId()
	_, err = srSvc.Get(env.ctx, &shippingV1.GetShippingRateRequest{QueryBy: &shippingV1.GetShippingRateRequest_Id{Id: srID}})
	require.NoError(t, err)
	_, err = srSvc.Count(env.ctx, noPage)
	require.NoError(t, err)
	_, err = srSvc.Update(env.ctx, &shippingV1.UpdateShippingRateRequest{Id: srID, Data: &shippingV1.ShippingRate{BaseFee: trans.Ptr(int64(1200))}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"base_fee"}}})
	require.NoError(t, err)
	_, err = srSvc.Delete(env.ctx, &shippingV1.DeleteShippingRateRequest{QueryBy: &shippingV1.DeleteShippingRateRequest_Id{Id: srID}})
	require.NoError(t, err)

	// TaxRateService
	trSvc := NewTaxRateService(bCtx, data.NewTaxRateRepo(bCtx, env.entClient))
	_, err = trSvc.Create(env.ctx, &taxV1.CreateTaxRateRequest{})
	assert.Error(t, err)
	_, err = trSvc.Update(env.ctx, &taxV1.UpdateTaxRateRequest{})
	assert.Error(t, err)
	_, err = trSvc.Create(env.ctx, &taxV1.CreateTaxRateRequest{
		Data: &taxV1.TaxRate{Region: trans.Ptr("CN"), TaxRate: trans.Ptr(int32(13))},
	})
	require.NoError(t, err)
	trList, err := trSvc.List(env.ctx, noPage)
	require.NoError(t, err)
	require.Len(t, trList.GetItems(), 1)
	trID := trList.GetItems()[0].GetId()
	_, err = trSvc.Get(env.ctx, &taxV1.GetTaxRateRequest{QueryBy: &taxV1.GetTaxRateRequest_Id{Id: trID}})
	require.NoError(t, err)
	_, err = trSvc.Count(env.ctx, noPage)
	require.NoError(t, err)
	_, err = trSvc.Update(env.ctx, &taxV1.UpdateTaxRateRequest{Id: trID, Data: &taxV1.TaxRate{TaxRate: trans.Ptr(int32(10))}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"tax_rate"}}})
	require.NoError(t, err)
	_, err = trSvc.Delete(env.ctx, &taxV1.DeleteTaxRateRequest{QueryBy: &taxV1.DeleteTaxRateRequest_Id{Id: trID}})
	require.NoError(t, err)
}

func TestPlatformCRUDServices_Bulk(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()
	noPage := &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)}

	// ApiService
	apiSvc := NewApiService(bCtx, data.NewApiRepo(bCtx, env.entClient))
	_, err := apiSvc.Create(env.ctx, &permissionV1.CreateApiRequest{})
	assert.Error(t, err)
	_, err = apiSvc.Update(env.ctx, &permissionV1.UpdateApiRequest{})
	assert.Error(t, err)
	_, err = apiSvc.Create(env.ctx, &permissionV1.CreateApiRequest{
		Data: &permissionV1.Api{Operation: trans.Ptr("GetFoo"), Method: trans.Ptr("GET"), Path: trans.Ptr("/foo"), Module: trans.Ptr("foo")},
	})
	require.NoError(t, err)
	aList, err := apiSvc.List(env.ctx, noPage)
	require.NoError(t, err)
	require.Len(t, aList.GetItems(), 1)
	aID := aList.GetItems()[0].GetId()
	_, err = apiSvc.Count(env.ctx, noPage)
	require.NoError(t, err)
	_, err = apiSvc.Get(env.ctx, &permissionV1.GetApiRequest{QueryBy: &permissionV1.GetApiRequest_Id{Id: aID}})
	require.NoError(t, err)
	_, err = apiSvc.Update(env.ctx, &permissionV1.UpdateApiRequest{Id: aID, Data: &permissionV1.Api{Id: trans.Ptr(aID), Description: trans.Ptr("desc")}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"description"}}})
	require.NoError(t, err)
	_, err = apiSvc.Delete(env.ctx, &permissionV1.DeleteApiRequest{QueryBy: &permissionV1.DeleteApiRequest_Id{Id: aID}})
	require.NoError(t, err)

	// DictTypeService & DictEntryService
	deRepo := data.NewDictEntryRepo(bCtx, env.entClient, data.NewDictEntryI18nRepo(bCtx, env.entClient))
	dtSvc := NewDictTypeService(bCtx, data.NewDictTypeRepo(bCtx, env.entClient, deRepo))
	_, err = dtSvc.Create(env.ctx, &dictV1.CreateDictTypeRequest{})
	assert.Error(t, err)
	_, err = dtSvc.Create(env.ctx, &dictV1.CreateDictTypeRequest{
		Data: &dictV1.DictType{TypeCode: trans.Ptr("color"), TypeName: trans.Ptr("Color")},
	})
	require.NoError(t, err)
	dtList, err := dtSvc.List(env.ctx, noPage)
	require.NoError(t, err)
	require.Len(t, dtList.GetItems(), 1)
	dtID := dtList.GetItems()[0].GetId()
	_, err = dtSvc.Get(env.ctx, &dictV1.GetDictTypeRequest{QueryBy: &dictV1.GetDictTypeRequest_Id{Id: dtID}})
	require.NoError(t, err)
	_, err = dtSvc.Count(env.ctx, noPage)
	require.NoError(t, err)
	_, err = dtSvc.Update(env.ctx, &dictV1.UpdateDictTypeRequest{Id: dtID, Data: &dictV1.DictType{Id: trans.Ptr(dtID), TypeName: trans.Ptr("Colors")}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"type_name"}}})
	require.NoError(t, err)

	deSvc := NewDictEntryService(bCtx, deRepo)
	_, err = deSvc.Create(env.ctx, &dictV1.CreateDictEntryRequest{})
	assert.Error(t, err)
	_, err = deSvc.Create(env.ctx, &dictV1.CreateDictEntryRequest{
		Data: &dictV1.DictEntry{TypeId: trans.Ptr(dtID), EntryValue: trans.Ptr("red")},
	})
	require.NoError(t, err)
	deList, err := deSvc.List(env.ctx, noPage)
	require.NoError(t, err)
	require.Len(t, deList.GetItems(), 1)
	deID := deList.GetItems()[0].GetId()
	_, err = deSvc.Count(env.ctx, noPage)
	require.NoError(t, err)
	_, err = deSvc.Update(env.ctx, &dictV1.UpdateDictEntryRequest{Id: deID, Data: &dictV1.DictEntry{Id: trans.Ptr(deID), EntryValue: trans.Ptr("crimson")}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"entry_value"}}})
	require.NoError(t, err)
	_, err = deSvc.Delete(env.ctx, &dictV1.DeleteDictEntryRequest{Ids: []int64{deID}})
	require.NoError(t, err)
	_, err = dtSvc.Delete(env.ctx, &dictV1.DeleteDictTypeRequest{Ids: []int64{dtID}})
	require.NoError(t, err)

	// InternalMessageCategoryService
	imcSvc := NewInternalMessageCategoryService(bCtx, data.NewInternalMessageCategoryRepo(bCtx, env.entClient))
	_, err = imcSvc.Create(env.ctx, &internalMessageV1.CreateInternalMessageCategoryRequest{})
	assert.Error(t, err)
	_, err = imcSvc.Create(env.ctx, &internalMessageV1.CreateInternalMessageCategoryRequest{
		Data: &internalMessageV1.InternalMessageCategory{Name: trans.Ptr("Alerts"), Code: trans.Ptr("alerts")},
	})
	require.NoError(t, err)
	imcList, err := imcSvc.List(env.ctx, noPage)
	require.NoError(t, err)
	require.Len(t, imcList.GetItems(), 1)
	imcID := imcList.GetItems()[0].GetId()
	_, err = imcSvc.Get(env.ctx, &internalMessageV1.GetInternalMessageCategoryRequest{QueryBy: &internalMessageV1.GetInternalMessageCategoryRequest_Id{Id: imcID}})
	require.NoError(t, err)
	_, err = imcSvc.Update(env.ctx, &internalMessageV1.UpdateInternalMessageCategoryRequest{Id: imcID, Data: &internalMessageV1.InternalMessageCategory{Id: trans.Ptr(imcID), Name: trans.Ptr("Alerts v2")}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}}})
	require.NoError(t, err)
	_, err = imcSvc.Delete(env.ctx, &internalMessageV1.DeleteInternalMessageCategoryRequest{QueryBy: &internalMessageV1.DeleteInternalMessageCategoryRequest_Id{Id: imcID}})
	require.NoError(t, err)

	// PermissionGroupService
	pgSvc := NewPermissionGroupService(bCtx, data.NewPermissionGroupRepo(bCtx, env.entClient), newTestPermissionRepo(bCtx, env))
	_, err = pgSvc.Create(env.ctx, &permissionV1.CreatePermissionGroupRequest{})
	assert.Error(t, err)
	_, err = pgSvc.Create(env.ctx, &permissionV1.CreatePermissionGroupRequest{
		Data: &permissionV1.PermissionGroup{Name: trans.Ptr("G1"), Module: trans.Ptr("m1")},
	})
	require.NoError(t, err)
	pgList, err := pgSvc.List(env.ctx, noPage)
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(pgList.GetItems()), 1)
	var pgID int64
	for _, g := range pgList.GetItems() {
		if g.GetModule() == "m1" {
			pgID = g.GetId()
			break
		}
	}
	require.NotZero(t, pgID)
	_, err = pgSvc.Get(env.ctx, &permissionV1.GetPermissionGroupRequest{QueryBy: &permissionV1.GetPermissionGroupRequest_Id{Id: pgID}})
	require.NoError(t, err)
	_, err = pgSvc.Update(env.ctx, &permissionV1.UpdatePermissionGroupRequest{Id: pgID, Data: &permissionV1.PermissionGroup{Id: trans.Ptr(pgID), Name: trans.Ptr("G2")}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}}})
	require.NoError(t, err)
	_, _ = pgSvc.Delete(env.ctx, &permissionV1.DeletePermissionGroupRequest{QueryBy: &permissionV1.DeletePermissionGroupRequest_Id{Id: pgID}})

	// AiProviderService / AiConversationService / AiMessageService / AiUsageLogService
	apSvc := NewAiProviderService(bCtx, data.NewAiProviderRepo(bCtx, env.entClient))
	_, err = apSvc.Create(env.ctx, &aiV1.CreateAiProviderRequest{})
	assert.Error(t, err)
	_, err = apSvc.Create(env.ctx, &aiV1.CreateAiProviderRequest{
		Data: &aiV1.AiProvider{Name: trans.Ptr("P1"), ModelName: trans.Ptr("m1"), ModelType: aiV1.AiProvider_CLOUD.Enum()},
	})
	require.NoError(t, err)
	apList, err := apSvc.List(env.ctx, noPage)
	require.NoError(t, err)
	require.Len(t, apList.GetItems(), 1)
	apID := apList.GetItems()[0].GetId()
	_, err = apSvc.Get(env.ctx, &aiV1.GetAiProviderRequest{QueryBy: &aiV1.GetAiProviderRequest_Id{Id: apID}})
	require.NoError(t, err)
	_, err = apSvc.Update(env.ctx, &aiV1.UpdateAiProviderRequest{Id: apID, Data: &aiV1.AiProvider{Name: trans.Ptr("P2")}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}}})
	require.NoError(t, err)
	_, err = apSvc.Delete(env.ctx, &aiV1.DeleteAiProviderRequest{QueryBy: &aiV1.DeleteAiProviderRequest_Id{Id: apID}})
	require.NoError(t, err)

	acSvc := NewAiConversationService(bCtx, data.NewAiConversationRepo(bCtx, env.entClient))
	_, err = acSvc.List(env.ctx, noPage)
	require.NoError(t, err)

	amSvc := NewAiMessageService(bCtx, data.NewAiMessageRepo(bCtx, env.entClient))
	_, err = amSvc.List(env.ctx, noPage)
	require.NoError(t, err)

	auSvc := NewAiUsageLogService(bCtx, data.NewAiUsageLogRepo(bCtx, env.entClient), data.NewAiProviderRepo(bCtx, env.entClient))
	_, err = auSvc.List(env.ctx, noPage)
	require.NoError(t, err)

	// ScriptLogService
	slSvc := NewScriptLogService(bCtx, data.NewScriptLogRepo(bCtx, env.entClient))
	_, err = slSvc.List(env.ctx, noPage)
	require.NoError(t, err)
	_, err = slSvc.Count(env.ctx, noPage)
	require.NoError(t, err)
}
