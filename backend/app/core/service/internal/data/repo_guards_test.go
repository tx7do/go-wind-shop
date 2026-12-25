package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	orderV1 "go-wind-shop/api/gen/go/order/service/v1"
	paymentV1 "go-wind-shop/api/gen/go/payment/service/v1"
)

func TestSkuRepo_AddStockGuards(t *testing.T) {
	repo := &SkuRepo{}
	ctx := context.Background()

	assert.Error(t, repo.AddStock(ctx, 0, 1))
	assert.Error(t, repo.AddStock(ctx, 1, 0))
	assert.Error(t, repo.AddStock(ctx, 1, -5))
}

func TestCoreRepos_NilGuards(t *testing.T) {
	ctx := context.Background()

	orderRepo := &OrderRepo{}
	assert.Error(t, orderRepo.Create(ctx, nil))
	assert.Error(t, orderRepo.Update(ctx, nil))
	assert.Error(t, orderRepo.Update(ctx, &orderV1.UpdateOrderRequest{Data: &orderV1.Order{}}))
	assert.Error(t, orderRepo.Delete(ctx, nil))

	txRepo := &PaymentTransactionRepo{}
	assert.Error(t, txRepo.Create(ctx, nil))
	assert.Error(t, txRepo.Update(ctx, nil))
	assert.Error(t, txRepo.Delete(ctx, nil))

	refundRepo := &PaymentRefundRepo{}
	assert.Error(t, refundRepo.Create(ctx, nil))
	assert.Error(t, refundRepo.Update(ctx, nil))
	assert.Error(t, refundRepo.Delete(ctx, nil))

	_ = paymentV1.PaymentRefund_PENDING
}
