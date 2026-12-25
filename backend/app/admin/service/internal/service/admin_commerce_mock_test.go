package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"

	authenticationV1 "go-wind-shop/api/gen/go/authentication/service/v1"
	orderV1 "go-wind-shop/api/gen/go/order/service/v1"
	paymentV1 "go-wind-shop/api/gen/go/payment/service/v1"
	shippingV1 "go-wind-shop/api/gen/go/shipping/service/v1"
	"go-wind-shop/pkg/middleware/auth"
)

type mockAdminPaymentTxClient struct {
	paymentV1.PaymentTransactionServiceClient
	createReq *paymentV1.CreatePaymentTransactionRequest
	updateReq *paymentV1.UpdatePaymentTransactionRequest
}

func (m *mockAdminPaymentTxClient) Create(_ context.Context, in *paymentV1.CreatePaymentTransactionRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	m.createReq = in
	return &emptypb.Empty{}, nil
}

func (m *mockAdminPaymentTxClient) Update(_ context.Context, in *paymentV1.UpdatePaymentTransactionRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	m.updateReq = in
	return &emptypb.Empty{}, nil
}

type mockAdminPaymentRefundClient struct {
	paymentV1.PaymentRefundServiceClient
	createReq *paymentV1.CreatePaymentRefundRequest
	updateReq *paymentV1.UpdatePaymentRefundRequest
}

func (m *mockAdminPaymentRefundClient) Create(_ context.Context, in *paymentV1.CreatePaymentRefundRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	m.createReq = in
	return &emptypb.Empty{}, nil
}

func (m *mockAdminPaymentRefundClient) Update(_ context.Context, in *paymentV1.UpdatePaymentRefundRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	m.updateReq = in
	return &emptypb.Empty{}, nil
}

type mockAdminShipmentClient struct {
	shippingV1.ShipmentServiceClient
	createReq *shippingV1.CreateShipmentRequest
	updateReq *shippingV1.UpdateShipmentRequest
}

func (m *mockAdminShipmentClient) Create(_ context.Context, in *shippingV1.CreateShipmentRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	m.createReq = in
	return &emptypb.Empty{}, nil
}

func (m *mockAdminShipmentClient) Update(_ context.Context, in *shippingV1.UpdateShipmentRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	m.updateReq = in
	return &emptypb.Empty{}, nil
}

func newAdminAuthedCtx(userId, tenantId int64) context.Context {
	return auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{
		UserId:   userId,
		TenantId: trans.Ptr(tenantId),
	})
}

func TestAdminPaymentServices_GuardsAndForwarding(t *testing.T) {
	ctx := context.Background()
	authCtx := newAdminAuthedCtx(100, 0)

	txMock := &mockAdminPaymentTxClient{}
	txSvc := &PaymentTransactionService{paymentTransactionServiceClient: txMock}
	_, err := txSvc.Create(ctx, &paymentV1.CreatePaymentTransactionRequest{})
	assert.Error(t, err)
	_, err = txSvc.Create(ctx, &paymentV1.CreatePaymentTransactionRequest{Data: &paymentV1.PaymentTransaction{}})
	assert.Error(t, err) // missing auth
	_, err = txSvc.Create(authCtx, &paymentV1.CreatePaymentTransactionRequest{Data: &paymentV1.PaymentTransaction{Amount: trans.Ptr(int64(100))}})
	require.NoError(t, err)
	assert.Equal(t, int64(100), txMock.createReq.Data.GetCreatedBy())

	_, err = txSvc.Update(ctx, &paymentV1.UpdatePaymentTransactionRequest{})
	assert.Error(t, err)
	_, err = txSvc.Update(authCtx, &paymentV1.UpdatePaymentTransactionRequest{Id: 5, Data: &paymentV1.PaymentTransaction{}})
	require.NoError(t, err)
	assert.Equal(t, int64(100), txMock.updateReq.Data.GetUpdatedBy())

	rfMock := &mockAdminPaymentRefundClient{}
	rfSvc := &PaymentRefundService{paymentRefundServiceClient: rfMock}
	_, err = rfSvc.Create(ctx, &paymentV1.CreatePaymentRefundRequest{})
	assert.Error(t, err)
	_, err = rfSvc.Create(ctx, &paymentV1.CreatePaymentRefundRequest{Data: &paymentV1.PaymentRefund{}})
	assert.Error(t, err)
	_, err = rfSvc.Create(authCtx, &paymentV1.CreatePaymentRefundRequest{Data: &paymentV1.PaymentRefund{Amount: trans.Ptr(int64(50))}})
	require.NoError(t, err)
	assert.Equal(t, int64(100), rfMock.createReq.Data.GetCreatedBy())

	_, err = rfSvc.Update(ctx, &paymentV1.UpdatePaymentRefundRequest{})
	assert.Error(t, err)
	_, err = rfSvc.Update(authCtx, &paymentV1.UpdatePaymentRefundRequest{Id: 7, Data: &paymentV1.PaymentRefund{Status: paymentV1.PaymentRefund_SUCCEEDED.Enum()}})
	require.NoError(t, err)
	assert.Equal(t, int64(100), rfMock.updateReq.Data.GetUpdatedBy())
}

func TestAdminShipmentService_GuardsAndForwarding(t *testing.T) {
	ctx := context.Background()
	authCtx := newAdminAuthedCtx(101, 0)
	mock := &mockAdminShipmentClient{}
	svc := &ShipmentService{shipmentServiceClient: mock}

	_, err := svc.Create(ctx, &shippingV1.CreateShipmentRequest{})
	assert.Error(t, err)
	_, err = svc.Create(authCtx, &shippingV1.CreateShipmentRequest{Data: &shippingV1.Shipment{OrderId: trans.Ptr(int64(9))}})
	require.NoError(t, err)
	assert.Equal(t, int64(101), mock.createReq.Data.GetCreatedBy())

	_, err = svc.Update(ctx, &shippingV1.UpdateShipmentRequest{})
	assert.Error(t, err)
	_, err = svc.Update(authCtx, &shippingV1.UpdateShipmentRequest{
		Id:   3,
		Data: &shippingV1.Shipment{Status: shippingV1.Shipment_SHIPPED.Enum()},
	})
	require.NoError(t, err)
	assert.Equal(t, int64(101), mock.updateReq.Data.GetUpdatedBy())

	// Keep orderV1 referenced for quick sanity check
	_ = orderV1.Order_PENDING_PAYMENT
}
