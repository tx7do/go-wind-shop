package payment

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseWechatCredentials(t *testing.T) {
	c, err := ParseWechatCredentials(`{"mchCertSerialNo":"s1","apiV3Key":"k1","privateKeyPem":"pem1"}`)
	require.NoError(t, err)
	assert.Equal(t, "s1", c.MchCertSerialNo)
	assert.Equal(t, "k1", c.APIv3Key)
	assert.Equal(t, "pem1", c.PrivateKeyPEM)

	_, err = ParseWechatCredentials(`{invalid`)
	assert.Error(t, err)

	_, err = ParseWechatCredentials(`{"mchCertSerialNo":"s1","apiV3Key":"","privateKeyPem":"pem1"}`)
	assert.Error(t, err)

	_, err = ParseWechatCredentials(`{}`)
	assert.Error(t, err)
}

func TestParseAlipayCredentials(t *testing.T) {
	c, err := ParseAlipayCredentials(`{"privateKey":"pk","alipayPublicKey":"pub"}`)
	require.NoError(t, err)
	assert.Equal(t, "pk", c.PrivateKey)
	assert.Equal(t, "pub", c.AlipayPublicKey)

	_, err = ParseAlipayCredentials(`{invalid`)
	assert.Error(t, err)

	_, err = ParseAlipayCredentials(`{"privateKey":"pk"}`)
	assert.Error(t, err)

	_, err = ParseAlipayCredentials(`{}`)
	assert.Error(t, err)
}
