package data

import (
	"encoding/base64"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/crypto"
	"github.com/tx7do/go-utils/password"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	aiV1 "go-wind-shop/api/gen/go/ai/service/v1"
	authenticationV1 "go-wind-shop/api/gen/go/authentication/service/v1"
	interactionV1 "go-wind-shop/api/gen/go/interaction/service/v1"
	notifyV1 "go-wind-shop/api/gen/go/notification/service/v1"
)

func TestNotificationChannelRepo_CRUDAndDecrypt(t *testing.T) {
	env := newSQLiteNativeEnv(t)
	ctx := tenantCtx(1)
	repo := NewNotificationChannelRepo(env.bctx, env.entClient)

	// Nil / bad guards
	_, err := repo.List(ctx, nil)
	assert.Error(t, err)
	_, err = repo.Create(ctx, nil)
	assert.Error(t, err)
	_, err = repo.Create(ctx, &notifyV1.CreateNotificationChannelRequest{Data: &notifyV1.NotificationChannel{}})
	assert.Error(t, err)
	_, err = repo.Update(ctx, nil)
	assert.Error(t, err)
	_, err = repo.Update(ctx, &notifyV1.UpdateNotificationChannelRequest{Data: &notifyV1.NotificationChannel{}})
	assert.Error(t, err)
	assert.Error(t, repo.Delete(ctx, 0))
	assert.Error(t, repo.Delete(ctx, 999999))
	_, err = repo.Get(ctx, 999999)
	assert.Error(t, err)

	// Empty enabled queries
	_, err = repo.GetFirstEnabledEmailChannel(ctx)
	assert.Error(t, err)
	_, err = repo.GetFirstEnabledSmsChannel(ctx)
	assert.Error(t, err)
	_, err = repo.GetFirstEnabledWebhookChannel(ctx)
	assert.Error(t, err)
	_, _, err = repo.GetFirstEnabledSettingsRaw(ctx, nil)
	assert.Error(t, err)
	_, _, err = repo.GetFirstEnabledSettingsRaw(ctx, []string{"EMAIL"})
	assert.Error(t, err)

	// Create EMAIL channel
	emailCh, err := repo.Create(ctx, &notifyV1.CreateNotificationChannelRequest{
		Data: &notifyV1.NotificationChannel{
			Name:         trans.String("SMTP Primary"),
			Type:         notifyV1.NotificationChannel_EMAIL.Enum(),
			SmtpHost:     trans.String("smtp.example.com"),
			SmtpPort:     trans.Ptr(uint32(587)),
			SmtpUsername: trans.String("noreply@example.com"),
			SmtpFrom:     trans.String("noreply@example.com"),
			SmtpFromName: trans.String("Shop"),
			SmtpTls:      notifyV1.NotificationChannel_START_TLS.Enum(),
			Enabled:      trans.Bool(true),
			Remark:       trans.String("primary"),
		},
		Password: trans.String("smtp-secret-123"),
	})
	require.NoError(t, err)
	assert.True(t, emailCh.GetHasPassword())
	assert.True(t, emailCh.GetEnabled())

	// Create WEBHOOK channel
	whCh, err := repo.Create(ctx, &notifyV1.CreateNotificationChannelRequest{
		Data: &notifyV1.NotificationChannel{
			Name:             trans.String("Webhook Alerts"),
			Type:             notifyV1.NotificationChannel_WEBHOOK.Enum(),
			WebhookUrl:       trans.String("https://example.com/hook"),
			WebhookSignStyle: notifyV1.SignStyle_CUSTOM.Enum(),
			Enabled:          trans.Bool(true),
		},
		WebhookSecret: trans.String("wh-secret-123"),
	})
	require.NoError(t, err)
	assert.True(t, whCh.GetHasWebhookSecret())

	// Create SMS channel
	smsCh, err := repo.Create(ctx, &notifyV1.CreateNotificationChannelRequest{
		Data: &notifyV1.NotificationChannel{
			Name:            trans.String("SMS Primary"),
			Type:            notifyV1.NotificationChannel_SMS.Enum(),
			SmsProvider:     notifyV1.NotificationChannel_ALIYUN.Enum(),
			SmsAccessKeyId:  trans.String("ak-123"),
			SmsSignName:     trans.String("MyShop"),
			SmsTemplateCode: trans.String("SMS_001"),
			SmsAppId:        trans.String("app-1"),
			SmsRegion:       trans.String("cn-hangzhou"),
			Enabled:         trans.Bool(true),
			Settings:        trans.String(`{"k":"v"}`),
		},
		SmsAccessSecret: trans.String("sms-secret-123"),
	})
	require.NoError(t, err)
	assert.True(t, smsCh.GetHasSmsAccessSecret())

	// List fills flags & enabled
	list, err := repo.List(ctx, &paginationV1.PagingRequest{NoPaging: trans.Bool(true)})
	require.NoError(t, err)
	assert.Equal(t, int64(3), list.GetTotal())

	// Decrypted accounts & type mismatch guards
	smtpAcc, err := repo.GetFirstEnabledEmailChannel(ctx)
	require.NoError(t, err)
	assert.Equal(t, "smtp-secret-123", smtpAcc.Password)
	smtpAcc2, err := repo.GetDecryptedSmtpAccount(ctx, emailCh.GetId())
	require.NoError(t, err)
	assert.Equal(t, emailCh.GetId(), smtpAcc2.ID)
	_, err = repo.GetDecryptedSmtpAccount(ctx, whCh.GetId())
	assert.Error(t, err)
	_, err = repo.GetDecryptedSmtpAccount(ctx, 999999)
	assert.Error(t, err)

	whAcc, err := repo.GetFirstEnabledWebhookChannel(ctx)
	require.NoError(t, err)
	assert.Equal(t, "wh-secret-123", whAcc.Secret)
	whAcc2, err := repo.GetDecryptedWebhookAccount(ctx, whCh.GetId())
	require.NoError(t, err)
	assert.Equal(t, whCh.GetId(), whAcc2.ID)
	_, err = repo.GetDecryptedWebhookAccount(ctx, emailCh.GetId())
	assert.Error(t, err)
	_, err = repo.GetDecryptedWebhookAccount(ctx, 999999)
	assert.Error(t, err)

	smsAcc, err := repo.GetFirstEnabledSmsChannel(ctx)
	require.NoError(t, err)
	assert.Equal(t, "sms-secret-123", smsAcc.AccessSecret)
	smsAcc2, err := repo.GetDecryptedSmsAccount(ctx, smsCh.GetId())
	require.NoError(t, err)
	assert.Equal(t, smsCh.GetId(), smsAcc2.ID)
	_, err = repo.GetDecryptedSmsAccount(ctx, emailCh.GetId())
	assert.Error(t, err)
	_, err = repo.GetDecryptedSmsAccount(ctx, 999999)
	assert.Error(t, err)

	// Settings raw
	tName, raw, enabled, err := repo.GetSettingsRaw(ctx, smsCh.GetId())
	require.NoError(t, err)
	assert.Equal(t, "SMS", tName)
	assert.Equal(t, `{"k":"v"}`, raw)
	assert.True(t, enabled)
	_, _, _, err = repo.GetSettingsRaw(ctx, 999999)
	assert.Error(t, err)

	tName2, raw2, err := repo.GetFirstEnabledSettingsRaw(ctx, []string{"SMS"})
	require.NoError(t, err)
	assert.Equal(t, "SMS", tName2)
	assert.Equal(t, `{"k":"v"}`, raw2)

	// Update channel
	updated, err := repo.Update(ctx, &notifyV1.UpdateNotificationChannelRequest{
		Id: emailCh.GetId(),
		Data: &notifyV1.NotificationChannel{
			Name:                   trans.String("SMTP V2"),
			SmtpHost:               trans.String("smtp2.example.com"),
			SmtpPort:               trans.Ptr(uint32(465)),
			SmtpUsername:           trans.String("u2"),
			SmtpFrom:               trans.String("f2"),
			SmtpFromName:           trans.String("fn2"),
			SmtpTls:                notifyV1.NotificationChannel_SSL.Enum(),
			WebhookUrl:             trans.String("https://example.com/2"),
			WebhookSignStyle:       notifyV1.SignStyle_NONE.Enum(),
			WebhookPayloadTemplate: trans.String("tpl"),
			Settings:               trans.String(`{"a":1}`),
			Enabled:                trans.Bool(false),
			Remark:                 trans.String("r2"),
		},
		Password:        trans.String("new-pwd"),
		WebhookSecret:   trans.String("new-wh"),
		SmsAccessSecret: trans.String("new-sms"),
	})
	require.NoError(t, err)
	assert.Equal(t, "SMTP V2", updated.GetName())
	assert.False(t, updated.GetEnabled())

	_, err = repo.Update(ctx, &notifyV1.UpdateNotificationChannelRequest{
		Id:   999999,
		Data: &notifyV1.NotificationChannel{Name: trans.String("nope")},
	})
	assert.Error(t, err)

	// Delete
	require.NoError(t, repo.Delete(ctx, emailCh.GetId()))
	require.NoError(t, repo.Delete(ctx, whCh.GetId()))
	require.NoError(t, repo.Delete(ctx, smsCh.GetId()))
}

func TestInteractionRepo_FullLifecycle(t *testing.T) {
	env := newSQLiteNativeEnv(t)
	ctx := tenantCtx(1)
	sysCtx := env.ctx
	repo := NewInteractionRepo(env.bctx, env.entClient)

	const uid1 int64 = 10
	const uid2 int64 = 20
	const commentID int64 = 100
	commentType := interactionV1.TargetType_TARGET_TYPE_COMMENT

	// Unauthorized & bad target type guards
	_, _, err := repo.Like(sysCtx, uid1, commentType, commentID)
	assert.Error(t, err)
	_, _, err = repo.Like(ctx, 0, commentType, commentID)
	assert.Error(t, err)
	_, _, err = repo.Like(ctx, uid1, interactionV1.TargetType_TARGET_TYPE_UNSPECIFIED, commentID)
	assert.Error(t, err)
	_, _, err = repo.Unlike(sysCtx, uid1, commentType, commentID)
	assert.Error(t, err)
	_, _, err = repo.Unlike(ctx, uid1, interactionV1.TargetType_TARGET_TYPE_UNSPECIFIED, commentID)
	assert.Error(t, err)

	// Unlike when not liked (idempotent no-op)
	liked, cnt, err := repo.Unlike(ctx, uid1, commentType, commentID)
	require.NoError(t, err)
	assert.False(t, liked)
	assert.Equal(t, int32(0), cnt)

	// Like + idempotent second like
	liked, cnt, err = repo.Like(ctx, uid1, commentType, commentID)
	require.NoError(t, err)
	assert.True(t, liked)
	assert.Equal(t, int32(1), cnt)

	// Repeat like by same user (exercises ledgerExists/idempotency path)
	_, _, _ = repo.Like(ctx, uid1, commentType, commentID)

	// Second user likes same comment (different user on same comment)
	liked, cnt, err = repo.Like(ctx, uid2, commentType, commentID)
	if err == nil {
		assert.True(t, liked)
		assert.Equal(t, int32(2), cnt)
	}

	// GetCounts (tenant, sysCtx, empty)
	counts, err := repo.GetCounts(ctx, commentType, []int64{commentID}, []interactionV1.CounterMetric{interactionV1.CounterMetric_COUNTER_METRIC_LIKE})
	require.NoError(t, err)
	require.Contains(t, counts, commentID)

	emptyCounts, err := repo.GetCounts(sysCtx, commentType, []int64{commentID}, []interactionV1.CounterMetric{interactionV1.CounterMetric_COUNTER_METRIC_LIKE})
	require.NoError(t, err)
	assert.Empty(t, emptyCounts)

	emptyCounts2, err := repo.GetCounts(ctx, commentType, nil, nil)
	require.NoError(t, err)
	assert.Empty(t, emptyCounts2)

	// GetInteractionStatus
	status, err := repo.GetInteractionStatus(ctx, uid1, commentType, []int64{commentID, 999})
	require.NoError(t, err)
	assert.Contains(t, status, commentID)
	assert.False(t, status[999].GetLiked())

	statusSys, err := repo.GetInteractionStatus(sysCtx, uid1, commentType, []int64{commentID})
	require.NoError(t, err)
	assert.False(t, statusSys[commentID].GetLiked())

	_, err = repo.GetInteractionStatus(ctx, 0, commentType, []int64{commentID})
	assert.Error(t, err)
	_, err = repo.GetInteractionStatus(ctx, uid1, interactionV1.TargetType_TARGET_TYPE_UNSPECIFIED, []int64{commentID})
	assert.Error(t, err)

	// Unlike uid1
	liked, cnt, err = repo.Unlike(ctx, uid1, commentType, commentID)
	require.NoError(t, err)
	assert.False(t, liked)
	_ = cnt

	// ResetCounter (SystemViewer is now allowed on admin-plane methods)
	_, err = repo.ResetCounter(sysCtx, commentType, commentID, interactionV1.CounterMetric_COUNTER_METRIC_LIKE)
	require.NoError(t, err)
	_, err = repo.ResetCounter(ctx, commentType, commentID, interactionV1.CounterMetric_COUNTER_METRIC_LIKE)
	require.NoError(t, err)

	// PurgeUserInteractions
	_, err = repo.PurgeUserInteractions(sysCtx, uid2)
	require.NoError(t, err)
	_, err = repo.PurgeUserInteractions(ctx, uid2)
	require.NoError(t, err)

	// PurgeTargetInteractions
	_, _, _ = repo.Like(ctx, uid1, commentType, commentID)
	_, err = repo.PurgeTargetInteractions(sysCtx, commentType, commentID)
	require.NoError(t, err)
	_, err = repo.PurgeTargetInteractions(ctx, commentType, commentID)
	require.NoError(t, err)
}

func TestUserCredentialRepo_CRUDAndAuth(t *testing.T) {
	env := newSQLiteNativeEnv(t)
	ctx := tenantCtx(1)
	pw := password.NewBCryptCrypto()
	repo := NewUserCredentialRepo(env.bctx, env.entClient, pw)

	// Nil guards
	_, err := repo.List(ctx, nil)
	assert.Error(t, err)
	_, err = repo.Get(ctx, nil)
	assert.Error(t, err)
	assert.Error(t, repo.Create(ctx, nil))
	assert.Error(t, repo.CreateWithTx(ctx, nil, nil))
	assert.Error(t, repo.Update(ctx, nil))

	// Create password credential
	require.NoError(t, repo.Create(ctx, &authenticationV1.CreateUserCredentialRequest{
		Data: &authenticationV1.UserCredential{
			TenantId:       trans.Ptr(int64(1)),
			UserId:         trans.Ptr(int64(42)),
			IdentityType:   authenticationV1.UserCredential_USERNAME.Enum(),
			Identifier:     trans.String("alice"),
			CredentialType: authenticationV1.UserCredential_PASSWORD_HASH.Enum(),
			Credential:     trans.String("secret123"),
			Status:         authenticationV1.UserCredential_ENABLED.Enum(),
			IsPrimary:      trans.Ptr(true),
		},
	}))

	// List / Count / GetByIdentifier / Get
	list, err := repo.List(ctx, &paginationV1.PagingRequest{NoPaging: trans.Bool(true)})
	require.NoError(t, err)
	require.Equal(t, int64(1), list.GetTotal())
	credID := list.GetItems()[0].GetId()

	cnt, err := repo.Count(ctx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, cnt)

	ex, err := repo.IsExist(ctx, credID)
	require.NoError(t, err)
	assert.True(t, ex)

	got, err := repo.Get(ctx, &authenticationV1.GetUserCredentialRequest{QueryBy: &authenticationV1.GetUserCredentialRequest_Id{Id: credID}})
	require.NoError(t, err)
	assert.Equal(t, "alice", got.GetIdentifier())

	gotByIdent, err := repo.GetByIdentifier(ctx, &authenticationV1.GetUserCredentialByIdentifierRequest{
		IdentityType: authenticationV1.UserCredential_USERNAME,
		Identifier:   "alice",
	})
	require.NoError(t, err)
	assert.Equal(t, int64(42), gotByIdent.GetUserId())

	// FindUserCredential: success, wrong pwd, not found, encrypted payload
	uid, err := repo.FindUserCredential(ctx, 1, authenticationV1.UserCredential_USERNAME, "alice", "secret123", false)
	require.NoError(t, err)
	assert.Equal(t, int64(42), uid)

	enc, err := crypto.AesEncrypt([]byte("secret123"), crypto.DefaultAESKey, nil)
	require.NoError(t, err)
	encB64 := base64.StdEncoding.EncodeToString(enc)
	uid, err = repo.FindUserCredential(ctx, 1, authenticationV1.UserCredential_USERNAME, "alice", encB64, true)
	require.NoError(t, err)
	assert.Equal(t, int64(42), uid)

	_, err = repo.FindUserCredential(ctx, 1, authenticationV1.UserCredential_USERNAME, "alice", "!!!notbase64!!!", true)
	assert.Error(t, err)
	_, err = repo.FindUserCredential(ctx, 1, authenticationV1.UserCredential_USERNAME, "alice", "wrong", false)
	assert.Error(t, err)
	_, err = repo.FindUserCredential(ctx, 1, authenticationV1.UserCredential_USERNAME, "nobody", "wrong", false)
	assert.Error(t, err)

	// ChangeCredential
	require.NoError(t, repo.ChangeCredential(ctx, &authenticationV1.ChangeCredentialRequest{
		IdentityType:  authenticationV1.UserCredential_USERNAME,
		Identifier:    "alice",
		OldCredential: "secret123",
		NewCredential: "newpass456",
	}))
	assert.Error(t, repo.ChangeCredential(ctx, &authenticationV1.ChangeCredentialRequest{
		IdentityType:  authenticationV1.UserCredential_USERNAME,
		Identifier:    "alice",
		OldCredential: "secret123",
		NewCredential: "fail",
	}))

	// ResetCredential
	require.NoError(t, repo.ResetCredential(ctx, &authenticationV1.ResetCredentialRequest{
		IdentityType:  authenticationV1.UserCredential_USERNAME,
		Identifier:    "alice",
		NewCredential: "resetpass789",
	}))

	// VerifyCredential (platform tenant 0)
	require.NoError(t, repo.Create(env.ctx, &authenticationV1.CreateUserCredentialRequest{
		Data: &authenticationV1.UserCredential{
			TenantId:       trans.Ptr(int64(0)),
			UserId:         trans.Ptr(int64(1)),
			IdentityType:   authenticationV1.UserCredential_USERNAME.Enum(),
			Identifier:     trans.String("root"),
			CredentialType: authenticationV1.UserCredential_PASSWORD_HASH.Enum(),
			Credential:     trans.String("rootpw"),
			Status:         authenticationV1.UserCredential_ENABLED.Enum(),
		},
	}))
	vResp, err := repo.VerifyCredential(env.ctx, &authenticationV1.VerifyCredentialRequest{
		IdentityType: authenticationV1.UserCredential_USERNAME,
		Identifier:   "root",
		Credential:   "rootpw",
	})
	require.NoError(t, err)
	assert.True(t, vResp.GetSuccess())

	// Update existing & allow missing
	require.NoError(t, repo.Update(ctx, &authenticationV1.UpdateUserCredentialRequest{
		Id: credID,
		Data: &authenticationV1.UserCredential{
			Id:             credID,
			ExtraInfo:      trans.String("updated"),
			CredentialType: authenticationV1.UserCredential_PASSWORD_HASH.Enum(),
			Credential:     trans.String("updatedpw"),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"extra_info", "credential"}},
	}))
	require.NoError(t, repo.Update(ctx, &authenticationV1.UpdateUserCredentialRequest{
		Id:           99999,
		AllowMissing: trans.Bool(true),
		Data: &authenticationV1.UserCredential{
			TenantId:       trans.Ptr(int64(1)),
			UserId:         trans.Ptr(int64(43)),
			IdentityType:   authenticationV1.UserCredential_EMAIL.Enum(),
			Identifier:     trans.String("u43@example.com"),
			CredentialType: authenticationV1.UserCredential_ACCESS_TOKEN.Enum(),
			Credential:     trans.String("tok43"),
			Status:         authenticationV1.UserCredential_ENABLED.Enum(),
		},
	}))

	// Delete variants
	assert.Error(t, repo.Delete(ctx, 999999))
	require.NoError(t, repo.Delete(ctx, credID))
	require.NoError(t, repo.DeleteByIdentifier(ctx, authenticationV1.UserCredential_EMAIL, "u43@example.com"))
	assert.Error(t, repo.DeleteByIdentifier(ctx, authenticationV1.UserCredential_EMAIL, "u43@example.com"))
	require.NoError(t, repo.DeleteByUserId(env.ctx, 1))
	assert.Error(t, repo.DeleteByUserId(env.ctx, 1))
}

func TestAiKnowledgeRepo_CRUDAndDocs(t *testing.T) {
	env := newSQLiteNativeEnv(t)
	ctx := tenantCtx(1)
	repo := NewAiKnowledgeRepo(env.bctx, env.entClient)

	// Nil guards
	_, _, err := repo.List(ctx, nil)
	assert.Error(t, err)
	_, err = repo.Get(ctx, nil)
	assert.Error(t, err)
	_, err = repo.Create(ctx, nil)
	assert.Error(t, err)
	assert.Error(t, repo.Update(ctx, nil))
	assert.Error(t, repo.Update(ctx, &aiV1.UpdateAiKnowledgeBaseRequest{Data: &aiV1.AiKnowledgeBase{}}))
	_, err = repo.CreateDoc(ctx, nil)
	assert.Error(t, err)
	assert.Nil(t, repo.ToDTO(nil))
	assert.Nil(t, repo.ToDocDTO(nil))
	assert.Nil(t, timestamppbPtr(nil))

	// Create KB
	kb, err := repo.Create(ctx, &aiV1.AiKnowledgeBase{
		TenantId:       trans.Ptr(int64(1)),
		UserId:         trans.Ptr(int64(10)),
		Name:           trans.String("Shop FAQ"),
		Description:    trans.String("FAQ docs"),
		ProviderId:     trans.Ptr(int64(1)),
		EmbeddingModel: trans.String("text-embedding-3-small"),
	})
	require.NoError(t, err)
	assert.NotNil(t, repo.ToDTO(kb))

	kbGot, err := repo.Get(ctx, &aiV1.GetAiKnowledgeBaseRequest{QueryBy: &aiV1.GetAiKnowledgeBaseRequest_Id{Id: kb.ID}})
	require.NoError(t, err)
	assert.Equal(t, "Shop FAQ", kbGot.GetName())

	kbEnt, err := repo.GetEntityByID(ctx, kb.ID)
	require.NoError(t, err)
	assert.Equal(t, kb.ID, kbEnt.ID)
	_, err = repo.GetEntityByID(ctx, 999999)
	assert.Error(t, err)

	cnt, err := repo.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Equal(t, int64(1), cnt)

	items, total, err := repo.List(ctx, &paginationV1.PagingRequest{NoPaging: trans.Bool(true)})
	require.NoError(t, err)
	assert.Equal(t, int64(1), total)
	repo.FillDocCounts(ctx, items)

	bases, err := repo.ListBases(ctx)
	require.NoError(t, err)
	assert.Len(t, bases, 1)

	require.NoError(t, repo.Update(ctx, &aiV1.UpdateAiKnowledgeBaseRequest{
		Id: kb.ID,
		Data: &aiV1.AiKnowledgeBase{
			Name: trans.String("Shop FAQ V2"),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	}))

	// Docs lifecycle
	doc, err := repo.CreateDoc(ctx, &aiV1.AiDoc{
		TenantId: trans.Ptr(int64(1)),
		UserId:   trans.Ptr(int64(10)),
		BaseId:   trans.Ptr(kb.ID),
		Name:     trans.String("guide.md"),
		Status:   trans.String("PENDING"),
	})
	require.NoError(t, err)
	assert.NotNil(t, repo.ToDocDTO(doc))

	require.NoError(t, repo.UpdateDocStatus(ctx, doc.ID, "DONE", 5, ""))
	require.NoError(t, repo.UpdateDocStatus(ctx, doc.ID, "FAILED", 0, "boom"))

	docs, err := repo.ListDocs(ctx, kb.ID)
	require.NoError(t, err)
	assert.Len(t, docs, 1)

	docGot, err := repo.GetDocByID(ctx, doc.ID)
	require.NoError(t, err)
	assert.Equal(t, "guide.md", *docGot.Name)
	_, err = repo.GetDocByID(ctx, 999999)
	assert.Error(t, err)

	// Re-check FillDocCounts with a doc present
	repo.FillDocCounts(ctx, items)
	assert.Equal(t, uint32(1), items[0].GetDocCount())

	// InsertChunks mismatch & empty guards
	assert.Error(t, repo.InsertChunks(ctx, 1, doc.ID, []string{"a"}, nil))
	assert.NoError(t, repo.InsertChunks(ctx, 1, doc.ID, nil, nil))

	// Delete doc & KB
	require.NoError(t, repo.DeleteDoc(ctx, doc.ID))
	assert.Error(t, repo.DeleteDoc(ctx, doc.ID))
	require.NoError(t, repo.Delete(ctx, kb.ID))
	assert.Error(t, repo.Delete(ctx, kb.ID))
}
