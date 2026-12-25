package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"

	catalogV1 "go-wind-shop/api/gen/go/catalog/service/v1"
	orderV1 "go-wind-shop/api/gen/go/order/service/v1"
	paymentV1 "go-wind-shop/api/gen/go/payment/service/v1"
	"go-wind-shop/app/core/service/internal/data"
	"go-wind-shop/app/core/service/internal/data/ent/coupontemplate"
	"go-wind-shop/app/core/service/internal/data/ent/grouponactivity"
	"go-wind-shop/app/core/service/internal/data/ent/groupongroup"
	"go-wind-shop/app/core/service/internal/data/ent/order"
	"go-wind-shop/app/core/service/internal/data/ent/paymentchannelconfig"
	"go-wind-shop/app/core/service/internal/data/ent/paymentrefund"
	"go-wind-shop/app/core/service/internal/data/ent/paymenttransaction"
	"go-wind-shop/app/core/service/internal/data/ent/usercoupon"
)

type paymentTestHarness struct {
	env        *testEntEnv
	orderSvc   *OrderService
	grouponSvc *GrouponService
	pointsSvc  *PointsLedgerService
	channelSvc *PaymentChannelConfigService
	txSvc      *PaymentTransactionService
	refundSvc  *PaymentRefundService
	channelId  int64
}

func newPaymentTestHarness(t *testing.T) *paymentTestHarness {
	t.Helper()
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()

	orderRepo := data.NewOrderRepo(bCtx, env.entClient)
	orderItemRepo := data.NewOrderItemRepo(bCtx, env.entClient)
	skuRepo := data.NewSkuRepo(bCtx, env.entClient)
	cartItemRepo := data.NewCartItemRepo(bCtx, env.entClient)
	grouponRepo := data.NewGrouponActivityRepo(bCtx, env.entClient)
	grouponSvc := NewGrouponService(bCtx, grouponRepo, env.entClient)

	channelRepo := data.NewPaymentChannelConfigRepo(bCtx, env.entClient)
	channelSvc := NewPaymentChannelConfigService(bCtx, channelRepo)
	resolver := NewPaymentGatewayResolver(bCtx, channelSvc)

	orderSvc := NewOrderService(bCtx, orderRepo, orderItemRepo, skuRepo, cartItemRepo, env.entClient, nil, resolver, grouponSvc)

	tierSvc := NewMemberTierService(bCtx, data.NewMemberTierRepo(bCtx, env.entClient), env.entClient)
	tmplRepo := data.NewCouponTemplateRepo(bCtx, env.entClient)
	pointsSvc := NewPointsLedgerService(bCtx, data.NewPointsLedgerRepo(bCtx, env.entClient), env.entClient, tmplRepo, tierSvc)

	txRepo := data.NewPaymentTransactionRepo(bCtx, env.entClient)
	txSvc := NewPaymentTransactionService(bCtx, txRepo, orderSvc, channelSvc, resolver, env.entClient, pointsSvc)

	refundRepo := data.NewPaymentRefundRepo(bCtx, env.entClient)
	refundSvc := NewPaymentRefundService(bCtx, refundRepo, txRepo, txSvc, resolver)
	grouponSvc.RegisterRefundService(refundSvc)

	now := time.Now()
	ch := env.client.PaymentChannelConfig.Create().
		SetName("Mock Pay").
		SetChannel(paymentchannelconfig.ChannelPaymentChannelTypeMock).
		SetEnabled(true).
		SetSandbox(true).
		SetTenantID(0).
		SetCreatedAt(now).
		SaveX(env.ctx)

	return &paymentTestHarness{
		env:        env,
		orderSvc:   orderSvc,
		grouponSvc: grouponSvc,
		pointsSvc:  pointsSvc,
		channelSvc: channelSvc,
		txSvc:      txSvc,
		refundSvc:  refundSvc,
		channelId:  ch.ID,
	}
}

func TestPaymentAndRefund_FullClosedLoop(t *testing.T) {
	h := newPaymentTestHarness(t)
	now := time.Now()

	// Seed cart (2 * 5000 = 10000) + coupon (fixed 2000 off -> payable 8000)
	_, skuId := seedCartWithSKU(t, h.env, 10, 0, 200, 10, "5000", 2)
	tmpl := h.env.client.CouponTemplate.Create().
		SetDiscountType(coupontemplate.DiscountTypeCouponTemplateDiscountTypeFixedAmount).
		SetDiscountValue(2000).
		SetCurrency("CNY").
		SetMaxRedemptions(5).
		SetRedeemedCount(0).
		SetStatus(coupontemplate.StatusCouponTemplateStatusActive).
		SetValidFrom(now.Add(-time.Hour)).
		SetValidUntil(now.Add(time.Hour)).
		SetTenantID(0).
		SetCreatedAt(now).
		SaveX(h.env.ctx)
	uc := h.env.client.UserCoupon.Create().
		SetUserID(10).
		SetCouponTemplateID(tmpl.ID).
		SetStatus(usercoupon.StatusUserCouponStatusUnused).
		SetTenantID(0).
		SetCreatedAt(now).
		SaveX(h.env.ctx)

	_, err := h.orderSvc.Create(h.env.ctx, &orderV1.CreateOrderRequest{
		CouponId: trans.Ptr(uc.ID),
		Data: &orderV1.Order{
			UserId:         trans.Ptr(int64(10)),
			TenantId:       trans.Ptr(int64(0)),
			Currency:       trans.Ptr("CNY"),
			IdempotencyKey: trans.Ptr("pay-ord-1"),
		},
	})
	require.NoError(t, err)
	o := h.env.client.Order.Query().Where(order.IdempotencyKeyEQ("pay-ord-1")).OnlyX(h.env.ctx)
	assert.Equal(t, int64(8000), *o.TotalAmount)
	assert.Equal(t, int32(8), *h.env.client.Sku.GetX(h.env.ctx, skuId).StockQty)

	// 1. CreatePaymentIntent: wrong user forbidden
	_, err = h.txSvc.CreatePaymentIntent(h.env.ctx, &paymentV1.CreatePaymentIntentRequest{
		OrderId:        o.ID,
		ChannelId:      h.channelId,
		UserId:         999,
		IdempotencyKey: "pi-wrong",
	})
	assert.Error(t, err)

	// 2. CreatePaymentIntent: success + idempotent replay
	pi1, err := h.txSvc.CreatePaymentIntent(h.env.ctx, &paymentV1.CreatePaymentIntentRequest{
		OrderId:        o.ID,
		ChannelId:      h.channelId,
		UserId:         10,
		IdempotencyKey: "pi-1",
	})
	require.NoError(t, err)
	pi2, err := h.txSvc.CreatePaymentIntent(h.env.ctx, &paymentV1.CreatePaymentIntentRequest{
		OrderId:        o.ID,
		ChannelId:      h.channelId,
		UserId:         10,
		IdempotencyKey: "pi-1",
	})
	require.NoError(t, err)
	assert.Equal(t, pi1.GetTransaction().GetId(), pi2.GetTransaction().GetId())
	assert.Equal(t, int64(8000), pi1.GetTransaction().GetAmount())
	txId := pi1.GetTransaction().GetId()

	// 3. ConfirmPayment: amount mismatch rejected
	_, err = h.txSvc.ConfirmPayment(h.env.ctx, &paymentV1.ConfirmPaymentRequest{
		TransactionId:  txId,
		GatewayTradeNo: "MOCK-TRADE-1",
		PaidAmount:     7999,
	})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "amount mismatch")

	// 4. ConfirmPayment: exact amount succeeds, marks order PAID, awards 80 points
	cf1, err := h.txSvc.ConfirmPayment(h.env.ctx, &paymentV1.ConfirmPaymentRequest{
		TransactionId:  txId,
		GatewayTradeNo: "MOCK-TRADE-1",
		PaidAmount:     8000,
	})
	require.NoError(t, err)
	assert.True(t, cf1.GetFirstSuccess())
	assert.Equal(t, order.StatusOrderStatusPaid, *h.env.client.Order.GetX(h.env.ctx, o.ID).Status)
	bal, err := h.pointsSvc.GetUserPointsBalance(h.env.ctx, &catalogV1.GetUserPointsBalanceRequest{UserId: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(80), bal.GetBalance())

	// 5. ConfirmPayment: idempotent replay returns FirstSuccess=false
	cf2, err := h.txSvc.ConfirmPayment(h.env.ctx, &paymentV1.ConfirmPaymentRequest{
		TransactionId:  txId,
		GatewayTradeNo: "MOCK-TRADE-1",
		PaidAmount:     8000,
	})
	require.NoError(t, err)
	assert.False(t, cf2.GetFirstSuccess())

	// 6. PaymentRefundService.Create guards
	_, err = h.refundSvc.Create(h.env.ctx, &paymentV1.CreatePaymentRefundRequest{
		Data: &paymentV1.PaymentRefund{TransactionId: trans.Ptr(txId), Amount: trans.Ptr(int64(0))},
	})
	assert.Error(t, err)
	_, err = h.refundSvc.Create(h.env.ctx, &paymentV1.CreatePaymentRefundRequest{
		Data: &paymentV1.PaymentRefund{TransactionId: trans.Ptr(txId), Amount: trans.Ptr(int64(9000))},
	})
	assert.Error(t, err)

	// 7. Create valid refund -> duplicate PENDING rejected
	_, err = h.refundSvc.Create(h.env.ctx, &paymentV1.CreatePaymentRefundRequest{
		Data: &paymentV1.PaymentRefund{
			TransactionId: trans.Ptr(txId),
			Amount:        trans.Ptr(int64(8000)),
			Currency:      trans.Ptr("CNY"),
		},
	})
	require.NoError(t, err)
	_, err = h.refundSvc.Create(h.env.ctx, &paymentV1.CreatePaymentRefundRequest{
		Data: &paymentV1.PaymentRefund{
			TransactionId: trans.Ptr(txId),
			Amount:        trans.Ptr(int64(8000)),
			Currency:      trans.Ptr("CNY"),
		},
	})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "pending refund")

	rf := h.env.client.PaymentRefund.Query().Where(paymentrefund.TransactionIDEQ(txId)).OnlyX(h.env.ctx)
	assert.Equal(t, paymentrefund.StatusPaymentRefundStatusPending, *rf.Status)

	// 8. Approve refund -> tx REFUNDED, stock restored (8 -> 10), coupon restored, points reversed (80 -> 0)
	_, err = h.refundSvc.Update(h.env.ctx, &paymentV1.UpdatePaymentRefundRequest{
		Id:   rf.ID,
		Data: &paymentV1.PaymentRefund{Status: paymentV1.PaymentRefund_SUCCEEDED.Enum()},
	})
	require.NoError(t, err)

	assert.Equal(t, paymenttransaction.StatusPaymentTransactionStatusRefunded, *h.env.client.PaymentTransaction.GetX(h.env.ctx, txId).Status)
	assert.Equal(t, int32(10), *h.env.client.Sku.GetX(h.env.ctx, skuId).StockQty)
	assert.Equal(t, usercoupon.StatusUserCouponStatusUnused, *h.env.client.UserCoupon.GetX(h.env.ctx, uc.ID).Status)
	assert.Equal(t, int32(0), *h.env.client.CouponTemplate.GetX(h.env.ctx, tmpl.ID).RedeemedCount)
	balAfter, err := h.pointsSvc.GetUserPointsBalance(h.env.ctx, &catalogV1.GetUserPointsBalanceRequest{UserId: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(0), balAfter.GetBalance())

	// 9. Transitioning an already-SUCCEEDED refund must fail
	_, err = h.refundSvc.Update(h.env.ctx, &paymentV1.UpdatePaymentRefundRequest{
		Id:   rf.ID,
		Data: &paymentV1.PaymentRefund{Status: paymentV1.PaymentRefund_FAILED.Enum()},
	})
	assert.Error(t, err)
}

func TestGrouponService_FailAutoRefundClosedLoop(t *testing.T) {
	h := newPaymentTestHarness(t)
	now := time.Now()

	// Seed SKU + groupon activity + expired group with 1 paid order and 1 SUCCEEDED payment tx
	_, skuId := seedCartWithSKU(t, h.env, 1, 0, 300, 10, "5000", 1)
	act := h.env.client.GrouponActivity.Create().
		SetName("Auto Refund Group").SetSkuID(skuId).SetGroupPrice(3000).
		SetGroupSize(2).SetGroupValidHours(24).SetCurrency("CNY").
		SetStatus(grouponactivity.StatusGrouponStatusActive).
		SetValidFrom(now.Add(-time.Hour)).SetValidUntil(now.Add(time.Hour)).
		SetTenantID(0).SetCreatedAt(now).SaveX(h.env.ctx)

	grp := h.env.client.GrouponGroup.Create().
		SetActivityID(act.ID).SetLeaderOrderID(1).SetMemberCount(1).SetPaidCount(1).SetTargetSize(2).
		SetStatus(groupongroup.StatusGrouponGroupStatusOpening).
		SetExpireAt(now.Add(-time.Minute)).SetCreatedAt(now).SaveX(h.env.ctx)

	o := h.env.client.Order.Create().
		SetUserID(1).SetTenantID(0).SetCurrency("CNY").
		SetStatus(order.StatusOrderStatusPaid).SetTotalAmount(3000).
		SetGrouponGroupID(grp.ID).SetIdempotencyKey("grp-ar-1").
		SetCreatedAt(now).SaveX(h.env.ctx)
	h.env.client.OrderItem.Create().
		SetOrderID(o.ID).SetSkuID(skuId).SetQuantity(1).SetUnitPrice(3000).SetSubtotal(3000).
		SetCreatedAt(now).ExecX(h.env.ctx)

	txEnt := h.env.client.PaymentTransaction.Create().
		SetOrderID(o.ID).SetUserID(1).SetAmount(3000).
		SetPaymentMethod(paymenttransaction.PaymentMethodMock).
		SetStatus(paymenttransaction.StatusPaymentTransactionStatusSucceeded).
		SetCurrency("CNY").SetTenantID(0).SetCreatedAt(now).SaveX(h.env.ctx)

	require.NoError(t, h.grouponSvc.HandleGrouponSweep("groupon.sweep", nil))

	assert.Equal(t, groupongroup.StatusGrouponGroupStatusFailed, *h.env.client.GrouponGroup.GetX(h.env.ctx, grp.ID).Status)
	assert.Equal(t, paymenttransaction.StatusPaymentTransactionStatusRefunded, *h.env.client.PaymentTransaction.GetX(h.env.ctx, txEnt.ID).Status)
	assert.Equal(t, order.StatusOrderStatusCancelled, *h.env.client.Order.GetX(h.env.ctx, o.ID).Status)
	assert.Equal(t, int32(11), *h.env.client.Sku.GetX(h.env.ctx, skuId).StockQty)
}
