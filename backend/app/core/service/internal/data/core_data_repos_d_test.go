package data

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"

	aiV1 "go-wind-shop/api/gen/go/ai/service/v1"
	auditV1 "go-wind-shop/api/gen/go/audit/service/v1"
	authenticationV1 "go-wind-shop/api/gen/go/authentication/service/v1"
	catalogV1 "go-wind-shop/api/gen/go/catalog/service/v1"
	permissionV1 "go-wind-shop/api/gen/go/permission/service/v1"
	shippingV1 "go-wind-shop/api/gen/go/shipping/service/v1"
	taxV1 "go-wind-shop/api/gen/go/tax/service/v1"
	wishlistV1 "go-wind-shop/api/gen/go/wishlist/service/v1"
)

func TestAuditLogRepos_CRUD(t *testing.T) {
	env := newTestEntEnv(t)
	noPaging := &paginationV1.PagingRequest{NoPaging: trans.Bool(true)}

	// LoginAuditLog
	loginRepo := NewLoginAuditLogRepo(env.bctx, env.entClient)
	assert.Error(t, loginRepo.Create(env.ctx, nil))
	require.NoError(t, loginRepo.Create(env.ctx, &auditV1.CreateLoginAuditLogRequest{
		Data: &auditV1.LoginAuditLog{Username: trans.String("alice")},
	}))
	ll, err := loginRepo.List(env.ctx, noPaging)
	require.NoError(t, err)
	require.Len(t, ll.GetItems(), 1)
	cnt, err := loginRepo.Count(env.ctx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, cnt)
	_, err = loginRepo.Get(env.ctx, &auditV1.GetLoginAuditLogRequest{QueryBy: &auditV1.GetLoginAuditLogRequest_Id{Id: ll.GetItems()[0].GetId()}})
	require.NoError(t, err)

	// OperationAuditLog
	opRepo := NewOperationAuditLogRepo(env.bctx, env.entClient)
	assert.Error(t, opRepo.Create(env.ctx, nil))
	require.NoError(t, opRepo.Create(env.ctx, &auditV1.CreateOperationAuditLogRequest{
		Data: &auditV1.OperationAuditLog{Username: trans.String("alice"), Success: trans.Bool(true)},
	}))
	ol, err := opRepo.List(env.ctx, noPaging)
	require.NoError(t, err)
	require.Len(t, ol.GetItems(), 1)
	cnt, err = opRepo.Count(env.ctx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, cnt)
	_, err = opRepo.Get(env.ctx, &auditV1.GetOperationAuditLogRequest{QueryBy: &auditV1.GetOperationAuditLogRequest_Id{Id: ol.GetItems()[0].GetId()}})
	require.NoError(t, err)

	// ApiAuditLog
	apiRepo := NewApiAuditLogRepo(env.bctx, env.entClient)
	assert.Error(t, apiRepo.Create(env.ctx, nil))
	require.NoError(t, apiRepo.Create(env.ctx, &auditV1.CreateApiAuditLogRequest{
		Data: &auditV1.ApiAuditLog{Path: trans.String("/api/v1/test"), HttpMethod: trans.String("GET"), Success: trans.Bool(true)},
	}))
	al, err := apiRepo.List(env.ctx, noPaging)
	require.NoError(t, err)
	require.Len(t, al.GetItems(), 1)
	cnt, err = apiRepo.Count(env.ctx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, cnt)
	_, err = apiRepo.Get(env.ctx, &auditV1.GetApiAuditLogRequest{QueryBy: &auditV1.GetApiAuditLogRequest_Id{Id: al.GetItems()[0].GetId()}})
	require.NoError(t, err)

	// DataAccessAuditLog
	daRepo := NewDataAccessAuditLogRepo(env.bctx, env.entClient)
	assert.Error(t, daRepo.Create(env.ctx, nil))
	require.NoError(t, daRepo.Create(env.ctx, &auditV1.CreateDataAccessAuditLogRequest{
		Data: &auditV1.DataAccessAuditLog{Username: trans.String("alice"), TableName: trans.String("users")},
	}))
	dl, err := daRepo.List(env.ctx, noPaging)
	require.NoError(t, err)
	require.Len(t, dl.GetItems(), 1)
	cnt, err = daRepo.Count(env.ctx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, cnt)
	_, err = daRepo.Get(env.ctx, &auditV1.GetDataAccessAuditLogRequest{QueryBy: &auditV1.GetDataAccessAuditLogRequest_Id{Id: dl.GetItems()[0].GetId()}})
	require.NoError(t, err)

	// PermissionAuditLog
	paRepo := NewPermissionAuditLogRepo(env.bctx, env.entClient)
	assert.Error(t, paRepo.Create(env.ctx, nil))
	require.NoError(t, paRepo.Create(env.ctx, &auditV1.CreatePermissionAuditLogRequest{
		Data: &auditV1.PermissionAuditLog{OperatorId: trans.Ptr(int64(1))},
	}))
	pl, err := paRepo.List(env.ctx, noPaging)
	require.NoError(t, err)
	require.Len(t, pl.GetItems(), 1)
	cnt, err = paRepo.Count(env.ctx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, cnt)
	_, err = paRepo.Get(env.ctx, &auditV1.GetPermissionAuditLogRequest{QueryBy: &auditV1.GetPermissionAuditLogRequest_Id{Id: pl.GetItems()[0].GetId()}})
	require.NoError(t, err)

	// PolicyEvaluationLog
	peRepo := NewPolicyEvaluationLogRepo(env.bctx, env.entClient)
	assert.Error(t, peRepo.Create(env.ctx, nil))
	require.NoError(t, peRepo.Create(env.ctx, &permissionV1.CreatePolicyEvaluationLogRequest{
		Data: &permissionV1.PolicyEvaluationLog{UserId: trans.Ptr(int64(1)), Result: trans.Bool(true)},
	}))
	pel, err := peRepo.List(env.ctx, noPaging)
	require.NoError(t, err)
	require.Len(t, pel.GetItems(), 1)
	cnt, err = peRepo.Count(env.ctx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, cnt)
	_, err = peRepo.Get(env.ctx, &permissionV1.GetPolicyEvaluationLogRequest{QueryBy: &permissionV1.GetPolicyEvaluationLogRequest_Id{Id: pel.GetItems()[0].GetId()}})
	require.NoError(t, err)
}

func TestCommerceAndMiscRepos_CRUD(t *testing.T) {
	env := newTestEntEnv(t)
	noPaging := &paginationV1.PagingRequest{NoPaging: trans.Bool(true)}

	// MemberTier
	mtRepo := NewMemberTierRepo(env.bctx, env.entClient)
	assert.Error(t, mtRepo.Create(env.ctx, nil))
	require.NoError(t, mtRepo.Create(env.ctx, &catalogV1.CreateMemberTierRequest{
		Data: &catalogV1.MemberTier{Name: trans.String("Gold"), Level: trans.Int32(2)},
	}))
	mtl, err := mtRepo.List(env.ctx, noPaging)
	require.NoError(t, err)
	require.Len(t, mtl.GetItems(), 1)
	cnt, err := mtRepo.Count(env.ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Equal(t, 1, cnt)
	_, err = mtRepo.Get(env.ctx, &catalogV1.GetMemberTierRequest{Id: mtl.GetItems()[0].GetId()})
	require.NoError(t, err)
	require.NoError(t, mtRepo.Delete(env.ctx, &catalogV1.DeleteMemberTierRequest{Id: mtl.GetItems()[0].GetId()}))

	// TaxRate
	trRepo := NewTaxRateRepo(env.bctx, env.entClient)
	assert.Error(t, trRepo.Create(env.ctx, nil))
	require.NoError(t, trRepo.Create(env.ctx, &taxV1.CreateTaxRateRequest{
		Data: &taxV1.TaxRate{Region: trans.String("CN"), TaxRate: trans.Int32(1300)},
	}))
	trl, err := trRepo.List(env.ctx, noPaging)
	require.NoError(t, err)
	require.Len(t, trl.GetItems(), 1)
	cnt, err = trRepo.Count(env.ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Equal(t, 1, cnt)
	_, err = trRepo.Get(env.ctx, &taxV1.GetTaxRateRequest{QueryBy: &taxV1.GetTaxRateRequest_Id{Id: trl.GetItems()[0].GetId()}})
	require.NoError(t, err)
	require.NoError(t, trRepo.Delete(env.ctx, &taxV1.DeleteTaxRateRequest{QueryBy: &taxV1.DeleteTaxRateRequest_Id{Id: trl.GetItems()[0].GetId()}}))

	// ShippingRate
	srRepo := NewShippingRateRepo(env.bctx, env.entClient)
	assert.Error(t, srRepo.Create(env.ctx, nil))
	require.NoError(t, srRepo.Create(env.ctx, &shippingV1.CreateShippingRateRequest{
		Data: &shippingV1.ShippingRate{Region: trans.String("CN"), BaseFee: trans.Int64(1000)},
	}))
	srl, err := srRepo.List(env.ctx, noPaging)
	require.NoError(t, err)
	require.Len(t, srl.GetItems(), 1)
	cnt, err = srRepo.Count(env.ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Equal(t, 1, cnt)
	_, err = srRepo.Get(env.ctx, &shippingV1.GetShippingRateRequest{QueryBy: &shippingV1.GetShippingRateRequest_Id{Id: srl.GetItems()[0].GetId()}})
	require.NoError(t, err)
	require.NoError(t, srRepo.Delete(env.ctx, &shippingV1.DeleteShippingRateRequest{QueryBy: &shippingV1.DeleteShippingRateRequest_Id{Id: srl.GetItems()[0].GetId()}}))

	// Wishlist
	wlRepo := NewWishlistRepo(env.bctx, env.entClient)
	assert.Error(t, wlRepo.Create(env.ctx, nil))
	require.NoError(t, wlRepo.Create(env.ctx, &wishlistV1.CreateWishlistRequest{
		Data: &wishlistV1.Wishlist{UserId: trans.Ptr(int64(1)), ProductId: trans.Ptr(int64(10))},
	}))
	wll, err := wlRepo.List(env.ctx, noPaging)
	require.NoError(t, err)
	require.Len(t, wll.GetItems(), 1)
	require.NoError(t, wlRepo.Delete(env.ctx, &wishlistV1.DeleteWishlistRequest{QueryBy: &wishlistV1.DeleteWishlistRequest_Id{Id: wll.GetItems()[0].GetId()}}))

	// PointsLedger / StockOpLog / ScriptLog / AiAgentRun / AiMessage / AiUsageLog
	plRepo := NewPointsLedgerRepo(env.bctx, env.entClient)
	pCnt, err := plRepo.Count(env.ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Equal(t, 0, pCnt)
	pList, err := plRepo.List(env.ctx, noPaging)
	require.NoError(t, err)
	assert.Empty(t, pList.GetItems())

	soRepo := NewStockOpLogRepo(env.bctx, env.entClient)
	soCnt, err := soRepo.Count(env.ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Equal(t, 0, soCnt)
	soList, err := soRepo.List(env.ctx, noPaging)
	require.NoError(t, err)
	assert.Empty(t, soList.GetItems())

	slRepo := NewScriptLogRepo(env.bctx, env.entClient)
	slList, err := slRepo.List(env.ctx, noPaging)
	require.NoError(t, err)
	assert.Empty(t, slList.GetItems())

	arRepo := NewAiAgentRunRepo(env.bctx, env.entClient)
	arList, err := arRepo.List(env.ctx, noPaging)
	require.NoError(t, err)
	assert.Empty(t, arList.GetItems())

	conv, err := env.client.AiConversation.Create().SetTitle("c1").SetUserID(1).Save(env.ctx)
	require.NoError(t, err)
	amRepo := NewAiMessageRepo(env.bctx, env.entClient)
	_, err = amRepo.Create(env.ctx, &aiV1.AiMessage{ConversationId: trans.Ptr(conv.ID), Content: trans.String("hi")})
	require.NoError(t, err)
	amCnt, err := amRepo.Count(env.ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Equal(t, int64(1), amCnt.GetCount())
	amList, err := amRepo.List(env.ctx, noPaging, 0)
	require.NoError(t, err)
	assert.Len(t, amList.GetItems(), 1)

	auRepo := NewAiUsageLogRepo(env.bctx, env.entClient)
	require.NoError(t, auRepo.Create(env.ctx, &UsageRecord{TenantID: 1, UserID: 2, ModelName: "gpt-4o-mini", PromptTokens: 10, CompletionTokens: 5}))
	auCnt, err := auRepo.Count(env.ctx, &paginationV1.PagingRequest{}, 1)
	require.NoError(t, err)
	assert.Equal(t, int64(1), auCnt.GetCount())
	auList, err := auRepo.List(env.ctx, noPaging, 1)
	require.NoError(t, err)
	assert.Len(t, auList.GetItems(), 1)

	lpRepo := NewLoginPolicyRepo(env.bctx, env.entClient)
	assert.Error(t, lpRepo.Create(env.ctx, nil))
	require.NoError(t, lpRepo.Create(env.ctx, &authenticationV1.CreateLoginPolicyRequest{
		Data: &authenticationV1.LoginPolicy{TargetId: trans.Ptr(int64(1))},
	}))
	lpl, err := lpRepo.List(env.ctx, noPaging)
	require.NoError(t, err)
	assert.Len(t, lpl.GetItems(), 1)
}
