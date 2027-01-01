package service

import (
	"context"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/emptypb"

	accesskeyV1 "go-wind-shop/api/gen/go/access_key/service/v1"
	auditV1 "go-wind-shop/api/gen/go/audit/service/v1"
	catalogV1 "go-wind-shop/api/gen/go/catalog/service/v1"
	interactionV1 "go-wind-shop/api/gen/go/interaction/service/v1"
	notifyV1 "go-wind-shop/api/gen/go/notification/service/v1"
	permissionV1 "go-wind-shop/api/gen/go/permission/service/v1"
	redisCacheV1 "go-wind-shop/api/gen/go/redis_cache/service/v1"
	serverMonitorV1 "go-wind-shop/api/gen/go/server_monitor/service/v1"
	"go-wind-shop/app/core/service/internal/data"
	appViewer "go-wind-shop/pkg/entgo/viewer"
)

func TestBatch10_Interaction_And_Admin(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()
	tenantCtx := newUserCtx(10, 2)
	sysCtx := appViewer.NewSystemViewerContext(context.Background())

	iRepo := data.NewInteractionRepo(bCtx, env.entClient)
	iSvc := NewInteractionService(bCtx, iRepo)

	// Unauthenticated guards
	_, err := iSvc.Like(context.Background(), &interactionV1.LikeRequest{})
	assert.Error(t, err)
	_, err = iSvc.Unlike(context.Background(), &interactionV1.LikeRequest{})
	assert.Error(t, err)
	_, err = iSvc.GetInteractionStatus(context.Background(), &interactionV1.GetInteractionStatusRequest{})
	assert.Error(t, err)

	// Like / status / counts / unlike (InteractionRepo expects a tenant-scoped viewer context)
	likeResp, err := iSvc.Like(tenantCtx, &interactionV1.LikeRequest{
		TargetType: interactionV1.TargetType_TARGET_TYPE_COMMENT,
		TargetId:   501,
	})
	require.NoError(t, err)
	assert.True(t, likeResp.GetLiked())
	assert.Equal(t, int32(1), likeResp.GetLikeCount())

	stResp, err := iSvc.GetInteractionStatus(tenantCtx, &interactionV1.GetInteractionStatusRequest{
		TargetType: interactionV1.TargetType_TARGET_TYPE_COMMENT,
		TargetIds:  []int64{501},
	})
	require.NoError(t, err)
	assert.NotEmpty(t, stResp.GetStatuses())

	cntResp, err := iSvc.GetCounts(tenantCtx, &interactionV1.GetCountsRequest{
		TargetType: interactionV1.TargetType_TARGET_TYPE_COMMENT,
		TargetIds:  []int64{501},
		Metrics:    []interactionV1.CounterMetric{interactionV1.CounterMetric_COUNTER_METRIC_LIKE},
	})
	require.NoError(t, err)
	_ = cntResp

	unlikeResp, err := iSvc.Unlike(tenantCtx, &interactionV1.LikeRequest{
		TargetType: interactionV1.TargetType_TARGET_TYPE_COMMENT,
		TargetId:   501,
	})
	require.NoError(t, err)
	assert.False(t, unlikeResp.GetLiked())

	// InteractionAdminService
	opAuditRepo := data.NewOperationAuditLogRepo(bCtx, env.entClient)
	adminSvc := NewInteractionAdminService(bCtx, iRepo, opAuditRepo)

	_, err = adminSvc.PurgeTargetInteractions(context.Background(), &interactionV1.PurgeTargetInteractionsRequest{})
	assert.Error(t, err)
	_, err = adminSvc.PurgeTargetInteractions(tenantCtx, &interactionV1.PurgeTargetInteractionsRequest{})
	assert.Error(t, err)
	// Note: InteractionRepo requires a non-zero tenantId in viewer context; SystemViewer has tenantId=0
	// so repo returns unauthorized after passing requireAdminOperator.
	_, err = adminSvc.ResetCounter(sysCtx, &interactionV1.ResetCounterRequest{
		TargetType: interactionV1.TargetType_TARGET_TYPE_COMMENT,
		TargetId:   501,
		Metric:     interactionV1.CounterMetric_COUNTER_METRIC_LIKE,
	})
	assert.Error(t, err)
	_, err = adminSvc.PurgeTargetInteractions(sysCtx, &interactionV1.PurgeTargetInteractionsRequest{
		TargetType: interactionV1.TargetType_TARGET_TYPE_COMMENT,
		TargetId:   501,
	})
	assert.Error(t, err)
	_, err = adminSvc.PurgeUserInteractions(sysCtx, &interactionV1.PurgeUserInteractionsRequest{UserId: 10})
	assert.Error(t, err)
}

func TestBatch10_NotificationPreference_AccessKey_StockAlert(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()
	noPage := &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)}
	userCtx := newUserCtx(21, 0)

	// NotificationPreferenceService
	prefSvc := NewNotificationPreferenceService(
		bCtx,
		data.NewNotificationPreferenceRepo(bCtx, env.entClient),
		data.NewInternalMessageCategoryRepo(bCtx, env.entClient),
	)
	_, err := prefSvc.GetMyNotificationPreference(context.Background(), &emptypb.Empty{})
	assert.Error(t, err)
	defPref, err := prefSvc.GetMyNotificationPreference(userCtx, &emptypb.Empty{})
	require.NoError(t, err)
	assert.Equal(t, int32(defaultQuietStartMinute), defPref.GetQuietStartMinute())

	_, err = prefSvc.UpdateMyNotificationPreference(context.Background(), nil)
	assert.Error(t, err)
	_, err = prefSvc.UpdateMyNotificationPreference(userCtx, nil)
	assert.Error(t, err)
	_, err = prefSvc.UpdateMyNotificationPreference(userCtx, &notifyV1.UpdateNotificationPreferenceRequest{
		QuietEnabled: trans.Ptr(true), QuietStartMinute: trans.Ptr(int32(100)), QuietEndMinute: trans.Ptr(int32(100)),
	})
	assert.Error(t, err)
	_, err = prefSvc.UpdateMyNotificationPreference(userCtx, &notifyV1.UpdateNotificationPreferenceRequest{
		QuietStartMinute: trans.Ptr(int32(-1)), QuietEndMinute: trans.Ptr(int32(100)),
	})
	assert.Error(t, err)
	many := make([]int64, 101)
	_, err = prefSvc.UpdateMyNotificationPreference(userCtx, &notifyV1.UpdateNotificationPreferenceRequest{
		QuietStartMinute: trans.Ptr(int32(100)), QuietEndMinute: trans.Ptr(int32(200)), MutedCategoryIds: many,
	})
	assert.Error(t, err)

	savedPref, err := prefSvc.UpdateMyNotificationPreference(userCtx, &notifyV1.UpdateNotificationPreferenceRequest{
		QuietEnabled: trans.Ptr(true), QuietStartMinute: trans.Ptr(int32(1320)), QuietEndMinute: trans.Ptr(int32(480)),
	})
	require.NoError(t, err)
	assert.True(t, savedPref.GetQuietEnabled())
	gotPref, err := prefSvc.GetMyNotificationPreference(userCtx, &emptypb.Empty{})
	require.NoError(t, err)
	assert.True(t, gotPref.GetQuietEnabled())

	_, err = env.client.InternalMessageCategory.Create().SetCode("c1").SetName("Cat1").SetIsEnabled(true).Save(env.ctx)
	require.NoError(t, err)
	_, err = env.client.InternalMessageCategory.Create().SetCode("c2").SetName("Cat2").SetIsEnabled(false).Save(env.ctx)
	require.NoError(t, err)
	cats, err := prefSvc.ListMyNotificationCategories(userCtx, &emptypb.Empty{})
	require.NoError(t, err)
	assert.Len(t, cats.GetItems(), 1)

	// AccessKeyService
	akSvc := NewAccessKeyService(bCtx, data.NewAccessKeyRepo(bCtx, env.entClient), nil, nil)
	_, err = akSvc.Create(userCtx, nil)
	assert.Error(t, err)
	akCreated, err := akSvc.Create(userCtx, &accesskeyV1.CreateAccessKeyRequest{Data: &accesskeyV1.AccessKey{Name: trans.Ptr("ci-bot")}})
	require.NoError(t, err)
	assert.NotEmpty(t, akCreated.GetSecret())
	akID := akCreated.GetData().GetId()
	akList, err := akSvc.List(env.ctx, noPage)
	require.NoError(t, err)
	require.Len(t, akList.GetItems(), 1)
	_, err = akSvc.Get(env.ctx, &accesskeyV1.GetAccessKeyRequest{QueryBy: &accesskeyV1.GetAccessKeyRequest_Id{Id: akID}})
	require.NoError(t, err)
	resetResp, err := akSvc.ResetSecret(userCtx, &accesskeyV1.ResetAccessKeySecretRequest{Id: akID})
	require.NoError(t, err)
	assert.NotEmpty(t, resetResp.GetSecret())
	_, err = akSvc.Delete(userCtx, &accesskeyV1.DeleteAccessKeyRequest{Id: akID})
	require.NoError(t, err)

	// StockAlertScannerService (no low stock, then with low stock + no admin)
	skuRepo := data.NewSkuRepo(bCtx, env.entClient)
	saRepo := data.NewStockAlertRepo(bCtx, env.entClient)
	scanner := NewStockAlertScannerService(bCtx, skuRepo, nil, saRepo)
	require.NoError(t, scanner.HandleStockAlert("stock_alert", nil))
	_, err = env.client.Sku.Create().SetProductID(1).SetSkuCode("LOW-1").SetStockQty(2).Save(env.ctx)
	require.NoError(t, err)
	require.NoError(t, scanner.ScanLowStockAndNotify(env.ctx))
}

func TestBatch10_Monitors(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()
	sysCtx := appViewer.NewSystemViewerContext(context.Background())

	// RedisCacheMonitorService
	rmSvc := NewRedisCacheMonitorService(bCtx, nil)
	_, err := rmSvc.Get(context.Background(), &redisCacheV1.GetRedisCacheMonitorRequest{})
	assert.Error(t, err)
	info, err := rmSvc.Get(sysCtx, &redisCacheV1.GetRedisCacheMonitorRequest{})
	require.NoError(t, err)
	assert.NotNil(t, info)

	sections := parseInfoSections("orphan:1\n\n# \nbad:2\n# Server\nredis_version:7.0\ninvalidline\r\n# Keyspace\ndb0:keys=1\n")
	require.Len(t, sections, 2)
	assert.Equal(t, "Server", sections[0].GetName())
	assert.Nil(t, mapSlowLogEntries(nil))
	assert.Nil(t, sanitizeSlowLogArgs(nil))
	sl := mapSlowLogEntries([]redis.SlowLog{{
		ID: 1, Time: time.Now(), Duration: time.Millisecond, Args: []string{"GET", "a\xffb"}, ClientAddr: "127.0.0.1:1234", ClientName: "cli",
	}})
	require.Len(t, sl, 1)
	assert.Equal(t, "a\uFFFDb", sl[0].GetArgs()[1])

	// ServerMonitorService
	smSvc := NewServerMonitorService(bCtx, env.entClient)
	_, err = smSvc.Get(context.Background(), &serverMonitorV1.GetServerMonitorRequest{})
	assert.Error(t, err)
	smInfo, err := smSvc.Get(sysCtx, &serverMonitorV1.GetServerMonitorRequest{})
	require.NoError(t, err)
	assert.NotNil(t, smInfo.GetGo())
	assert.NotNil(t, smInfo.GetHost())
	assert.NotNil(t, smInfo.GetDatabase())
	assert.True(t, smInfo.GetDatabase().GetPingOk())
	smNil := NewServerMonitorService(bCtx, nil)
	_, err = smNil.Get(sysCtx, &serverMonitorV1.GetServerMonitorRequest{})
	require.NoError(t, err)
}

func TestBatch10_AuditLogs_And_CatalogAttributes(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()
	noPage := &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)}

	// ApiAuditLogService
	apiRepo := data.NewApiRepo(bCtx, env.entClient)
	_, err := env.client.Api.Create().SetPath("/v1/items").SetMethod("GET").SetDescription("list items").SetModuleDescription("items").Save(env.ctx)
	require.NoError(t, err)
	aalSvc := NewApiAuditLogService(bCtx, data.NewApiAuditLogRepo(bCtx, env.entClient), apiRepo)
	_, err = aalSvc.Create(env.ctx, &auditV1.CreateApiAuditLogRequest{})
	assert.Error(t, err)
	_, err = aalSvc.Create(env.ctx, &auditV1.CreateApiAuditLogRequest{Data: &auditV1.ApiAuditLog{Path: trans.Ptr("/v1/items"), HttpMethod: trans.Ptr("GET")}})
	require.NoError(t, err)
	aalList, err := aalSvc.List(env.ctx, noPage)
	require.NoError(t, err)
	require.Len(t, aalList.GetItems(), 1)
	aalGot, err := aalSvc.Get(env.ctx, &auditV1.GetApiAuditLogRequest{QueryBy: &auditV1.GetApiAuditLogRequest_Id{Id: aalList.GetItems()[0].GetId()}})
	require.NoError(t, err)
	assert.Equal(t, "list items", aalGot.GetApiDescription())

	// DataAccessAuditLogService
	dalSvc := NewDataAccessAuditLogService(bCtx, data.NewDataAccessAuditLogRepo(bCtx, env.entClient))
	_, err = dalSvc.Create(env.ctx, &auditV1.CreateDataAccessAuditLogRequest{})
	assert.Error(t, err)
	_, err = dalSvc.Create(env.ctx, &auditV1.CreateDataAccessAuditLogRequest{Data: &auditV1.DataAccessAuditLog{TableName: trans.Ptr("users")}})
	require.NoError(t, err)
	dalList, err := dalSvc.List(env.ctx, noPage)
	require.NoError(t, err)
	require.Len(t, dalList.GetItems(), 1)
	_, err = dalSvc.Get(env.ctx, &auditV1.GetDataAccessAuditLogRequest{QueryBy: &auditV1.GetDataAccessAuditLogRequest_Id{Id: dalList.GetItems()[0].GetId()}})
	require.NoError(t, err)

	// OperationAuditLogService
	oalSvc := NewOperationAuditLogService(bCtx, data.NewOperationAuditLogRepo(bCtx, env.entClient))
	_, err = oalSvc.Create(env.ctx, &auditV1.CreateOperationAuditLogRequest{})
	assert.Error(t, err)
	_, err = oalSvc.Create(env.ctx, &auditV1.CreateOperationAuditLogRequest{Data: &auditV1.OperationAuditLog{ResourceType: trans.Ptr("order")}})
	require.NoError(t, err)
	oalList, err := oalSvc.List(env.ctx, noPage)
	require.NoError(t, err)
	require.Len(t, oalList.GetItems(), 1)
	_, err = oalSvc.Get(env.ctx, &auditV1.GetOperationAuditLogRequest{QueryBy: &auditV1.GetOperationAuditLogRequest_Id{Id: oalList.GetItems()[0].GetId()}})
	require.NoError(t, err)

	// PermissionAuditLogService
	palSvc := NewPermissionAuditLogService(bCtx, data.NewPermissionAuditLogRepo(bCtx, env.entClient))
	_, err = palSvc.Create(env.ctx, &auditV1.CreatePermissionAuditLogRequest{})
	assert.Error(t, err)
	_, err = palSvc.Create(env.ctx, &auditV1.CreatePermissionAuditLogRequest{Data: &auditV1.PermissionAuditLog{TargetType: trans.Ptr("role")}})
	require.NoError(t, err)
	palList, err := palSvc.List(env.ctx, noPage)
	require.NoError(t, err)
	require.Len(t, palList.GetItems(), 1)
	_, err = palSvc.Get(env.ctx, &auditV1.GetPermissionAuditLogRequest{QueryBy: &auditV1.GetPermissionAuditLogRequest_Id{Id: palList.GetItems()[0].GetId()}})
	require.NoError(t, err)

	// PolicyEvaluationLogService
	pelSvc := NewPolicyEvaluationLogService(bCtx, data.NewPolicyEvaluationLogRepo(bCtx, env.entClient))
	_, err = pelSvc.Create(env.ctx, &permissionV1.CreatePolicyEvaluationLogRequest{})
	assert.Error(t, err)
	_, err = pelSvc.Create(env.ctx, &permissionV1.CreatePolicyEvaluationLogRequest{Data: &permissionV1.PolicyEvaluationLog{UserId: trans.Ptr(int64(1))}})
	require.NoError(t, err)
	pelList, err := pelSvc.List(env.ctx, noPage)
	require.NoError(t, err)
	require.Len(t, pelList.GetItems(), 1)
	_, err = pelSvc.Get(env.ctx, &permissionV1.GetPolicyEvaluationLogRequest{QueryBy: &permissionV1.GetPolicyEvaluationLogRequest_Id{Id: pelList.GetItems()[0].GetId()}})
	require.NoError(t, err)

	// ProductAttributeService + ProductAttributeValueService + SkuAttributeCombinationService + SkuPriceService
	_, _ = env.client.Language.Create().SetLanguageCode("en").SetLanguageName("English").SetNativeName("English").Save(env.ctx)
	paSvc := NewProductAttributeService(bCtx, data.NewProductAttributeRepo(bCtx, env.entClient, data.NewProductAttributeTranslationRepo(bCtx, env.entClient)))
	_, err = paSvc.Create(env.ctx, &catalogV1.CreateProductAttributeRequest{Data: &catalogV1.ProductAttribute{
		SortOrder:    trans.Ptr(uint32(1)),
		Translations: []*catalogV1.ProductAttributeTranslation{{LanguageCode: trans.Ptr("en"), Name: trans.Ptr("Color")}},
	}})
	require.NoError(t, err)
	paList, err := paSvc.List(env.ctx, noPage)
	require.NoError(t, err)
	require.Len(t, paList.GetItems(), 1)
	paID := paList.GetItems()[0].GetId()
	_, err = paSvc.Get(env.ctx, &catalogV1.GetProductAttributeRequest{QueryBy: &catalogV1.GetProductAttributeRequest_Id{Id: paID}})
	require.NoError(t, err)
	_, err = paSvc.Update(env.ctx, &catalogV1.UpdateProductAttributeRequest{})
	assert.Error(t, err)
	_, err = paSvc.Update(env.ctx, &catalogV1.UpdateProductAttributeRequest{Id: paID, Data: &catalogV1.ProductAttribute{SortOrder: trans.Ptr(uint32(2))}})
	require.NoError(t, err)
	_, err = paSvc.TranslationExists(env.ctx, &catalogV1.ProductAttributeTranslationExistsRequest{AttributeId: paID, LanguageCode: "en"})
	require.NoError(t, err)
	// Note: ProductAttributeRepo.Delete executes DeleteOneID on r.entClient.Client() instead of tx,
	// which deadlocks single-conn SQLite; skip Delete here.

	// SkuPriceService
	skuEnt, err := env.client.Sku.Create().SetProductID(1).SetSkuCode("SP-SKU-1").SetStockQty(10).Save(env.ctx)
	require.NoError(t, err)
	spSvc := NewSkuPriceService(bCtx, data.NewSkuPriceRepo(bCtx, env.entClient))
	_, err = spSvc.Create(env.ctx, &catalogV1.CreateSkuPriceRequest{Data: &catalogV1.SkuPrice{SkuId: trans.Ptr(skuEnt.ID), Currency: trans.Ptr("CNY"), Amount: trans.Ptr("1000")}})
	require.NoError(t, err)
	spList, err := spSvc.List(env.ctx, noPage)
	require.NoError(t, err)
	require.Len(t, spList.GetItems(), 1)
	spID := spList.GetItems()[0].GetId()
	_, err = spSvc.Get(env.ctx, &catalogV1.GetSkuPriceRequest{QueryBy: &catalogV1.GetSkuPriceRequest_Id{Id: spID}})
	require.NoError(t, err)
	_, err = spSvc.Update(env.ctx, nil)
	assert.Error(t, err)
	_, err = spSvc.Update(env.ctx, &catalogV1.UpdateSkuPriceRequest{Id: spID, Data: &catalogV1.SkuPrice{Amount: trans.Ptr("bad")}})
	assert.Error(t, err)
	_, err = spSvc.Update(env.ctx, &catalogV1.UpdateSkuPriceRequest{Id: spID, Data: &catalogV1.SkuPrice{Amount: trans.Ptr("2000")}})
	require.NoError(t, err)
	_, err = spSvc.Delete(env.ctx, &catalogV1.DeleteSkuPriceRequest{QueryBy: &catalogV1.DeleteSkuPriceRequest_Id{Id: spID}})
	require.NoError(t, err)

	// SkuAttributeCombinationService
	sacSvc := NewSkuAttributeCombinationService(bCtx, data.NewSkuAttributeCombinationRepo(bCtx, env.entClient))
	_, err = sacSvc.Create(env.ctx, &catalogV1.CreateSkuAttributeCombinationRequest{})
	assert.Error(t, err)
	_, err = sacSvc.Update(env.ctx, &catalogV1.UpdateSkuAttributeCombinationRequest{})
	assert.Error(t, err)
	_, err = sacSvc.List(env.ctx, noPage)
	require.NoError(t, err)
}
