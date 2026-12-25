package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	cartV1 "go-wind-shop/api/gen/go/cart/service/v1"
	commentV1 "go-wind-shop/api/gen/go/comment/service/v1"
)

type mockAppCommentClient struct {
	commentV1.CommentServiceClient
	listResp  *commentV1.ListCommentResponse
	getResp   *commentV1.Comment
	createReq *commentV1.CreateCommentRequest
	updateReq *commentV1.UpdateCommentRequest
}

func (m *mockAppCommentClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*commentV1.ListCommentResponse, error) {
	return m.listResp, nil
}

func (m *mockAppCommentClient) Get(_ context.Context, _ *commentV1.GetCommentRequest, _ ...grpc.CallOption) (*commentV1.Comment, error) {
	return m.getResp, nil
}

func (m *mockAppCommentClient) Create(_ context.Context, in *commentV1.CreateCommentRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	m.createReq = in
	return &emptypb.Empty{}, nil
}

func (m *mockAppCommentClient) Update(_ context.Context, in *commentV1.UpdateCommentRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	m.updateReq = in
	return &emptypb.Empty{}, nil
}

// Regression test for BUG-47: buyers cannot self-approve comments on Create or Update.
func TestAppCommentService_ModerationAndIDORGuards(t *testing.T) {
	mock := &mockAppCommentClient{
		listResp: &commentV1.ListCommentResponse{
			Items: []*commentV1.Comment{
				{Id: trans.Ptr(int64(1)), Status: commentV1.Comment_STATUS_APPROVED.Enum()},
				{Id: trans.Ptr(int64(2)), Status: commentV1.Comment_STATUS_PENDING.Enum()},
				{Id: trans.Ptr(int64(3)), Status: commentV1.Comment_STATUS_REJECTED.Enum()},
			},
			Total: 3,
		},
		getResp: &commentV1.Comment{
			Id:        trans.Ptr(int64(1)),
			CreatedBy: trans.Ptr(int64(50)),
			Status:    commentV1.Comment_STATUS_PENDING.Enum(),
		},
	}
	svc := &CommentService{commentClient: mock}
	ownerCtx := newAuthedCtx(50, 0)
	otherCtx := newAuthedCtx(99, 0)

	// List keeps only APPROVED
	lResp, err := svc.List(context.Background(), &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Len(t, lResp.GetItems(), 1)
	assert.Equal(t, int64(1), lResp.GetTotal())

	// Get hides non-APPROVED
	_, err = svc.Get(context.Background(), &commentV1.GetCommentRequest{})
	assert.Error(t, err)

	// Nil guards
	_, err = svc.Create(ownerCtx, nil)
	assert.Error(t, err)
	_, err = svc.Update(ownerCtx, nil)
	assert.Error(t, err)

	// Invalid rating rejected
	_, err = svc.Create(ownerCtx, &commentV1.CreateCommentRequest{
		Data: &commentV1.Comment{Rating: trans.Ptr(uint32(6))},
	})
	assert.Error(t, err)

	// Create forces STATUS_PENDING even if caller sends STATUS_APPROVED
	_, err = svc.Create(ownerCtx, &commentV1.CreateCommentRequest{
		Data: &commentV1.Comment{
			Rating: trans.Ptr(uint32(5)),
			Status: commentV1.Comment_STATUS_APPROVED.Enum(),
		},
	})
	require.NoError(t, err)
	assert.Equal(t, commentV1.Comment_STATUS_PENDING, mock.createReq.Data.GetStatus())
	assert.Equal(t, int64(50), mock.createReq.Data.GetCreatedBy())

	// Non-owner Update rejected (IDOR)
	_, err = svc.Update(otherCtx, &commentV1.UpdateCommentRequest{
		Id:   1,
		Data: &commentV1.Comment{Content: trans.Ptr("hack")},
	})
	assert.Error(t, err)

	// Owner Update strips status from both Data and UpdateMask
	_, err = svc.Update(ownerCtx, &commentV1.UpdateCommentRequest{
		Id: 1,
		Data: &commentV1.Comment{
			Content: trans.Ptr("edited"),
			Status:  commentV1.Comment_STATUS_APPROVED.Enum(),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"content", "status"}},
	})
	require.NoError(t, err)
	assert.Nil(t, mock.updateReq.Data.Status)
	assert.NotContains(t, mock.updateReq.UpdateMask.GetPaths(), "status")
	assert.Contains(t, mock.updateReq.UpdateMask.GetPaths(), "content")
	assert.Contains(t, mock.updateReq.UpdateMask.GetPaths(), "updated_by")
}

func TestAppCartAndWishlist_NilGuards(t *testing.T) {
	authCtx := newAuthedCtx(10, 1)

	cartSvc := &CartService{}
	_, err := cartSvc.Create(authCtx, nil)
	assert.Error(t, err)
	_, err = cartSvc.BatchCreate(authCtx, nil)
	assert.Error(t, err)
	_, err = cartSvc.Update(authCtx, nil)
	assert.Error(t, err)
	_, err = cartSvc.Create(authCtx, &cartV1.CreateCartRequest{})
	assert.Error(t, err)

	wlSvc := &WishlistService{}
	_, err = wlSvc.Create(authCtx, nil)
	assert.Error(t, err)
}
