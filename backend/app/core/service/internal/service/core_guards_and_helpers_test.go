package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/tx7do/go-utils/trans"

	cartV1 "go-wind-shop/api/gen/go/cart/service/v1"
	catalogV1 "go-wind-shop/api/gen/go/catalog/service/v1"
	couponV1 "go-wind-shop/api/gen/go/coupon/service/v1"
	shippingV1 "go-wind-shop/api/gen/go/shipping/service/v1"
	"go-wind-shop/app/core/service/internal/data/ent"
	"go-wind-shop/app/core/service/internal/data/ent/grouponactivity"
	"go-wind-shop/app/core/service/internal/data/ent/groupongroup"
	"go-wind-shop/app/core/service/internal/data/ent/membertier"
	appViewer "go-wind-shop/pkg/entgo/viewer"
)

func TestMemberTierService_InputGuardsAndToDTO(t *testing.T) {
	svc := &MemberTierService{}
	ctx := context.Background()

	_, err := svc.Create(ctx, nil)
	assert.Error(t, err)
	_, err = svc.Create(ctx, &catalogV1.CreateMemberTierRequest{})
	assert.Error(t, err)
	_, err = svc.Create(ctx, &catalogV1.CreateMemberTierRequest{
		Data: &catalogV1.MemberTier{},
	})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "name is required")

	_, err = svc.Create(ctx, &catalogV1.CreateMemberTierRequest{
		Data: &catalogV1.MemberTier{
			Name:     trans.Ptr("Gold"),
			MinSpend: trans.Ptr(int64(-1)),
		},
	})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "min_spend")

	_, err = svc.Update(ctx, nil)
	assert.Error(t, err)
	_, err = svc.Update(ctx, &catalogV1.UpdateMemberTierRequest{})
	assert.Error(t, err)

	_, err = svc.GetUserTierInfo(ctx, &catalogV1.GetUserTierInfoRequest{})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "user_id is required")

	now := time.Date(2026, 12, 25, 10, 0, 0, 0, time.UTC)
	status := membertier.StatusMemberTierStatusActive
	badge := "gold.png"
	dto := svc.toDTO(&ent.MemberTier{
		ID:               7,
		Name:             "Gold",
		Level:            2,
		MinSpend:         50000,
		PointsMultiplier: 3,
		BadgeIcon:        &badge,
		Currency:         "CNY",
		TenantID:         trans.Ptr(int64(1)),
		Status:           &status,
		CreatedAt:        &now,
	})
	assert.Equal(t, int64(7), dto.GetId())
	assert.Equal(t, "Gold", dto.GetName())
	assert.Equal(t, int32(2), dto.GetLevel())
	assert.Equal(t, int64(50000), dto.GetMinSpend())
	assert.Equal(t, int32(3), dto.GetPointsMultiplier())
	assert.Equal(t, "gold.png", dto.GetBadgeIcon())
	assert.Equal(t, "CNY", dto.GetCurrency())
	assert.Equal(t, int64(1), dto.GetTenantId())
	assert.Equal(t, catalogV1.MemberTier_ACTIVE, dto.GetStatus())
	assert.NotNil(t, dto.GetCreatedAt())
}

func TestCouponServices_InputGuards(t *testing.T) {
	ctx := context.Background()

	tmplSvc := &CouponTemplateService{}
	_, err := tmplSvc.Create(ctx, nil)
	assert.Error(t, err)
	_, err = tmplSvc.Create(ctx, &couponV1.CreateCouponTemplateRequest{})
	assert.Error(t, err)
	_, err = tmplSvc.Update(ctx, nil)
	assert.Error(t, err)
	_, err = tmplSvc.Update(ctx, &couponV1.UpdateCouponTemplateRequest{})
	assert.Error(t, err)

	ucSvc := &UserCouponService{}
	_, err = ucSvc.Create(ctx, nil)
	assert.Error(t, err)
	_, err = ucSvc.Create(ctx, &couponV1.CreateUserCouponRequest{})
	assert.Error(t, err)
	_, err = ucSvc.Update(ctx, nil)
	assert.Error(t, err)
	_, err = ucSvc.Update(ctx, &couponV1.UpdateUserCouponRequest{})
	assert.Error(t, err)

	// Claim without viewer context must fail forbidden
	_, err = ucSvc.Claim(ctx, &couponV1.ClaimCouponRequest{CouponTemplateId: 1})
	assert.Error(t, err)

	// Claim with system viewer (user_id == 0) must fail forbidden
	sysCtx := appViewer.NewSystemViewerContext(ctx)
	_, err = ucSvc.Claim(sysCtx, &couponV1.ClaimCouponRequest{CouponTemplateId: 1})
	assert.Error(t, err)

	// Quote with zero coupon id returns non-applicable cleanly
	qResp, err := ucSvc.Quote(ctx, &couponV1.QuoteRequest{})
	assert.NoError(t, err)
	assert.False(t, qResp.GetApplicable())
	assert.Equal(t, int64(0), qResp.GetDiscount())
}

func TestPointsLedgerService_InputGuards(t *testing.T) {
	svc := &PointsLedgerService{}
	ctx := context.Background()

	_, err := svc.CheckIn(ctx, &catalogV1.CheckInRequest{})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "user_id is required")

	_, err = svc.GetCheckInStatus(ctx, &catalogV1.GetCheckInStatusRequest{})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "user_id is required")

	_, err = svc.ExchangePointsForCoupon(ctx, &catalogV1.ExchangePointsForCouponRequest{})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "user_id and coupon_template_id are required")

	_, err = svc.ExchangePointsForCoupon(ctx, &catalogV1.ExchangePointsForCouponRequest{UserId: 1})
	assert.Error(t, err)
}

func TestCartItemAndShipmentService_InputGuards(t *testing.T) {
	ctx := context.Background()

	cartSvc := &CartItemService{}
	_, err := cartSvc.Create(ctx, nil)
	assert.Error(t, err)
	_, err = cartSvc.Create(ctx, &cartV1.CreateCartItemRequest{})
	assert.Error(t, err)
	_, err = cartSvc.Update(ctx, nil)
	assert.Error(t, err)
	_, err = cartSvc.Update(ctx, &cartV1.UpdateCartItemRequest{})
	assert.Error(t, err)

	shipSvc := &ShipmentService{}
	_, err = shipSvc.Create(ctx, nil)
	assert.Error(t, err)
	_, err = shipSvc.Create(ctx, &shippingV1.CreateShipmentRequest{})
	assert.Error(t, err)
	_, err = shipSvc.Update(ctx, nil)
	assert.Error(t, err)
	_, err = shipSvc.Update(ctx, &shippingV1.UpdateShipmentRequest{})
	assert.Error(t, err)
}

func TestGrouponService_ToDTOAndHelpers(t *testing.T) {
	svc := &GrouponService{}
	now := time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)
	actStatus := grouponactivity.StatusGrouponStatusActive
	grpStatus := groupongroup.StatusGrouponGroupStatusOpening

	actDTO := svc.toActivityDTO(&ent.GrouponActivity{
		ID:              11,
		Name:            "Holiday Group",
		SkuID:           trans.Ptr(int64(22)),
		GroupPrice:      trans.Ptr(int64(9900)),
		GroupSize:       3,
		GroupValidHours: 48,
		PerUserLimit:    2,
		ValidFrom:       &now,
		ValidUntil:      &now,
		Currency:        "CNY",
		TenantID:        trans.Ptr(int64(0)),
		Status:          &actStatus,
		CreatedAt:       &now,
		UpdatedAt:       &now,
	})
	assert.Equal(t, int64(11), actDTO.GetId())
	assert.Equal(t, "Holiday Group", actDTO.GetName())
	assert.Equal(t, int64(22), actDTO.GetSkuId())
	assert.Equal(t, int64(9900), actDTO.GetGroupPrice())
	assert.Equal(t, int32(3), actDTO.GetGroupSize())
	assert.Equal(t, catalogV1.GrouponActivity_ACTIVE, actDTO.GetStatus())
	assert.NotNil(t, actDTO.GetCreatedAt())
	assert.NotNil(t, actDTO.GetUpdatedAt())

	grpDTO := svc.toGroupDTO(&ent.GrouponGroup{
		ID:            33,
		ActivityID:    trans.Ptr(int64(11)),
		LeaderOrderID: trans.Ptr(int64(44)),
		MemberCount:   1,
		PaidCount:     1,
		TargetSize:    3,
		ExpireAt:      &now,
		Status:        &grpStatus,
		CreatedAt:     &now,
	})
	assert.Equal(t, int64(33), grpDTO.GetId())
	assert.Equal(t, int64(11), grpDTO.GetActivityId())
	assert.Equal(t, int64(44), grpDTO.GetLeaderOrderId())
	assert.Equal(t, catalogV1.GrouponGroup_OPENING, grpDTO.GetStatus())
	assert.NotNil(t, grpDTO.GetCreatedAt())

	_, err := svc.ListGroups(context.Background(), &catalogV1.ListGrouponGroupsRequest{})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "activity_id is required")

	assert.Nil(t, timeToTspb(nil))
	assert.Equal(t, int64(0), itDerefInt64(nil))
	assert.Equal(t, int64(42), itDerefInt64(trans.Ptr(int64(42))))
	assert.Equal(t, int64(0), derefInt64(nil))
	assert.Equal(t, int64(9), derefInt64(trans.Ptr(int64(9))))
	assert.Equal(t, int32(0), derefInt32(nil))
	assert.Equal(t, int32(5), derefInt32(trans.Ptr(int32(5))))
	assert.Equal(t, int64(8), *int64Ptr(8))
	assert.True(t, *boolPtr(true))
	assert.False(t, *boolPtr(false))

	refundSvc := &PaymentRefundService{}
	assert.Equal(t, `{"transaction_id":99}`, refundSvc.buildRefundFilterQuery(99))
}
