package service

import (
	"context"
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/tx7do/go-utils/trans"

	authenticationV1 "go-wind-shop/api/gen/go/authentication/service/v1"
	catalogV1 "go-wind-shop/api/gen/go/catalog/service/v1"
	"go-wind-shop/app/core/service/internal/data"
	"go-wind-shop/app/core/service/internal/data/ent/usermfafactor"
)

func TestComputeAdjustedStock(t *testing.T) {
	after, err := computeAdjustedStock(10, 5)
	assert.NoError(t, err)
	assert.Equal(t, int32(15), after)

	after, err = computeAdjustedStock(10, -10)
	assert.NoError(t, err)
	assert.Equal(t, int32(0), after)

	_, err = computeAdjustedStock(10, -11)
	assert.Error(t, err)

	// Overflow guard: int32(2_000_000_000) + int32(1_000_000_000) would wrap negative without int64 check
	_, err = computeAdjustedStock(2_000_000_000, 1_000_000_000)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "overflow")

	after, err = computeAdjustedStock(math.MaxInt32-1, 1)
	assert.NoError(t, err)
	assert.Equal(t, int32(math.MaxInt32), after)
}

func TestSkuService_Guards(t *testing.T) {
	svc := &SkuService{}
	ctx := context.Background()

	_, err := svc.Create(ctx, nil)
	assert.Error(t, err)
	_, err = svc.Update(ctx, nil)
	assert.Error(t, err)
	_, err = svc.AdjustStock(ctx, nil)
	assert.Error(t, err)
	_, err = svc.AdjustStock(ctx, &catalogV1.AdjustSkuStockRequest{Id: 1})
	assert.Error(t, err)

	// Direct stockQty mutation via Update must be rejected
	_, err = svc.Update(ctx, &catalogV1.UpdateSkuRequest{
		Id:   1,
		Data: &catalogV1.Sku{StockQty: trans.Ptr(int32(99))},
	})
	assert.Error(t, err)
}

func TestMfaHelpers(t *testing.T) {
	m, err := methodToEntity(authenticationV1.MFAMethod_TOTP)
	assert.NoError(t, err)
	assert.Equal(t, usermfafactor.MethodTotp, m)

	_, err = methodToEntity(authenticationV1.MFAMethod_MFA_METHOD_UNSPECIFIED)
	assert.Error(t, err)

	assert.True(t, isASCII("alice"))
	assert.False(t, isASCII(""))
	assert.False(t, isASCII("张三"))

	id, err := parseFactorId("12345")
	assert.NoError(t, err)
	assert.Equal(t, int64(12345), id)
	_, err = parseFactorId("bad")
	assert.Error(t, err)

	now := time.Now()
	out := buildEnrolledProto([]data.EnrolledFactorInfo{
		{ID: 7, Method: authenticationV1.MFAMethod_TOTP, DisplayName: "Phone", Enabled: true, CreatedAt: &now, LastUsedAt: &now},
	})
	assert.Len(t, out, 1)
	assert.Equal(t, "7", out[0].GetId())
	assert.Equal(t, "Phone", out[0].GetDisplay())
	assert.NotNil(t, out[0].GetCreatedAt())
	assert.NotNil(t, out[0].GetLastUsedAt())

	_, err = totpQrDataUri(nil)
	assert.Error(t, err)
}
