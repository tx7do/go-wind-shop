package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"

	paymentV1 "go-wind-shop/api/gen/go/payment/service/v1"
)

// Regression test for BUG-46: PAYMENT_CHANNEL_WECHAT_H5 must be accepted and
// encrypted by validateAndEncrypt (previously rejected as unsupported channel).
func TestPaymentChannelConfigService_ValidateAndEncrypt(t *testing.T) {
	t.Setenv(envPaymentCredentialKey, "test-secret-key-for-unit-test")
	svc := &PaymentChannelConfigService{}
	ctx := context.Background()

	// MOCK strips credentials
	mockCfg := &paymentV1.PaymentChannelConfig{
		Name:        trans.Ptr("Mock"),
		Channel:     paymentV1.PaymentChannelType_PAYMENT_CHANNEL_MOCK.Enum(),
		Credentials: trans.Ptr("should-be-cleared"),
	}
	require.NoError(t, svc.validateAndEncrypt(ctx, mockCfg))
	assert.Nil(t, mockCfg.Credentials)

	// WECHAT_H5 with valid credentials succeeds and encrypts credentials
	wechatCred := `{"mchCertSerialNo":"SERIAL1","apiV3Key":"01234567890123456789012345678901","privateKeyPem":"PEM"}`
	h5Cfg := &paymentV1.PaymentChannelConfig{
		Name:        trans.Ptr("WeChat H5"),
		Channel:     paymentV1.PaymentChannelType_PAYMENT_CHANNEL_WECHAT_H5.Enum(),
		AppId:       trans.Ptr("wx123"),
		MchId:       trans.Ptr("mch456"),
		Credentials: trans.Ptr(wechatCred),
	}
	require.NoError(t, svc.validateAndEncrypt(ctx, h5Cfg))
	assert.NotEmpty(t, h5Cfg.GetCredentials())
	assert.NotEqual(t, wechatCred, h5Cfg.GetCredentials())

	// WECHAT_H5 missing mch_id rejected
	badH5 := &paymentV1.PaymentChannelConfig{
		Name:        trans.Ptr("WeChat H5"),
		Channel:     paymentV1.PaymentChannelType_PAYMENT_CHANNEL_WECHAT_H5.Enum(),
		AppId:       trans.Ptr("wx123"),
		Credentials: trans.Ptr(wechatCred),
	}
	assert.Error(t, svc.validateAndEncrypt(ctx, badH5))

	// ALIPAY_PAGE with valid credentials succeeds and encrypts
	alipayCred := `{"privateKey":"priv","alipayPublicKey":"pub"}`
	aliCfg := &paymentV1.PaymentChannelConfig{
		Name:        trans.Ptr("Alipay"),
		Channel:     paymentV1.PaymentChannelType_PAYMENT_CHANNEL_ALIPAY_PAGE.Enum(),
		AppId:       trans.Ptr("2021000"),
		Credentials: trans.Ptr(alipayCred),
	}
	require.NoError(t, svc.validateAndEncrypt(ctx, aliCfg))
	assert.NotEqual(t, alipayCred, aliCfg.GetCredentials())

	// stripCredentials sets CredentialsConfigured and clears ciphertext
	stripCredentials(aliCfg)
	assert.Nil(t, aliCfg.Credentials)
	assert.True(t, aliCfg.GetCredentialsConfigured())
	stripCredentials(nil) // nil-safe

	// Unsupported channel rejected
	assert.Error(t, svc.validateAndEncrypt(ctx, &paymentV1.PaymentChannelConfig{
		Name:    trans.Ptr("Unknown"),
		Channel: paymentV1.PaymentChannelType_PAYMENT_CHANNEL_UNSPECIFIED.Enum(),
	}))
}
