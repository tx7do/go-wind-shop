package server

import (
	"context"
	"testing"

	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/kratos-authz/engine/noop"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
)

func newServerTestCtx(cfg *conf.Bootstrap) *bootstrap.Context {
	return bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{Name: "admin-server-test"}, cfg, bLogger.NopLogger())
}

func TestAdminServerConstructors(t *testing.T) {
	ctx := newServerTestCtx(nil)

	ms := NewGrpcMiddleware(ctx)
	assert.Len(t, ms, 2)

	grpcSrv, err := NewGrpcServer(ctx, ms)
	require.NoError(t, err)
	assert.Nil(t, grpcSrv)

	sseSrv := NewSseServer(ctx, nil, nil)
	assert.Nil(t, sseSrv)

	restMs := NewRestMiddleware(ctx, &stubAccessTokenChecker{}, noop.State{}, nil, nil, nil)
	assert.Len(t, restMs, 3)

	restSrv := NewRestServer(
		ctx, restMs, &stubAccessTokenChecker{},
		nil, nil, nil, nil, nil, nil, // user..position (6)
		nil, nil, nil, nil, // menu..permission (4)
		nil, nil, // adminPortal, task (2)
		nil, nil, // auth, loginPolicy (2)
		nil,                                    // language (1)
		nil, nil, nil, nil, nil, nil, nil, nil, // category..skuAttr (8)
		nil, nil, nil, nil, nil, nil, nil, // cart..shipment (7)
		nil, nil, nil, nil, nil, // coupon..userCoupon (5)
		nil, nil, nil, nil, nil, nil, // shippingRate..invoice (6)
		nil, nil, // file, fileTransfer (2)
		nil, nil, nil, // internalMessage..recipient (3)
		nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, // notification..aiUsageLog (31)
		nil, nil, nil, nil, nil, nil, // audit logs (6)
		nil, nil, nil, nil, // memberTier..seckill (4)
	)
	assert.Nil(t, restSrv)
}

func TestAdminRestServer_WithConfig(t *testing.T) {
	ctx := newServerTestCtx(&conf.Bootstrap{
		Server: &conf.Server{
			Rest: &conf.Server_REST{
				Addr:          "127.0.0.1:0",
				EnableSwagger: true,
			},
		},
	})

	restMs := NewRestMiddleware(ctx, &stubAccessTokenChecker{}, noop.State{}, nil, nil, nil)
	srv := NewRestServer(
		ctx, restMs, &stubAccessTokenChecker{},
		nil, nil, nil, nil, nil, nil,
		nil, nil, nil, nil,
		nil, nil,
		nil, nil,
		nil,
		nil, nil, nil, nil, nil, nil, nil, nil,
		nil, nil, nil, nil, nil, nil, nil,
		nil, nil, nil, nil, nil,
		nil, nil, nil, nil, nil, nil,
		nil, nil,
		nil, nil, nil,
		nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
		nil, nil, nil, nil, nil, nil,
		nil, nil, nil, nil,
	)
	assert.NotNil(t, srv)
}
