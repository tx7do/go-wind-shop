package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	orderV1 "go-wind-shop/api/gen/go/order/service/v1"
	paymentV1 "go-wind-shop/api/gen/go/payment/service/v1"
)

// Regression test for BUG-30: app BFF Create/Update must safely reject nil request without panicking.
func TestAppOrderService_NilAndAuthGuards(t *testing.T) {
	svc := &OrderService{}
	ctx := context.Background()

	_, err := svc.Create(ctx, nil)
	assert.Error(t, err)
	_, err = svc.Create(ctx, &orderV1.CreateOrderRequest{})
	assert.Error(t, err)
	_, err = svc.Create(ctx, &orderV1.CreateOrderRequest{Data: &orderV1.Order{}})
	assert.Error(t, err) // missing auth

	_, err = svc.Update(ctx, nil)
	assert.Error(t, err)
	_, err = svc.Update(ctx, &orderV1.UpdateOrderRequest{})
	assert.Error(t, err)
	_, err = svc.Update(ctx, &orderV1.UpdateOrderRequest{Data: &orderV1.Order{}})
	assert.Error(t, err) // missing auth

	_, err = svc.CancelOrder(ctx, &orderV1.CancelOrderRequest{Id: 1})
	assert.Error(t, err) // missing auth

	_, err = svc.ConfirmReceipt(ctx, &orderV1.ConfirmReceiptRequest{Id: 1})
	assert.Error(t, err) // missing auth
}

func TestAppPaymentRefundService_NilAndAuthGuards(t *testing.T) {
	svc := &PaymentRefundService{}
	ctx := context.Background()

	_, err := svc.Create(ctx, nil)
	assert.Error(t, err)
	_, err = svc.Create(ctx, &paymentV1.CreatePaymentRefundRequest{})
	assert.Error(t, err)
	_, err = svc.Create(ctx, &paymentV1.CreatePaymentRefundRequest{Data: &paymentV1.PaymentRefund{}})
	assert.Error(t, err) // missing auth
}

func TestPaymentTransactionService_HandleNotifyUnknownChannel(t *testing.T) {
	svc := &PaymentTransactionService{}
	req := httptest.NewRequest(http.MethodPost, "/app/v1/payments/notify/mock", nil)

	code, body := svc.HandleNotify(context.Background(), "mock", req)
	assert.Equal(t, http.StatusNotFound, code)
	assert.Equal(t, "unknown channel", body)

	code, body = svc.HandleNotify(context.Background(), "nonexistent", req)
	assert.Equal(t, http.StatusNotFound, code)
	assert.Equal(t, "unknown channel", body)
}
