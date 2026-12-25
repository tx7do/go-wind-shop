package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	cartV1 "go-wind-shop/api/gen/go/cart/service/v1"
	catalogV1 "go-wind-shop/api/gen/go/catalog/service/v1"
	paymentV1 "go-wind-shop/api/gen/go/payment/service/v1"
)

type stubAdminRefundClient struct {
	paymentV1.PaymentRefundServiceClient
	lastCreate *paymentV1.CreatePaymentRefundRequest
	lastUpdate *paymentV1.UpdatePaymentRefundRequest
}

func (c *stubAdminRefundClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*paymentV1.ListPaymentRefundResponse, error) {
	return &paymentV1.ListPaymentRefundResponse{}, nil
}
func (c *stubAdminRefundClient) Count(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*paymentV1.CountPaymentRefundResponse, error) {
	return &paymentV1.CountPaymentRefundResponse{Count: 3}, nil
}
func (c *stubAdminRefundClient) Get(_ context.Context, _ *paymentV1.GetPaymentRefundRequest, _ ...grpc.CallOption) (*paymentV1.PaymentRefund, error) {
	return &paymentV1.PaymentRefund{}, nil
}
func (c *stubAdminRefundClient) Create(_ context.Context, in *paymentV1.CreatePaymentRefundRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	c.lastCreate = in
	return &emptypb.Empty{}, nil
}
func (c *stubAdminRefundClient) Update(_ context.Context, in *paymentV1.UpdatePaymentRefundRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	c.lastUpdate = in
	return &emptypb.Empty{}, nil
}
func (c *stubAdminRefundClient) Delete(_ context.Context, _ *paymentV1.DeletePaymentRefundRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type stubAdminSkuClient struct {
	catalogV1.SkuServiceClient
	lastCreate *catalogV1.CreateSkuRequest
	lastUpdate *catalogV1.UpdateSkuRequest
}

func (c *stubAdminSkuClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*catalogV1.ListSkuResponse, error) {
	return &catalogV1.ListSkuResponse{}, nil
}
func (c *stubAdminSkuClient) Get(_ context.Context, _ *catalogV1.GetSkuRequest, _ ...grpc.CallOption) (*catalogV1.Sku, error) {
	return &catalogV1.Sku{}, nil
}
func (c *stubAdminSkuClient) Create(_ context.Context, in *catalogV1.CreateSkuRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	c.lastCreate = in
	return &emptypb.Empty{}, nil
}
func (c *stubAdminSkuClient) Update(_ context.Context, in *catalogV1.UpdateSkuRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	c.lastUpdate = in
	return &emptypb.Empty{}, nil
}
func (c *stubAdminSkuClient) Delete(_ context.Context, _ *catalogV1.DeleteSkuRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type stubAdminCartClient struct {
	cartV1.CartServiceClient
	lastCreate *cartV1.CreateCartRequest
	lastUpdate *cartV1.UpdateCartRequest
}

func (c *stubAdminCartClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*cartV1.ListCartResponse, error) {
	return &cartV1.ListCartResponse{}, nil
}
func (c *stubAdminCartClient) Get(_ context.Context, _ *cartV1.GetCartRequest, _ ...grpc.CallOption) (*cartV1.Cart, error) {
	return &cartV1.Cart{}, nil
}
func (c *stubAdminCartClient) Create(_ context.Context, in *cartV1.CreateCartRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	c.lastCreate = in
	return &emptypb.Empty{}, nil
}
func (c *stubAdminCartClient) Update(_ context.Context, in *cartV1.UpdateCartRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	c.lastUpdate = in
	return &emptypb.Empty{}, nil
}
func (c *stubAdminCartClient) Delete(_ context.Context, _ *cartV1.DeleteCartRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

func TestAdminBFF_RefundSkuCartCoverage(t *testing.T) {
	ctx := withOperator(context.Background(), 12)

	// PaymentRefundService
	rfClient := &stubAdminRefundClient{}
	rfSvc := &PaymentRefundService{paymentRefundServiceClient: rfClient}
	_, err := rfSvc.List(ctx, &paginationV1.PagingRequest{})
	assert.NoError(t, err)
	cnt, err := rfSvc.Count(ctx, &paginationV1.PagingRequest{})
	assert.NoError(t, err)
	assert.Equal(t, int64(3), cnt.GetCount())
	_, err = rfSvc.Get(ctx, &paymentV1.GetPaymentRefundRequest{})
	assert.NoError(t, err)
	_, err = rfSvc.Create(context.Background(), &paymentV1.CreatePaymentRefundRequest{})
	assert.Error(t, err)
	_, err = rfSvc.Create(ctx, &paymentV1.CreatePaymentRefundRequest{Data: &paymentV1.PaymentRefund{}})
	assert.NoError(t, err)
	assert.Equal(t, int64(12), rfClient.lastCreate.Data.GetCreatedBy())
	_, err = rfSvc.Update(ctx, &paymentV1.UpdatePaymentRefundRequest{
		Id:         7,
		Data:       &paymentV1.PaymentRefund{},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"status"}},
	})
	assert.NoError(t, err)
	assert.Equal(t, int64(7), rfClient.lastUpdate.Data.GetId())
	assert.Equal(t, int64(12), rfClient.lastUpdate.Data.GetUpdatedBy())
	assert.Contains(t, rfClient.lastUpdate.UpdateMask.Paths, "updated_by")
	_, err = rfSvc.Delete(ctx, &paymentV1.DeletePaymentRefundRequest{})
	assert.NoError(t, err)

	// SkuService
	skuClient := &stubAdminSkuClient{}
	skuSvc := &SkuService{skuServiceClient: skuClient}
	_, err = skuSvc.List(ctx, &paginationV1.PagingRequest{})
	assert.NoError(t, err)
	_, err = skuSvc.Get(ctx, &catalogV1.GetSkuRequest{})
	assert.NoError(t, err)
	_, err = skuSvc.Create(ctx, &catalogV1.CreateSkuRequest{Data: &catalogV1.Sku{}})
	assert.NoError(t, err)
	assert.Equal(t, int64(12), skuClient.lastCreate.Data.GetCreatedBy())
	_, err = skuSvc.Update(ctx, &catalogV1.UpdateSkuRequest{
		Id:         5,
		Data:       &catalogV1.Sku{},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"sku_code"}},
	})
	assert.NoError(t, err)
	assert.Equal(t, int64(12), skuClient.lastUpdate.Data.GetUpdatedBy())
	_, err = skuSvc.Delete(ctx, &catalogV1.DeleteSkuRequest{})
	assert.NoError(t, err)

	// CartService
	cartClient := &stubAdminCartClient{}
	cartSvc := &CartService{cartServiceClient: cartClient}
	_, err = cartSvc.List(ctx, &paginationV1.PagingRequest{})
	assert.NoError(t, err)
	_, err = cartSvc.Get(ctx, &cartV1.GetCartRequest{})
	assert.NoError(t, err)
	_, err = cartSvc.Create(ctx, &cartV1.CreateCartRequest{Data: &cartV1.Cart{}})
	assert.NoError(t, err)
	assert.Equal(t, int64(12), cartClient.lastCreate.Data.GetCreatedBy())
	_, err = cartSvc.Update(ctx, &cartV1.UpdateCartRequest{
		Id:         3,
		Data:       &cartV1.Cart{},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"status"}},
	})
	assert.NoError(t, err)
	assert.Equal(t, int64(12), cartClient.lastUpdate.Data.GetUpdatedBy())
	_, err = cartSvc.Delete(ctx, &cartV1.DeleteCartRequest{})
	assert.NoError(t, err)
}
