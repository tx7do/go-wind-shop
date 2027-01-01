package service

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	appV1 "go-wind-shop/api/gen/go/app/service/v1"
	cartV1 "go-wind-shop/api/gen/go/cart/service/v1"
	catalogV1 "go-wind-shop/api/gen/go/catalog/service/v1"
	commentV1 "go-wind-shop/api/gen/go/comment/service/v1"
	invoiceV1 "go-wind-shop/api/gen/go/invoice/service/v1"
	orderV1 "go-wind-shop/api/gen/go/order/service/v1"
	paymentV1 "go-wind-shop/api/gen/go/payment/service/v1"
)

// --- PaymentRefundService full forwarding & constructor ---

type fullStubRefundClient struct {
	paymentV1.PaymentRefundServiceClient
	listReq  *paginationV1.PagingRequest
	countReq *paginationV1.PagingRequest
	getReq   *paymentV1.GetPaymentRefundRequest
}

func (c *fullStubRefundClient) List(_ context.Context, req *paginationV1.PagingRequest, _ ...grpc.CallOption) (*paymentV1.ListPaymentRefundResponse, error) {
	c.listReq = req
	return &paymentV1.ListPaymentRefundResponse{}, nil
}

func (c *fullStubRefundClient) Count(_ context.Context, req *paginationV1.PagingRequest, _ ...grpc.CallOption) (*paymentV1.CountPaymentRefundResponse, error) {
	c.countReq = req
	return &paymentV1.CountPaymentRefundResponse{Count: 3}, nil
}

func (c *fullStubRefundClient) Get(_ context.Context, req *paymentV1.GetPaymentRefundRequest, _ ...grpc.CallOption) (*paymentV1.PaymentRefund, error) {
	c.getReq = req
	return &paymentV1.PaymentRefund{Id: trans.Ptr(req.GetId())}, nil
}

func TestPaymentRefundService_ConstructorAndForwarding(t *testing.T) {
	bctx := newTestAppCtx()
	cli := &fullStubRefundClient{}
	svc := NewPaymentRefundService(bctx, cli)
	require.NotNil(t, svc)
	ctx := newAuthedCtx(10, 1)

	lReq := &paginationV1.PagingRequest{}
	_, err := svc.List(ctx, lReq)
	require.NoError(t, err)
	assert.Same(t, lReq, cli.listReq)

	cReq := &paginationV1.PagingRequest{}
	cResp, err := svc.Count(ctx, cReq)
	require.NoError(t, err)
	assert.Equal(t, int64(3), cResp.GetCount())
	assert.Same(t, cReq, cli.countReq)

	gReq := &paymentV1.GetPaymentRefundRequest{QueryBy: &paymentV1.GetPaymentRefundRequest_Id{Id: 77}}
	gResp, err := svc.Get(ctx, gReq)
	require.NoError(t, err)
	assert.Equal(t, int64(77), gResp.GetId())
	assert.Same(t, gReq, cli.getReq)
}

// --- CartItemService full forwarding, constructor & Update/auth guards ---

type fullStubCartItemClient struct {
	cartV1.CartItemServiceClient
	listReq   *paginationV1.PagingRequest
	countReq  *paginationV1.PagingRequest
	getReq    *cartV1.GetCartItemRequest
	createReq *cartV1.CreateCartItemRequest
	batchReq  *cartV1.BatchCreateCartItemsRequest
	updateReq *cartV1.UpdateCartItemRequest
	deleteReq *cartV1.DeleteCartItemRequest
}

func (c *fullStubCartItemClient) List(_ context.Context, req *paginationV1.PagingRequest, _ ...grpc.CallOption) (*cartV1.ListCartItemResponse, error) {
	c.listReq = req
	return &cartV1.ListCartItemResponse{}, nil
}

func (c *fullStubCartItemClient) Count(_ context.Context, req *paginationV1.PagingRequest, _ ...grpc.CallOption) (*cartV1.CountCartItemResponse, error) {
	c.countReq = req
	return &cartV1.CountCartItemResponse{Count: 5}, nil
}

func (c *fullStubCartItemClient) Get(_ context.Context, req *cartV1.GetCartItemRequest, _ ...grpc.CallOption) (*cartV1.CartItem, error) {
	c.getReq = req
	return &cartV1.CartItem{Id: trans.Ptr(req.GetId())}, nil
}

func (c *fullStubCartItemClient) Create(_ context.Context, req *cartV1.CreateCartItemRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	c.createReq = req
	return &emptypb.Empty{}, nil
}

func (c *fullStubCartItemClient) BatchCreate(_ context.Context, req *cartV1.BatchCreateCartItemsRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	c.batchReq = req
	return &emptypb.Empty{}, nil
}

func (c *fullStubCartItemClient) Update(_ context.Context, req *cartV1.UpdateCartItemRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	c.updateReq = req
	return &emptypb.Empty{}, nil
}

func (c *fullStubCartItemClient) Delete(_ context.Context, req *cartV1.DeleteCartItemRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	c.deleteReq = req
	return &emptypb.Empty{}, nil
}

func TestCartItemService_FullCoverage(t *testing.T) {
	bctx := newTestAppCtx()
	cli := &fullStubCartItemClient{}
	svc := NewCartItemService(bctx, cli)
	require.NotNil(t, svc)
	ctx := newAuthedCtx(42, 7)
	unauth := context.Background()

	// Forwarding methods
	lReq := &paginationV1.PagingRequest{}
	_, err := svc.List(ctx, lReq)
	require.NoError(t, err)
	assert.Same(t, lReq, cli.listReq)

	cResp, err := svc.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Equal(t, int64(5), cResp.GetCount())

	gResp, err := svc.Get(ctx, &cartV1.GetCartItemRequest{QueryBy: &cartV1.GetCartItemRequest_Id{Id: 9}})
	require.NoError(t, err)
	assert.Equal(t, int64(9), gResp.GetId())

	dReq := &cartV1.DeleteCartItemRequest{QueryBy: &cartV1.DeleteCartItemRequest_Id{Id: 9}}
	_, err = svc.Delete(ctx, dReq)
	require.NoError(t, err)
	assert.Same(t, dReq, cli.deleteReq)

	// Create nil & unauth guards
	_, err = svc.Create(ctx, nil)
	assert.Error(t, err)
	_, err = svc.Create(ctx, &cartV1.CreateCartItemRequest{})
	assert.Error(t, err)
	_, err = svc.Create(unauth, &cartV1.CreateCartItemRequest{Data: &cartV1.CartItem{}})
	assert.Error(t, err)

	// BatchCreate nil & unauth guards
	_, err = svc.BatchCreate(ctx, nil)
	assert.Error(t, err)
	_, err = svc.BatchCreate(unauth, &cartV1.BatchCreateCartItemsRequest{})
	assert.Error(t, err)

	// Update guards
	_, err = svc.Update(ctx, nil)
	assert.Error(t, err)
	_, err = svc.Update(ctx, &cartV1.UpdateCartItemRequest{})
	assert.Error(t, err)
	_, err = svc.Update(unauth, &cartV1.UpdateCartItemRequest{Data: &cartV1.CartItem{}})
	assert.Error(t, err)

	// Update with UpdateMask
	_, err = svc.Update(ctx, &cartV1.UpdateCartItemRequest{
		Id:         12,
		Data:       &cartV1.CartItem{},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"quantity"}},
	})
	require.NoError(t, err)
	assert.Equal(t, int64(12), cli.updateReq.Data.GetId())
	assert.Equal(t, int64(42), cli.updateReq.Data.GetUpdatedBy())
	assert.Equal(t, []string{"quantity", "updated_by"}, cli.updateReq.UpdateMask.GetPaths())

	// Update without UpdateMask
	_, err = svc.Update(ctx, &cartV1.UpdateCartItemRequest{
		Id:   13,
		Data: &cartV1.CartItem{},
	})
	require.NoError(t, err)
	assert.Equal(t, int64(13), cli.updateReq.Data.GetId())
	assert.Equal(t, int64(42), cli.updateReq.Data.GetUpdatedBy())
	assert.Nil(t, cli.updateReq.UpdateMask)
}

// --- CartService full forwarding, constructor & Update/auth guards ---

type fullStubCartClient struct {
	cartV1.CartServiceClient
	listReq   *paginationV1.PagingRequest
	countReq  *paginationV1.PagingRequest
	getReq    *cartV1.GetCartRequest
	createReq *cartV1.CreateCartRequest
	batchReq  *cartV1.BatchCreateCartsRequest
	updateReq *cartV1.UpdateCartRequest
	deleteReq *cartV1.DeleteCartRequest
}

func (c *fullStubCartClient) List(_ context.Context, req *paginationV1.PagingRequest, _ ...grpc.CallOption) (*cartV1.ListCartResponse, error) {
	c.listReq = req
	return &cartV1.ListCartResponse{}, nil
}

func (c *fullStubCartClient) Count(_ context.Context, req *paginationV1.PagingRequest, _ ...grpc.CallOption) (*cartV1.CountCartResponse, error) {
	c.countReq = req
	return &cartV1.CountCartResponse{Count: 2}, nil
}

func (c *fullStubCartClient) Get(_ context.Context, req *cartV1.GetCartRequest, _ ...grpc.CallOption) (*cartV1.Cart, error) {
	c.getReq = req
	return &cartV1.Cart{Id: trans.Ptr(req.GetId())}, nil
}

func (c *fullStubCartClient) Create(_ context.Context, req *cartV1.CreateCartRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	c.createReq = req
	return &emptypb.Empty{}, nil
}

func (c *fullStubCartClient) BatchCreate(_ context.Context, req *cartV1.BatchCreateCartsRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	c.batchReq = req
	return &emptypb.Empty{}, nil
}

func (c *fullStubCartClient) Update(_ context.Context, req *cartV1.UpdateCartRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	c.updateReq = req
	return &emptypb.Empty{}, nil
}

func (c *fullStubCartClient) Delete(_ context.Context, req *cartV1.DeleteCartRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	c.deleteReq = req
	return &emptypb.Empty{}, nil
}

func TestCartService_FullCoverage(t *testing.T) {
	bctx := newTestAppCtx()
	cli := &fullStubCartClient{}
	svc := NewCartService(bctx, cli)
	require.NotNil(t, svc)
	ctx := newAuthedCtx(42, 7)
	unauth := context.Background()

	// Forwarding methods
	lReq := &paginationV1.PagingRequest{}
	_, err := svc.List(ctx, lReq)
	require.NoError(t, err)
	assert.Same(t, lReq, cli.listReq)

	cResp, err := svc.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Equal(t, int64(2), cResp.GetCount())

	gResp, err := svc.Get(ctx, &cartV1.GetCartRequest{QueryBy: &cartV1.GetCartRequest_Id{Id: 4}})
	require.NoError(t, err)
	assert.Equal(t, int64(4), gResp.GetId())

	dReq := &cartV1.DeleteCartRequest{QueryBy: &cartV1.DeleteCartRequest_Id{Id: 4}}
	_, err = svc.Delete(ctx, dReq)
	require.NoError(t, err)
	assert.Same(t, dReq, cli.deleteReq)

	// Unauth guards
	_, err = svc.Create(unauth, &cartV1.CreateCartRequest{Data: &cartV1.Cart{}})
	assert.Error(t, err)
	_, err = svc.BatchCreate(unauth, &cartV1.BatchCreateCartsRequest{})
	assert.Error(t, err)
	_, err = svc.Update(unauth, &cartV1.UpdateCartRequest{Data: &cartV1.Cart{}})
	assert.Error(t, err)

	// Update with UpdateMask
	_, err = svc.Update(ctx, &cartV1.UpdateCartRequest{
		Id:         20,
		Data:       &cartV1.Cart{},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"status"}},
	})
	require.NoError(t, err)
	assert.Equal(t, int64(20), cli.updateReq.Data.GetId())
	assert.Equal(t, int64(42), cli.updateReq.Data.GetUpdatedBy())
	assert.Equal(t, []string{"status", "updated_by"}, cli.updateReq.UpdateMask.GetPaths())

	// Update without UpdateMask
	_, err = svc.Update(ctx, &cartV1.UpdateCartRequest{
		Id:   21,
		Data: &cartV1.Cart{},
	})
	require.NoError(t, err)
	assert.Equal(t, int64(21), cli.updateReq.Data.GetId())
	assert.Equal(t, int64(42), cli.updateReq.Data.GetUpdatedBy())
	assert.Nil(t, cli.updateReq.UpdateMask)
}

// --- InvoiceService constructor & Get ---

type fullStubInvoiceClient struct {
	invoiceV1.InvoiceServiceClient
	getReq *invoiceV1.GetInvoiceRequest
}

func (c *fullStubInvoiceClient) Get(_ context.Context, req *invoiceV1.GetInvoiceRequest, _ ...grpc.CallOption) (*invoiceV1.Invoice, error) {
	c.getReq = req
	return &invoiceV1.Invoice{Id: trans.Ptr(req.GetId())}, nil
}

func TestInvoiceService_ConstructorAndGet(t *testing.T) {
	bctx := newTestAppCtx()
	cli := &fullStubInvoiceClient{}
	svc := NewInvoiceService(bctx, cli)
	require.NotNil(t, svc)

	gReq := &invoiceV1.GetInvoiceRequest{QueryBy: &invoiceV1.GetInvoiceRequest_Id{Id: 33}}
	resp, err := svc.Get(newAuthedCtx(10, 1), gReq)
	require.NoError(t, err)
	assert.Equal(t, int64(33), resp.GetId())
	assert.Same(t, gReq, cli.getReq)
}

// --- MemberTierService constructor & ListTiers ---

type fullStubMemberTierClient struct {
	catalogV1.MemberTierServiceClient
	listReq *catalogV1.ListActiveMemberTiersRequest
}

func (c *fullStubMemberTierClient) ListActiveMemberTiers(_ context.Context, req *catalogV1.ListActiveMemberTiersRequest, _ ...grpc.CallOption) (*catalogV1.ListMemberTierResponse, error) {
	c.listReq = req
	return &catalogV1.ListMemberTierResponse{}, nil
}

func TestMemberTierService_ConstructorAndListTiers(t *testing.T) {
	bctx := newTestAppCtx()
	cli := &fullStubMemberTierClient{}
	svc := NewMemberTierService(bctx, cli)
	require.NotNil(t, svc)

	req := &catalogV1.ListActiveMemberTiersRequest{}
	resp, err := svc.ListTiers(context.Background(), req)
	require.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Same(t, req, cli.listReq)
}

// --- CommentService constructor, Delete, rating, summary & error branches ---

type fullStubCommentClient struct {
	commentV1.CommentServiceClient
	listErr    error
	getResp    *commentV1.Comment
	getErr     error
	deleteReq  *commentV1.DeleteCommentRequest
	ratingReq  *commentV1.GetProductRatingRequest
	summaryReq *commentV1.GetProductReviewSummaryRequest
	summaryErr error
}

func (c *fullStubCommentClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*commentV1.ListCommentResponse, error) {
	return nil, c.listErr
}

func (c *fullStubCommentClient) Get(_ context.Context, _ *commentV1.GetCommentRequest, _ ...grpc.CallOption) (*commentV1.Comment, error) {
	return c.getResp, c.getErr
}

func (c *fullStubCommentClient) Delete(_ context.Context, req *commentV1.DeleteCommentRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	c.deleteReq = req
	return &emptypb.Empty{}, nil
}

func (c *fullStubCommentClient) GetProductRating(_ context.Context, req *commentV1.GetProductRatingRequest, _ ...grpc.CallOption) (*commentV1.ProductRatingSummary, error) {
	c.ratingReq = req
	return &commentV1.ProductRatingSummary{Average: 4.5, Count: 10}, nil
}

func (c *fullStubCommentClient) GetProductReviewSummary(_ context.Context, req *commentV1.GetProductReviewSummaryRequest, _ ...grpc.CallOption) (*commentV1.ProductReviewSummary, error) {
	c.summaryReq = req
	if c.summaryErr != nil {
		return nil, c.summaryErr
	}
	return &commentV1.ProductReviewSummary{
		Summary:      "great product",
		CommentCount: 12,
		Available:    true,
	}, nil
}

func TestCommentService_RemainingCoverage(t *testing.T) {
	bctx := newTestAppCtx()
	cli := &fullStubCommentClient{}
	svc := NewCommentService(bctx, cli)
	require.NotNil(t, svc)
	ownerCtx := newAuthedCtx(50, 0)
	otherCtx := newAuthedCtx(99, 0)
	unauth := context.Background()

	// List error propagation
	cli.listErr = errors.New("rpc fail")
	_, err := svc.List(ownerCtx, &paginationV1.PagingRequest{})
	assert.Error(t, err)
	cli.listErr = nil

	// Get error propagation & APPROVED success
	cli.getErr = errors.New("get fail")
	_, err = svc.Get(ownerCtx, &commentV1.GetCommentRequest{})
	assert.Error(t, err)
	cli.getErr = nil
	cli.getResp = &commentV1.Comment{
		Id:        trans.Ptr(int64(1)),
		CreatedBy: trans.Ptr(int64(50)),
		Status:    commentV1.Comment_STATUS_APPROVED.Enum(),
	}
	got, err := svc.Get(ownerCtx, &commentV1.GetCommentRequest{})
	require.NoError(t, err)
	assert.Equal(t, int64(1), got.GetId())

	// Create & Update unauth guards
	_, err = svc.Create(unauth, &commentV1.CreateCommentRequest{Data: &commentV1.Comment{}})
	assert.Error(t, err)
	_, err = svc.Update(unauth, &commentV1.UpdateCommentRequest{Data: &commentV1.Comment{}})
	assert.Error(t, err)

	// Delete unauth, owner check error, non-owner forbidden, owner success
	_, err = svc.Delete(unauth, &commentV1.DeleteCommentRequest{})
	assert.Error(t, err)

	cli.getErr = errors.New("lookup fail")
	_, err = svc.Delete(ownerCtx, &commentV1.DeleteCommentRequest{QueryBy: &commentV1.DeleteCommentRequest_Id{Id: 1}})
	assert.Error(t, err)
	cli.getErr = nil

	_, err = svc.Delete(otherCtx, &commentV1.DeleteCommentRequest{QueryBy: &commentV1.DeleteCommentRequest_Id{Id: 1}})
	assert.Error(t, err)

	dReq := &commentV1.DeleteCommentRequest{QueryBy: &commentV1.DeleteCommentRequest_Id{Id: 1}}
	_, err = svc.Delete(ownerCtx, dReq)
	require.NoError(t, err)
	assert.Same(t, dReq, cli.deleteReq)

	// GetProductRating
	rReq := &commentV1.GetProductRatingRequest{ProductId: 88}
	rResp, err := svc.GetProductRating(context.Background(), rReq)
	require.NoError(t, err)
	assert.Equal(t, float64(4.5), rResp.GetAverage())
	assert.Equal(t, int64(10), rResp.GetCount())
	assert.Same(t, rReq, cli.ratingReq)

	// GetProductReviewSummary success & error
	sResp, err := svc.GetProductReviewSummary(context.Background(), &appV1.GetProductReviewSummaryRequest{ProductId: 99})
	require.NoError(t, err)
	assert.Equal(t, int64(99), cli.summaryReq.GetProductId())
	assert.Equal(t, "great product", sResp.GetSummary())
	assert.Equal(t, uint32(12), sResp.GetCommentCount())
	assert.True(t, sResp.GetAvailable())

	cli.summaryErr = errors.New("llm down")
	_, err = svc.GetProductReviewSummary(context.Background(), &appV1.GetProductReviewSummaryRequest{ProductId: 99})
	assert.Error(t, err)
}

// --- OrderService constructor, List/Count/Get & nil shipping address client ---

type fullStubOrderClient struct {
	orderV1.OrderServiceClient
	listReq  *paginationV1.PagingRequest
	countReq *paginationV1.PagingRequest
	getReq   *orderV1.GetOrderRequest
}

func (c *fullStubOrderClient) List(_ context.Context, req *paginationV1.PagingRequest, _ ...grpc.CallOption) (*orderV1.ListOrderResponse, error) {
	c.listReq = req
	return &orderV1.ListOrderResponse{}, nil
}

func (c *fullStubOrderClient) Count(_ context.Context, req *paginationV1.PagingRequest, _ ...grpc.CallOption) (*orderV1.CountOrderResponse, error) {
	c.countReq = req
	return &orderV1.CountOrderResponse{Count: 6}, nil
}

func (c *fullStubOrderClient) Get(_ context.Context, req *orderV1.GetOrderRequest, _ ...grpc.CallOption) (*orderV1.Order, error) {
	c.getReq = req
	return &orderV1.Order{Id: trans.Ptr(req.GetId())}, nil
}

func TestOrderService_ConstructorForwardingAndNilAddrClient(t *testing.T) {
	bctx := newTestAppCtx()
	cli := &fullStubOrderClient{}
	svc := NewOrderService(bctx, cli, nil)
	require.NotNil(t, svc)
	ctx := newAuthedCtx(42, 7)

	lReq := &paginationV1.PagingRequest{}
	_, err := svc.List(ctx, lReq)
	require.NoError(t, err)
	assert.Same(t, lReq, cli.listReq)

	cResp, err := svc.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Equal(t, int64(6), cResp.GetCount())

	gReq := &orderV1.GetOrderRequest{QueryBy: &orderV1.GetOrderRequest_Id{Id: 101}}
	gResp, err := svc.Get(ctx, gReq)
	require.NoError(t, err)
	assert.Equal(t, int64(101), gResp.GetId())
	assert.Same(t, gReq, cli.getReq)

	// shipping_address_id set when shippingAddressServiceClient is nil
	_, err = svc.Create(ctx, &orderV1.CreateOrderRequest{
		ShippingAddressId: trans.Ptr(int64(10)),
		Data:              &orderV1.Order{},
	})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unavailable")
}
