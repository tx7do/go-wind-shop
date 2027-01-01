package data

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	authenticationV1 "go-wind-shop/api/gen/go/authentication/service/v1"
	internalMessageV1 "go-wind-shop/api/gen/go/internal_message/service/v1"
	scriptV1 "go-wind-shop/api/gen/go/script/service/v1"
	"go-wind-shop/app/core/service/internal/data/ent/usermfafactor"
)

func TestScriptRepo_CRUD(t *testing.T) {
	env := newSQLiteNativeEnv(t)
	ctx := env.ctx
	repo := NewScriptRepo(env.bctx, env.entClient)

	// Nil guards
	_, err := repo.List(ctx, nil)
	assert.Error(t, err)
	_, err = repo.Get(ctx, nil)
	assert.Error(t, err)
	assert.Error(t, repo.Create(ctx, nil))
	assert.Error(t, repo.Update(ctx, nil))
	assert.Error(t, repo.Update(ctx, &scriptV1.UpdateScriptRequest{Data: &scriptV1.Script{}}))
	assert.Error(t, repo.Delete(ctx, nil))
	assert.Error(t, repo.Delete(ctx, &scriptV1.DeleteScriptRequest{}))

	require.NoError(t, repo.Create(ctx, &scriptV1.CreateScriptRequest{
		Data: &scriptV1.Script{
			Name:      trans.String("order_hook"),
			HookPoint: trans.String("order.created"),
			Language:  scriptV1.Language_LUA.Enum(),
			Source:    trans.String("return true"),
			Version:   trans.Ptr(uint32(1)),
			IsEnabled: trans.Bool(true),
			Critical:  trans.Bool(false),
			Priority:  trans.Ptr(int32(10)),
		},
	}))

	cnt, err := repo.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Equal(t, int64(1), cnt.GetCount())

	list, err := repo.List(ctx, &paginationV1.PagingRequest{NoPaging: trans.Bool(true)})
	require.NoError(t, err)
	require.Equal(t, int64(1), list.GetTotal())
	id := list.GetItems()[0].GetId()

	ex, err := repo.IsExist(ctx, id)
	require.NoError(t, err)
	assert.True(t, ex)

	nameEx, err := repo.IsNameExist(ctx, "order_hook", 0)
	require.NoError(t, err)
	assert.True(t, nameEx)
	nameEx2, err := repo.IsNameExist(ctx, "order_hook", id)
	require.NoError(t, err)
	assert.False(t, nameEx2)

	got, err := repo.Get(ctx, &scriptV1.GetScriptRequest{QueryBy: &scriptV1.GetScriptRequest_Id{Id: id}})
	require.NoError(t, err)
	assert.Equal(t, "order_hook", got.GetName())
	gotByName, err := repo.Get(ctx, &scriptV1.GetScriptRequest{QueryBy: &scriptV1.GetScriptRequest_Name{Name: "order_hook"}})
	require.NoError(t, err)
	assert.Equal(t, id, gotByName.GetId())
	gotInternal, err := repo.GetByName(ctx, "order_hook")
	require.NoError(t, err)
	assert.Equal(t, id, gotInternal.GetId())

	src, err := repo.GetSourceByName(ctx, "order_hook")
	require.NoError(t, err)
	assert.Equal(t, "return true", src)

	ver, err := repo.GetVersionByName(ctx, "order_hook")
	require.NoError(t, err)
	assert.Equal(t, "1", ver)

	enabled, err := repo.ListEnabledScripts(ctx)
	require.NoError(t, err)
	assert.Len(t, enabled, 1)

	require.NoError(t, repo.Update(ctx, &scriptV1.UpdateScriptRequest{
		Id: id,
		Data: &scriptV1.Script{
			Source:   trans.String("return false"),
			Language: scriptV1.Language_LUA.Enum(),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"source"}},
	}))
	ver2, err := repo.GetVersionByName(ctx, "order_hook")
	require.NoError(t, err)
	assert.Equal(t, "2", ver2)

	require.NoError(t, repo.Update(ctx, &scriptV1.UpdateScriptRequest{
		Id:           7777,
		AllowMissing: trans.Bool(true),
		Data:         &scriptV1.Script{Id: trans.Ptr(int64(7777)), Name: trans.String("created_hook"), HookPoint: trans.String("x"), Source: trans.String("")},
	}))

	require.NoError(t, repo.Delete(ctx, &scriptV1.DeleteScriptRequest{Ids: []int64{id, 7777}}))
}

func TestUserMfaFactorRepo_CRUD(t *testing.T) {
	env := newSQLiteNativeEnv(t)
	ctx := env.ctx
	repo := NewUserMfaFactorRepo(env.bctx, env.entClient)

	has, err := repo.HasEnabledTotp(ctx, 1, 10)
	require.NoError(t, err)
	assert.False(t, has)
	_, _, err = repo.FindEnabledTotpForUser(ctx, 1, 10)
	assert.Error(t, err)

	fid, err := repo.CreateTotpFactor(ctx, 1, 10, "JBSWY3DPEHPK3PXP", "Phone")
	require.NoError(t, err)
	assert.Greater(t, fid, int64(0))

	has, err = repo.HasEnabledTotp(ctx, 1, 10)
	require.NoError(t, err)
	assert.True(t, has)

	gotID, secret, err := repo.FindEnabledTotpForUser(ctx, 1, 10)
	require.NoError(t, err)
	assert.Equal(t, fid, gotID)
	assert.Equal(t, "JBSWY3DPEHPK3PXP", secret)

	list, err := repo.ListByUser(ctx, 1, 10)
	require.NoError(t, err)
	assert.Len(t, list, 1)

	tid, uid, found, err := repo.GetFactorById(ctx, fid)
	require.NoError(t, err)
	assert.True(t, found)
	assert.Equal(t, int64(1), tid)
	assert.Equal(t, int64(10), uid)
	_, _, found, err = repo.GetFactorById(ctx, 999999)
	require.NoError(t, err)
	assert.False(t, found)

	tid, uid, found, err = repo.FindFirstByUser(ctx, 10, usermfafactor.MethodTotp)
	require.NoError(t, err)
	assert.True(t, found)
	assert.Equal(t, int64(1), tid)
	assert.Equal(t, int64(10), uid)

	require.NoError(t, repo.UpdateLastUsed(ctx, 1, 10, fid, time.Now()))

	for _, m := range []usermfafactor.Method{
		usermfafactor.MethodTotp, usermfafactor.MethodSms,
		usermfafactor.MethodEmail, usermfafactor.MethodWebauthn, usermfafactor.Method("OTHER"),
	} {
		_ = toMFAMethod(&m)
	}
	assert.Equal(t, authenticationV1.MFAMethod_MFA_METHOD_UNSPECIFIED, toMFAMethod(nil))
	assert.False(t, toEnrolledEnabled(nil))

	deleted, err := repo.DeleteForUser(ctx, 1, 10, fid)
	require.NoError(t, err)
	assert.True(t, deleted)

	_, err = repo.CreateTotpFactor(ctx, 1, 10, "JBSWY3DPEHPK3PXP", "Phone2")
	require.NoError(t, err)
	n, err := repo.DeleteAllByUserMethod(ctx, 1, 10, usermfafactor.MethodTotp)
	require.NoError(t, err)
	assert.Equal(t, 1, n)
}

func TestInternalMessageRecipientRepo_CRUD(t *testing.T) {
	env := newSQLiteNativeEnv(t)
	ctx := env.ctx
	repo := NewInternalMessageRecipientRepo(env.bctx, env.entClient)

	_, err := repo.List(ctx, nil)
	assert.Error(t, err)
	_, err = repo.Get(ctx, nil)
	assert.Error(t, err)
	_, err = repo.Create(ctx, nil)
	assert.Error(t, err)
	assert.Error(t, repo.Update(ctx, nil))
	assert.Error(t, repo.Delete(ctx, 0))
	assert.Error(t, repo.MarkNotificationAsRead(ctx, &internalMessageV1.MarkNotificationAsReadRequest{}))
	assert.Error(t, repo.MarkNotificationAsRead(ctx, &internalMessageV1.MarkNotificationAsReadRequest{RecipientIds: []int64{1}}))
	assert.Error(t, repo.MarkNotificationsStatus(ctx, &internalMessageV1.MarkNotificationsStatusRequest{}))
	assert.Error(t, repo.MarkNotificationsStatus(ctx, &internalMessageV1.MarkNotificationsStatusRequest{RecipientIds: []int64{1}}))

	rec, err := repo.Create(ctx, &internalMessageV1.InternalMessageRecipient{
		TenantId:        trans.Ptr(int64(1)),
		MessageId:       trans.Ptr(int64(50)),
		RecipientUserId: trans.Ptr(int64(10)),
		Status:          internalMessageV1.InternalMessageRecipient_SENT.Enum(),
	})
	require.NoError(t, err)
	rid := rec.GetId()

	cnt, err := repo.Count(ctx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, cnt)
	ex, err := repo.IsExist(ctx, rid)
	require.NoError(t, err)
	assert.True(t, ex)

	list, err := repo.List(ctx, &paginationV1.PagingRequest{NoPaging: trans.Bool(true)})
	require.NoError(t, err)
	assert.Equal(t, int64(1), list.GetTotal())

	got, err := repo.Get(ctx, &internalMessageV1.GetInternalMessageRecipientRequest{QueryBy: &internalMessageV1.GetInternalMessageRecipientRequest_Id{Id: rid}})
	require.NoError(t, err)
	assert.Equal(t, int64(50), got.GetMessageId())

	require.NoError(t, repo.Update(ctx, &internalMessageV1.UpdateInternalMessageRecipientRequest{
		Id:         rid,
		Data:       &internalMessageV1.InternalMessageRecipient{Status: internalMessageV1.InternalMessageRecipient_RECEIVED.Enum()},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"status"}},
	}))
	require.NoError(t, repo.MarkNotificationsStatus(ctx, &internalMessageV1.MarkNotificationsStatusRequest{
		UserId:       10,
		RecipientIds: []int64{rid},
		NewStatus:    internalMessageV1.InternalMessageRecipient_READ,
	}))
	require.NoError(t, repo.MarkNotificationAsRead(ctx, &internalMessageV1.MarkNotificationAsReadRequest{
		UserId:       10,
		RecipientIds: []int64{rid},
	}))
	require.NoError(t, repo.DeleteNotificationFromInbox(ctx, &internalMessageV1.DeleteNotificationFromInboxRequest{
		UserId:       10,
		RecipientIds: []int64{rid},
	}))

	rec2, err := repo.Create(ctx, &internalMessageV1.InternalMessageRecipient{
		TenantId:        trans.Ptr(int64(1)),
		MessageId:       trans.Ptr(int64(51)),
		RecipientUserId: trans.Ptr(int64(10)),
		Status:          internalMessageV1.InternalMessageRecipient_SENT.Enum(),
	})
	require.NoError(t, err)
	require.NoError(t, repo.RevokeMessage(ctx, &internalMessageV1.RevokeMessageRequest{MessageId: 51, UserId: 10}))
	assert.Error(t, repo.Delete(ctx, rec2.GetId()))
}

func TestMfaChallengeCache_AllOps(t *testing.T) {
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })

	ctx := context.Background()
	cache := NewMfaChallengeCache(newTestBootstrapContext(), rdb)

	payload := &authenticationV1.UserTokenPayload{UserId: 10, TenantId: trans.Ptr(int64(1)), Username: trans.String("alice")}
	opID, err := cache.SetLoginChallenge(ctx, payload, authenticationV1.ClientType_admin)
	require.NoError(t, err)
	assert.NotEmpty(t, opID)

	got, err := cache.PeekLoginChallenge(ctx, opID)
	require.NoError(t, err)
	assert.Equal(t, int64(10), got.Payload.GetUserId())

	assert.False(t, cache.RecordLoginFailure(ctx, opID))
	assert.True(t, cache.TakeLoginChallengeAtomic(ctx, opID))
	assert.False(t, cache.TakeLoginChallengeAtomic(ctx, opID))

	_, err = cache.PeekLoginChallenge(ctx, opID)
	assert.ErrorIs(t, err, ErrMfaChallengeNotFound)

	// Failure limit invalidates challenge
	opID2, err := cache.SetLoginChallenge(ctx, payload, authenticationV1.ClientType_app)
	require.NoError(t, err)
	for i := 1; i < MaxLoginChallengeFailures; i++ {
		assert.False(t, cache.RecordLoginFailure(ctx, opID2))
	}
	assert.True(t, cache.RecordLoginFailure(ctx, opID2))
	cache.ConsumeLoginChallenge(ctx, opID2)

	// Enroll cooldown + challenge
	assert.True(t, cache.TryAcquireEnrollCooldown(ctx, 1, 10))
	assert.False(t, cache.TryAcquireEnrollCooldown(ctx, 1, 10))

	eID, err := cache.SetEnrollChallenge(ctx, "SECRET", 1, 10)
	require.NoError(t, err)
	eg, err := cache.PeekEnrollChallenge(ctx, eID)
	require.NoError(t, err)
	assert.Equal(t, "SECRET", eg.Secret)
	cache.DeleteEnrollChallenge(ctx, eID)
	_, err = cache.PeekEnrollChallenge(ctx, eID)
	assert.ErrorIs(t, err, ErrMfaChallengeNotFound)
}
