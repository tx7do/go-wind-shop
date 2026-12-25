package service

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"

	addressV1 "go-wind-shop/api/gen/go/address/service/v1"
	cartV1 "go-wind-shop/api/gen/go/cart/service/v1"
	couponV1 "go-wind-shop/api/gen/go/coupon/service/v1"
	invoiceV1 "go-wind-shop/api/gen/go/invoice/service/v1"
)

type mockUserCouponClient struct {
	couponV1.UserCouponServiceClient
	listReq *paginationV1.PagingRequest
}

func (m *mockUserCouponClient) List(_ context.Context, in *paginationV1.PagingRequest, _ ...grpc.CallOption) (*couponV1.ListUserCouponResponse, error) {
	m.listReq = in
	return &couponV1.ListUserCouponResponse{}, nil
}

type mockInvoiceClient struct {
	invoiceV1.InvoiceServiceClient
	listReq *paginationV1.PagingRequest
}

func (m *mockInvoiceClient) List(_ context.Context, in *paginationV1.PagingRequest, _ ...grpc.CallOption) (*invoiceV1.ListInvoiceResponse, error) {
	m.listReq = in
	return &invoiceV1.ListInvoiceResponse{}, nil
}

type mockCartItemClient struct {
	cartV1.CartItemServiceClient
	batchReq *cartV1.BatchCreateCartItemsRequest
}

func (m *mockCartItemClient) BatchCreate(_ context.Context, in *cartV1.BatchCreateCartItemsRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	m.batchReq = in
	return &emptypb.Empty{}, nil
}

type mockShippingAddrClient struct {
	addressV1.ShippingAddressServiceClient
	createReq *addressV1.CreateShippingAddressRequest
}

func (m *mockShippingAddrClient) Create(_ context.Context, in *addressV1.CreateShippingAddressRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	m.createReq = in
	return &emptypb.Empty{}, nil
}

// Regression test for BUG-34: BFF handlers must guard nil requests and enforce userId/tenantId isolation.
func TestAppBFF_NilGuardsAndUserIsolation(t *testing.T) {
	authCtx := newAuthedCtx(77, 3)

	// UserCouponService.List: nil req does not panic and injects userId=77
	ucMock := &mockUserCouponClient{}
	ucSvc := &UserCouponService{userCouponServiceClient: ucMock}
	_, err := ucSvc.List(authCtx, nil)
	require.NoError(t, err)
	var ucQuery map[string]any
	require.NoError(t, json.Unmarshal([]byte(ucMock.listReq.GetQuery()), &ucQuery))
	assert.Equal(t, float64(77), ucQuery["userId"])

	// Invalid JSON query fails closed
	_, err = ucSvc.List(authCtx, &paginationV1.PagingRequest{
		FilteringType: &paginationV1.PagingRequest_Query{Query: "{bad-json"},
	})
	assert.Error(t, err)

	// InvoiceService.List: nil req does not panic and injects userId=77
	invMock := &mockInvoiceClient{}
	invSvc := &InvoiceService{invoiceServiceClient: invMock}
	_, err = invSvc.List(authCtx, nil)
	require.NoError(t, err)
	var invQuery map[string]any
	require.NoError(t, json.Unmarshal([]byte(invMock.listReq.GetQuery()), &invQuery))
	assert.Equal(t, float64(77), invQuery["userId"])

	// CartItemService: nil guards + BatchCreate overrides tenantId
	cartMock := &mockCartItemClient{}
	cartSvc := &CartItemService{cartItemServiceClient: cartMock}
	_, err = cartSvc.Create(authCtx, nil)
	assert.Error(t, err)
	_, err = cartSvc.Update(authCtx, nil)
	assert.Error(t, err)
	_, err = cartSvc.BatchCreate(authCtx, nil)
	assert.Error(t, err)
	_, err = cartSvc.BatchCreate(authCtx, &cartV1.BatchCreateCartItemsRequest{
		Items: []*cartV1.CartItem{{TenantId: trans.Ptr(int64(999)), SkuId: trans.Ptr(int64(1))}},
	})
	require.NoError(t, err)
	assert.Equal(t, int64(3), cartMock.batchReq.Items[0].GetTenantId())

	// ShippingAddressService: nil guards + Create overrides userId/tenantId
	addrMock := &mockShippingAddrClient{}
	addrSvc := &ShippingAddressService{shippingAddressServiceClient: addrMock}
	_, err = addrSvc.Create(authCtx, nil)
	assert.Error(t, err)
	_, err = addrSvc.Update(authCtx, nil)
	assert.Error(t, err)
	_, err = addrSvc.Create(authCtx, &addressV1.CreateShippingAddressRequest{
		Data: &addressV1.ShippingAddress{UserId: trans.Ptr(int64(999)), TenantId: trans.Ptr(int64(888))},
	})
	require.NoError(t, err)
	assert.Equal(t, int64(77), addrMock.createReq.Data.GetUserId())
	assert.Equal(t, int64(3), addrMock.createReq.Data.GetTenantId())
}
