package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	addressV1 "go-wind-shop/api/gen/go/address/service/v1"
	cartV1 "go-wind-shop/api/gen/go/cart/service/v1"
)

func TestCoreServices_NilGuards(t *testing.T) {
	ctx := context.Background()

	cartSvc := &CartService{}
	_, err := cartSvc.Create(ctx, nil)
	assert.Error(t, err)
	_, err = cartSvc.Create(ctx, &cartV1.CreateCartRequest{})
	assert.Error(t, err)
	_, err = cartSvc.Update(ctx, nil)
	assert.Error(t, err)
	_, err = cartSvc.Update(ctx, &cartV1.UpdateCartRequest{})
	assert.Error(t, err)

	cartItemSvc := &CartItemService{}
	_, err = cartItemSvc.Create(ctx, nil)
	assert.Error(t, err)
	_, err = cartItemSvc.Update(ctx, nil)
	assert.Error(t, err)

	addrSvc := &ShippingAddressService{}
	_, err = addrSvc.Create(ctx, nil)
	assert.Error(t, err)
	_, err = addrSvc.Update(ctx, nil)
	assert.Error(t, err)
	_, err = addrSvc.Update(ctx, &addressV1.UpdateShippingAddressRequest{})
	assert.Error(t, err)

	invoiceSvc := &InvoiceService{}
	_, err = invoiceSvc.Create(ctx, nil)
	assert.Error(t, err)
	_, err = invoiceSvc.Update(ctx, nil)
	assert.Error(t, err)

	wishlistSvc := &WishlistService{}
	_, err = wishlistSvc.Create(ctx, nil)
	assert.Error(t, err)

	commentSvc := &CommentService{}
	_, err = commentSvc.Create(ctx, nil)
	assert.Error(t, err)
	_, err = commentSvc.Update(ctx, nil)
	assert.Error(t, err)

	couponTmplSvc := &CouponTemplateService{}
	_, err = couponTmplSvc.Create(ctx, nil)
	assert.Error(t, err)
	_, err = couponTmplSvc.Update(ctx, nil)
	assert.Error(t, err)
}
