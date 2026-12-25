package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	addressV1 "go-wind-shop/api/gen/go/address/service/v1"
	authenticationV1 "go-wind-shop/api/gen/go/authentication/service/v1"
	cartV1 "go-wind-shop/api/gen/go/cart/service/v1"
	orderV1 "go-wind-shop/api/gen/go/order/service/v1"
	"go-wind-shop/pkg/middleware/auth"
)

func withAppUser(ctx context.Context, userID, tenantID int64) context.Context {
	return auth.NewContext(ctx, &authenticationV1.UserTokenPayload{
		UserId:   userID,
		TenantId: &tenantID,
	})
}

type stubAppOrderClient struct {
	orderV1.OrderServiceClient
	lastCreate *orderV1.CreateOrderRequest
	lastUpdate *orderV1.UpdateOrderRequest
}

func (c *stubAppOrderClient) Create(_ context.Context, in *orderV1.CreateOrderRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	c.lastCreate = in
	return &emptypb.Empty{}, nil
}

func (c *stubAppOrderClient) Update(_ context.Context, in *orderV1.UpdateOrderRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	c.lastUpdate = in
	return &emptypb.Empty{}, nil
}

func TestAppOrderService_CreateAndUpdateGuards(t *testing.T) {
	client := &stubAppOrderClient{}
	svc := &OrderService{orderServiceClient: client}

	_, err := svc.Create(context.Background(), &orderV1.CreateOrderRequest{})
	assert.Error(t, err)
	_, err = svc.Create(context.Background(), &orderV1.CreateOrderRequest{Data: &orderV1.Order{}})
	assert.Error(t, err)

	// Spoofed userId/tenantId must be overwritten by JWT operator
	_, err = svc.Create(withAppUser(context.Background(), 42, 7), &orderV1.CreateOrderRequest{
		Data: &orderV1.Order{
			UserId:   trans.Ptr(int64(999)),
			TenantId: trans.Ptr(int64(888)),
		},
	})
	assert.NoError(t, err)
	assert.Equal(t, int64(42), client.lastCreate.Data.GetUserId())
	assert.Equal(t, int64(7), client.lastCreate.Data.GetTenantId())
	assert.Equal(t, int64(42), client.lastCreate.Data.GetCreatedBy())

	// Generic Update must reject status changes
	_, err = svc.Update(withAppUser(context.Background(), 42, 7), &orderV1.UpdateOrderRequest{
		Id:   10,
		Data: &orderV1.Order{Status: orderV1.Order_CANCELLED.Enum()},
	})
	assert.Error(t, err)

	// Generic Update must clamp update_mask to updated_by only
	_, err = svc.Update(withAppUser(context.Background(), 42, 7), &orderV1.UpdateOrderRequest{
		Id:         10,
		Data:       &orderV1.Order{TotalAmount: trans.Ptr(int64(0))},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"total_amount"}},
	})
	assert.NoError(t, err)
	assert.Equal(t, []string{"updated_by"}, client.lastUpdate.UpdateMask.Paths)
	assert.Equal(t, int64(42), client.lastUpdate.Data.GetUpdatedBy())

	// CancelOrder / ConfirmReceipt require auth
	_, err = svc.CancelOrder(context.Background(), &orderV1.CancelOrderRequest{Id: 1})
	assert.Error(t, err)
	_, err = svc.ConfirmReceipt(context.Background(), &orderV1.ConfirmReceiptRequest{Id: 1})
	assert.Error(t, err)
}

type stubAppCartClient struct {
	cartV1.CartServiceClient
	lastCreate      *cartV1.CreateCartRequest
	lastBatchCreate *cartV1.BatchCreateCartsRequest
}

func (c *stubAppCartClient) Create(_ context.Context, in *cartV1.CreateCartRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	c.lastCreate = in
	return &emptypb.Empty{}, nil
}

func (c *stubAppCartClient) BatchCreate(_ context.Context, in *cartV1.BatchCreateCartsRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	c.lastBatchCreate = in
	return &emptypb.Empty{}, nil
}

type stubAppCartItemClient struct {
	cartV1.CartItemServiceClient
	lastCreate      *cartV1.CreateCartItemRequest
	lastBatchCreate *cartV1.BatchCreateCartItemsRequest
}

func (c *stubAppCartItemClient) Create(_ context.Context, in *cartV1.CreateCartItemRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	c.lastCreate = in
	return &emptypb.Empty{}, nil
}

func (c *stubAppCartItemClient) BatchCreate(_ context.Context, in *cartV1.BatchCreateCartItemsRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	c.lastBatchCreate = in
	return &emptypb.Empty{}, nil
}

type stubAppAddressClient struct {
	addressV1.ShippingAddressServiceClient
	lastCreate *addressV1.CreateShippingAddressRequest
	lastUpdate *addressV1.UpdateShippingAddressRequest
	getResp    *addressV1.ShippingAddress
	getErr     error
}

func (c *stubAppAddressClient) Get(_ context.Context, _ *addressV1.GetShippingAddressRequest, _ ...grpc.CallOption) (*addressV1.ShippingAddress, error) {
	return c.getResp, c.getErr
}

func (c *stubAppAddressClient) Create(_ context.Context, in *addressV1.CreateShippingAddressRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	c.lastCreate = in
	return &emptypb.Empty{}, nil
}

func (c *stubAppAddressClient) Update(_ context.Context, in *addressV1.UpdateShippingAddressRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	c.lastUpdate = in
	return &emptypb.Empty{}, nil
}

func TestAppCartAndAddress_OwnershipInjection(t *testing.T) {
	ctx := withAppUser(context.Background(), 55, 3)

	cartClient := &stubAppCartClient{}
	cartSvc := &CartService{cartServiceClient: cartClient}
	_, err := cartSvc.Create(ctx, &cartV1.CreateCartRequest{Data: &cartV1.Cart{UserId: trans.Ptr(int64(1))}})
	assert.NoError(t, err)
	assert.Equal(t, int64(55), cartClient.lastCreate.Data.GetUserId())
	assert.Equal(t, int64(3), cartClient.lastCreate.Data.GetTenantId())

	_, err = cartSvc.BatchCreate(ctx, &cartV1.BatchCreateCartsRequest{Items: []*cartV1.Cart{nil, {UserId: trans.Ptr(int64(9))}}})
	assert.NoError(t, err)
	assert.Equal(t, int64(55), cartClient.lastBatchCreate.Items[1].GetUserId())

	itemClient := &stubAppCartItemClient{}
	itemSvc := &CartItemService{cartItemServiceClient: itemClient}
	_, err = itemSvc.Create(ctx, &cartV1.CreateCartItemRequest{Data: &cartV1.CartItem{TenantId: trans.Ptr(int64(99))}})
	assert.NoError(t, err)
	assert.Equal(t, int64(3), itemClient.lastCreate.Data.GetTenantId())
	assert.Equal(t, int64(55), itemClient.lastCreate.Data.GetCreatedBy())

	_, err = itemSvc.BatchCreate(ctx, &cartV1.BatchCreateCartItemsRequest{Items: []*cartV1.CartItem{nil, {TenantId: trans.Ptr(int64(99))}}})
	assert.NoError(t, err)
	assert.Equal(t, int64(3), itemClient.lastBatchCreate.Items[1].GetTenantId())
	assert.Equal(t, int64(55), itemClient.lastBatchCreate.Items[1].GetCreatedBy())

	addrClient := &stubAppAddressClient{}
	addrSvc := &ShippingAddressService{shippingAddressServiceClient: addrClient}
	_, err = addrSvc.Create(ctx, &addressV1.CreateShippingAddressRequest{Data: &addressV1.ShippingAddress{UserId: trans.Ptr(int64(9))}})
	assert.NoError(t, err)
	assert.Equal(t, int64(55), addrClient.lastCreate.Data.GetUserId())
	assert.Equal(t, int64(3), addrClient.lastCreate.Data.GetTenantId())

	_, err = addrSvc.Update(ctx, &addressV1.UpdateShippingAddressRequest{
		Id:         1,
		Data:       &addressV1.ShippingAddress{UserId: trans.Ptr(int64(9))},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"receiver_name"}},
	})
	assert.NoError(t, err)
	assert.Equal(t, int64(55), addrClient.lastUpdate.Data.GetUserId())
	assert.Contains(t, addrClient.lastUpdate.UpdateMask.Paths, "updated_by")
}

func TestAppOrderService_ShippingRegionInjection(t *testing.T) {
	orderClient := &stubAppOrderClient{}
	addrClient := &stubAppAddressClient{
		getResp: &addressV1.ShippingAddress{
			Id:             trans.Ptr(int64(7)),
			UserId:         trans.Ptr(int64(42)),
			Region:         trans.Ptr("CN-SH"),
			RecipientName:  trans.Ptr("Alice"),
			RecipientPhone: trans.Ptr("13800000000"),
			DetailAddress:  trans.Ptr("No.1 Nanjing Rd"),
		},
	}
	svc := &OrderService{
		orderServiceClient:           orderClient,
		shippingAddressServiceClient: addrClient,
	}
	ctx := withAppUser(context.Background(), 42, 1)

	// Without shipping_address_id, spoofed ShippingRegion must be cleared
	_, err := svc.Create(ctx, &orderV1.CreateOrderRequest{
		Data: &orderV1.Order{ShippingRegion: trans.Ptr("FAKE-REGION")},
	})
	assert.NoError(t, err)
	assert.Nil(t, orderClient.lastCreate.Data.ShippingRegion)

	// With owned shipping_address_id, region and blank recipient fields are injected
	_, err = svc.Create(ctx, &orderV1.CreateOrderRequest{
		ShippingAddressId: trans.Ptr(int64(7)),
		Data:              &orderV1.Order{ShippingRegion: trans.Ptr("FAKE-REGION")},
	})
	assert.NoError(t, err)
	assert.Equal(t, "CN-SH", orderClient.lastCreate.Data.GetShippingRegion())
	assert.Equal(t, "Alice", orderClient.lastCreate.Data.GetRecipientName())
	assert.Equal(t, "13800000000", orderClient.lastCreate.Data.GetRecipientPhone())
	assert.Equal(t, "No.1 Nanjing Rd", orderClient.lastCreate.Data.GetShippingAddress())

	// Cross-user shipping address must be rejected with 403
	addrClient.getResp.UserId = trans.Ptr(int64(999))
	_, err = svc.Create(ctx, &orderV1.CreateOrderRequest{
		ShippingAddressId: trans.Ptr(int64(7)),
		Data:              &orderV1.Order{},
	})
	assert.Error(t, err)

	// Missing address must be rejected
	addrClient.getResp = nil
	_, err = svc.Create(ctx, &orderV1.CreateOrderRequest{
		ShippingAddressId: trans.Ptr(int64(7)),
		Data:              &orderV1.Order{},
	})
	assert.Error(t, err)
}
