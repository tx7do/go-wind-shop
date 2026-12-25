package service

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/tx7do/go-utils/trans"

	orderV1 "go-wind-shop/api/gen/go/order/service/v1"
	"go-wind-shop/app/core/service/internal/data/ent"
)

func TestIsAllowedOrderTransition(t *testing.T) {
	allowed := []struct {
		from, to orderV1.Order_Status
	}{
		{orderV1.Order_PENDING_PAYMENT, orderV1.Order_PAID},
		{orderV1.Order_PENDING_PAYMENT, orderV1.Order_CANCELLED},
		{orderV1.Order_PAID, orderV1.Order_FULFILLED},
		{orderV1.Order_PAID, orderV1.Order_CLOSED},
		{orderV1.Order_FULFILLED, orderV1.Order_CLOSED},
	}
	for _, tc := range allowed {
		assert.True(t, isAllowedTransition(tc.from, tc.to), "expected %v -> %v allowed", tc.from, tc.to)
	}

	disallowed := []struct {
		from, to orderV1.Order_Status
	}{
		{orderV1.Order_PENDING_PAYMENT, orderV1.Order_FULFILLED},
		{orderV1.Order_PENDING_PAYMENT, orderV1.Order_CLOSED},
		{orderV1.Order_PAID, orderV1.Order_CANCELLED},
		{orderV1.Order_PAID, orderV1.Order_PENDING_PAYMENT},
		{orderV1.Order_FULFILLED, orderV1.Order_PAID},
		{orderV1.Order_FULFILLED, orderV1.Order_CANCELLED},
		{orderV1.Order_CANCELLED, orderV1.Order_PAID},
		{orderV1.Order_CANCELLED, orderV1.Order_CLOSED},
		{orderV1.Order_CLOSED, orderV1.Order_PAID},
		{orderV1.Order_CLOSED, orderV1.Order_CANCELLED},
		{orderV1.Order_STATUS_UNSPECIFIED, orderV1.Order_PAID},
	}
	for _, tc := range disallowed {
		assert.False(t, isAllowedTransition(tc.from, tc.to), "expected %v -> %v disallowed", tc.from, tc.to)
	}
}

func TestOrderService_InputGuards(t *testing.T) {
	svc := &OrderService{}
	ctx := context.Background()

	_, err := svc.Update(ctx, nil)
	assert.Error(t, err)

	_, err = svc.Update(ctx, &orderV1.UpdateOrderRequest{})
	assert.Error(t, err)

	// Missing expected_status on status transition
	_, err = svc.Update(ctx, &orderV1.UpdateOrderRequest{
		Id:   1,
		Data: &orderV1.Order{Status: orderV1.Order_PAID.Enum()},
	})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "expected_status")

	// Illegal status transition
	_, err = svc.Update(ctx, &orderV1.UpdateOrderRequest{
		Id:             1,
		Data:           &orderV1.Order{Status: orderV1.Order_FULFILLED.Enum()},
		ExpectedStatus: []orderV1.Order_Status{orderV1.Order_PENDING_PAYMENT},
	})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "illegal order status transition")

	// Create guards
	_, err = svc.Create(ctx, nil)
	assert.Error(t, err)

	_, err = svc.Create(ctx, &orderV1.CreateOrderRequest{})
	assert.Error(t, err)

	_, err = svc.Create(ctx, &orderV1.CreateOrderRequest{
		Data: &orderV1.Order{UserId: trans.Ptr(int64(1))},
	})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "idempotency_key")

	_, err = svc.Create(ctx, &orderV1.CreateOrderRequest{
		Data: &orderV1.Order{IdempotencyKey: trans.Ptr("key-1")},
	})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "user_id")

	// CancelOrder / ConfirmReceipt zero id guards
	_, err = svc.CancelOrder(ctx, &orderV1.CancelOrderRequest{})
	assert.Error(t, err)

	_, err = svc.ConfirmReceipt(ctx, &orderV1.ConfirmReceiptRequest{})
	assert.Error(t, err)
}

func TestValidateGrouponCartSkus(t *testing.T) {
	item := func(skuID int64, qty int32) *ent.CartItem {
		return &ent.CartItem{SkuID: trans.Ptr(skuID), Quantity: trans.Ptr(qty)}
	}

	// Non-groupon orders allow any cart composition
	assert.NoError(t, validateGrouponCartSkus(0, nil))
	assert.NoError(t, validateGrouponCartSkus(0, []*ent.CartItem{item(1, 1), item(2, 1)}))

	// Groupon orders require exactly one distinct valid SKU (multiple lines of same SKU allowed)
	assert.NoError(t, validateGrouponCartSkus(10, []*ent.CartItem{item(1, 1)}))
	assert.NoError(t, validateGrouponCartSkus(10, []*ent.CartItem{item(1, 1), item(1, 2)}))
	assert.Error(t, validateGrouponCartSkus(10, nil))
	assert.Error(t, validateGrouponCartSkus(10, []*ent.CartItem{item(0, 1), item(1, 0)}))
	assert.Error(t, validateGrouponCartSkus(10, []*ent.CartItem{item(1, 1), item(2, 1)}))
}

// Regression test for BUG-26: participant groupon orders must bind groupon_group_id
// so groupon sweep counts them for success and auto-refunds them on failure.
func TestResolveGrouponGroupBinding(t *testing.T) {
	gid, ok := resolveGrouponGroupBinding(0, 0)
	assert.False(t, ok)
	assert.Equal(t, int64(0), gid)

	gid, ok = resolveGrouponGroupBinding(101, 0)
	assert.True(t, ok)
	assert.Equal(t, int64(101), gid)

	gid, ok = resolveGrouponGroupBinding(0, 202)
	assert.True(t, ok)
	assert.Equal(t, int64(202), gid)

	gid, ok = resolveGrouponGroupBinding(101, 202)
	assert.True(t, ok)
	assert.Equal(t, int64(202), gid)
}

// Regression test for BUG-27 & BUG-28: Ent bulk Update().Save(ctx) returns (0, nil)
// when no rows match predicates. Precondition checks must detect affected == 0.
func TestIsPreconditionMissed(t *testing.T) {
	assert.True(t, isPreconditionMissed(0, nil))
	assert.False(t, isPreconditionMissed(1, nil))
	assert.False(t, isPreconditionMissed(2, nil))
	assert.True(t, isPreconditionMissed(0, &ent.NotFoundError{}))
	assert.True(t, isPreconditionMissed(1, &ent.NotFoundError{}))
	assert.False(t, isPreconditionMissed(0, errors.New("db connection lost")))
}
