package service

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/tx7do/go-utils/trans"

	orderV1 "go-wind-shop/api/gen/go/order/service/v1"
	paymentV1 "go-wind-shop/api/gen/go/payment/service/v1"
	appViewer "go-wind-shop/pkg/entgo/viewer"
)

func TestIsAllowedTxTransition(t *testing.T) {
	userCtx := context.Background()
	sysCtx := appViewer.NewSystemViewerContext(context.Background())

	// Normal caller transitions
	assert.True(t, isAllowedTxTransition(userCtx, paymentV1.PaymentTransaction_PENDING, paymentV1.PaymentTransaction_SUCCEEDED))
	assert.True(t, isAllowedTxTransition(userCtx, paymentV1.PaymentTransaction_PENDING, paymentV1.PaymentTransaction_FAILED))
	assert.True(t, isAllowedTxTransition(userCtx, paymentV1.PaymentTransaction_SUCCEEDED, paymentV1.PaymentTransaction_REFUNDED))
	assert.False(t, isAllowedTxTransition(userCtx, paymentV1.PaymentTransaction_SUCCEEDED, paymentV1.PaymentTransaction_FAILED))
	assert.False(t, isAllowedTxTransition(userCtx, paymentV1.PaymentTransaction_REFUNDED, paymentV1.PaymentTransaction_SUCCEEDED))
	assert.False(t, isAllowedTxTransition(userCtx, paymentV1.PaymentTransaction_FAILED, paymentV1.PaymentTransaction_SUCCEEDED))
	assert.False(t, isAllowedTxTransition(userCtx, paymentV1.PaymentTransaction_PENDING, paymentV1.PaymentTransaction_REFUNDED))

	// System caller additionally allows SUCCEEDED -> FAILED (orphan payment cleanup)
	assert.True(t, isAllowedTxTransition(sysCtx, paymentV1.PaymentTransaction_SUCCEEDED, paymentV1.PaymentTransaction_FAILED))
	assert.False(t, isAllowedTxTransition(sysCtx, paymentV1.PaymentTransaction_REFUNDED, paymentV1.PaymentTransaction_FAILED))
	assert.False(t, isAllowedTxTransition(sysCtx, paymentV1.PaymentTransaction_FAILED, paymentV1.PaymentTransaction_SUCCEEDED))
}

func TestChannelPaymentMethod(t *testing.T) {
	assert.Equal(t, paymentV1.PaymentMethod_WECHAT, channelPaymentMethod(paymentV1.PaymentChannelType_PAYMENT_CHANNEL_WECHAT_NATIVE))
	assert.Equal(t, paymentV1.PaymentMethod_WECHAT, channelPaymentMethod(paymentV1.PaymentChannelType_PAYMENT_CHANNEL_WECHAT_H5))
	assert.Equal(t, paymentV1.PaymentMethod_ALIPAY, channelPaymentMethod(paymentV1.PaymentChannelType_PAYMENT_CHANNEL_ALIPAY_PAGE))
	assert.Equal(t, paymentV1.PaymentMethod_MOCK, channelPaymentMethod(paymentV1.PaymentChannelType_PAYMENT_CHANNEL_MOCK))
	assert.Equal(t, paymentV1.PaymentMethod_PAYMENT_METHOD_UNSPECIFIED, channelPaymentMethod(paymentV1.PaymentChannelType_PAYMENT_CHANNEL_UNSPECIFIED))
}

func TestIsGatewayClosedState(t *testing.T) {
	assert.True(t, isGatewayClosedState(paymentV1.PaymentMethod_WECHAT, "CLOSED"))
	assert.True(t, isGatewayClosedState(paymentV1.PaymentMethod_WECHAT, "REVOKED"))
	assert.True(t, isGatewayClosedState(paymentV1.PaymentMethod_WECHAT, "PAYERROR"))
	assert.False(t, isGatewayClosedState(paymentV1.PaymentMethod_WECHAT, "NOTPAY"))
	assert.False(t, isGatewayClosedState(paymentV1.PaymentMethod_WECHAT, "SUCCESS"))

	assert.True(t, isGatewayClosedState(paymentV1.PaymentMethod_ALIPAY, "TRADE_CLOSED"))
	assert.False(t, isGatewayClosedState(paymentV1.PaymentMethod_ALIPAY, "WAIT_BUYER_PAY"))
	assert.False(t, isGatewayClosedState(paymentV1.PaymentMethod_MOCK, "CLOSED"))
}

func TestPaymentSubject(t *testing.T) {
	assert.Equal(t, "订单支付 ORD-001", paymentSubject(&orderV1.Order{
		Id:            trans.Ptr(int64(10)),
		BusinessRefId: trans.Ptr("ORD-001"),
	}))
	assert.Equal(t, "订单支付 10", paymentSubject(&orderV1.Order{Id: trans.Ptr(int64(10))}))
}

// Regression test for BUG-16: idempotency_key containing quotes/special chars must produce valid JSON.
func TestBuildIdempotencyKeyQuery(t *testing.T) {
	key := `ord-1","status":"SUCCEEDED`
	raw := buildIdempotencyKeyQuery(key)

	var parsed map[string]string
	err := json.Unmarshal([]byte(raw), &parsed)
	assert.NoError(t, err)
	assert.Len(t, parsed, 1)
	assert.Equal(t, key, parsed["idempotency_key"])
}

func TestPaymentServices_NilGuards(t *testing.T) {
	ctx := context.Background()
	txSvc := &PaymentTransactionService{}

	_, err := txSvc.Create(ctx, nil)
	assert.Error(t, err)
	_, err = txSvc.Update(ctx, nil)
	assert.Error(t, err)
	_, err = txSvc.Update(ctx, &paymentV1.UpdatePaymentTransactionRequest{})
	assert.Error(t, err)
	_, err = txSvc.CreatePaymentIntent(ctx, nil)
	assert.Error(t, err)
	_, err = txSvc.ConfirmPayment(ctx, nil)
	assert.Error(t, err)

	refundSvc := &PaymentRefundService{}
	_, err = refundSvc.Create(ctx, nil)
	assert.Error(t, err)
	_, err = refundSvc.Create(ctx, &paymentV1.CreatePaymentRefundRequest{})
	assert.Error(t, err)
	_, err = refundSvc.Update(ctx, nil)
	assert.Error(t, err)
	_, err = refundSvc.Update(ctx, &paymentV1.UpdatePaymentRefundRequest{})
	assert.Error(t, err)
}

func TestSummarizeRefundsAndFullCoverage(t *testing.T) {
	items := []*paymentV1.PaymentRefund{
		nil,
		{TransactionId: trans.Ptr(int64(10)), Amount: trans.Ptr(int64(300)), Status: paymentV1.PaymentRefund_SUCCEEDED.Enum()},
		{TransactionId: trans.Ptr(int64(10)), Amount: trans.Ptr(int64(200)), Status: paymentV1.PaymentRefund_FAILED.Enum()},
		{TransactionId: trans.Ptr(int64(10)), Amount: trans.Ptr(int64(150)), Status: paymentV1.PaymentRefund_SUCCEEDED.Enum()},
		{TransactionId: trans.Ptr(int64(99)), Amount: trans.Ptr(int64(999)), Status: paymentV1.PaymentRefund_PENDING.Enum()},
	}

	total, hasPending := summarizeRefunds(items, 10)
	assert.Equal(t, int64(450), total)
	assert.False(t, hasPending)
	assert.False(t, isRefundFullyCovered(total, 500))
	assert.True(t, isRefundFullyCovered(total+50, 500))
	assert.True(t, isRefundFullyCovered(total+100, 500))
	assert.False(t, isRefundFullyCovered(100, 0))

	items = append(items, &paymentV1.PaymentRefund{
		TransactionId: trans.Ptr(int64(10)),
		Amount:        trans.Ptr(int64(50)),
		Status:        paymentV1.PaymentRefund_PENDING.Enum(),
	})
	total, hasPending = summarizeRefunds(items, 10)
	assert.Equal(t, int64(450), total)
	assert.True(t, hasPending)
}

func TestValidateRefundImmutableFields(t *testing.T) {
	existing := &paymentV1.PaymentRefund{
		TransactionId: trans.Ptr(int64(10)),
		Amount:        trans.Ptr(int64(500)),
	}

	assert.NoError(t, validateRefundImmutableFields(existing, &paymentV1.PaymentRefund{
		Status: paymentV1.PaymentRefund_SUCCEEDED.Enum(),
	}))
	assert.NoError(t, validateRefundImmutableFields(existing, &paymentV1.PaymentRefund{
		TransactionId: trans.Ptr(int64(10)),
		Amount:        trans.Ptr(int64(500)),
	}))
	assert.Error(t, validateRefundImmutableFields(existing, &paymentV1.PaymentRefund{
		TransactionId: trans.Ptr(int64(99)),
	}))
	assert.Error(t, validateRefundImmutableFields(existing, &paymentV1.PaymentRefund{
		Amount: trans.Ptr(int64(999)),
	}))
}

func TestValidateIdempotentIntentOwner(t *testing.T) {
	existing := &paymentV1.PaymentTransaction{
		UserId:  trans.Ptr(int64(42)),
		OrderId: trans.Ptr(int64(100)),
	}

	assert.NoError(t, validateIdempotentIntentOwner(nil, 42, 100))
	assert.NoError(t, validateIdempotentIntentOwner(existing, 42, 100))
	assert.Error(t, validateIdempotentIntentOwner(existing, 99, 100))
	assert.Error(t, validateIdempotentIntentOwner(existing, 42, 200))
}
