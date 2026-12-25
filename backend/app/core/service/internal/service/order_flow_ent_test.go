package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"

	orderV1 "go-wind-shop/api/gen/go/order/service/v1"
	"go-wind-shop/app/core/service/internal/data"
	"go-wind-shop/app/core/service/internal/data/ent/cartitem"
	"go-wind-shop/app/core/service/internal/data/ent/coupontemplate"
	"go-wind-shop/app/core/service/internal/data/ent/grouponactivity"
	"go-wind-shop/app/core/service/internal/data/ent/groupongroup"
	"go-wind-shop/app/core/service/internal/data/ent/order"
	"go-wind-shop/app/core/service/internal/data/ent/orderitem"
	"go-wind-shop/app/core/service/internal/data/ent/paymenttransaction"
	"go-wind-shop/app/core/service/internal/data/ent/promotion"
	"go-wind-shop/app/core/service/internal/data/ent/seckillactivity"
	"go-wind-shop/app/core/service/internal/data/ent/shippingrate"
	"go-wind-shop/app/core/service/internal/data/ent/skuprice"
	"go-wind-shop/app/core/service/internal/data/ent/stockoplog"
	"go-wind-shop/app/core/service/internal/data/ent/taxrate"
	"go-wind-shop/app/core/service/internal/data/ent/usercoupon"
)

func newTestOrderService(env *testEntEnv) *OrderService {
	bCtx := newTestBootstrapContext()
	orderRepo := data.NewOrderRepo(bCtx, env.entClient)
	orderItemRepo := data.NewOrderItemRepo(bCtx, env.entClient)
	skuRepo := data.NewSkuRepo(bCtx, env.entClient)
	cartItemRepo := data.NewCartItemRepo(bCtx, env.entClient)
	grouponRepo := data.NewGrouponActivityRepo(bCtx, env.entClient)
	grouponSvc := NewGrouponService(bCtx, grouponRepo, env.entClient)
	return NewOrderService(bCtx, orderRepo, orderItemRepo, skuRepo, cartItemRepo, env.entClient, nil, nil, grouponSvc)
}

func seedCartWithSKU(t *testing.T, env *testEntEnv, userId, tenantId int64, productId int64, stock int32, price string, qty int32) (int64, int64) {
	t.Helper()
	cartEnt := env.client.Cart.Create().
		SetUserID(userId).
		SetTenantID(tenantId).
		SetCreatedAt(time.Now()).
		SaveX(env.ctx)

	skuEnt := env.client.Sku.Create().
		SetProductID(productId).
		SetSkuCode("SKU-" + time.Now().Format("150405.000000")).
		SetStockQty(stock).
		SetCreatedAt(time.Now()).
		SaveX(env.ctx)

	env.client.SkuPrice.Create().
		SetSkuID(skuEnt.ID).
		SetCurrency("CNY").
		SetAmount(price).
		SetCreatedAt(time.Now()).
		ExecX(env.ctx)

	env.client.CartItem.Create().
		SetCartID(cartEnt.ID).
		SetSkuID(skuEnt.ID).
		SetQuantity(qty).
		SetTenantID(tenantId).
		SetCreatedAt(time.Now()).
		ExecX(env.ctx)

	return cartEnt.ID, skuEnt.ID
}

func TestOrderService_Create_FullClosedLoop(t *testing.T) {
	env := newTestEntEnv(t)
	svc := newTestOrderService(env)

	const (
		userId   = int64(10)
		tenantId = int64(0)
		prodId   = int64(100)
	)
	cartId, skuId := seedCartWithSKU(t, env, userId, tenantId, prodId, 20, "10000", 2) // 2 * 100.00 = 200.00

	// Shipping rate: base 500 + per_unit 200 * 2 = 900
	env.client.ShippingRate.Create().
		SetRegion("CN-EAST").
		SetCurrency("CNY").
		SetBaseFee(500).
		SetPerUnitFee(200).
		SetStatus(shippingrate.StatusShippingRateStatusActive).
		SetTenantID(tenantId).
		SetCreatedAt(time.Now()).
		ExecX(env.ctx)

	// Tax rate: 10% of taxable (original - discount)
	env.client.TaxRate.Create().
		SetRegion("CN-EAST").
		SetCurrency("CNY").
		SetTaxRate(10).
		SetStatus(taxrate.StatusTaxRateStatusActive).
		SetTenantID(tenantId).
		SetCreatedAt(time.Now()).
		ExecX(env.ctx)

	// Coupon: fixed 2000 off
	now := time.Now()
	tmpl := env.client.CouponTemplate.Create().
		SetDiscountType(coupontemplate.DiscountTypeCouponTemplateDiscountTypeFixedAmount).
		SetDiscountValue(2000).
		SetCurrency("CNY").
		SetMaxRedemptions(10).
		SetRedeemedCount(0).
		SetStatus(coupontemplate.StatusCouponTemplateStatusActive).
		SetValidFrom(now.Add(-time.Hour)).
		SetValidUntil(now.Add(time.Hour)).
		SetTenantID(tenantId).
		SetCreatedAt(now).
		SaveX(env.ctx)

	uc := env.client.UserCoupon.Create().
		SetUserID(userId).
		SetCouponTemplateID(tmpl.ID).
		SetStatus(usercoupon.StatusUserCouponStatusUnused).
		SetTenantID(tenantId).
		SetCreatedAt(now).
		SaveX(env.ctx)

	// Promotion: FULL_REDUCTION 10000 -> 1000
	env.client.Promotion.Create().
		SetName("Spend 100 Save 10").
		SetPromoType(promotion.PromoTypePromotionTypeFullReduction).
		SetThresholdAmount(10000).
		SetReductionAmount(1000).
		SetCurrency("CNY").
		SetStatus(promotion.StatusPromotionStatusActive).
		SetValidFrom(now.Add(-time.Hour)).
		SetValidUntil(now.Add(time.Hour)).
		SetTenantID(tenantId).
		SetCreatedAt(now).
		ExecX(env.ctx)

	_, err := svc.Create(env.ctx, &orderV1.CreateOrderRequest{
		CouponId: trans.Ptr(uc.ID),
		Data: &orderV1.Order{
			UserId:         trans.Ptr(userId),
			TenantId:       trans.Ptr(tenantId),
			Currency:       trans.Ptr("CNY"),
			IdempotencyKey: trans.Ptr("idem-full-1"),
			ShippingRegion: trans.Ptr("CN-EAST"),
		},
	})
	require.NoError(t, err)

	// Verify order amounts: original=20000, discount=2000+1000=3000, taxable=17000, tax=1700, shipping=900, final=19600
	o := env.client.Order.Query().Where(order.IdempotencyKeyEQ("idem-full-1")).OnlyX(env.ctx)
	assert.Equal(t, order.StatusOrderStatusPendingPayment, *o.Status)
	assert.Equal(t, int64(20000), *o.OriginalAmount)
	assert.Equal(t, int64(3000), *o.DiscountAmount)
	assert.Equal(t, int64(900), *o.ShippingFee)
	assert.Equal(t, int64(1700), *o.TaxAmount)
	assert.Equal(t, int64(19600), *o.TotalAmount)

	// Verify SKU deducted + StockOpLog written + cart cleared
	skuEnt := env.client.Sku.GetX(env.ctx, skuId)
	assert.Equal(t, int32(18), *skuEnt.StockQty)
	logs := env.client.StockOpLog.Query().Where(stockoplog.SkuIDEQ(skuId)).AllX(env.ctx)
	require.Len(t, logs, 1)
	assert.Equal(t, int32(-2), *logs[0].Delta)
	assert.Equal(t, stockoplog.ReasonStockOpReasonOrderDeduct, *logs[0].Reason)

	remCart := env.client.CartItem.Query().Where(cartitem.CartIDEQ(cartId)).CountX(env.ctx)
	assert.Equal(t, 0, remCart)

	// Verify coupon marked USED and template redeemed_count incremented to 1
	ucAfter := env.client.UserCoupon.GetX(env.ctx, uc.ID)
	assert.Equal(t, usercoupon.StatusUserCouponStatusUsed, *ucAfter.Status)
	assert.Equal(t, o.ID, *ucAfter.RedeemedOrderID)
	tmplAfter := env.client.CouponTemplate.GetX(env.ctx, tmpl.ID)
	assert.Equal(t, int32(1), *tmplAfter.RedeemedCount)
}

func TestOrderService_Create_RejectsInvalidCartOrStock(t *testing.T) {
	env := newTestEntEnv(t)
	svc := newTestOrderService(env)

	// Missing cart
	_, err := svc.Create(env.ctx, &orderV1.CreateOrderRequest{
		Data: &orderV1.Order{
			UserId:         trans.Ptr(int64(999)),
			TenantId:       trans.Ptr(int64(0)),
			Currency:       trans.Ptr("CNY"),
			IdempotencyKey: trans.Ptr("idem-no-cart"),
		},
	})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "cart is empty")

	// Empty cart
	env.client.Cart.Create().SetUserID(2).SetTenantID(0).SetCreatedAt(time.Now()).ExecX(env.ctx)
	_, err = svc.Create(env.ctx, &orderV1.CreateOrderRequest{
		Data: &orderV1.Order{
			UserId:         trans.Ptr(int64(2)),
			TenantId:       trans.Ptr(int64(0)),
			Currency:       trans.Ptr("CNY"),
			IdempotencyKey: trans.Ptr("idem-empty"),
		},
	})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "cart is empty")

	// Insufficient stock
	seedCartWithSKU(t, env, 3, 0, 10, 1, "5000", 5)
	_, err = svc.Create(env.ctx, &orderV1.CreateOrderRequest{
		Data: &orderV1.Order{
			UserId:         trans.Ptr(int64(3)),
			TenantId:       trans.Ptr(int64(0)),
			Currency:       trans.Ptr("CNY"),
			IdempotencyKey: trans.Ptr("idem-low-stock"),
		},
	})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "insufficient stock")
}

// Regression test for BUG-26: participant groupon orders must bind groupon_group_id
// and only increment MemberCount once even with multiple cart items.
func TestOrderService_Create_GrouponLeaderAndParticipant(t *testing.T) {
	env := newTestEntEnv(t)
	svc := newTestOrderService(env)

	now := time.Now()
	_, skuId := seedCartWithSKU(t, env, 1, 0, 50, 50, "10000", 1)

	act := env.client.GrouponActivity.Create().
		SetName("2-Person Group").
		SetSkuID(skuId).
		SetGroupPrice(6000).
		SetGroupSize(2).
		SetGroupValidHours(24).
		SetCurrency("CNY").
		SetStatus(grouponactivity.StatusGrouponStatusActive).
		SetValidFrom(now.Add(-time.Hour)).
		SetValidUntil(now.Add(time.Hour)).
		SetTenantID(0).
		SetCreatedAt(now).
		SaveX(env.ctx)

	// Leader opens a group
	_, err := svc.Create(env.ctx, &orderV1.CreateOrderRequest{
		GrouponActivityId: trans.Ptr(act.ID),
		Data: &orderV1.Order{
			UserId:         trans.Ptr(int64(1)),
			TenantId:       trans.Ptr(int64(0)),
			Currency:       trans.Ptr("CNY"),
			IdempotencyKey: trans.Ptr("grp-leader"),
		},
	})
	require.NoError(t, err)

	leaderOrder := env.client.Order.Query().Where(order.IdempotencyKeyEQ("grp-leader")).OnlyX(env.ctx)
	require.NotNil(t, leaderOrder.GrouponGroupID)
	groupId := *leaderOrder.GrouponGroupID
	assert.Equal(t, int64(6000), *leaderOrder.TotalAmount)

	// Participant joins with TWO cart items (same SKU) — MemberCount must only become 2, not 3!
	partCart := env.client.Cart.Create().SetUserID(2).SetTenantID(0).SetCreatedAt(now).SaveX(env.ctx)
	env.client.CartItem.Create().SetCartID(partCart.ID).SetSkuID(skuId).SetQuantity(1).SetTenantID(0).SetCreatedAt(now).ExecX(env.ctx)
	env.client.CartItem.Create().SetCartID(partCart.ID).SetSkuID(skuId).SetQuantity(1).SetTenantID(0).SetCreatedAt(now).ExecX(env.ctx)

	_, err = svc.Create(env.ctx, &orderV1.CreateOrderRequest{
		GrouponActivityId: trans.Ptr(act.ID),
		GrouponGroupId:    trans.Ptr(groupId),
		Data: &orderV1.Order{
			UserId:         trans.Ptr(int64(2)),
			TenantId:       trans.Ptr(int64(0)),
			Currency:       trans.Ptr("CNY"),
			IdempotencyKey: trans.Ptr("grp-part"),
		},
	})
	require.NoError(t, err)

	partOrder := env.client.Order.Query().Where(order.IdempotencyKeyEQ("grp-part")).OnlyX(env.ctx)
	require.NotNil(t, partOrder.GrouponGroupID, "participant order must bind groupon_group_id")
	assert.Equal(t, groupId, *partOrder.GrouponGroupID)

	grp := env.client.GrouponGroup.GetX(env.ctx, groupId)
	assert.Equal(t, int32(2), grp.MemberCount, "multi-item cart must only increment MemberCount once")

	// BUG-37 regression: per_user_limit=1 must reject a second groupon order from the same user
	env.client.GrouponActivity.UpdateOneID(act.ID).SetPerUserLimit(1).ExecX(env.ctx)
	env.client.CartItem.Create().SetCartID(partCart.ID).SetSkuID(skuId).SetQuantity(1).SetTenantID(0).SetCreatedAt(now).ExecX(env.ctx)
	_, err = svc.Create(env.ctx, &orderV1.CreateOrderRequest{
		GrouponActivityId: trans.Ptr(act.ID),
		Data: &orderV1.Order{
			UserId:         trans.Ptr(int64(2)),
			TenantId:       trans.Ptr(int64(0)),
			Currency:       trans.Ptr("CNY"),
			IdempotencyKey: trans.Ptr("grp-limit-exceed"),
		},
	})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "per-user limit exceeded")
}

// Regression test for BUG-27: ExpireOrderByTimeout must be idempotent and never double-restore stock or coupons.
func TestOrderService_ExpireOrderByTimeout_IdempotentAndNoDoubleRestore(t *testing.T) {
	env := newTestEntEnv(t)
	svc := newTestOrderService(env)

	now := time.Now()
	_, skuId := seedCartWithSKU(t, env, 1, 0, 100, 10, "5000", 3)

	tmpl := env.client.CouponTemplate.Create().
		SetDiscountType(coupontemplate.DiscountTypeCouponTemplateDiscountTypeFixedAmount).
		SetDiscountValue(1000).
		SetCurrency("CNY").
		SetMaxRedemptions(5).
		SetRedeemedCount(0).
		SetStatus(coupontemplate.StatusCouponTemplateStatusActive).
		SetValidFrom(now.Add(-time.Hour)).
		SetValidUntil(now.Add(time.Hour)).
		SetTenantID(0).
		SetCreatedAt(now).
		SaveX(env.ctx)

	uc := env.client.UserCoupon.Create().
		SetUserID(1).
		SetCouponTemplateID(tmpl.ID).
		SetStatus(usercoupon.StatusUserCouponStatusUnused).
		SetTenantID(0).
		SetCreatedAt(now).
		SaveX(env.ctx)

	_, err := svc.Create(env.ctx, &orderV1.CreateOrderRequest{
		CouponId: trans.Ptr(uc.ID),
		Data: &orderV1.Order{
			UserId:         trans.Ptr(int64(1)),
			TenantId:       trans.Ptr(int64(0)),
			Currency:       trans.Ptr("CNY"),
			IdempotencyKey: trans.Ptr("idem-expire"),
		},
	})
	require.NoError(t, err)

	o := env.client.Order.Query().Where(order.IdempotencyKeyEQ("idem-expire")).OnlyX(env.ctx)
	// Seed an orphan SUCCEEDED payment to verify cleanup
	orphanTx := env.client.PaymentTransaction.Create().
		SetOrderID(o.ID).
		SetUserID(1).
		SetAmount(*o.TotalAmount).
		SetStatus(paymenttransaction.StatusPaymentTransactionStatusSucceeded).
		SetCurrency("CNY").
		SetTenantID(0).
		SetCreatedAt(now).
		SaveX(env.ctx)

	// First expire: should expire, restore stock (7 -> 10), restore coupon (1 -> 0), flip orphan tx to FAILED
	resp1, err := svc.ExpireOrderByTimeout(env.ctx, &orderV1.ExpireOrderByTimeoutRequest{OrderId: trans.Ptr(o.ID)})
	require.NoError(t, err)
	assert.True(t, resp1.GetExpired())

	assert.Equal(t, int32(10), *env.client.Sku.GetX(env.ctx, skuId).StockQty)
	assert.Equal(t, usercoupon.StatusUserCouponStatusUnused, *env.client.UserCoupon.GetX(env.ctx, uc.ID).Status)
	assert.Equal(t, int32(0), *env.client.CouponTemplate.GetX(env.ctx, tmpl.ID).RedeemedCount)
	assert.Equal(t, paymenttransaction.StatusPaymentTransactionStatusFailed, *env.client.PaymentTransaction.GetX(env.ctx, orphanTx.ID).Status)

	// Second expire: must be a no-op
	resp2, err := svc.ExpireOrderByTimeout(env.ctx, &orderV1.ExpireOrderByTimeoutRequest{OrderId: trans.Ptr(o.ID)})
	require.NoError(t, err)
	assert.False(t, resp2.GetExpired())
	assert.Equal(t, int32(10), *env.client.Sku.GetX(env.ctx, skuId).StockQty)
	assert.Equal(t, int32(0), *env.client.CouponTemplate.GetX(env.ctx, tmpl.ID).RedeemedCount)
}

func TestOrderService_CancelConfirmRefundAndSweep(t *testing.T) {
	env := newTestEntEnv(t)
	svc := newTestOrderService(env)
	now := time.Now()

	// CancelOrder: owner succeeds, non-owner forbidden
	_, skuId := seedCartWithSKU(t, env, 1, 0, 100, 10, "5000", 2)
	oCancel := env.client.Order.Create().
		SetUserID(1).SetTenantID(0).SetCurrency("CNY").
		SetStatus(order.StatusOrderStatusPendingPayment).
		SetTotalAmount(10000).SetIdempotencyKey("cancel-1").
		SetCreatedAt(now).SaveX(env.ctx)
	env.client.OrderItem.Create().SetOrderID(oCancel.ID).SetSkuID(skuId).SetQuantity(2).SetUnitPrice(5000).SetSubtotal(10000).SetCreatedAt(now).ExecX(env.ctx)

	_, err := svc.CancelOrder(newUserCtx(99, 0), &orderV1.CancelOrderRequest{Id: oCancel.ID})
	assert.Error(t, err)

	_, err = svc.CancelOrder(env.ctx, &orderV1.CancelOrderRequest{Id: oCancel.ID, Reason: trans.Ptr("changed mind")})
	require.NoError(t, err)
	assert.Equal(t, order.StatusOrderStatusCancelled, *env.client.Order.GetX(env.ctx, oCancel.ID).Status)
	assert.Equal(t, int32(12), *env.client.Sku.GetX(env.ctx, skuId).StockQty)

	// ConfirmReceipt: FULFILLED -> CLOSED
	oFulfilled := env.client.Order.Create().
		SetUserID(1).SetTenantID(0).SetCurrency("CNY").
		SetStatus(order.StatusOrderStatusFulfilled).
		SetTotalAmount(10000).SetIdempotencyKey("ful-1").
		SetCreatedAt(now).SaveX(env.ctx)

	_, err = svc.ConfirmReceipt(newUserCtx(99, 0), &orderV1.ConfirmReceiptRequest{Id: oFulfilled.ID})
	assert.Error(t, err)

	_, err = svc.ConfirmReceipt(env.ctx, &orderV1.ConfirmReceiptRequest{Id: oFulfilled.ID})
	require.NoError(t, err)
	assert.Equal(t, order.StatusOrderStatusClosed, *env.client.Order.GetX(env.ctx, oFulfilled.ID).Status)

	// RestoreStockForRefund
	err = svc.RestoreStockForRefund(env.ctx, 0)
	assert.Error(t, err)
	err = svc.RestoreStockForRefund(env.ctx, oCancel.ID)
	require.NoError(t, err)
	assert.Equal(t, int32(14), *env.client.Sku.GetX(env.ctx, skuId).StockQty)

	// HandleOrderSweep: Phase 1 stale pending, Phase 2 stale fulfilled
	stalePending := env.client.Order.Create().
		SetUserID(1).SetTenantID(0).SetCurrency("CNY").
		SetStatus(order.StatusOrderStatusPendingPayment).
		SetTotalAmount(1000).SetIdempotencyKey("stale-p").
		SetCreatedAt(now.Add(-OrderPendingTTL - time.Minute)).SaveX(env.ctx)
	staleFulfilled := env.client.Order.Create().
		SetUserID(1).SetTenantID(0).SetCurrency("CNY").
		SetStatus(order.StatusOrderStatusFulfilled).
		SetTotalAmount(1000).SetIdempotencyKey("stale-f").
		SetCreatedAt(now.Add(-OrderAutoConfirmTTL - time.Hour)).
		SetUpdatedAt(now.Add(-OrderAutoConfirmTTL - time.Hour)).SaveX(env.ctx)

	err = svc.HandleOrderSweep("order.sweep", nil)
	require.NoError(t, err)
	assert.Equal(t, order.StatusOrderStatusCancelled, *env.client.Order.GetX(env.ctx, stalePending.ID).Status)
	assert.Equal(t, order.StatusOrderStatusClosed, *env.client.Order.GetX(env.ctx, staleFulfilled.ID).Status)

	// Keep unused imports referenced if needed
	_ = orderitem.FieldID
	_ = skuprice.FieldID
	_ = groupongroup.FieldID
}

// Regression test for BUG-39: seckill sold_count must be recorded in OrderItem.SkuSnapshot
// and restored (floored at 0) on ExpireOrderByTimeout and RestoreStockForRefund.
func TestOrderService_SeckillSoldCountRestore_Ent(t *testing.T) {
	env := newTestEntEnv(t)
	svc := newTestOrderService(env)
	now := time.Now()

	_, skuId := seedCartWithSKU(t, env, 1, 0, 500, 10, "10000", 2)
	sk := env.client.SeckillActivity.Create().
		SetName("Restore Test").
		SetSkuID(skuId).
		SetSeckillPrice(5000).
		SetTotalStock(5).
		SetSoldCount(0).
		SetPerUserLimit(5).
		SetCurrency("CNY").
		SetStatus(seckillactivity.StatusSeckillStatusActive).
		SetValidFrom(now.Add(-time.Hour)).
		SetValidUntil(now.Add(time.Hour)).
		SetTenantID(0).
		SetCreatedAt(now).
		SaveX(env.ctx)

	_, err := svc.Create(env.ctx, &orderV1.CreateOrderRequest{
		Data: &orderV1.Order{
			UserId:         trans.Ptr(int64(1)),
			TenantId:       trans.Ptr(int64(0)),
			Currency:       trans.Ptr("CNY"),
			IdempotencyKey: trans.Ptr("sk-restore-1"),
		},
	})
	require.NoError(t, err)

	// Seckill price applied (2 * 5000 = 10000) and sold_count incremented to 2
	o := env.client.Order.Query().Where(order.IdempotencyKeyEQ("sk-restore-1")).OnlyX(env.ctx)
	assert.Equal(t, int64(10000), *o.TotalAmount)
	assert.Equal(t, int32(2), env.client.SeckillActivity.GetX(env.ctx, sk.ID).SoldCount)

	// Expire order -> sold_count restored to 0, SKU stock restored to 10
	resp, err := svc.ExpireOrderByTimeout(env.ctx, &orderV1.ExpireOrderByTimeoutRequest{OrderId: trans.Ptr(o.ID)})
	require.NoError(t, err)
	assert.True(t, resp.GetExpired())
	assert.Equal(t, int32(0), env.client.SeckillActivity.GetX(env.ctx, sk.ID).SoldCount)
	assert.Equal(t, int32(10), *env.client.Sku.GetX(env.ctx, skuId).StockQty)

	// Second expire is a no-op (never negative)
	resp2, err := svc.ExpireOrderByTimeout(env.ctx, &orderV1.ExpireOrderByTimeoutRequest{OrderId: trans.Ptr(o.ID)})
	require.NoError(t, err)
	assert.False(t, resp2.GetExpired())
	assert.Equal(t, int32(0), env.client.SeckillActivity.GetX(env.ctx, sk.ID).SoldCount)

	// Refund restore path also restores sold_count (set sold_count=3 first -> becomes 1)
	env.client.SeckillActivity.UpdateOneID(sk.ID).SetSoldCount(3).ExecX(env.ctx)
	require.NoError(t, svc.RestoreStockForRefund(env.ctx, o.ID))
	assert.Equal(t, int32(1), env.client.SeckillActivity.GetX(env.ctx, sk.ID).SoldCount)
}
