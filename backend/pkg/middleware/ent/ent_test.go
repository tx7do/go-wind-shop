package ent

import (
	"context"
	"errors"
	"testing"

	"github.com/go-kratos/kratos/v2/metadata"
	"github.com/go-kratos/kratos/v2/transport"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/viewer"

	authenticationV1 "go-wind-shop/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-shop/api/gen/go/identity/service/v1"
	appMetadata "go-wind-shop/pkg/metadata"
)

type stubTenantResolver struct {
	tid int64
	err error
}

func (s stubTenantResolver) ResolveTenantIDByDomain(_ context.Context, _ string) (int64, error) {
	return s.tid, s.err
}

type fakeTransport struct {
	kind      transport.Kind
	operation string
	endpoint  string
	hdr       transport.Header
}

func (f fakeTransport) Kind() transport.Kind            { return f.kind }
func (f fakeTransport) Endpoint() string                { return f.endpoint }
func (f fakeTransport) Operation() string               { return f.operation }
func (f fakeTransport) RequestHeader() transport.Header { return f.hdr }
func (f fakeTransport) ReplyHeader() transport.Header   { return f.hdr }

func TestServer_AnonymousFallbackToSystemViewer(t *testing.T) {
	var captured viewer.Context
	mw := Server()(func(ctx context.Context, req any) (any, error) {
		var ok bool
		captured, ok = viewer.FromContext(ctx)
		assert.True(t, ok)
		return "ok", nil
	})
	ctx := transport.NewServerContext(context.Background(), fakeTransport{kind: transport.KindGRPC, operation: "/op"})
	res, err := mw(ctx, "req")
	require.NoError(t, err)
	assert.Equal(t, "ok", res)
	require.NotNil(t, captured)
	assert.True(t, captured.IsSystemContext())
}

func TestServer_AnonymousWithTenantResolver(t *testing.T) {
	t.Run("missing host fails closed", func(t *testing.T) {
		var captured viewer.Context
		mw := Server(WithTenantResolver(stubTenantResolver{tid: 5}))(func(ctx context.Context, req any) (any, error) {
			captured, _ = viewer.FromContext(ctx)
			return nil, nil
		})
		_, err := mw(context.Background(), nil)
		require.NoError(t, err)
		require.NotNil(t, captured)
		assert.False(t, captured.IsSystemContext())
	})

	t.Run("resolver error fails closed", func(t *testing.T) {
		var captured viewer.Context
		mw := Server(WithTenantResolver(stubTenantResolver{err: errors.New("boom")}))(func(ctx context.Context, req any) (any, error) {
			captured, _ = viewer.FromContext(ctx)
			return nil, nil
		})
		_, err := mw(context.Background(), nil)
		require.NoError(t, err)
		require.NotNil(t, captured)
		assert.False(t, captured.IsSystemContext())
	})

	t.Run("resolver returns nil host fails closed", func(t *testing.T) {
		var captured viewer.Context
		mw := Server(WithTenantResolver(stubTenantResolver{tid: 42}))(func(ctx context.Context, req any) (any, error) {
			captured, _ = viewer.FromContext(ctx)
			return nil, nil
		})
		_, err := mw(context.Background(), nil)
		require.NoError(t, err)
		require.NotNil(t, captured)
		assert.False(t, captured.IsSystemContext())
	})
}

func withServerOperator(t *testing.T, ctx context.Context, op *authenticationV1.OperatorMetadata) context.Context {
	t.Helper()
	enc, err := appMetadata.EncodeOperatorMetadata(op)
	require.NoError(t, err)
	return metadata.NewServerContext(ctx, metadata.New(map[string][]string{
		"x-md-global-operator": {enc},
	}))
}

func TestServer_AuthenticatedUserViewer(t *testing.T) {
	op := &authenticationV1.OperatorMetadata{
		UserId:    11,
		TenantId:  22,
		OrgUnitId: 33,
		DataScope: identityV1.DataScope_SELF,
	}
	ctx := withServerOperator(t, context.Background(), op)

	var captured viewer.Context
	mw := Server()(func(ctx context.Context, req any) (any, error) {
		captured, _ = viewer.FromContext(ctx)
		return "done", nil
	})
	res, err := mw(ctx, nil)
	require.NoError(t, err)
	assert.Equal(t, "done", res)
	require.NotNil(t, captured)
	assert.Equal(t, int64(11), captured.UserID())
	assert.Equal(t, int64(22), captured.TenantID())
}

func TestInjectViewerForStream(t *testing.T) {
	anonCtx := InjectViewerForStream(context.Background())
	v, ok := viewer.FromContext(anonCtx)
	require.True(t, ok)
	assert.True(t, v.IsSystemContext())

	op := &authenticationV1.OperatorMetadata{UserId: 9, TenantId: 3}
	authCtx := withServerOperator(t, context.Background(), op)
	injected := InjectViewerForStream(authCtx)
	v2, ok := viewer.FromContext(injected)
	require.True(t, ok)
	assert.Equal(t, int64(9), v2.UserID())
	assert.Equal(t, int64(3), v2.TenantID())
}

func TestMetaDataToUserViewerContext_Nil(t *testing.T) {
	assert.Nil(t, metaDataToUserViewerContext(nil, ""))
}
