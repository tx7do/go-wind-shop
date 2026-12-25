package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/timestamppb"

	catalogV1 "go-wind-shop/api/gen/go/catalog/service/v1"
	"go-wind-shop/app/core/service/internal/data/ent"
)

// Regression test for BUG-10: seckill deduction must check sold+quantity <= total.
func TestCanDeductSeckill(t *testing.T) {
	assert.True(t, canDeductSeckill(0, 10, 1))
	assert.True(t, canDeductSeckill(7, 10, 3))
	assert.False(t, canDeductSeckill(8, 10, 3))
	assert.False(t, canDeductSeckill(10, 10, 1))
	assert.False(t, canDeductSeckill(0, 0, 1))
	assert.False(t, canDeductSeckill(0, 10, 0))
	assert.False(t, canDeductSeckill(0, 10, -2))
}

// Regression test for BUG-11: per-user seckill limit must compare summed quantities, not row counts.
func TestIsSeckillUserLimitExceeded(t *testing.T) {
	assert.False(t, isSeckillUserLimitExceeded(0, 1, 1))
	assert.True(t, isSeckillUserLimitExceeded(0, 2, 1))
	assert.True(t, isSeckillUserLimitExceeded(3, 1, 3))
	assert.False(t, isSeckillUserLimitExceeded(1, 2, 3))
	assert.True(t, isSeckillUserLimitExceeded(2, 2, 3))
	// Non-positive limit defaults to 1
	assert.True(t, isSeckillUserLimitExceeded(1, 1, 0))
}

func TestSeckillActivityService_ValidateAndNilGuards(t *testing.T) {
	svc := &SeckillActivityService{}
	ctx := context.Background()

	_, err := svc.Create(ctx, nil)
	assert.Error(t, err)
	_, err = svc.Update(ctx, nil)
	assert.Error(t, err)

	now := time.Now()
	assert.Error(t, svc.validateSeckill(&catalogV1.SeckillActivity{}))
	assert.Error(t, svc.validateSeckill(&catalogV1.SeckillActivity{
		SkuId:        trans.Ptr(int64(1)),
		SeckillPrice: trans.Ptr(int64(0)),
		TotalStock:   trans.Ptr(int32(10)),
	}))
	assert.Error(t, svc.validateSeckill(&catalogV1.SeckillActivity{
		SkuId:        trans.Ptr(int64(1)),
		SeckillPrice: trans.Ptr(int64(99)),
		TotalStock:   trans.Ptr(int32(0)),
	}))
	assert.Error(t, svc.validateSeckill(&catalogV1.SeckillActivity{
		SkuId:        trans.Ptr(int64(1)),
		SeckillPrice: trans.Ptr(int64(99)),
		TotalStock:   trans.Ptr(int32(10)),
		ValidFrom:    timestamppb.New(now.Add(time.Hour)),
		ValidUntil:   timestamppb.New(now),
	}))

	valid := &catalogV1.SeckillActivity{
		SkuId:        trans.Ptr(int64(1)),
		SeckillPrice: trans.Ptr(int64(99)),
		TotalStock:   trans.Ptr(int32(10)),
		ValidFrom:    timestamppb.New(now),
		ValidUntil:   timestamppb.New(now.Add(time.Hour)),
	}
	assert.NoError(t, svc.validateSeckill(valid))
	assert.Equal(t, int32(1), valid.GetPerUserLimit())
}

func TestPromotionService_ValidateAndNilGuards(t *testing.T) {
	svc := &PromotionService{}
	ctx := context.Background()

	_, err := svc.Create(ctx, nil)
	assert.Error(t, err)
	_, err = svc.Update(ctx, nil)
	assert.Error(t, err)

	now := time.Now()
	// Special price validation
	assert.Error(t, svc.validatePromotion(&catalogV1.Promotion{
		PromoType: catalogV1.Promotion_SPECIAL_PRICE.Enum(),
	}))
	assert.Error(t, svc.validatePromotion(&catalogV1.Promotion{
		PromoType:    catalogV1.Promotion_SPECIAL_PRICE.Enum(),
		ProductId:    trans.Ptr(int64(1)),
		SpecialPrice: trans.Ptr(int64(0)),
	}))
	assert.NoError(t, svc.validatePromotion(&catalogV1.Promotion{
		PromoType:    catalogV1.Promotion_SPECIAL_PRICE.Enum(),
		ProductId:    trans.Ptr(int64(1)),
		SpecialPrice: trans.Ptr(int64(100)),
		ValidFrom:    timestamppb.New(now),
		ValidUntil:   timestamppb.New(now.Add(time.Hour)),
	}))

	// Full reduction validation
	assert.Error(t, svc.validatePromotion(&catalogV1.Promotion{
		PromoType:       catalogV1.Promotion_FULL_REDUCTION.Enum(),
		ThresholdAmount: trans.Ptr(int64(100)),
		ReductionAmount: trans.Ptr(int64(150)),
	}))
	assert.Error(t, svc.validatePromotion(&catalogV1.Promotion{
		PromoType:       catalogV1.Promotion_FULL_REDUCTION.Enum(),
		ThresholdAmount: trans.Ptr(int64(0)),
		ReductionAmount: trans.Ptr(int64(50)),
	}))
	assert.Error(t, svc.validatePromotion(&catalogV1.Promotion{
		PromoType:       catalogV1.Promotion_FULL_REDUCTION.Enum(),
		ThresholdAmount: trans.Ptr(int64(100)),
		ReductionAmount: trans.Ptr(int64(20)),
		ValidFrom:       timestamppb.New(now),
		ValidUntil:      timestamppb.New(now),
	}))
	assert.NoError(t, svc.validatePromotion(&catalogV1.Promotion{
		PromoType:       catalogV1.Promotion_FULL_REDUCTION.Enum(),
		ThresholdAmount: trans.Ptr(int64(100)),
		ReductionAmount: trans.Ptr(int64(20)),
		ValidFrom:       timestamppb.New(now),
		ValidUntil:      timestamppb.New(now.Add(time.Hour)),
	}))

	assert.Equal(t, int32(0), promoPriority(&ent.Promotion{}))
	assert.Equal(t, int32(5), promoPriority(&ent.Promotion{Priority: trans.Ptr(int32(5))}))
}

func TestGrouponService_ValidateAndNilGuards(t *testing.T) {
	svc := &GrouponService{}
	ctx := context.Background()

	_, err := svc.Create(ctx, nil)
	assert.Error(t, err)
	_, err = svc.Update(ctx, nil)
	assert.Error(t, err)

	now := time.Now()
	assert.Error(t, svc.validate(&catalogV1.GrouponActivity{}))
	assert.Error(t, svc.validate(&catalogV1.GrouponActivity{
		SkuId:      trans.Ptr(int64(1)),
		GroupPrice: trans.Ptr(int64(0)),
	}))
	assert.Error(t, svc.validate(&catalogV1.GrouponActivity{
		SkuId:      trans.Ptr(int64(1)),
		GroupPrice: trans.Ptr(int64(50)),
		ValidFrom:  timestamppb.New(now.Add(time.Hour)),
		ValidUntil: timestamppb.New(now),
	}))

	valid := &catalogV1.GrouponActivity{
		SkuId:      trans.Ptr(int64(1)),
		GroupPrice: trans.Ptr(int64(50)),
		GroupSize:  trans.Ptr(int32(1)),
	}
	assert.NoError(t, svc.validate(valid))
	assert.Equal(t, int32(2), valid.GetGroupSize())
	assert.Equal(t, int32(24), valid.GetGroupValidHours())
}

func TestDecideGrouponSweepOutcome(t *testing.T) {
	// Target met takes priority over expiration (must NOT fail/refund a full group)
	assert.Equal(t, grouponSweepSuccess, decideGrouponSweepOutcome(2, 2, false))
	assert.Equal(t, grouponSweepSuccess, decideGrouponSweepOutcome(3, 2, true))

	// Target < 2 normalizes to 2
	assert.Equal(t, grouponSweepKeepOpen, decideGrouponSweepOutcome(1, 0, false))
	assert.Equal(t, grouponSweepFail, decideGrouponSweepOutcome(1, 1, true))
	assert.Equal(t, grouponSweepSuccess, decideGrouponSweepOutcome(2, 0, false))

	// Under target
	assert.Equal(t, grouponSweepKeepOpen, decideGrouponSweepOutcome(1, 3, false))
	assert.Equal(t, grouponSweepFail, decideGrouponSweepOutcome(1, 3, true))
}
