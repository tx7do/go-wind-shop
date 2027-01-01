package metadata

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/metadata"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	authenticationV1 "go-wind-shop/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-shop/api/gen/go/identity/service/v1"
)

func TestNewOperators(t *testing.T) {
	sysOp := NewSystemOperator(10)
	require.NotNil(t, sysOp)
	assert.Equal(t, authenticationV1.OperatorMetadata_SYSTEM, sysOp.Type)
	assert.Equal(t, int64(0), sysOp.UserId)
	assert.Equal(t, int64(10), sysOp.TenantId)
	assert.Equal(t, identityV1.DataScope_ALL, sysOp.DataScope)

	svcOp := NewServiceOperator(55, 20)
	require.NotNil(t, svcOp)
	assert.Equal(t, authenticationV1.OperatorMetadata_SERVICE, svcOp.Type)
	assert.Equal(t, int64(55), svcOp.UserId)
	assert.Equal(t, int64(20), svcOp.TenantId)
	assert.Equal(t, identityV1.DataScope_ALL, svcOp.DataScope)
}

func TestFromClientContext_AndFallback(t *testing.T) {
	info := NewUserOperator(101, 202, 303, identityV1.DataScope_ALL)

	// Client context populated via NewContext
	ctx, err := NewContext(context.Background(), info)
	require.NoError(t, err)
	got, err := FromClientContext(ctx)
	require.NoError(t, err)
	assert.Equal(t, int64(101), got.UserId)
	assert.Equal(t, int64(202), got.TenantId)

	// Fallback from missing client context to server context
	encoded, err := EncodeOperatorMetadata(info)
	require.NoError(t, err)
	serverCtx := metadata.NewServerContext(context.Background(), metadata.Metadata{
		mdOperatorKey: []string{encoded},
	})
	got, err = FromClientContext(serverCtx)
	require.NoError(t, err)
	assert.Equal(t, int64(101), got.UserId)

	// Invalid header value in context
	badCtx := metadata.NewServerContext(context.Background(), metadata.Metadata{
		mdOperatorKey: []string{"!!!invalid!!!"},
	})
	got, err = FromServerContext(badCtx)
	assert.ErrorIs(t, err, ErrInvalidOperator)
	assert.Nil(t, got)
}

func TestNewContext_NilOperator(t *testing.T) {
	ctx, err := NewContext(context.Background(), nil)
	assert.ErrorIs(t, err, ErrNilOperatorMetadata)
	assert.NotNil(t, ctx)
}

func TestDecodeOperatorMetadata_EmptyAndInvalidProto(t *testing.T) {
	got, err := DecodeOperatorMetadata("")
	assert.ErrorIs(t, err, ErrEmptyOperatorMetadataString)
	assert.Nil(t, got)

	// Invalid proto bytes
	got, err = DecodeOperatorMetadata("YWJjZGVm")
	assert.Error(t, err)
	assert.Nil(t, got)
}

func TestRequestHeader_RoundTripAndErrors(t *testing.T) {
	got, err := GetOperatorFromRequestHeader(nil)
	assert.ErrorIs(t, err, ErrNilRequestHeader)
	assert.Nil(t, got)

	hdr := mapHeader{}
	got, err = GetOperatorFromRequestHeader(hdr)
	assert.ErrorIs(t, err, ErrNoOperatorHeader)
	assert.Nil(t, got)

	err = SetOperatorToRequestHeader(hdr, nil)
	assert.ErrorIs(t, err, ErrNilOperatorMetadata)

	hdr.Set(mdOperatorKey, "not-valid-base64!")
	got, err = GetOperatorFromRequestHeader(hdr)
	assert.ErrorIs(t, err, ErrInvalidOperator)
	assert.Nil(t, got)

	op := NewUserOperator(7, 8, 9, identityV1.DataScope_ALL)
	require.NoError(t, SetOperatorToRequestHeader(hdr, op))
	got, err = GetOperatorFromRequestHeader(hdr)
	require.NoError(t, err)
	assert.Equal(t, int64(7), got.UserId)
	assert.Equal(t, int64(8), got.TenantId)
	assert.Equal(t, int64(9), got.OrgUnitId)
}
