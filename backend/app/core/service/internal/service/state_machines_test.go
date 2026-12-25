package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	catalogV1 "go-wind-shop/api/gen/go/catalog/service/v1"
	couponV1 "go-wind-shop/api/gen/go/coupon/service/v1"
)

func TestIsAllowedStockAlertTransition(t *testing.T) {
	assert.True(t, isAllowedStockAlertTransition(catalogV1.StockAlert_OPEN, catalogV1.StockAlert_RESOLVED))
	assert.False(t, isAllowedStockAlertTransition(catalogV1.StockAlert_RESOLVED, catalogV1.StockAlert_RESOLVED))
	assert.False(t, isAllowedStockAlertTransition(catalogV1.StockAlert_RESOLVED, catalogV1.StockAlert_OPEN))
	assert.False(t, isAllowedStockAlertTransition(catalogV1.StockAlert_STATUS_UNSPECIFIED, catalogV1.StockAlert_RESOLVED))
	assert.False(t, isAllowedStockAlertTransition(catalogV1.StockAlert_OPEN, catalogV1.StockAlert_OPEN))

	svc := &StockAlertService{}
	ctx := context.Background()
	_, err := svc.Update(ctx, nil)
	assert.Error(t, err)
	_, err = svc.Update(ctx, &catalogV1.UpdateStockAlertRequest{})
	assert.Error(t, err)
	_, err = svc.Update(ctx, &catalogV1.UpdateStockAlertRequest{
		Id:   1,
		Data: &catalogV1.StockAlert{Status: catalogV1.StockAlert_OPEN.Enum()},
	})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "only resolution is permitted")
}

func TestIsAllowedUserCouponTransition(t *testing.T) {
	assert.True(t, isAllowedUserCouponTransition(couponV1.UserCoupon_UNUSED, couponV1.UserCoupon_USED))
	assert.True(t, isAllowedUserCouponTransition(couponV1.UserCoupon_UNUSED, couponV1.UserCoupon_EXPIRED))

	assert.False(t, isAllowedUserCouponTransition(couponV1.UserCoupon_USED, couponV1.UserCoupon_UNUSED))
	assert.False(t, isAllowedUserCouponTransition(couponV1.UserCoupon_USED, couponV1.UserCoupon_EXPIRED))
	assert.False(t, isAllowedUserCouponTransition(couponV1.UserCoupon_EXPIRED, couponV1.UserCoupon_UNUSED))
	assert.False(t, isAllowedUserCouponTransition(couponV1.UserCoupon_EXPIRED, couponV1.UserCoupon_USED))
	assert.False(t, isAllowedUserCouponTransition(couponV1.UserCoupon_STATUS_UNSPECIFIED, couponV1.UserCoupon_USED))

	svc := &UserCouponService{}
	_, err := svc.Update(context.Background(), nil)
	assert.Error(t, err)
	_, err = svc.Update(context.Background(), &couponV1.UpdateUserCouponRequest{})
	assert.Error(t, err)
}
