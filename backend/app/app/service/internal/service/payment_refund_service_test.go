package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"

	paymentV1 "go-wind-shop/api/gen/go/payment/service/v1"
)

type stubAppRefundClient struct {
	paymentV1.PaymentRefundServiceClient
	lastCreate *paymentV1.CreatePaymentRefundRequest
}

func (c *stubAppRefundClient) Create(_ context.Context, in *paymentV1.CreatePaymentRefundRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	c.lastCreate = in
	return &emptypb.Empty{}, nil
}

func TestAppPaymentRefundService_CreateForcesPendingStatus(t *testing.T) {
	client := &stubAppRefundClient{}
	svc := &PaymentRefundService{paymentRefundServiceClient: client}

	_, err := svc.Create(context.Background(), nil)
	assert.Error(t, err)
	_, err = svc.Create(context.Background(), &paymentV1.CreatePaymentRefundRequest{Data: &paymentV1.PaymentRefund{}})
	assert.Error(t, err)

	// Spoofed SUCCEEDED status must be forced back to PENDING
	_, err = svc.Create(withAppUser(context.Background(), 42, 1), &paymentV1.CreatePaymentRefundRequest{
		Data: &paymentV1.PaymentRefund{
			Status: paymentV1.PaymentRefund_SUCCEEDED.Enum(),
		},
	})
	assert.NoError(t, err)
	assert.Equal(t, paymentV1.PaymentRefund_PENDING, client.lastCreate.Data.GetStatus())
	assert.Equal(t, int64(42), client.lastCreate.Data.GetCreatedBy())
}
