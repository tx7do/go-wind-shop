package service

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"

	couponV1 "go-wind-shop/api/gen/go/coupon/service/v1"
	invoiceV1 "go-wind-shop/api/gen/go/invoice/service/v1"
)

type stubAppUserCouponClient struct {
	couponV1.UserCouponServiceClient
	lastList *paginationV1.PagingRequest
}

func (c *stubAppUserCouponClient) List(_ context.Context, in *paginationV1.PagingRequest, _ ...grpc.CallOption) (*couponV1.ListUserCouponResponse, error) {
	c.lastList = in
	return &couponV1.ListUserCouponResponse{}, nil
}

func (c *stubAppUserCouponClient) Claim(_ context.Context, _ *couponV1.ClaimCouponRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type stubAppInvoiceClient struct {
	invoiceV1.InvoiceServiceClient
	lastList *paginationV1.PagingRequest
}

func (c *stubAppInvoiceClient) List(_ context.Context, in *paginationV1.PagingRequest, _ ...grpc.CallOption) (*invoiceV1.ListInvoiceResponse, error) {
	c.lastList = in
	return &invoiceV1.ListInvoiceResponse{}, nil
}

func TestAppUserCouponService_IsolationAndGuards(t *testing.T) {
	client := &stubAppUserCouponClient{}
	svc := &UserCouponService{userCouponServiceClient: client}

	// Unauthenticated rejected
	_, err := svc.List(context.Background(), nil)
	assert.Error(t, err)

	ctx := withAppUser(context.Background(), 42, 1)

	// Invalid query JSON fails closed
	_, err = svc.List(ctx, &paginationV1.PagingRequest{
		FilteringType: &paginationV1.PagingRequest_Query{Query: "{bad-json"},
	})
	assert.Error(t, err)

	// Spoofed userId overwritten with JWT operator
	_, err = svc.List(ctx, &paginationV1.PagingRequest{
		FilteringType: &paginationV1.PagingRequest_Query{Query: `{"userId":999,"status":"UNUSED"}`},
	})
	assert.NoError(t, err)
	var m map[string]any
	assert.NoError(t, json.Unmarshal([]byte(client.lastList.GetQuery()), &m))
	assert.Equal(t, float64(42), m["userId"])
	assert.Equal(t, "UNUSED", m["status"])

	// Nil claim rejected
	_, err = svc.Claim(ctx, nil)
	assert.Error(t, err)
}

func TestAppInvoiceService_Isolation(t *testing.T) {
	client := &stubAppInvoiceClient{}
	svc := &InvoiceService{invoiceServiceClient: client}

	// Unauthenticated rejected
	_, err := svc.List(context.Background(), nil)
	assert.Error(t, err)

	ctx := withAppUser(context.Background(), 77, 1)

	// Invalid query JSON fails closed
	_, err = svc.List(ctx, &paginationV1.PagingRequest{
		FilteringType: &paginationV1.PagingRequest_Query{Query: "{bad-json"},
	})
	assert.Error(t, err)

	// Nil request still injects userId
	_, err = svc.List(ctx, nil)
	assert.NoError(t, err)
	var m map[string]any
	assert.NoError(t, json.Unmarshal([]byte(client.lastList.GetQuery()), &m))
	assert.Equal(t, float64(77), m["userId"])
}
