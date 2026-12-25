package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	shippingV1 "go-wind-shop/api/gen/go/shipping/service/v1"
)

type stubAdminShipmentClient struct {
	shippingV1.ShipmentServiceClient
	lastCreate *shippingV1.CreateShipmentRequest
	lastUpdate *shippingV1.UpdateShipmentRequest
}

func (c *stubAdminShipmentClient) Create(_ context.Context, in *shippingV1.CreateShipmentRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	c.lastCreate = in
	return &emptypb.Empty{}, nil
}

func (c *stubAdminShipmentClient) Update(_ context.Context, in *shippingV1.UpdateShipmentRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	c.lastUpdate = in
	return &emptypb.Empty{}, nil
}

func TestAdminShipmentService_CreateAndUpdateExpectedStatus(t *testing.T) {
	client := &stubAdminShipmentClient{}
	svc := &ShipmentService{shipmentServiceClient: client}

	_, err := svc.Create(context.Background(), nil)
	assert.Error(t, err)
	_, err = svc.Update(context.Background(), nil)
	assert.Error(t, err)

	ctx := withOperator(context.Background(), 88)

	// Create forces initial status PENDING and clears UpdatedBy
	_, err = svc.Create(ctx, &shippingV1.CreateShipmentRequest{
		Data: &shippingV1.Shipment{
			Status: shippingV1.Shipment_DELIVERED.Enum(),
		},
	})
	assert.NoError(t, err)
	assert.Equal(t, shippingV1.Shipment_PENDING, client.lastCreate.Data.GetStatus())
	assert.Equal(t, int64(88), client.lastCreate.Data.GetCreatedBy())
	assert.Nil(t, client.lastCreate.Data.UpdatedBy)

	// SHIPPED injects expected_status = [PENDING]
	_, err = svc.Update(ctx, &shippingV1.UpdateShipmentRequest{
		Id:         5,
		Data:       &shippingV1.Shipment{Status: shippingV1.Shipment_SHIPPED.Enum()},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"status"}},
	})
	assert.NoError(t, err)
	assert.Equal(t, []shippingV1.Shipment_Status{shippingV1.Shipment_PENDING}, client.lastUpdate.GetExpectedStatus())
	assert.Equal(t, int64(5), client.lastUpdate.Data.GetId())
	assert.Equal(t, int64(88), client.lastUpdate.Data.GetUpdatedBy())
	assert.Contains(t, client.lastUpdate.UpdateMask.Paths, "updated_by")

	// DELIVERED injects expected_status = [SHIPPED]
	_, err = svc.Update(ctx, &shippingV1.UpdateShipmentRequest{
		Id:   6,
		Data: &shippingV1.Shipment{Status: shippingV1.Shipment_DELIVERED.Enum()},
	})
	assert.NoError(t, err)
	assert.Equal(t, []shippingV1.Shipment_Status{shippingV1.Shipment_SHIPPED}, client.lastUpdate.GetExpectedStatus())
}
