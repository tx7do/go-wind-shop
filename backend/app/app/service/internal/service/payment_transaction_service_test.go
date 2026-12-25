package service

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	paymentV1 "go-wind-shop/api/gen/go/payment/service/v1"
)

// Regression test for BUG-23: WECHAT_H5 must return WeChat JSON ack/fail format.
func TestPaymentTransactionService_AckAndFailNotify(t *testing.T) {
	svc := &PaymentTransactionService{}

	code, body := svc.ackNotify(paymentV1.PaymentChannelType_PAYMENT_CHANNEL_ALIPAY_PAGE)
	assert.Equal(t, http.StatusOK, code)
	assert.Equal(t, "success", body)

	code, body = svc.ackNotify(paymentV1.PaymentChannelType_PAYMENT_CHANNEL_WECHAT_NATIVE)
	assert.Equal(t, http.StatusOK, code)
	assert.Equal(t, `{"code":"SUCCESS","message":"成功"}`, body)

	code, body = svc.ackNotify(paymentV1.PaymentChannelType_PAYMENT_CHANNEL_WECHAT_H5)
	assert.Equal(t, http.StatusOK, code)
	assert.Equal(t, `{"code":"SUCCESS","message":"成功"}`, body)

	code, body = svc.failNotify(paymentV1.PaymentChannelType_PAYMENT_CHANNEL_ALIPAY_PAGE, "err")
	assert.Equal(t, http.StatusInternalServerError, code)
	assert.Equal(t, "failure", body)

	code, body = svc.failNotify(paymentV1.PaymentChannelType_PAYMENT_CHANNEL_WECHAT_NATIVE, "err")
	assert.Equal(t, http.StatusInternalServerError, code)
	assert.Equal(t, `{"code":"FAIL","message":"err"}`, body)

	code, body = svc.failNotify(paymentV1.PaymentChannelType_PAYMENT_CHANNEL_WECHAT_H5, "err")
	assert.Equal(t, http.StatusInternalServerError, code)
	assert.Equal(t, `{"code":"FAIL","message":"err"}`, body)
}

func TestChannelSlugAndTypeMapping(t *testing.T) {
	assert.Equal(t, "alipay", channelSlug(paymentV1.PaymentChannelType_PAYMENT_CHANNEL_ALIPAY_PAGE))
	assert.Equal(t, "wechat", channelSlug(paymentV1.PaymentChannelType_PAYMENT_CHANNEL_WECHAT_NATIVE))
	assert.Equal(t, "wechat-h5", channelSlug(paymentV1.PaymentChannelType_PAYMENT_CHANNEL_WECHAT_H5))
	assert.Equal(t, "mock", channelSlug(paymentV1.PaymentChannelType_PAYMENT_CHANNEL_MOCK))

	ch, ok := channelTypeBySlug("alipay")
	assert.True(t, ok)
	assert.Equal(t, paymentV1.PaymentChannelType_PAYMENT_CHANNEL_ALIPAY_PAGE, ch)

	ch, ok = channelTypeBySlug("wechat")
	assert.True(t, ok)
	assert.Equal(t, paymentV1.PaymentChannelType_PAYMENT_CHANNEL_WECHAT_NATIVE, ch)

	ch, ok = channelTypeBySlug("wechat-h5")
	assert.True(t, ok)
	assert.Equal(t, paymentV1.PaymentChannelType_PAYMENT_CHANNEL_WECHAT_H5, ch)

	_, ok = channelTypeBySlug("mock")
	assert.False(t, ok)
	_, ok = channelTypeBySlug("unknown")
	assert.False(t, ok)
}

func TestPaymentTransactionService_NotifyURLAndInputGuards(t *testing.T) {
	t.Setenv(envPaymentNotifyBaseURL, "https://shop.example.com/")
	svc := &PaymentTransactionService{}
	assert.Equal(t, "https://shop.example.com/app/v1/payments/notify/wechat-h5",
		svc.notifyURL(paymentV1.PaymentChannelType_PAYMENT_CHANNEL_WECHAT_H5))

	ctx := context.Background()
	assert.Equal(t, "127.0.0.1", clientIPFromContext(ctx))

	_, err := svc.Create(ctx, nil)
	assert.Error(t, err)
	_, err = svc.Create(ctx, &paymentV1.CreatePaymentTransactionRequest{})
	assert.Error(t, err)

	_, err = svc.CreatePaymentIntent(ctx, nil)
	assert.Error(t, err)
	_, err = svc.MockConfirmPayment(ctx, nil)
	assert.Error(t, err)
}
