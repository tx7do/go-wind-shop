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
	return bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{Name: "app-server-test"}, cfg, bLogger.NopLogger())
}

func TestAppServerConstructors(t *testing.T) {
	ctx := newServerTestCtx(nil)

	ms := NewGrpcMiddleware(ctx)
	assert.Len(t, ms, 2)

	grpcSrv, err := NewGrpcServer(ctx, ms)
	require.NoError(t, err)
	assert.Nil(t, grpcSrv)

	sseSrv := NewSseServer(ctx, nil)
	assert.Nil(t, sseSrv)

	restMs := NewRestMiddleware(ctx, &stubAccessTokenChecker{}, noop.State{})
	assert.Len(t, restMs, 3)

	restSrv := NewRestServer(
		ctx, restMs, &stubAccessTokenChecker{},
		nil, nil, nil,
		nil, nil, nil, nil, nil, nil, nil, nil,
		nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
		nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
	)
	assert.Nil(t, restSrv)
}

func TestAppRestServer_WithConfig(t *testing.T) {
	ctx := newServerTestCtx(&conf.Bootstrap{
		Server: &conf.Server{
			Rest: &conf.Server_REST{
				Addr:          "127.0.0.1:0",
				EnableSwagger: true,
			},
			Sse: &conf.Server_SSE{
				Addr: "127.0.0.1:0",
			},
		},
	})

	restMs := NewRestMiddleware(ctx, &stubAccessTokenChecker{}, noop.State{})
	srv := NewRestServer(
		ctx, restMs, &stubAccessTokenChecker{},
		nil, nil, nil,
		nil, nil, nil, nil, nil, nil, nil, nil,
		nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
		nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
	)
	assert.NotNil(t, srv)

	sseSrv := NewSseServer(ctx, nil)
	assert.NotNil(t, sseSrv)
}
