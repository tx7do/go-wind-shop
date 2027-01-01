package data

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	aiV1 "go-wind-shop/api/gen/go/ai/service/v1"
	dictV1 "go-wind-shop/api/gen/go/dict/service/v1"
	monitorAlertV1 "go-wind-shop/api/gen/go/monitor_alert/service/v1"
	notifyV1 "go-wind-shop/api/gen/go/notification/service/v1"
	"go-wind-shop/app/core/service/internal/data/ent/accesskey"
	"go-wind-shop/app/core/service/internal/data/ent/notificationdelivery"
)

func TestAccessKeyRepo_SystemAndSecret(t *testing.T) {
	env := newTestEntEnv(t)
	repo := NewAccessKeyRepo(env.bctx, env.entClient)

	ak, err := env.client.AccessKey.Create().
		SetTenantID(1).
		SetName("svc-key").
		SetAccessKey("ak_test_123").
		SetSecretHash("old_hash").
		SetStatus(accesskey.StatusOn).
		Save(env.ctx)
	require.NoError(t, err)

	require.NoError(t, repo.UpdateSecretHash(env.ctx, ak.ID, "new_hash"))
	got, err := repo.GetByAccessKeyBySystem(env.ctx, "ak_test_123")
	require.NoError(t, err)
	require.Equal(t, "new_hash", *got.SecretHash)

	repo.TouchLastUsedBySystem(env.ctx, ak.ID)
	updated, err := env.client.AccessKey.Get(env.ctx, ak.ID)
	require.NoError(t, err)
	require.NotNil(t, updated.LastUsedAt)

	_, err = repo.GetByAccessKeyBySystem(env.ctx, "missing_ak")
	require.Error(t, err)
}

func TestAiRepos_Coverage(t *testing.T) {
	env := newTestEntEnv(t)

	// AiAgentAppRepo
	agentRepo := NewAiAgentAppRepo(env.bctx, env.entClient)
	_, err := agentRepo.Get(env.ctx, 999)
	require.Error(t, err)
	_, err = agentRepo.GetEntityByID(env.ctx, 999)
	require.Error(t, err)

	app, err := env.client.AiAgentApp.Create().
		SetTenantID(1).
		SetName("SupportBot").
		SetEnabled(true).
		Save(env.ctx)
	require.NoError(t, err)
	dto, err := agentRepo.Get(env.ctx, app.ID)
	require.NoError(t, err)
	require.True(t, dto.GetEnabled())
	entApp, err := agentRepo.GetEntityByID(env.ctx, app.ID)
	require.NoError(t, err)
	require.Equal(t, app.ID, entApp.ID)

	// AiProviderRepo
	provRepo := NewAiProviderRepo(env.bctx, env.entClient)
	_, err = provRepo.GetEnabledDefault(env.ctx)
	require.Error(t, err)
	_, err = provRepo.GetApiKeyEncrypted(env.ctx, 999)
	require.Error(t, err)
	_, err = provRepo.GetEntityByID(env.ctx, 999)
	require.Error(t, err)

	// allowMissing create path
	err = provRepo.Update(env.ctx, &aiV1.UpdateAiProviderRequest{
		Id:           901,
		AllowMissing: trans.Ptr(true),
		Data: &aiV1.AiProvider{
			Id:        trans.Ptr(int64(901)),
			Name:      trans.Ptr("OpenAI Fallback"),
			ModelName: trans.Ptr("gpt-4o-mini"),
			IsEnabled: trans.Ptr(true),
			IsDefault: trans.Ptr(false),
		},
	})
	require.NoError(t, err)

	// Fallback to any enabled
	pFallback, err := provRepo.GetEnabledDefault(env.ctx)
	require.NoError(t, err)
	require.Equal(t, int64(901), pFallback.ID)
	keyStr, err := provRepo.GetApiKeyEncrypted(env.ctx, 901)
	require.NoError(t, err)
	require.Empty(t, keyStr)

	// Update existing + make default with api key
	require.NoError(t, provRepo.Update(env.ctx, &aiV1.UpdateAiProviderRequest{
		Id: 901,
		Data: &aiV1.AiProvider{
			ApiKey:    trans.Ptr("enc_secret"),
			IsDefault: trans.Ptr(true),
			LocalPort: trans.Ptr(int32(8080)),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"api_key", "is_default", "local_port"}},
	}))
	pDef, err := provRepo.GetEnabledDefault(env.ctx)
	require.NoError(t, err)
	require.Equal(t, int64(901), pDef.ID)
	keyStr, err = provRepo.GetApiKeyEncrypted(env.ctx, 901)
	require.NoError(t, err)
	require.Equal(t, "enc_secret", keyStr)
	entProv, err := provRepo.GetEntityByID(env.ctx, 901)
	require.NoError(t, err)
	require.Equal(t, int64(901), entProv.ID)

	// AiConversationRepo
	convRepo := NewAiConversationRepo(env.bctx, env.entClient)
	require.Nil(t, convRepo.ToDTO(nil))
	_, err = convRepo.GetEntityByID(env.ctx, 999)
	require.Error(t, err)
	conv, err := convRepo.Create(env.ctx, &aiV1.AiConversation{
		Title:      trans.Ptr("Hello"),
		ProviderId: trans.Ptr(int64(901)),
		UserId:     trans.Ptr(int64(1)),
		TenantId:   trans.Ptr(int64(1)),
	})
	require.NoError(t, err)
	require.NotNil(t, convRepo.ToDTO(conv))
	entConv, err := convRepo.GetEntityByID(env.ctx, conv.ID)
	require.NoError(t, err)
	require.Equal(t, conv.ID, entConv.ID)
	require.NoError(t, convRepo.TouchLastMessage(env.ctx, conv.ID))

	// AiMessageRepo
	msgRepo := NewAiMessageRepo(env.bctx, env.entClient)
	require.Nil(t, msgRepo.ToDTO(nil))
	_, err = msgRepo.GetEntityByID(env.ctx, 999)
	require.Error(t, err)
	m1, err := msgRepo.Create(env.ctx, &aiV1.AiMessage{
		ConversationId: trans.Ptr(conv.ID),
		Content:        trans.Ptr("hi"),
		UserId:         trans.Ptr(int64(1)),
		TenantId:       trans.Ptr(int64(1)),
	})
	require.NoError(t, err)
	m2, err := msgRepo.Create(env.ctx, &aiV1.AiMessage{
		ConversationId: trans.Ptr(conv.ID),
		Content:        trans.Ptr("hello back"),
		UserId:         trans.Ptr(int64(1)),
		TenantId:       trans.Ptr(int64(1)),
	})
	require.NoError(t, err)
	require.NotNil(t, msgRepo.ToDTO(m1))
	entMsg, err := msgRepo.GetEntityByID(env.ctx, m1.ID)
	require.NoError(t, err)
	require.Equal(t, m1.ID, entMsg.ID)
	recent, err := msgRepo.ListRecentByConversation(env.ctx, conv.ID, 0)
	require.NoError(t, err)
	require.Len(t, recent, 2)
	require.NoError(t, msgRepo.Delete(env.ctx, &aiV1.DeleteAiMessageRequest{
		QueryBy: &aiV1.DeleteAiMessageRequest_Id{Id: m2.ID},
	}))

	// AiUsageLogRepo
	usageRepo := NewAiUsageLogRepo(env.bctx, env.entClient)
	monthStart := time.Now().Add(-24 * time.Hour)
	_, err = env.client.AiUsageLog.Create().
		SetTenantID(1).
		SetUserID(7).
		SetProviderID(901).
		SetModelName("gpt-4o-mini").
		SetPromptTokens(100).
		SetCompletionTokens(50).
		SetTotalTokens(150).
		SetCreatedAt(time.Now()).
		Save(env.ctx)
	require.NoError(t, err)

	total, cnt, err := usageRepo.MonthStats(env.ctx, 1, monthStart)
	require.NoError(t, err)
	require.Equal(t, int64(150), total)
	require.Equal(t, int64(1), cnt)

	totalAll, cntAll, err := usageRepo.MonthStats(env.ctx, 0, monthStart)
	require.NoError(t, err)
	require.Equal(t, int64(150), totalAll)
	require.Equal(t, int64(1), cntAll)

	uTokens, err := usageRepo.UserTokensSince(env.ctx, 7, monthStart)
	require.NoError(t, err)
	require.Equal(t, int64(150), uTokens)

	breakdown, err := usageRepo.MonthBreakdown(env.ctx, 1, monthStart)
	require.NoError(t, err)
	require.Len(t, breakdown, 1)
	require.Equal(t, uint32(150), breakdown[0].TotalTokens)

	breakdownAll, err := usageRepo.MonthBreakdown(env.ctx, 0, monthStart)
	require.NoError(t, err)
	require.Len(t, breakdownAll, 1)
}

func TestApiRepo_Extra(t *testing.T) {
	env := newTestEntEnv(t)
	repo := NewApiRepo(env.bctx, env.entClient)

	exist, err := repo.IsExist(env.ctx, 1)
	require.NoError(t, err)
	require.False(t, exist)

	_, err = repo.GetApiByEndpoint(env.ctx, "", "GET")
	require.Error(t, err)
	_, err = repo.GetApiByEndpoint(env.ctx, "/none", "GET")
	require.Error(t, err)
	_, err = repo.GetApiByIDs(env.ctx, nil)
	require.Error(t, err)

	a, err := env.client.Api.Create().
		SetPath("/api/v1/test").
		SetMethod("GET").
		SetModule("test").
		Save(env.ctx)
	require.NoError(t, err)

	exist, err = repo.IsExist(env.ctx, a.ID)
	require.NoError(t, err)
	require.True(t, exist)

	dto, err := repo.GetApiByEndpoint(env.ctx, "/api/v1/test", "GET")
	require.NoError(t, err)
	require.Equal(t, a.ID, dto.GetId())

	list, err := repo.GetApiByIDs(env.ctx, []int64{a.ID})
	require.NoError(t, err)
	require.Len(t, list, 1)

	require.NoError(t, repo.Truncate(env.ctx))
	exist, err = repo.IsExist(env.ctx, a.ID)
	require.NoError(t, err)
	require.False(t, exist)
}

func TestDictRepos_Extra(t *testing.T) {
	env := newTestEntEnv(t)
	i18nRepo := NewDictEntryI18nRepo(env.bctx, env.entClient)
	entryRepo := NewDictEntryRepo(env.bctx, env.entClient, i18nRepo)
	typeRepo := NewDictTypeRepo(env.bctx, env.entClient, entryRepo)

	dt, err := env.client.DictType.Create().
		SetTypeCode("order_status").
		SetTypeName("Order Status").
		SetIsEnabled(true).
		Save(env.ctx)
	require.NoError(t, err)

	e1, err := env.client.DictEntry.Create().
		SetDictType(dt).
		SetEntryValue("paid").
		SetIsEnabled(true).
		SetSortOrder(1).
		Save(env.ctx)
	require.NoError(t, err)
	e2, err := env.client.DictEntry.Create().
		SetDictType(dt).
		SetEntryValue("shipped").
		SetIsEnabled(true).
		SetSortOrder(2).
		Save(env.ctx)
	require.NoError(t, err)

	// DictTypeRepo Count/count/IsExist
	cnt, err := typeRepo.count(env.ctx, nil)
	require.NoError(t, err)
	require.Equal(t, 1, cnt)
	cnt, err = typeRepo.Count(env.ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Equal(t, 1, cnt)
	exist, err := typeRepo.IsExist(env.ctx, dt.ID)
	require.NoError(t, err)
	require.True(t, exist)

	// DictEntryRepo Count/IsExist/ListByTypeCode
	ecnt, err := entryRepo.Count(env.ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Equal(t, 2, ecnt)
	exist, err = entryRepo.IsExist(env.ctx, e1.ID)
	require.NoError(t, err)
	require.True(t, exist)

	_, err = entryRepo.ListByTypeCode(env.ctx, nil)
	require.Error(t, err)
	byCode, err := entryRepo.ListByTypeCode(env.ctx, &dictV1.ListDictEntryByTypeCodeRequest{
		TypeCode: "order_status",
	})
	require.NoError(t, err)
	require.Len(t, byCode.Items, 2)

	// Delete & BatchDelete guards
	require.Error(t, entryRepo.Delete(env.ctx, 0))
	require.Error(t, entryRepo.BatchDelete(env.ctx, nil))
	require.NoError(t, entryRepo.Delete(env.ctx, e1.ID))
	require.NoError(t, entryRepo.BatchDelete(env.ctx, []int64{e2.ID}))

	// DictTypeRepo Delete & BatchDelete
	require.Error(t, typeRepo.Delete(env.ctx, 0))
	require.Error(t, typeRepo.BatchDelete(env.ctx, nil))
	dt2, err := env.client.DictType.Create().
		SetTypeCode("pay_method").
		SetTypeName("Pay Method").
		SetIsEnabled(true).
		Save(env.ctx)
	require.NoError(t, err)
	require.NoError(t, typeRepo.Delete(env.ctx, dt.ID))
	require.NoError(t, typeRepo.BatchDelete(env.ctx, []int64{dt2.ID}))
}

func TestTenantUsageRepo_Extra(t *testing.T) {
	env := newTestEntEnv(t)
	repo := NewTenantUsageRepo(env.bctx, env.entClient, nil)

	_, err := env.client.User.Create().
		SetUsername("usage_u1").
		SetTenantID(42).
		Save(env.ctx)
	require.NoError(t, err)
	_, err = env.client.File.Create().
		SetTenantID(42).
		SetFileName("a.png").
		SetSize(1024).
		Save(env.ctx)
	require.NoError(t, err)

	uCnt, err := repo.CountUsersInTenant(env.ctx, 42)
	require.NoError(t, err)
	require.Equal(t, int64(1), uCnt)

	storage, err := repo.SumStorageInTenant(env.ctx, 42)
	require.NoError(t, err)
	require.Equal(t, int64(1024), storage)
}

func TestMonitorAndNotificationRepos_Extra(t *testing.T) {
	env := newTestEntEnv(t)

	// MonitorAlertRuleRepo
	alertRepo := NewMonitorAlertRuleRepo(env.bctx, env.entClient)
	_, err := alertRepo.Get(env.ctx, 0)
	require.Error(t, err)
	_, err = alertRepo.Get(env.ctx, 999)
	require.Error(t, err)
	id, err := alertRepo.Create(env.ctx, &monitorAlertV1.MonitorAlertRule{
		Name:      trans.Ptr("High Error Rate"),
		IsEnabled: trans.Ptr(true),
		Threshold: trans.Ptr(float64(5.0)),
	}, 1)
	require.NoError(t, err)
	rule, err := alertRepo.Get(env.ctx, id)
	require.NoError(t, err)
	require.Equal(t, "High Error Rate", rule.GetName())
	enabled, err := alertRepo.ListEnabled(env.ctx)
	require.NoError(t, err)
	require.Len(t, enabled, 1)
	now := time.Now()
	val := 12.5
	require.NoError(t, alertRepo.MarkFiring(env.ctx, id, true, &val, &now))

	// NotificationDeliveryRepo
	delRepo := NewNotificationDeliveryRepo(env.bctx, env.entClient)
	_, err = delRepo.Get(env.ctx, 0)
	require.Error(t, err)
	_, err = delRepo.Get(env.ctx, 999)
	require.Error(t, err)
	require.Error(t, delRepo.MarkResult(env.ctx, 0, nil))
	require.Error(t, delRepo.MarkAttempted(env.ctx, 0, 1))
	_, err = delRepo.SweepStaleSending(env.ctx, time.Now(), "timeout", 0)
	require.Error(t, err)

	dRow, err := env.client.NotificationDelivery.Create().
		SetStatus(notificationdelivery.StatusSending).
		SetCreatedAt(time.Now().Add(-2 * time.Hour)).
		Save(env.ctx)
	require.NoError(t, err)
	dDTO, err := delRepo.Get(env.ctx, dRow.ID)
	require.NoError(t, err)
	require.Equal(t, dRow.ID, dDTO.GetId())
	require.NoError(t, delRepo.MarkAttempted(env.ctx, dRow.ID, 2))
	swept, err := delRepo.SweepStaleSending(env.ctx, time.Now().Add(-1*time.Hour), "stale", 10)
	require.NoError(t, err)
	require.Equal(t, 1, swept)

	attempts := int64(3)
	provID := "msg_123"
	require.NoError(t, delRepo.MarkResult(env.ctx, dRow.ID, &DeliveryOutcome{
		Status:     notifyV1.DeliveryStatus_SENT,
		LastError:  "",
		Attempts:   &attempts,
		SentAt:     &now,
		ProviderID: &provID,
	}))

	// NotificationPreferenceRepo
	prefRepo := NewNotificationPreferenceRepo(env.bctx, env.entClient)
	_, err = prefRepo.Upsert(env.ctx, 1, nil, 1)
	require.Error(t, err)
	p1, err := prefRepo.Upsert(env.ctx, 1, &notifyV1.UpdateNotificationPreferenceRequest{
		QuietEnabled:     trans.Ptr(true),
		QuietStartMinute: trans.Ptr(int32(1320)),
		QuietEndMinute:   trans.Ptr(int32(420)),
		MutedCategoryIds: []int64{1, 2},
	}, 1)
	require.NoError(t, err)
	require.True(t, p1.GetQuietEnabled())
	p2, err := prefRepo.Upsert(env.ctx, 1, &notifyV1.UpdateNotificationPreferenceRequest{
		QuietEnabled:     trans.Ptr(false),
		MutedCategoryIds: []int64{3},
	}, 0)
	require.NoError(t, err)
	require.False(t, p2.GetQuietEnabled())

	// NotificationRuleRepo
	nRuleRepo := NewNotificationRuleRepo(env.bctx, env.entClient)
	_, err = nRuleRepo.Get(env.ctx, 0)
	require.Error(t, err)
	_, err = nRuleRepo.Get(env.ctx, 999)
	require.Error(t, err)
	nr, err := nRuleRepo.GetByEventType(env.ctx, notifyV1.EventType_EVENT_TYPE_UNSPECIFIED)
	require.NoError(t, err)
	require.Nil(t, nr)
	nrID, err := nRuleRepo.Create(env.ctx, &notifyV1.NotificationRule{
		EventType: trans.Ptr(notifyV1.EventType_INTERNAL_MESSAGE),
		Channel:   trans.Ptr(notifyV1.Channel_EMAIL),
		IsEnabled: trans.Ptr(true),
	}, 1)
	require.NoError(t, err)
	gotNR, err := nRuleRepo.Get(env.ctx, nrID)
	require.NoError(t, err)
	require.Equal(t, nrID, gotNR.GetId())
	gotNRByEv, err := nRuleRepo.GetByEventType(env.ctx, notifyV1.EventType_INTERNAL_MESSAGE)
	require.NoError(t, err)
	require.NotNil(t, gotNRByEv)
	require.Error(t, nRuleRepo.Delete(env.ctx, 0))
	require.NoError(t, nRuleRepo.Delete(env.ctx, nrID))

	// NotificationTemplateRepo
	tplRepo := NewNotificationTemplateRepo(env.bctx, env.entClient)
	_, err = tplRepo.Get(env.ctx, 0)
	require.Error(t, err)
	_, err = tplRepo.Get(env.ctx, 999)
	require.Error(t, err)
	gotTpl, err := tplRepo.GetByCode(env.ctx, "")
	require.NoError(t, err)
	require.Nil(t, gotTpl)
	gotTpl, err = tplRepo.GetByCode(env.ctx, "missing")
	require.NoError(t, err)
	require.Nil(t, gotTpl)
	tplID, err := tplRepo.Create(env.ctx, &notifyV1.NotificationTemplate{
		Name:            trans.Ptr("Order Paid Template"),
		Code:            trans.Ptr("order_paid_email"),
		TitleTemplate:   trans.Ptr("Order Paid"),
		ContentTemplate: trans.Ptr("Thanks!"),
	}, 1)
	require.NoError(t, err)
	gotTpl, err = tplRepo.Get(env.ctx, tplID)
	require.NoError(t, err)
	require.Equal(t, "order_paid_email", gotTpl.GetCode())
	gotTpl, err = tplRepo.GetByCode(env.ctx, "order_paid_email")
	require.NoError(t, err)
	require.NotNil(t, gotTpl)
	_, err = tplRepo.Update(env.ctx, &notifyV1.UpdateNotificationTemplateRequest{
		Id: tplID,
		Data: &notifyV1.NotificationTemplate{
			TitleTemplate: trans.Ptr("Order Paid V2"),
		},
	}, 2)
	require.NoError(t, err)
	require.Error(t, tplRepo.Delete(env.ctx, 0))
	require.NoError(t, tplRepo.Delete(env.ctx, tplID))
}
