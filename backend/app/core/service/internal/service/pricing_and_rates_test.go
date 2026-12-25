package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/tx7do/go-utils/trans"

	catalogV1 "go-wind-shop/api/gen/go/catalog/service/v1"
	orderV1 "go-wind-shop/api/gen/go/order/service/v1"
	shippingV1 "go-wind-shop/api/gen/go/shipping/service/v1"
	taxV1 "go-wind-shop/api/gen/go/tax/service/v1"
	"go-wind-shop/app/core/service/internal/data"
	"go-wind-shop/pkg/task"
)

// Regression test for BUG-40 & BUG-41: validate sku price, shipping rate, tax rate, and nil guards.
func TestPricingRatesAndProduct_ValidationAndNilGuards(t *testing.T) {
	ctx := context.Background()

	// SkuPriceService
	spSvc := &SkuPriceService{}
	_, err := spSvc.Create(ctx, nil)
	assert.Error(t, err)
	_, err = spSvc.Update(ctx, nil)
	assert.Error(t, err)
	_, err = spSvc.Create(ctx, &catalogV1.CreateSkuPriceRequest{
		Data: &catalogV1.SkuPrice{Amount: trans.Ptr("0")},
	})
	assert.Error(t, err)
	_, err = spSvc.Create(ctx, &catalogV1.CreateSkuPriceRequest{
		Data: &catalogV1.SkuPrice{Amount: trans.Ptr("-100")},
	})
	assert.Error(t, err)
	_, err = spSvc.Create(ctx, &catalogV1.CreateSkuPriceRequest{
		Data: &catalogV1.SkuPrice{Amount: trans.Ptr("abc")},
	})
	assert.Error(t, err)
	assert.NoError(t, validateSkuPrice(&catalogV1.SkuPrice{Amount: trans.Ptr("9900")}))

	// ShippingRateService
	srSvc := &ShippingRateService{}
	_, err = srSvc.Create(ctx, nil)
	assert.Error(t, err)
	_, err = srSvc.Update(ctx, nil)
	assert.Error(t, err)
	_, err = srSvc.Create(ctx, &shippingV1.CreateShippingRateRequest{
		Data: &shippingV1.ShippingRate{BaseFee: trans.Ptr(int64(-1))},
	})
	assert.Error(t, err)
	_, err = srSvc.Create(ctx, &shippingV1.CreateShippingRateRequest{
		Data: &shippingV1.ShippingRate{PerUnitFee: trans.Ptr(int64(-5))},
	})
	assert.Error(t, err)
	assert.NoError(t, validateShippingRate(&shippingV1.ShippingRate{
		BaseFee:    trans.Ptr(int64(500)),
		PerUnitFee: trans.Ptr(int64(100)),
	}))

	// TaxRateService
	trSvc := &TaxRateService{}
	_, err = trSvc.Create(ctx, nil)
	assert.Error(t, err)
	_, err = trSvc.Update(ctx, nil)
	assert.Error(t, err)
	_, err = trSvc.Create(ctx, &taxV1.CreateTaxRateRequest{
		Data: &taxV1.TaxRate{TaxRate: trans.Ptr(int32(-1))},
	})
	assert.Error(t, err)
	_, err = trSvc.Create(ctx, &taxV1.CreateTaxRateRequest{
		Data: &taxV1.TaxRate{TaxRate: trans.Ptr(int32(101))},
	})
	assert.Error(t, err)
	assert.NoError(t, validateTaxRate(&taxV1.TaxRate{TaxRate: trans.Ptr(int32(13))}))

	// ProductService nil guards
	pSvc := &ProductService{}
	_, err = pSvc.Create(ctx, nil)
	assert.Error(t, err)
	_, err = pSvc.Update(ctx, nil)
	assert.Error(t, err)
}

func TestOrderStatusNotificationText(t *testing.T) {
	title, content := orderStatusNotificationText(orderV1.Order_PAID, 10)
	assert.NotEmpty(t, title)
	assert.Contains(t, content, "#10")

	title, _ = orderStatusNotificationText(orderV1.Order_FULFILLED, 11)
	assert.NotEmpty(t, title)

	title, _ = orderStatusNotificationText(orderV1.Order_CANCELLED, 12)
	assert.NotEmpty(t, title)

	// CLOSED uses custom文案, generic helper returns empty
	title, content = orderStatusNotificationText(orderV1.Order_CLOSED, 13)
	assert.Empty(t, title)
	assert.Empty(t, content)
}

func TestProductSearchService_ReindexGuards(t *testing.T) {
	bCtx := newTestBootstrapContext()
	svc := NewProductSearchService(bCtx, nil, (*data.ProductRepo)(nil))

	assert.NoError(t, svc.ReindexProduct("search.reindex", nil))
	assert.NoError(t, svc.ReindexProduct("search.reindex", &task.SearchReindexPayload{Entity: "category", ID: 1, Op: "index"}))
	assert.NoError(t, svc.ReindexProduct("search.reindex", &task.SearchReindexPayload{Entity: "product", ID: 1, Op: "unknown"}))
}
