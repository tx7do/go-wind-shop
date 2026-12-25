package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"

	addressV1 "go-wind-shop/api/gen/go/address/service/v1"
	authenticationV1 "go-wind-shop/api/gen/go/authentication/service/v1"
	orderV1 "go-wind-shop/api/gen/go/order/service/v1"
	paymentV1 "go-wind-shop/api/gen/go/payment/service/v1"
	"go-wind-shop/pkg/middleware/auth"
)

type mockOrderServiceClient struct {
	orderV1.OrderServiceClient
	createReq  *orderV1.CreateOrderRequest
	updateReq  *orderV1.UpdateOrderRequest
	cancelReq  *orderV1.CancelOrderRequest
	confirmReq *orderV1.ConfirmReceiptRequest
}

func (m *mockOrderServiceClient) Create(_ context.Context, in *orderV1.CreateOrderRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	m.createReq = in
	return &emptypb.Empty{}, nil
}

func (m *mockOrderServiceClient) Update(_ context.Context, in *orderV1.UpdateOrderRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	m.updateReq = in
	return &emptypb.Empty{}, nil
}

func (m *mockOrderServiceClient) CancelOrder(_ context.Context, in *orderV1.CancelOrderRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	m.cancelReq = in
	return &emptypb.Empty{}, nil
}

func (m *mockOrderServiceClient) ConfirmReceipt(_ context.Context, in *orderV1.ConfirmReceiptRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	m.confirmReq = in
	return &emptypb.Empty{}, nil
}

type mockPaymentRefundClient struct {
	paymentV1.PaymentRefundServiceClient
	createReq *paymentV1.CreatePaymentRefundRequest
}

func (m *mockPaymentRefundClient) Create(_ context.Context, in *paymentV1.CreatePaymentRefundRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	m.createReq = in
	return &emptypb.Empty{}, nil
}

type mockPaymentTxClient struct {
	paymentV1.PaymentTransactionServiceClient
	txToGet    *paymentV1.PaymentTransaction
	confirmReq *paymentV1.ConfirmPaymentRequest
}

func (m *mockPaymentTxClient) Get(_ context.Context, _ *paymentV1.GetPaymentTransactionRequest, _ ...grpc.CallOption) (*paymentV1.PaymentTransaction, error) {
	return m.txToGet, nil
}

func (m *mockPaymentTxClient) ConfirmPayment(_ context.Context, in *paymentV1.ConfirmPaymentRequest, _ ...grpc.CallOption) (*paymentV1.ConfirmPaymentResponse, error) {
	m.confirmReq = in
	return &paymentV1.ConfirmPaymentResponse{
		TransactionId: in.GetTransactionId(),
		Status:        paymentV1.PaymentTransaction_SUCCEEDED,
	}, nil
}

func newAuthedCtx(userId, tenantId int64) context.Context {
	return auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{
		UserId:   userId,
		TenantId: trans.Ptr(tenantId),
	})
}

type mockOrderAddrClient struct {
	addressV1.ShippingAddressServiceClient
	addr *addressV1.ShippingAddress
}

func (m *mockOrderAddrClient) Get(_ context.Context, _ *addressV1.GetShippingAddressRequest, _ ...grpc.CallOption) (*addressV1.ShippingAddress, error) {
	return m.addr, nil
}

func TestAppOrderService_WithMockClient(t *testing.T) {
	mock := &mockOrderServiceClient{}
	addrMock := &mockOrderAddrClient{
		addr: &addressV1.ShippingAddress{
			Id:             trans.Ptr(int64(10)),
			UserId:         trans.Ptr(int64(42)),
			Region:         trans.Ptr("CN-SH"),
			RecipientName:  trans.Ptr("Bob"),
			RecipientPhone: trans.Ptr("13800000000"),
			DetailAddress:  trans.Ptr("123 Main St"),
		},
	}
	svc := &OrderService{orderServiceClient: mock, shippingAddressServiceClient: addrMock}
	ctx := newAuthedCtx(42, 7)

	// Create without shipping_address_id clears spoofed shipping_region
	_, err := svc.Create(ctx, &orderV1.CreateOrderRequest{
		Data: &orderV1.Order{
			UserId:         trans.Ptr(int64(999)),
			TenantId:       trans.Ptr(int64(888)),
			ShippingRegion: trans.Ptr("FREE-TAX-ZONE"),
		},
	})
	require.NoError(t, err)
	assert.Equal(t, int64(42), mock.createReq.Data.GetUserId())
	assert.Equal(t, int64(7), mock.createReq.Data.GetTenantId())
	assert.Equal(t, int64(42), mock.createReq.Data.GetCreatedBy())
	assert.Nil(t, mock.createReq.Data.ShippingRegion)

	// Create with valid shipping_address_id overrides spoofed region and fills recipient info
	_, err = svc.Create(ctx, &orderV1.CreateOrderRequest{
		ShippingAddressId: trans.Ptr(int64(10)),
		Data: &orderV1.Order{
			ShippingRegion: trans.Ptr("FREE-TAX-ZONE"),
		},
	})
	require.NoError(t, err)
	assert.Equal(t, "CN-SH", mock.createReq.Data.GetShippingRegion())
	assert.Equal(t, "Bob", mock.createReq.Data.GetRecipientName())
	assert.Equal(t, "13800000000", mock.createReq.Data.GetRecipientPhone())
	assert.Equal(t, "123 Main St", mock.createReq.Data.GetShippingAddress())

	// Create with another user's shipping_address_id is forbidden
	otherAddrSvc := &OrderService{
		orderServiceClient:           mock,
		shippingAddressServiceClient: &mockOrderAddrClient{addr: &addressV1.ShippingAddress{Id: trans.Ptr(int64(11)), UserId: trans.Ptr(int64(99))}},
	}
	_, err = otherAddrSvc.Create(ctx, &orderV1.CreateOrderRequest{
		ShippingAddressId: trans.Ptr(int64(11)),
		Data:              &orderV1.Order{},
	})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "does not belong")

	// Update must block generic status changes
	_, err = svc.Update(ctx, &orderV1.UpdateOrderRequest{
		Id:   10,
		Data: &orderV1.Order{Status: orderV1.Order_CANCELLED.Enum()},
	})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not allowed")

	// Update without status restricts update_mask to updated_by
	_, err = svc.Update(ctx, &orderV1.UpdateOrderRequest{
		Id:   10,
		Data: &orderV1.Order{TotalAmount: trans.Ptr(int64(0))},
	})
	require.NoError(t, err)
	assert.Equal(t, []string{"updated_by"}, mock.updateReq.GetUpdateMask().GetPaths())
	assert.Equal(t, int64(42), mock.updateReq.Data.GetUpdatedBy())

	// CancelOrder & ConfirmReceipt forward to core
	_, err = svc.CancelOrder(ctx, &orderV1.CancelOrderRequest{Id: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(10), mock.cancelReq.GetId())

	_, err = svc.ConfirmReceipt(ctx, &orderV1.ConfirmReceiptRequest{Id: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(10), mock.confirmReq.GetId())
}

func TestAppPaymentRefundService_WithMockClient(t *testing.T) {
	mock := &mockPaymentRefundClient{}
	svc := &PaymentRefundService{paymentRefundServiceClient: mock}
	ctx := newAuthedCtx(55, 1)

	_, err := svc.Create(ctx, &paymentV1.CreatePaymentRefundRequest{
		Data: &paymentV1.PaymentRefund{TransactionId: trans.Ptr(int64(99)), Amount: trans.Ptr(int64(500))},
	})
	require.NoError(t, err)
	assert.Equal(t, int64(55), mock.createReq.Data.GetCreatedBy())
}

func TestAppPaymentTransactionService_MockConfirmPaymentGuards(t *testing.T) {
	ctx := newAuthedCtx(12, 0)

	// Non-MOCK payment channel must be rejected (prevents free-purchase backdoor)
	mockNonMock := &mockPaymentTxClient{
		txToGet: &paymentV1.PaymentTransaction{
			Id:            trans.Ptr(int64(1)),
			PaymentMethod: paymentV1.PaymentMethod_WECHAT.Enum(),
			Amount:        trans.Ptr(int64(5000)),
		},
	}
	svc := &PaymentTransactionService{paymentTransactionServiceClient: mockNonMock}
	_, err := svc.MockConfirmPayment(ctx, &paymentV1.MockConfirmPaymentRequest{TransactionId: 1})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "only allowed for mock")

	// MOCK payment channel succeeds and forwards exact transaction amount
	mockOk := &mockPaymentTxClient{
		txToGet: &paymentV1.PaymentTransaction{
			Id:            trans.Ptr(int64(2)),
			PaymentMethod: paymentV1.PaymentMethod_MOCK.Enum(),
			Amount:        trans.Ptr(int64(5000)),
		},
	}
	svcOk := &PaymentTransactionService{paymentTransactionServiceClient: mockOk}
	resp, err := svcOk.MockConfirmPayment(ctx, &paymentV1.MockConfirmPaymentRequest{TransactionId: 2})
	require.NoError(t, err)
	assert.Equal(t, paymentV1.PaymentTransaction_SUCCEEDED, resp.GetStatus())
	assert.Equal(t, int64(5000), mockOk.confirmReq.GetPaidAmount())
	assert.Equal(t, "MOCK-12", mockOk.confirmReq.GetGatewayTradeNo())

	// BUG-35 regression: direct Create must be forbidden on storefront BFF
	_, err = svcOk.Create(ctx, &paymentV1.CreatePaymentTransactionRequest{
		Data: &paymentV1.PaymentTransaction{OrderId: trans.Ptr(int64(1)), Amount: trans.Ptr(int64(0))},
	})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not allowed")
}
