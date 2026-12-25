package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	authenticationV1 "go-wind-shop/api/gen/go/authentication/service/v1"
	orderV1 "go-wind-shop/api/gen/go/order/service/v1"
	"go-wind-shop/pkg/middleware/auth"
)

type stubOrderClient struct {
	orderV1.OrderServiceClient
	lastUpdate *orderV1.UpdateOrderRequest
}

func (c *stubOrderClient) Update(_ context.Context, in *orderV1.UpdateOrderRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	c.lastUpdate = in
	return &emptypb.Empty{}, nil
}

func withOperator(ctx context.Context, userID int64) context.Context {
	return auth.NewContext(ctx, &authenticationV1.UserTokenPayload{
		UserId: userID,
	})
}

func TestAdminOrderService_Update_ExpectedStatusInjection(t *testing.T) {
	client := &stubOrderClient{}
	svc := &OrderService{orderServiceClient: client}

	// Missing Data
	_, err := svc.Update(context.Background(), &orderV1.UpdateOrderRequest{})
	assert.Error(t, err)

	// Missing auth context
	_, err = svc.Update(context.Background(), &orderV1.UpdateOrderRequest{
		Id:   10,
		Data: &orderV1.Order{Status: orderV1.Order_FULFILLED.Enum()},
	})
	assert.Error(t, err)

	// FULFILLED injects expected_status = [PAID]
	_, err = svc.Update(withOperator(context.Background(), 99), &orderV1.UpdateOrderRequest{
		Id:         10,
		Data:       &orderV1.Order{Status: orderV1.Order_FULFILLED.Enum()},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"status"}},
	})
	assert.NoError(t, err)
	assert.Equal(t, []orderV1.Order_Status{orderV1.Order_PAID}, client.lastUpdate.GetExpectedStatus())
	assert.Equal(t, int64(10), client.lastUpdate.Data.GetId())
	assert.Equal(t, int64(99), client.lastUpdate.Data.GetUpdatedBy())
	assert.Contains(t, client.lastUpdate.UpdateMask.Paths, "updated_by")

	// CLOSED injects expected_status = [PAID, FULFILLED]
	_, err = svc.Update(withOperator(context.Background(), 99), &orderV1.UpdateOrderRequest{
		Id:   11,
		Data: &orderV1.Order{Status: orderV1.Order_CLOSED.Enum()},
	})
	assert.NoError(t, err)
	assert.Equal(t, []orderV1.Order_Status{orderV1.Order_PAID, orderV1.Order_FULFILLED}, client.lastUpdate.GetExpectedStatus())
}
