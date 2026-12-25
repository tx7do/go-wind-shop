package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	shippingV1 "go-wind-shop/api/gen/go/shipping/service/v1"
)

func TestIsAllowedShipmentTransition(t *testing.T) {
	assert.True(t, isAllowedShipmentTransition(shippingV1.Shipment_PENDING, shippingV1.Shipment_SHIPPED))
	assert.True(t, isAllowedShipmentTransition(shippingV1.Shipment_SHIPPED, shippingV1.Shipment_DELIVERED))

	assert.False(t, isAllowedShipmentTransition(shippingV1.Shipment_PENDING, shippingV1.Shipment_DELIVERED))
	assert.False(t, isAllowedShipmentTransition(shippingV1.Shipment_SHIPPED, shippingV1.Shipment_PENDING))
	assert.False(t, isAllowedShipmentTransition(shippingV1.Shipment_DELIVERED, shippingV1.Shipment_SHIPPED))
	assert.False(t, isAllowedShipmentTransition(shippingV1.Shipment_STATUS_UNSPECIFIED, shippingV1.Shipment_SHIPPED))
}

func TestShipmentService_InputGuards(t *testing.T) {
	svc := &ShipmentService{}
	ctx := context.Background()

	_, err := svc.Update(ctx, nil)
	assert.Error(t, err)

	_, err = svc.Update(ctx, &shippingV1.UpdateShipmentRequest{})
	assert.Error(t, err)

	// Missing expected_status on status change
	_, err = svc.Update(ctx, &shippingV1.UpdateShipmentRequest{
		Id:   1,
		Data: &shippingV1.Shipment{Status: shippingV1.Shipment_SHIPPED.Enum()},
	})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "expected_status")

	// Illegal transition
	_, err = svc.Update(ctx, &shippingV1.UpdateShipmentRequest{
		Id:             1,
		Data:           &shippingV1.Shipment{Status: shippingV1.Shipment_DELIVERED.Enum()},
		ExpectedStatus: []shippingV1.Shipment_Status{shippingV1.Shipment_PENDING},
	})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "illegal shipment status transition")
}
