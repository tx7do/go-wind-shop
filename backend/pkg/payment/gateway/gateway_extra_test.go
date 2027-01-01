package gateway

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	paymentV1 "go-wind-shop/api/gen/go/payment/service/v1"
)

func TestNewGateway(t *testing.T) {
	// Mock channel
	gw, err := New(paymentV1.PaymentChannelType_PAYMENT_CHANNEL_MOCK, "", "", false, "")
	require.NoError(t, err)
	assert.IsType(t, &MockGateway{}, gw)

	// Unsupported channel
	gw, err = New(paymentV1.PaymentChannelType(9999), "", "", false, "")
	assert.Error(t, err)
	assert.Nil(t, gw)

	// WeChat Native / H5 with sandbox=true must be rejected
	gw, err = New(paymentV1.PaymentChannelType_PAYMENT_CHANNEL_WECHAT_NATIVE, "app", "mch", true, "{}")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "no sandbox")
	assert.Nil(t, gw)

	gw, err = New(paymentV1.PaymentChannelType_PAYMENT_CHANNEL_WECHAT_H5, "app", "mch", true, "{}")
	assert.Error(t, err)
	assert.Nil(t, gw)

	// WeChat with invalid credentials JSON
	gw, err = New(paymentV1.PaymentChannelType_PAYMENT_CHANNEL_WECHAT_NATIVE, "app", "mch", false, "{bad")
	assert.Error(t, err)
	assert.Nil(t, gw)

	// WeChat with invalid private key PEM
	gw, err = New(paymentV1.PaymentChannelType_PAYMENT_CHANNEL_WECHAT_NATIVE, "app", "mch", false,
		`{"mchCertSerialNo":"SERIAL","apiV3Key":"12345678901234567890123456789012","privateKeyPEM":"not-a-pem"}`)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "private key")
	assert.Nil(t, gw)

	// Alipay with invalid credentials JSON
	gw, err = New(paymentV1.PaymentChannelType_PAYMENT_CHANNEL_ALIPAY_PAGE, "app", "", true, "{bad")
	assert.Error(t, err)
	assert.Nil(t, gw)

	// Alipay with valid credentials via New()
	privPEM, pubPEM := generateTestRSAKeyPair(t)
	gw, err = New(paymentV1.PaymentChannelType_PAYMENT_CHANNEL_ALIPAY_PAGE, "2021000000000000", "", true,
		`{"privateKey":`+quoteJSON(privPEM)+`,"alipayPublicKey":`+quoteJSON(pubPEM)+`}`)
	require.NoError(t, err)
	assert.IsType(t, &AlipayPageGateway{}, gw)
}

func TestMockGateway_AllMethods(t *testing.T) {
	ctx := context.Background()
	g := NewMockGateway()

	require.NoError(t, g.CloseOrder(ctx, "order-1"))
	require.NoError(t, g.Refund(ctx, RefundRequest{OutTradeNo: "1", OutRequestNo: "r1", RefundCents: 100}))

	qr, err := g.QueryOrder(ctx, "order-1")
	require.NoError(t, err)
	assert.Nil(t, qr)

	rq, err := g.QueryRefund(ctx, "refund-1")
	require.NoError(t, err)
	assert.Nil(t, rq)
}

func TestAlipayPageGateway_CreateAndQueryRefund(t *testing.T) {
	privPEM, pubPEM := generateTestRSAKeyPair(t)
	gw, err := NewAlipayPageGateway("2021000000000000", true,
		`{"privateKey":`+quoteJSON(privPEM)+`,"alipayPublicKey":`+quoteJSON(pubPEM)+`}`)
	require.NoError(t, err)

	// CreatePayment builds signed redirect URL locally without network call
	res, err := gw.CreatePayment(context.Background(), PayRequest{
		OutTradeNo:  "10001",
		AmountCents: 12345,
		Subject:     "Test Order",
		NotifyURL:   "https://example.com/notify",
	})
	require.NoError(t, err)
	require.NotNil(t, res)
	assert.True(t, strings.Contains(res.RedirectURL, "alipay"))
	assert.True(t, strings.Contains(res.RedirectURL, "FAST_INSTANT_TRADE_PAY"))

	// QueryRefund returns nil, nil
	rq, err := gw.QueryRefund(context.Background(), "refund-1")
	require.NoError(t, err)
	assert.Nil(t, rq)

	// ParseNotify with invalid signature returns error
	req, err := http.NewRequest(http.MethodPost, "http://local/notify", strings.NewReader("out_trade_no=1&sign=bad"))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	_, err = gw.ParseNotify(context.Background(), req)
	assert.Error(t, err)
}

func TestWechatHelpers(t *testing.T) {
	assert.Equal(t, "", deref(nil))
	s := "hello"
	assert.Equal(t, "hello", deref(&s))
}

func TestYuanStringToCents_MoreEdges(t *testing.T) {
	got, err := YuanStringToCents("42")
	require.NoError(t, err)
	assert.Equal(t, int64(4200), got)

	got, err = YuanStringToCents("  9.05 ")
	require.NoError(t, err)
	assert.Equal(t, int64(905), got)
}
