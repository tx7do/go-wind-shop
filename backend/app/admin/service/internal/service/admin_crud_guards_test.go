package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"

	catalogV1 "go-wind-shop/api/gen/go/catalog/service/v1"
	couponV1 "go-wind-shop/api/gen/go/coupon/service/v1"
	invoiceV1 "go-wind-shop/api/gen/go/invoice/service/v1"
	paymentV1 "go-wind-shop/api/gen/go/payment/service/v1"
	"github.com/tx7do/go-utils/trans"
)

type mockAdminChannelClient struct {
	paymentV1.PaymentChannelConfigServiceClient
	createReq *paymentV1.CreatePaymentChannelConfigRequest
	updateReq *paymentV1.UpdatePaymentChannelConfigRequest
}

func (m *mockAdminChannelClient) Create(_ context.Context, in *paymentV1.CreatePaymentChannelConfigRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	m.createReq = in
	return &emptypb.Empty{}, nil
}

func (m *mockAdminChannelClient) Update(_ context.Context, in *paymentV1.UpdatePaymentChannelConfigRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	m.updateReq = in
	return &emptypb.Empty{}, nil
}

func TestAdminPaymentChannelConfigService_Guards(t *testing.T) {
	ctx := context.Background()
	mock := &mockAdminChannelClient{}
	svc := &PaymentChannelConfigService{channelConfigServiceClient: mock}

	_, err := svc.Create(ctx, nil)
	assert.Error(t, err)
	_, err = svc.Create(ctx, &paymentV1.CreatePaymentChannelConfigRequest{})
	assert.Error(t, err)
	_, err = svc.Create(ctx, &paymentV1.CreatePaymentChannelConfigRequest{
		Data: &paymentV1.PaymentChannelConfig{Name: trans.Ptr("Mock")},
	})
	require.NoError(t, err)
	assert.Equal(t, "Mock", mock.createReq.Data.GetName())

	_, err = svc.Update(ctx, nil)
	assert.Error(t, err)
	_, err = svc.Update(ctx, &paymentV1.UpdatePaymentChannelConfigRequest{
		Data: &paymentV1.PaymentChannelConfig{Name: trans.Ptr("Mock")},
	})
	assert.Error(t, err) // id == 0
	_, err = svc.Update(ctx, &paymentV1.UpdatePaymentChannelConfigRequest{
		Id:   1,
		Data: &paymentV1.PaymentChannelConfig{Name: trans.Ptr("Mock")},
	})
	require.NoError(t, err)
}

func TestAdminCatalogAndInvoice_NilGuards(t *testing.T) {
	ctx := context.Background()

	invSvc := &InvoiceService{}
	_, err := invSvc.Create(ctx, &invoiceV1.CreateInvoiceRequest{})
	assert.Error(t, err)
	_, err = invSvc.Update(ctx, &invoiceV1.UpdateInvoiceRequest{})
	assert.Error(t, err)

	gpSvc := &GrouponService{}
	_, err = gpSvc.Create(ctx, &catalogV1.CreateGrouponActivityRequest{})
	assert.Error(t, err)
	_, err = gpSvc.Update(ctx, &catalogV1.UpdateGrouponActivityRequest{})
	assert.Error(t, err)

	mtSvc := &MemberTierService{}
	_, err = mtSvc.Create(ctx, &catalogV1.CreateMemberTierRequest{})
	assert.Error(t, err)
	_, err = mtSvc.Update(ctx, &catalogV1.UpdateMemberTierRequest{})
	assert.Error(t, err)

	cpSvc := &CouponTemplateService{}
	_, err = cpSvc.Create(ctx, &couponV1.CreateCouponTemplateRequest{})
	assert.Error(t, err)
	_, err = cpSvc.Update(ctx, &couponV1.UpdateCouponTemplateRequest{})
	assert.Error(t, err)
}
