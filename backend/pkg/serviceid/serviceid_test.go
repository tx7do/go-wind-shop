package serviceid

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestServiceID(t *testing.T) {
	assert.Equal(t, "gowind-shop", ProjectName)
	assert.Equal(t, "gowind-shop/admin-service", NewDiscoveryName(AdminService))
	assert.Equal(t, "gowind-shop/app-service", NewDiscoveryName(AppService))
	assert.Equal(t, "gowind-shop/core-service", NewDiscoveryName(CoreService))
	assert.Equal(t, "discovery:///dtm-service", DtmServiceAddress)
	assert.Equal(t, "discovery:///custom", MakeDiscoveryAddress("custom"))
}
