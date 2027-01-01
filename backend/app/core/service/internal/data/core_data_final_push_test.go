package data

import (
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	gwLog "github.com/tx7do/go-wind/log"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"

	catalogV1 "go-wind-shop/api/gen/go/catalog/service/v1"
)

func TestBackupRepo_ExportCoreTables(t *testing.T) {
	env := newTestEntEnv(t)

	var nilRepo *BackupRepo
	require.False(t, nilRepo.IsConfigured())
	_, err := nilRepo.ExportCoreTables(env.ctx)
	require.Error(t, err)

	repo := NewBackupRepo(env.bctx, env.entClient)
	require.True(t, repo.IsConfigured())

	exported, err := repo.ExportCoreTables(env.ctx)
	require.NoError(t, err)
	require.NotEmpty(t, exported)
	require.Contains(t, exported, "tenants")
}

func TestDataHelpers_AndLoggerBridge(t *testing.T) {
	env := newTestEntEnv(t)

	// windLoggerBridge
	b := windLoggerBridge{h: env.bctx.NewLoggerHelper("test")}
	b.Debug(env.ctx, "d %s", "1")
	b.Info(env.ctx, "i %s", "2")
	b.Warn(env.ctx, "w %s", "3")
	b.Error(env.ctx, "e %s", "4")
	require.True(t, b.Enabled(gwLog.LevelInfo))
	require.NotNil(t, b.With("k", "v"))
	_ = bLogger.NewStdLogger()

	// NewDiscovery / NewPasswordCrypto
	require.Nil(t, NewDiscovery(env.bctx))
	crypto := NewPasswordCrypto()
	require.NotNil(t, crypto)
}

func TestRateLimiters_IsLocked(t *testing.T) {
	env := newTestEntEnv(t)
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })

	// AccessKeyRateLimiter
	var nilAK *AccessKeyRateLimiter
	locked, err := nilAK.IsLocked(env.ctx, "1.2.3.4", "ak1")
	require.NoError(t, err)
	require.False(t, locked)

	akRL := NewAccessKeyRateLimiter(env.bctx, rdb)
	locked, err = akRL.IsLocked(env.ctx, "1.2.3.4", "ak1")
	require.NoError(t, err)
	require.False(t, locked)
	for i := 0; i < accessKeyFailThreshold; i++ {
		_, _, _, _ = akRL.CheckAndIncr(env.ctx, "1.2.3.4", "ak1")
	}
	locked, err = akRL.IsLocked(env.ctx, "1.2.3.4", "ak1")
	require.NoError(t, err)
	require.True(t, locked)

	// LoginRateLimiter
	var nilLR *LoginRateLimiter
	locked, err = nilLR.IsLocked(env.ctx, "1.2.3.4", "alice")
	require.NoError(t, err)
	require.False(t, locked)

	loginRL := NewLoginRateLimiter(env.bctx, rdb)
	locked, err = loginRL.IsLocked(env.ctx, "1.2.3.4", "alice")
	require.NoError(t, err)
	require.False(t, locked)
	for i := 0; i < loginFailThreshold; i++ {
		_, _, _, _ = loginRL.CheckAndIncr(env.ctx, "1.2.3.4", "alice")
	}
	locked, err = loginRL.IsLocked(env.ctx, "1.2.3.4", "alice")
	require.NoError(t, err)
	require.True(t, locked)
}

func TestIsExistAndCountSweep_Batch4(t *testing.T) {
	env := newTestEntEnv(t)

	// Audit log repos IsExist
	checkFalse := func(name string, exist bool, err error) {
		t.Helper()
		require.NoError(t, err, name)
		require.False(t, exist, name)
	}

	e, err := NewApiAuditLogRepo(env.bctx, env.entClient).IsExist(env.ctx, 999)
	checkFalse("ApiAuditLog", e, err)
	e, err = NewDataAccessAuditLogRepo(env.bctx, env.entClient).IsExist(env.ctx, 999)
	checkFalse("DataAccessAuditLog", e, err)
	e, err = NewLoginAuditLogRepo(env.bctx, env.entClient).IsExist(env.ctx, 999)
	checkFalse("LoginAuditLog", e, err)
	e, err = NewOperationAuditLogRepo(env.bctx, env.entClient).IsExist(env.ctx, 999)
	checkFalse("OperationAuditLog", e, err)
	e, err = NewPermissionAuditLogRepo(env.bctx, env.entClient).IsExist(env.ctx, 999)
	checkFalse("PermissionAuditLog", e, err)
	e, err = NewPolicyEvaluationLogRepo(env.bctx, env.entClient).IsExist(env.ctx, 999)
	checkFalse("PolicyEvaluationLog", e, err)

	// Commerce / catalog / ops IsExist
	e, err = NewCartItemRepo(env.bctx, env.entClient).IsExist(env.ctx, 999)
	checkFalse("CartItem", e, err)
	ctRepo := NewCouponTemplateRepo(env.bctx, env.entClient)
	e, err = ctRepo.IsExist(env.ctx, 999)
	checkFalse("CouponTemplate", e, err)
	claimable, err := ctRepo.ListClaimable(env.ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.NotNil(t, claimable)

	e, err = NewGrouponActivityRepo(env.bctx, env.entClient).IsExist(env.ctx, 999)
	checkFalse("Groupon", e, err)
	e, err = NewInternalMessageRepo(env.bctx, env.entClient).IsExist(env.ctx, 999)
	checkFalse("InternalMessage", e, err)
	e, err = NewInvoiceRepo(env.bctx, env.entClient).IsExist(env.ctx, 999)
	checkFalse("Invoice", e, err)
	e, err = NewMemberTierRepo(env.bctx, env.entClient).IsExist(env.ctx, 999)
	checkFalse("MemberTier", e, err)
	items, err := NewOrderItemRepo(env.bctx, env.entClient).ListByOrderId(env.ctx, 999)
	require.NoError(t, err)
	require.Empty(t, items)
	e, err = NewOrderRepo(env.bctx, env.entClient).IsExist(env.ctx, 999)
	checkFalse("Order", e, err)
	e, err = NewPaymentTransactionRepo(env.bctx, env.entClient).IsExist(env.ctx, 999)
	checkFalse("PaymentTransaction", e, err)
	e, err = NewShipmentRepo(env.bctx, env.entClient).IsExist(env.ctx, 999)
	checkFalse("Shipment", e, err)
	e, err = NewShippingAddressRepo(env.bctx, env.entClient).IsExist(env.ctx, 999)
	checkFalse("ShippingAddress", e, err)
	e, err = NewShippingRateRepo(env.bctx, env.entClient).IsExist(env.ctx, 999)
	checkFalse("ShippingRate", e, err)
	e, err = NewSkuAttributeCombinationRepo(env.bctx, env.entClient).IsExist(env.ctx, 999)
	checkFalse("SkuAttributeCombination", e, err)
	e, err = NewSkuPriceRepo(env.bctx, env.entClient).IsExist(env.ctx, 999)
	checkFalse("SkuPrice", e, err)
	taskRepo := NewTaskRepo(env.bctx, env.entClient)
	e, err = taskRepo.IsExist(env.ctx, 999)
	checkFalse("Task", e, err)
	tcnt, err := taskRepo.Count(env.ctx, nil)
	require.NoError(t, err)
	require.Equal(t, 0, tcnt)
	e, err = NewTaxRateRepo(env.bctx, env.entClient).IsExist(env.ctx, 999)
	checkFalse("TaxRate", e, err)
	e, err = NewUserCouponRepo(env.bctx, env.entClient).IsExist(env.ctx, 999)
	checkFalse("UserCoupon", e, err)

	// PointsLedgerRepo Get
	plRepo := NewPointsLedgerRepo(env.bctx, env.entClient)
	_, err = plRepo.Get(env.ctx, nil)
	require.Error(t, err)
	_, err = plRepo.Get(env.ctx, &catalogV1.GetPointsLedgerRequest{Id: 999})
	require.Error(t, err)
	plRow, err := env.client.PointsLedger.Create().
		SetTenantID(1).
		SetUserID(1).
		SetDelta(10).
		SetBalanceAfter(10).
		Save(env.ctx)
	require.NoError(t, err)
	plDTO, err := plRepo.Get(env.ctx, &catalogV1.GetPointsLedgerRequest{Id: plRow.ID})
	require.NoError(t, err)
	require.Equal(t, plRow.ID, plDTO.GetId())

	// StockOpLogRepo CreateInTx + Get
	solRepo := NewStockOpLogRepo(env.bctx, env.entClient)
	_, err = solRepo.Get(env.ctx, nil)
	require.Error(t, err)
	tx, err := env.client.Tx(env.ctx)
	require.NoError(t, err)
	err = solRepo.CreateInTx(env.ctx, tx, 1, 1, 5, 10, 15, catalogV1.StockOpLog_MANUAL_ADJUST, 100, 1, "restock")
	require.NoError(t, err)
	require.NoError(t, tx.Commit())
	solRows, err := env.client.StockOpLog.Query().All(env.ctx)
	require.NoError(t, err)
	require.Len(t, solRows, 1)
	solDTO, err := solRepo.Get(env.ctx, &catalogV1.GetStockOpLogRequest{
		QueryBy: &catalogV1.GetStockOpLogRequest_Id{Id: solRows[0].ID},
	})
	require.NoError(t, err)
	require.Equal(t, solRows[0].ID, solDTO.GetId())

	// count() on PositionRepo, TenantRepo, RoleRepo
	pcnt, err := NewPositionRepo(env.bctx, env.entClient).count(env.ctx, nil)
	require.NoError(t, err)
	require.Equal(t, 0, pcnt)
	tencnt, err := NewTenantRepo(env.bctx, env.entClient).count(env.ctx, nil)
	require.NoError(t, err)
	require.Equal(t, 0, tencnt)
	rcnt, err := NewRoleRepo(env.bctx, env.entClient, nil, nil, nil, nil).count(env.ctx, nil)
	require.NoError(t, err)
	require.Equal(t, 0, rcnt)

	// Brand / Category IsExist & CleanTranslations
	bTr := NewBrandTranslationRepo(env.bctx, env.entClient)
	bRepo := NewBrandRepo(env.bctx, env.entClient, bTr)
	e, err = bRepo.IsExist(env.ctx, 999)
	checkFalse("Brand", e, err)

	cTr := NewCategoryTranslationRepo(env.bctx, env.entClient)
	cRepo := NewCategoryRepo(env.bctx, env.entClient, cTr)
	e, err = cRepo.IsExist(env.ctx, 999)
	checkFalse("Category", e, err)

	tx2, err := env.client.Tx(env.ctx)
	require.NoError(t, err)
	require.NoError(t, bRepo.CleanTranslations(env.ctx, tx2, 999))
	require.NoError(t, cRepo.CleanTranslations(env.ctx, tx2, 999))
	paRepo := NewProductAttributeRepo(env.bctx, env.entClient, NewProductAttributeTranslationRepo(env.bctx, env.entClient))
	require.NoError(t, paRepo.CleanTranslations(env.ctx, tx2, 999))
	pavRepo := NewProductAttributeValueRepo(env.bctx, env.entClient, NewProductAttributeValueTranslationRepo(env.bctx, env.entClient))
	require.NoError(t, pavRepo.CleanTranslations(env.ctx, tx2, 999))
	require.NoError(t, tx2.Commit())

	// PermissionRepo helpers
	permRepo := NewPermissionRepo(env.bctx, env.entClient, nil, nil)
	tx3, err := env.client.Tx(env.ctx)
	require.NoError(t, err)
	permIDs, err := permRepo.GetPermissionIDsByCodesWithTx(env.ctx, tx3, []string{"missing.code"})
	require.NoError(t, err)
	require.Empty(t, permIDs)
	require.NoError(t, tx3.Commit())
}
