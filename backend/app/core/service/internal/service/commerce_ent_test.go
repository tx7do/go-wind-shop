package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"

	catalogV1 "go-wind-shop/api/gen/go/catalog/service/v1"
	couponV1 "go-wind-shop/api/gen/go/coupon/service/v1"
	shippingV1 "go-wind-shop/api/gen/go/shipping/service/v1"
	"go-wind-shop/app/core/service/internal/data"
	"go-wind-shop/app/core/service/internal/data/ent/coupontemplate"
	"go-wind-shop/app/core/service/internal/data/ent/grouponactivity"
	"go-wind-shop/app/core/service/internal/data/ent/groupongroup"
	"go-wind-shop/app/core/service/internal/data/ent/membertier"
	"go-wind-shop/app/core/service/internal/data/ent/order"
	"go-wind-shop/app/core/service/internal/data/ent/promotion"
	"go-wind-shop/app/core/service/internal/data/ent/seckillactivity"
	"go-wind-shop/app/core/service/internal/data/ent/shipment"
	"go-wind-shop/app/core/service/internal/data/ent/usercoupon"
)

// Regression test for BUG-28: shipping an unpaid or cancelled order must return Conflict
// and roll back the shipment status update.
func TestShipmentService_FulfillmentClosedLoop(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()
	shipSvc := NewShipmentService(bCtx, data.NewShipmentRepo(bCtx, env.entClient), env.entClient)
	now := time.Now()

	// Case 1: Order is CANCELLED -> shipping must fail and shipment stays PENDING
	cancelledOrder := env.client.Order.Create().
		SetUserID(1).SetTenantID(0).SetCurrency("CNY").
		SetStatus(order.StatusOrderStatusCancelled).
		SetTotalAmount(1000).SetIdempotencyKey("ship-cancel").
		SetCreatedAt(now).SaveX(env.ctx)
	shipCancelled := env.client.Shipment.Create().
		SetOrderID(cancelledOrder.ID).
		SetStatus(shipment.StatusShipmentStatusPending).
		SetTenantID(0).SetCreatedAt(now).SaveX(env.ctx)

	_, err := shipSvc.Update(env.ctx, &shippingV1.UpdateShipmentRequest{
		Id: shipCancelled.ID,
		Data: &shippingV1.Shipment{
			OrderId:        trans.Ptr(cancelledOrder.ID),
			Status:         shippingV1.Shipment_SHIPPED.Enum(),
			Carrier:        trans.Ptr("SF"),
			TrackingNumber: trans.Ptr("SF123"),
		},
		ExpectedStatus: []shippingV1.Shipment_Status{shippingV1.Shipment_PENDING},
	})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "order status precondition failed")
	assert.Equal(t, shipment.StatusShipmentStatusPending, *env.client.Shipment.GetX(env.ctx, shipCancelled.ID).Status)
	assert.Equal(t, order.StatusOrderStatusCancelled, *env.client.Order.GetX(env.ctx, cancelledOrder.ID).Status)

	// Case 2: Order is PAID -> shipping atomically flips shipment SHIPPED and order FULFILLED
	paidOrder := env.client.Order.Create().
		SetUserID(1).SetTenantID(0).SetCurrency("CNY").
		SetStatus(order.StatusOrderStatusPaid).
		SetTotalAmount(2000).SetIdempotencyKey("ship-paid").
		SetCreatedAt(now).SaveX(env.ctx)
	shipPaid := env.client.Shipment.Create().
		SetOrderID(paidOrder.ID).
		SetStatus(shipment.StatusShipmentStatusPending).
		SetTenantID(0).SetCreatedAt(now).SaveX(env.ctx)

	_, err = shipSvc.Update(env.ctx, &shippingV1.UpdateShipmentRequest{
		Id: shipPaid.ID,
		Data: &shippingV1.Shipment{
			OrderId:        trans.Ptr(paidOrder.ID),
			Status:         shippingV1.Shipment_SHIPPED.Enum(),
			Carrier:        trans.Ptr("SF"),
			TrackingNumber: trans.Ptr("SF456"),
		},
		ExpectedStatus: []shippingV1.Shipment_Status{shippingV1.Shipment_PENDING},
	})
	require.NoError(t, err)
	assert.Equal(t, shipment.StatusShipmentStatusShipped, *env.client.Shipment.GetX(env.ctx, shipPaid.ID).Status)
	assert.Equal(t, order.StatusOrderStatusFulfilled, *env.client.Order.GetX(env.ctx, paidOrder.ID).Status)

	// Case 3: Shipping the already-SHIPPED shipment again must fail Conflict
	_, err = shipSvc.Update(env.ctx, &shippingV1.UpdateShipmentRequest{
		Id: shipPaid.ID,
		Data: &shippingV1.Shipment{
			OrderId: trans.Ptr(paidOrder.ID),
			Status:  shippingV1.Shipment_SHIPPED.Enum(),
		},
		ExpectedStatus: []shippingV1.Shipment_Status{shippingV1.Shipment_PENDING},
	})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "shipment status precondition failed")
}

// Regression test for BUG-29: ExchangePointsForCoupon must NOT increment redeemed_count at issue time.
func TestPointsLedgerService_CheckInAwardDeductAndExchange(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()
	tierSvc := NewMemberTierService(bCtx, data.NewMemberTierRepo(bCtx, env.entClient), env.entClient)
	tmplRepo := data.NewCouponTemplateRepo(bCtx, env.entClient)
	pointsSvc := NewPointsLedgerService(bCtx, data.NewPointsLedgerRepo(bCtx, env.entClient), env.entClient, tmplRepo, tierSvc)
	now := time.Now()

	// Seed a Gold tier: min_spend=10000, multiplier=2
	env.client.MemberTier.Create().
		SetName("Gold").SetLevel(2).SetMinSpend(10000).SetPointsMultiplier(2).
		SetCurrency("CNY").SetStatus(membertier.StatusMemberTierStatusActive).
		SetTenantID(0).SetCreatedAt(now).ExecX(env.ctx)

	// Seed a PAID order of 15000 so user qualifies for Gold (2x points)
	env.client.Order.Create().
		SetUserID(7).SetTenantID(0).SetCurrency("CNY").
		SetStatus(order.StatusOrderStatusPaid).
		SetTotalAmount(15000).SetIdempotencyKey("pts-ord-1").
		SetCreatedAt(now).ExecX(env.ctx)

	// Check-in + idempotency
	c1, err := pointsSvc.CheckIn(env.ctx, &catalogV1.CheckInRequest{UserId: 7})
	require.NoError(t, err)
	assert.False(t, c1.GetAlreadyCheckedIn())
	assert.Equal(t, int64(5), c1.GetAwarded())

	c2, err := pointsSvc.CheckIn(env.ctx, &catalogV1.CheckInRequest{UserId: 7})
	require.NoError(t, err)
	assert.True(t, c2.GetAlreadyCheckedIn())
	assert.Equal(t, int64(0), c2.GetAwarded())

	st, err := pointsSvc.GetCheckInStatus(env.ctx, &catalogV1.GetCheckInStatusRequest{UserId: 7})
	require.NoError(t, err)
	assert.True(t, st.GetCheckedInToday())
	assert.Equal(t, int32(1), st.GetConsecutiveDays())

	// AwardForOrder: 10000 / 100 * 2 (Gold multiplier) = 200; idempotent on repeat
	require.NoError(t, pointsSvc.AwardForOrder(env.ctx, 7, 501, 10000))
	require.NoError(t, pointsSvc.AwardForOrder(env.ctx, 7, 501, 10000))

	bal, err := pointsSvc.GetUserPointsBalance(env.ctx, &catalogV1.GetUserPointsBalanceRequest{UserId: 7})
	require.NoError(t, err)
	assert.Equal(t, int64(205), bal.GetBalance())

	// ExchangePointsForCoupon: costs 100 points, must leave redeemed_count == 0
	tmpl := env.client.CouponTemplate.Create().
		SetDiscountType(coupontemplate.DiscountTypeCouponTemplateDiscountTypeFixedAmount).
		SetDiscountValue(1000).
		SetCurrency("CNY").
		SetPointsPrice(100).
		SetMaxRedemptions(5).
		SetRedeemedCount(0).
		SetStatus(coupontemplate.StatusCouponTemplateStatusActive).
		SetValidFrom(now.Add(-time.Hour)).
		SetValidUntil(now.Add(time.Hour)).
		SetTenantID(0).
		SetCreatedAt(now).
		SaveX(env.ctx)

	exResp, err := pointsSvc.ExchangePointsForCoupon(env.ctx, &catalogV1.ExchangePointsForCouponRequest{
		UserId:           7,
		CouponTemplateId: tmpl.ID,
	})
	require.NoError(t, err)
	assert.Equal(t, int64(100), exResp.GetPointsDeducted())
	assert.Equal(t, int64(105), exResp.GetBalance())
	assert.Equal(t, int32(0), *env.client.CouponTemplate.GetX(env.ctx, tmpl.ID).RedeemedCount,
		"redeemed_count must only increment on order redemption, not coupon exchange")

	// Refund reversal (DeductForOrder): floors at 0
	require.NoError(t, pointsSvc.DeductForOrder(env.ctx, 501))
	require.NoError(t, pointsSvc.DeductForOrder(env.ctx, 501)) // idempotent
	balAfter, err := pointsSvc.GetUserPointsBalance(env.ctx, &catalogV1.GetUserPointsBalanceRequest{UserId: 7})
	require.NoError(t, err)
	assert.Equal(t, int64(0), balAfter.GetBalance())

	// MemberTier GetUserTierInfo
	tierInfo, err := tierSvc.GetUserTierInfo(env.ctx, &catalogV1.GetUserTierInfoRequest{UserId: 7})
	require.NoError(t, err)
	require.NotNil(t, tierInfo.GetTier())
	assert.Equal(t, "Gold", tierInfo.GetTier().GetName())
	assert.Equal(t, int32(2), tierSvc.GetPointsMultiplierForUser(env.ctx, 7))
}

func TestGrouponService_HandleGrouponSweep(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()
	svc := NewGrouponService(bCtx, data.NewGrouponActivityRepo(bCtx, env.entClient), env.entClient)
	now := time.Now()

	act := env.client.GrouponActivity.Create().
		SetName("Sweep Test").SetSkuID(1).SetGroupPrice(500).SetGroupSize(2).SetGroupValidHours(24).
		SetCurrency("CNY").SetStatus(grouponactivity.StatusGrouponStatusActive).
		SetValidFrom(now.Add(-time.Hour)).SetValidUntil(now.Add(time.Hour)).
		SetTenantID(0).SetCreatedAt(now).SaveX(env.ctx)

	// Group 1: 2 paid orders -> SUCCESS
	gSuccess := env.client.GrouponGroup.Create().
		SetActivityID(act.ID).SetLeaderOrderID(1).SetMemberCount(2).SetPaidCount(0).SetTargetSize(2).
		SetStatus(groupongroup.StatusGrouponGroupStatusOpening).
		SetExpireAt(now.Add(time.Hour)).SetCreatedAt(now).SaveX(env.ctx)
	env.client.Order.Create().SetUserID(1).SetTenantID(0).SetCurrency("CNY").
		SetStatus(order.StatusOrderStatusPaid).SetTotalAmount(500).SetGrouponGroupID(gSuccess.ID).
		SetIdempotencyKey("gs-1").SetCreatedAt(now).ExecX(env.ctx)
	env.client.Order.Create().SetUserID(2).SetTenantID(0).SetCurrency("CNY").
		SetStatus(order.StatusOrderStatusPaid).SetTotalAmount(500).SetGrouponGroupID(gSuccess.ID).
		SetIdempotencyKey("gs-2").SetCreatedAt(now).ExecX(env.ctx)

	// Group 2: expired with only 1 paid order -> FAILED
	gFail := env.client.GrouponGroup.Create().
		SetActivityID(act.ID).SetLeaderOrderID(3).SetMemberCount(1).SetPaidCount(0).SetTargetSize(2).
		SetStatus(groupongroup.StatusGrouponGroupStatusOpening).
		SetExpireAt(now.Add(-time.Minute)).SetCreatedAt(now).SaveX(env.ctx)
	env.client.Order.Create().SetUserID(3).SetTenantID(0).SetCurrency("CNY").
		SetStatus(order.StatusOrderStatusPaid).SetTotalAmount(500).SetGrouponGroupID(gFail.ID).
		SetIdempotencyKey("gf-1").SetCreatedAt(now).ExecX(env.ctx)

	require.NoError(t, svc.HandleGrouponSweep("groupon.sweep", nil))
	assert.Equal(t, groupongroup.StatusGrouponGroupStatusSuccess, *env.client.GrouponGroup.GetX(env.ctx, gSuccess.ID).Status)
	assert.Equal(t, groupongroup.StatusGrouponGroupStatusFailed, *env.client.GrouponGroup.GetX(env.ctx, gFail.ID).Status)
}

func TestSeckillAndPromotion_EntFlows(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()
	promoSvc := NewPromotionService(bCtx, data.NewPromotionRepo(bCtx, env.entClient), env.entClient)
	now := time.Now()

	// Seed SKU + price
	skuEnt := env.client.Sku.Create().SetProductID(88).SetSkuCode("SK-88").SetStockQty(20).SetCreatedAt(now).SaveX(env.ctx)
	env.client.SkuPrice.Create().SetSkuID(skuEnt.ID).SetCurrency("CNY").SetAmount("10000").SetCreatedAt(now).ExecX(env.ctx)

	// Special price promotion: 8000 (priority 5) beats 9000 (priority 1)
	env.client.Promotion.Create().SetName("SP Low").SetPromoType(promotion.PromoTypePromotionTypeSpecialPrice).
		SetProductID(88).SetSpecialPrice(9000).SetPriority(1).SetCurrency("CNY").
		SetStatus(promotion.StatusPromotionStatusActive).SetValidFrom(now.Add(-time.Hour)).SetValidUntil(now.Add(time.Hour)).
		SetTenantID(0).SetCreatedAt(now).ExecX(env.ctx)
	env.client.Promotion.Create().SetName("SP High").SetPromoType(promotion.PromoTypePromotionTypeSpecialPrice).
		SetProductID(88).SetSpecialPrice(8000).SetPriority(5).SetCurrency("CNY").
		SetStatus(promotion.StatusPromotionStatusActive).SetValidFrom(now.Add(-time.Hour)).SetValidUntil(now.Add(time.Hour)).
		SetTenantID(0).SetCreatedAt(now).ExecX(env.ctx)
	// Full reduction: spend 10000 save 1500
	env.client.Promotion.Create().SetName("FR 15").SetPromoType(promotion.PromoTypePromotionTypeFullReduction).
		SetThresholdAmount(10000).SetReductionAmount(1500).SetCurrency("CNY").
		SetStatus(promotion.StatusPromotionStatusActive).SetValidFrom(now.Add(-time.Hour)).SetValidUntil(now.Add(time.Hour)).
		SetTenantID(0).SetCreatedAt(now).ExecX(env.ctx)

	qResp, err := promoSvc.QuoteOrderPromotions(env.ctx, &catalogV1.QuoteOrderPromotionsRequest{
		Currency: trans.Ptr("CNY"),
		Items:    []*catalogV1.QuoteOrderPromotionsRequest_QuoteOrderItem{{SkuId: skuEnt.ID, Quantity: 2}},
	})
	require.NoError(t, err)
	assert.Equal(t, int64(16000), qResp.GetOriginalAmount())
	assert.Equal(t, int64(1500), qResp.GetPromoDiscount())

	// Seckill tx deduction & limit check
	sk := env.client.SeckillActivity.Create().
		SetName("Flash").SetSkuID(skuEnt.ID).SetSeckillPrice(5000).SetTotalStock(3).SetSoldCount(0).SetPerUserLimit(2).
		SetCurrency("CNY").SetStatus(seckillactivity.StatusSeckillStatusActive).
		SetValidFrom(now.Add(-time.Hour)).SetValidUntil(now.Add(time.Hour)).
		SetTenantID(0).SetCreatedAt(now).SaveX(env.ctx)

	tx, err := env.client.Tx(env.ctx)
	require.NoError(t, err)
	hit, ok := activeSeckillInTx(env.ctx, tx, skuEnt.ID, now)
	assert.True(t, ok)
	assert.Equal(t, sk.ID, hit.ID)
	require.NoError(t, checkSeckillUserLimitInTx(env.ctx, tx, hit, 1, 2))
	assert.Error(t, checkSeckillUserLimitInTx(env.ctx, tx, hit, 1, 3))
	require.NoError(t, deductSeckillInTx(env.ctx, tx, sk.ID, 2))
	assert.Error(t, deductSeckillInTx(env.ctx, tx, sk.ID, 2)) // sold=2, total=3 -> cannot deduct 2
	require.NoError(t, tx.Commit())
	assert.Equal(t, int32(2), env.client.SeckillActivity.GetX(env.ctx, sk.ID).SoldCount)
}

func TestUserCouponService_ClaimAndSweepExpired(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()
	tmplRepo := data.NewCouponTemplateRepo(bCtx, env.entClient)
	ucRepo := data.NewUserCouponRepo(bCtx, env.entClient)
	ucSvc := NewUserCouponService(bCtx, ucRepo, tmplRepo, env.entClient)
	now := time.Now()

	// Claimable active template with per-user limit 1
	tmpl := env.client.CouponTemplate.Create().
		SetClaimable(true).
		SetDiscountType(coupontemplate.DiscountTypeCouponTemplateDiscountTypeFixedAmount).
		SetDiscountValue(500).
		SetCurrency("CNY").
		SetMaxRedemptions(10).
		SetMaxRedemptionsPerUser(1).
		SetRedeemedCount(0).
		SetStatus(coupontemplate.StatusCouponTemplateStatusActive).
		SetValidFrom(now.Add(-time.Hour)).
		SetValidUntil(now.Add(time.Hour)).
		SetTenantID(0).
		SetCreatedAt(now).
		SaveX(env.ctx)

	uCtx := newUserCtx(42, 0)
	_, err := ucSvc.Claim(uCtx, &couponV1.ClaimCouponRequest{CouponTemplateId: tmpl.ID})
	require.NoError(t, err)

	// Second claim must hit per-user limit
	_, err = ucSvc.Claim(uCtx, &couponV1.ClaimCouponRequest{CouponTemplateId: tmpl.ID})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "per-user issuance limit")

	// Expired template sweep
	expTmpl := env.client.CouponTemplate.Create().
		SetDiscountType(coupontemplate.DiscountTypeCouponTemplateDiscountTypeFixedAmount).
		SetDiscountValue(500).
		SetCurrency("CNY").
		SetStatus(coupontemplate.StatusCouponTemplateStatusActive).
		SetValidFrom(now.Add(-48 * time.Hour)).
		SetValidUntil(now.Add(-24 * time.Hour)).
		SetTenantID(0).
		SetCreatedAt(now).
		SaveX(env.ctx)
	ucUnused := env.client.UserCoupon.Create().
		SetUserID(42).SetCouponTemplateID(expTmpl.ID).
		SetStatus(usercoupon.StatusUserCouponStatusUnused).SetTenantID(0).SetCreatedAt(now).SaveX(env.ctx)
	ucUsed := env.client.UserCoupon.Create().
		SetUserID(42).SetCouponTemplateID(expTmpl.ID).
		SetStatus(usercoupon.StatusUserCouponStatusUsed).SetTenantID(0).SetCreatedAt(now).SaveX(env.ctx)

	require.NoError(t, ucSvc.SweepExpiredCoupons(env.ctx))
	assert.Equal(t, usercoupon.StatusUserCouponStatusExpired, *env.client.UserCoupon.GetX(env.ctx, ucUnused.ID).Status)
	assert.Equal(t, usercoupon.StatusUserCouponStatusUsed, *env.client.UserCoupon.GetX(env.ctx, ucUsed.ID).Status)
}
