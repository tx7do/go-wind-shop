package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/timestamppb"

	couponV1 "go-wind-shop/api/gen/go/coupon/service/v1"
	"go-wind-shop/app/core/service/internal/data/ent"
	"go-wind-shop/app/core/service/internal/data/ent/coupontemplate"
)

func TestComputeDiscount_FixedAmount(t *testing.T) {
	tests := []struct {
		name           string
		total          int64
		value          int64
		wantDiscount   int64
		wantApplicable bool
	}{
		{"normal fixed discount", 1000, 300, 300, true},
		{"face exceeds total caps at total", 500, 800, 500, true},
		{"face equals total", 500, 500, 500, true},
		{"zero face value", 500, 0, 0, false},
		{"negative face value", 500, -100, 0, false},
		{"zero total", 0, 100, 0, false},
		{"negative total", -10, 100, 0, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := computeDiscount(tc.total, discountParams{
				discountType:  couponV1.CouponTemplate_FIXED_AMOUNT,
				discountValue: tc.value,
			})
			assert.Equal(t, tc.wantApplicable, ok)
			assert.Equal(t, tc.wantDiscount, got)
		})
	}
}

func TestComputeDiscount_PercentageFloor(t *testing.T) {
	tests := []struct {
		name           string
		total          int64
		pct            int32
		wantDiscount   int64
		wantApplicable bool
	}{
		{"floor semantic 199 * 15% = 29", 199, 15, 29, true},
		{"exact percentage", 1000, 20, 200, true},
		{"100 percent caps at total", 500, 100, 500, true},
		{"over 100 percent caps at total", 500, 120, 500, true},
		{"zero percent", 500, 0, 0, false},
		{"negative percent", 500, -5, 0, false},
		{"zero total", 0, 10, 0, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := computeDiscount(tc.total, discountParams{
				discountType:       couponV1.CouponTemplate_PERCENTAGE,
				discountPercentage: tc.pct,
			})
			assert.Equal(t, tc.wantApplicable, ok)
			assert.Equal(t, tc.wantDiscount, got)
		})
	}
}

func TestComputeDiscount_Unspecified(t *testing.T) {
	got, ok := computeDiscount(1000, discountParams{
		discountType: couponV1.CouponTemplate_DISCOUNT_TYPE_UNSPECIFIED,
	})
	assert.False(t, ok)
	assert.Equal(t, int64(0), got)
}

func TestDiscountParamsFromEntity(t *testing.T) {
	assert.Equal(t, couponV1.CouponTemplate_DISCOUNT_TYPE_UNSPECIFIED, discountParamsFromEntity(nil).discountType)
	assert.Equal(t, couponV1.CouponTemplate_DISCOUNT_TYPE_UNSPECIFIED, discountParamsFromEntity(&ent.CouponTemplate{}).discountType)

	fixed := coupontemplate.DiscountTypeCouponTemplateDiscountTypeFixedAmount
	p := discountParamsFromEntity(&ent.CouponTemplate{
		DiscountType:  &fixed,
		DiscountValue: trans.Ptr(int64(250)),
	})
	assert.Equal(t, couponV1.CouponTemplate_FIXED_AMOUNT, p.discountType)
	assert.Equal(t, int64(250), p.discountValue)

	pct := coupontemplate.DiscountTypeCouponTemplateDiscountTypePercentage
	p = discountParamsFromEntity(&ent.CouponTemplate{
		DiscountType:       &pct,
		DiscountPercentage: trans.Ptr(int32(15)),
	})
	assert.Equal(t, couponV1.CouponTemplate_PERCENTAGE, p.discountType)
	assert.Equal(t, int32(15), p.discountPercentage)
}

func TestCouponApplicableNow(t *testing.T) {
	now := time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)
	past := now.Add(-time.Hour)
	future := now.Add(time.Hour)

	assert.False(t, couponApplicableNow(nil, now))
	assert.True(t, couponApplicableNow(&couponV1.CouponTemplate{}, now))
	assert.True(t, couponApplicableNow(&couponV1.CouponTemplate{
		ValidFrom:  timestamppb.New(past),
		ValidUntil: timestamppb.New(future),
	}, now))
	assert.False(t, couponApplicableNow(&couponV1.CouponTemplate{
		ValidFrom: timestamppb.New(future),
	}, now))
	assert.False(t, couponApplicableNow(&couponV1.CouponTemplate{
		ValidUntil: timestamppb.New(past),
	}, now))

	assert.False(t, couponApplicableNowEntity(nil, now))
	assert.True(t, couponApplicableNowEntity(&ent.CouponTemplate{}, now))
	assert.True(t, couponApplicableNowEntity(&ent.CouponTemplate{
		ValidFrom:  &past,
		ValidUntil: &future,
	}, now))
	assert.False(t, couponApplicableNowEntity(&ent.CouponTemplate{ValidFrom: &future}, now))
	assert.False(t, couponApplicableNowEntity(&ent.CouponTemplate{ValidUntil: &past}, now))
}

// Regression test for BUG-5 / BUG-20 / BUG-25:
//   - redeemedCount == nil must be treated as 0 (not "limit reached").
//   - maxRedemptions == nil or <= 0 means unlimited (must not block when redeemedCount == 0).
func TestIsCouponRedemptionLimitReached(t *testing.T) {
	tests := []struct {
		name     string
		max      *int32
		redeemed *int32
		want     bool
	}{
		{"nil max means unlimited", nil, nil, false},
		{"zero max means unlimited even with zero redeemed", trans.Ptr(int32(0)), trans.Ptr(int32(0)), false},
		{"negative max means unlimited", trans.Ptr(int32(-1)), trans.Ptr(int32(5)), false},
		{"positive max with nil redeemed is available", trans.Ptr(int32(10)), nil, false},
		{"positive max with fewer redeemed is available", trans.Ptr(int32(10)), trans.Ptr(int32(9)), false},
		{"positive max with equal redeemed is reached", trans.Ptr(int32(10)), trans.Ptr(int32(10)), true},
		{"positive max with greater redeemed is reached", trans.Ptr(int32(10)), trans.Ptr(int32(12)), true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, isCouponRedemptionLimitReached(tc.max, tc.redeemed))
		})
	}
}
