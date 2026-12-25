package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"

	catalogV1 "go-wind-shop/api/gen/go/catalog/service/v1"
	couponV1 "go-wind-shop/api/gen/go/coupon/service/v1"
	orderV1 "go-wind-shop/api/gen/go/order/service/v1"
	paymentV1 "go-wind-shop/api/gen/go/payment/service/v1"
	shippingV1 "go-wind-shop/api/gen/go/shipping/service/v1"
	"go-wind-shop/app/core/service/internal/data"
	"go-wind-shop/app/core/service/internal/data/ent/coupontemplate"
	"go-wind-shop/app/core/service/internal/data/ent/grouponactivity"
	"go-wind-shop/app/core/service/internal/data/ent/groupongroup"
	"go-wind-shop/app/core/service/internal/data/ent/order"
	"go-wind-shop/app/core/service/internal/data/ent/paymentrefund"
	"go-wind-shop/app/core/service/internal/data/ent/seckillactivity"
	"go-wind-shop/app/core/service/internal/data/ent/stockalert"
	"go-wind-shop/app/core/service/internal/data/ent/usercoupon"
	"go-wind-shop/pkg/task"
)

func TestPaymentRefundService_PartialThenFullRefundClosedLoop(t *testing.T) {
	h := newPaymentTestHarness(t)
	env := h.env

	// Seed cart (price 8000, stock 5, qty 1) -> create order
	_, skuId := seedCartWithSKU(t, env, 1, 0, 200, 5, "8000", 1)
	_, err := h.orderSvc.Create(env.ctx, &orderV1.CreateOrderRequest{
		Data: &orderV1.Order{
			UserId:         trans.Ptr(int64(1)),
			TenantId:       trans.Ptr(int64(0)),
			Currency:       trans.Ptr("CNY"),
			IdempotencyKey: trans.Ptr("partial-rf-ord"),
		},
	})
	require.NoError(t, err)
	ord := env.client.Order.Query().Where(order.IdempotencyKeyEQ("partial-rf-ord")).OnlyX(env.ctx)
	assert.Equal(t, int32(4), *env.client.Sku.GetX(env.ctx, skuId).StockQty)

	// Create payment intent & confirm payment
	intent, err := h.txSvc.CreatePaymentIntent(env.ctx, &paymentV1.CreatePaymentIntentRequest{
		OrderId:        ord.ID,
		ChannelId:      h.channelId,
		UserId:         1,
		IdempotencyKey: "partial-rf-intent",
	})
	require.NoError(t, err)
	txId := intent.GetTransaction().GetId()

	_, err = h.txSvc.ConfirmPayment(env.ctx, &paymentV1.ConfirmPaymentRequest{
		TransactionId:  txId,
		GatewayTradeNo: "MOCK-PARTIAL-1",
		PaidAmount:     8000,
	})
	require.NoError(t, err)

	// 1. First partial refund: 3000 / 8000
	_, err = h.refundSvc.Create(env.ctx, &paymentV1.CreatePaymentRefundRequest{
		Data: &paymentV1.PaymentRefund{
			TransactionId: trans.Ptr(txId),
			Amount:        trans.Ptr(int64(3000)),
			Currency:      trans.Ptr("CNY"),
			Status:        paymentV1.PaymentRefund_SUCCEEDED.Enum(), // must be forced to PENDING
		},
	})
	require.NoError(t, err)
	rf1 := env.client.PaymentRefund.Query().Where(paymentrefund.TransactionIDEQ(txId)).OnlyX(env.ctx)
	assert.Equal(t, paymentrefund.StatusPaymentRefundStatusPending, *rf1.Status)

	// Approve first partial refund: transaction must STAY SUCCEEDED, stock NOT restored yet
	_, err = h.refundSvc.Update(env.ctx, &paymentV1.UpdatePaymentRefundRequest{
		Id:   rf1.ID,
		Data: &paymentV1.PaymentRefund{Status: paymentV1.PaymentRefund_SUCCEEDED.Enum()},
	})
	require.NoError(t, err)
	txAfterFirst := env.client.PaymentTransaction.GetX(env.ctx, txId)
	assert.Equal(t, "SUCCEEDED", string(*txAfterFirst.Status))
	assert.Equal(t, int32(4), *env.client.Sku.GetX(env.ctx, skuId).StockQty)

	// 2. Over-refund (5001 > remaining 5000) must be rejected
	_, err = h.refundSvc.Create(env.ctx, &paymentV1.CreatePaymentRefundRequest{
		Data: &paymentV1.PaymentRefund{
			TransactionId: trans.Ptr(txId),
			Amount:        trans.Ptr(int64(5001)),
			Currency:      trans.Ptr("CNY"),
		},
	})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "cumulative refund amount exceeds")

	// 3. Remaining refund: 5000 / 8000 -> total 8000 -> tx flips REFUNDED, stock restored to 5
	_, err = h.refundSvc.Create(env.ctx, &paymentV1.CreatePaymentRefundRequest{
		Data: &paymentV1.PaymentRefund{
			TransactionId: trans.Ptr(txId),
			Amount:        trans.Ptr(int64(5000)),
			Currency:      trans.Ptr("CNY"),
		},
	})
	require.NoError(t, err)
	rfs := env.client.PaymentRefund.Query().Where(paymentrefund.TransactionIDEQ(txId)).AllX(env.ctx)
	var rf2ID int64
	for _, r := range rfs {
		if r.ID != rf1.ID {
			rf2ID = r.ID
		}
	}
	require.NotZero(t, rf2ID)

	_, err = h.refundSvc.Update(env.ctx, &paymentV1.UpdatePaymentRefundRequest{
		Id:   rf2ID,
		Data: &paymentV1.PaymentRefund{Status: paymentV1.PaymentRefund_SUCCEEDED.Enum()},
	})
	require.NoError(t, err)
	assert.Equal(t, "REFUNDED", string(*env.client.PaymentTransaction.GetX(env.ctx, txId).Status))
	assert.Equal(t, int32(5), *env.client.Sku.GetX(env.ctx, skuId).StockQty)

	// 4. Duplicate approval on already SUCCEEDED refund must fail
	_, err = h.refundSvc.Update(env.ctx, &paymentV1.UpdatePaymentRefundRequest{
		Id:   rf2ID,
		Data: &paymentV1.PaymentRefund{Status: paymentV1.PaymentRefund_SUCCEEDED.Enum()},
	})
	assert.Error(t, err)

	// Also exercise List/Count/Get on refund and transaction services
	rfList, err := h.refundSvc.List(env.ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.Len(t, rfList.GetItems(), 2)
	rfCnt, err := h.refundSvc.Count(env.ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Equal(t, int64(2), rfCnt.GetCount())
	rfGot, err := h.refundSvc.Get(env.ctx, &paymentV1.GetPaymentRefundRequest{
		QueryBy: &paymentV1.GetPaymentRefundRequest_Id{Id: rf1.ID},
	})
	require.NoError(t, err)
	assert.Equal(t, rf1.ID, rfGot.GetId())

	txList, err := h.txSvc.List(env.ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.Len(t, txList.GetItems(), 1)
	txCnt, err := h.txSvc.Count(env.ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Equal(t, int64(1), txCnt.GetCount())
	txGot, err := h.txSvc.Get(env.ctx, &paymentV1.GetPaymentTransactionRequest{
		QueryBy: &paymentV1.GetPaymentTransactionRequest_Id{Id: txId},
	})
	require.NoError(t, err)
	assert.Equal(t, txId, txGot.GetId())

	// Exercise reconcile with no stale pendings
	require.NoError(t, h.txSvc.HandlePaymentReconcile(task.PaymentReconcileTaskType, &task.PaymentReconcileTaskData{}))
}

func TestCoreServices_StateMachinesAndCRUDCoverage(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()
	now := time.Now()

	// StockAlert OPEN -> RESOLVED, second RESOLVED conflicts
	alertEnt := env.client.StockAlert.Create().
		SetSkuID(101).
		SetStockQtyAtTrigger(2).
		SetThreshold(10).
		SetStatus(stockalert.StatusStockAlertStatusOpen).
		SetCreatedAt(now).
		SaveX(env.ctx)
	alertSvc := NewStockAlertService(bCtx, data.NewStockAlertRepo(bCtx, env.entClient))
	_, err := alertSvc.List(env.ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	gotAlert, err := alertSvc.Get(env.ctx, &catalogV1.GetStockAlertRequest{
		QueryBy: &catalogV1.GetStockAlertRequest_Id{Id: alertEnt.ID},
	})
	require.NoError(t, err)
	assert.Equal(t, catalogV1.StockAlert_OPEN, gotAlert.GetStatus())
	_, err = alertSvc.Update(env.ctx, &catalogV1.UpdateStockAlertRequest{
		Id:   alertEnt.ID,
		Data: &catalogV1.StockAlert{Status: catalogV1.StockAlert_RESOLVED.Enum()},
	})
	require.NoError(t, err)
	_, err = alertSvc.Update(env.ctx, &catalogV1.UpdateStockAlertRequest{
		Id:   alertEnt.ID,
		Data: &catalogV1.StockAlert{Status: catalogV1.StockAlert_RESOLVED.Enum()},
	})
	assert.Error(t, err)

	// UserCoupon UNUSED -> EXPIRED, reverse EXPIRED -> UNUSED conflicts
	tmpl := env.client.CouponTemplate.Create().
		SetDiscountType(coupontemplate.DiscountTypeCouponTemplateDiscountTypeFixedAmount).
		SetDiscountValue(100).
		SetCurrency("CNY").
		SetStatus(coupontemplate.StatusCouponTemplateStatusActive).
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
	ucSvc := NewUserCouponService(bCtx, data.NewUserCouponRepo(bCtx, env.entClient), data.NewCouponTemplateRepo(bCtx, env.entClient), env.entClient)
	_, err = ucSvc.Update(env.ctx, &couponV1.UpdateUserCouponRequest{
		Id:   uc.ID,
		Data: &couponV1.UserCoupon{Status: couponV1.UserCoupon_EXPIRED.Enum()},
	})
	require.NoError(t, err)
	_, err = ucSvc.Update(env.ctx, &couponV1.UpdateUserCouponRequest{
		Id:   uc.ID,
		Data: &couponV1.UserCoupon{Status: couponV1.UserCoupon_UNUSED.Enum()},
	})
	assert.Error(t, err)

	// Groupon CRUD + active + group query
	act := env.client.GrouponActivity.Create().
		SetName("G1").
		SetSkuID(1).
		SetGroupPrice(500).
		SetGroupSize(2).
		SetGroupValidHours(24).
		SetStatus(grouponactivity.StatusGrouponStatusActive).
		SetValidFrom(now.Add(-time.Hour)).
		SetValidUntil(now.Add(time.Hour)).
		SetCurrency("CNY").
		SetTenantID(0).
		SetCreatedAt(now).
		SaveX(env.ctx)
	grp := env.client.GrouponGroup.Create().
		SetActivityID(act.ID).
		SetLeaderOrderID(1).
		SetMemberCount(1).
		SetPaidCount(0).
		SetTargetSize(2).
		SetStatus(groupongroup.StatusGrouponGroupStatusOpening).
		SetExpireAt(now.Add(time.Hour)).
		SetCreatedAt(now).
		SaveX(env.ctx)
	gSvc := NewGrouponService(bCtx, data.NewGrouponActivityRepo(bCtx, env.entClient), env.entClient)
	gActList, err := gSvc.ListActiveGroupons(env.ctx, &catalogV1.ListActiveGrouponsRequest{})
	require.NoError(t, err)
	assert.Len(t, gActList.GetItems(), 1)
	gCnt, err := gSvc.Count(env.ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Equal(t, int64(1), gCnt.GetCount())
	_, err = gSvc.List(env.ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	_, err = gSvc.Get(env.ctx, &catalogV1.GetGrouponActivityRequest{Id: act.ID})
	require.NoError(t, err)
	gotGrp, err := gSvc.GetGroup(env.ctx, &catalogV1.GetGrouponGroupRequest{Id: grp.ID})
	require.NoError(t, err)
	assert.Equal(t, grp.ID, gotGrp.GetId())
	grpList, err := gSvc.ListGroups(env.ctx, &catalogV1.ListGrouponGroupsRequest{ActivityId: act.ID, Status: trans.Ptr("OPENING")})
	require.NoError(t, err)
	assert.Len(t, grpList.GetItems(), 1)

	// Seckill CRUD + active
	sk := env.client.SeckillActivity.Create().
		SetName("S1").
		SetSkuID(1).
		SetSeckillPrice(300).
		SetTotalStock(10).
		SetSoldCount(0).
		SetPerUserLimit(1).
		SetStatus(seckillactivity.StatusSeckillStatusActive).
		SetValidFrom(now.Add(-time.Hour)).
		SetValidUntil(now.Add(time.Hour)).
		SetTenantID(0).
		SetCreatedAt(now).
		SaveX(env.ctx)
	skSvc := NewSeckillActivityService(bCtx, data.NewSeckillActivityRepo(bCtx, env.entClient), env.entClient)
	_, err = skSvc.List(env.ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	skCnt, err := skSvc.Count(env.ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Equal(t, int64(1), skCnt.GetCount())
	_, err = skSvc.Get(env.ctx, &catalogV1.GetSeckillActivityRequest{QueryBy: &catalogV1.GetSeckillActivityRequest_Id{Id: sk.ID}})
	require.NoError(t, err)
	_, err = skSvc.ListActiveSeckills(env.ctx, &catalogV1.ListActiveSeckillsRequest{})
	require.NoError(t, err)

	// OrderService CRUD + HandleOrderTimeout
	orderSvc := newTestOrderService(env)
	_, skuId := seedCartWithSKU(t, env, 9, 0, 300, 3, "500", 1)
	_, err = orderSvc.Create(env.ctx, &orderV1.CreateOrderRequest{
		Data: &orderV1.Order{
			UserId:         trans.Ptr(int64(9)),
			TenantId:       trans.Ptr(int64(0)),
			Currency:       trans.Ptr("CNY"),
			IdempotencyKey: trans.Ptr("timeout-handler-ord"),
		},
	})
	require.NoError(t, err)
	ord := env.client.Order.Query().Where(order.IdempotencyKeyEQ("timeout-handler-ord")).OnlyX(env.ctx)
	_, err = orderSvc.List(env.ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	oCnt, err := orderSvc.Count(env.ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Equal(t, int64(1), oCnt.GetCount())
	require.NoError(t, orderSvc.HandleOrderTimeout(task.OrderTimeoutTaskType, &task.OrderTimeoutTaskData{
		OrderId: ord.ID,
		TaskId:  "t-1",
	}))
	assert.Equal(t, int32(3), *env.client.Sku.GetX(env.ctx, skuId).StockQty)

	// Shipment CRUD
	shipSvc := NewShipmentService(bCtx, data.NewShipmentRepo(bCtx, env.entClient), env.entClient)
	shipSvc.RegisterOrderService(orderSvc)
	_, err = shipSvc.List(env.ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	shCnt, err := shipSvc.Count(env.ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Equal(t, int64(0), shCnt.GetCount())
	_, err = shipSvc.Create(env.ctx, &shippingV1.CreateShipmentRequest{Data: &shippingV1.Shipment{OrderId: trans.Ptr(ord.ID)}})
	require.NoError(t, err)

	// Sku List/Get
	skuSvc := NewSkuService(bCtx, data.NewSkuRepo(bCtx, env.entClient), env.entClient)
	_, err = skuSvc.List(env.ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	_, err = skuSvc.Get(env.ctx, &catalogV1.GetSkuRequest{QueryBy: &catalogV1.GetSkuRequest_Id{Id: skuId}})
	require.NoError(t, err)
}
