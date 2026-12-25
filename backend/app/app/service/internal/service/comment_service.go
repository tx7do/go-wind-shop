package service

import (
	"context"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"go-wind-shop/pkg/logx"
	"google.golang.org/protobuf/types/known/emptypb"

	appV1 "go-wind-shop/api/gen/go/app/service/v1"
	commentV1 "go-wind-shop/api/gen/go/comment/service/v1"

	"go-wind-shop/pkg/middleware/auth"
)

// CommentService 商品评论前台服务（app BFF，REST → gRPC 转发）。
//
// 安全双闸：
//  1. List/Get 在 BFF 层过滤 STATUS_APPROVED——未审核/拒绝/垃圾评论对前台不可见；
//  2. Update/Delete 调 ensureCommentOwner——仅作者可改/删自己的评论（IDOR 防护）。
//
// Create 注入 CreatedBy（防作者伪造）；用户隔离由 core UserPrivacy 行级隔离兜底。
type CommentService struct {
	appV1.CommentServiceHTTPServer

	log *logx.Helper

	commentClient commentV1.CommentServiceClient
}

func NewCommentService(
	ctx *bootstrap.Context,
	commentClient commentV1.CommentServiceClient,
) *CommentService {
	return &CommentService{
		log:           logx.New(ctx.NewLoggerHelper("comment/service/app-service")),
		commentClient: commentClient,
	}
}

func (s *CommentService) List(ctx context.Context, req *paginationV1.PagingRequest) (*commentV1.ListCommentResponse, error) {
	resp, err := s.commentClient.List(ctx, req)
	if err != nil {
		return nil, err
	}

	// 前台仅展示已审核通过的评论，未审核/拒绝/垃圾一律过滤。
	if resp != nil {
		filtered := make([]*commentV1.Comment, 0, len(resp.GetItems()))
		for _, c := range resp.GetItems() {
			if c.GetStatus() == commentV1.Comment_STATUS_APPROVED {
				filtered = append(filtered, c)
			}
		}
		resp.Items = filtered
		resp.Total = int64(len(filtered))
	}

	return resp, nil
}

func (s *CommentService) Get(ctx context.Context, req *commentV1.GetCommentRequest) (*commentV1.Comment, error) {
	resp, err := s.commentClient.Get(ctx, req)
	if err != nil {
		return nil, err
	}

	// 非 APPROVED 评论对前台不可见，返回 NotFound 不泄露存在性。
	if resp == nil || resp.GetStatus() != commentV1.Comment_STATUS_APPROVED {
		return nil, commentV1.ErrorNotFound("comment not found")
	}

	return resp, nil
}

func (s *CommentService) Create(ctx context.Context, req *commentV1.CreateCommentRequest) (*emptypb.Empty, error) {
	if req == nil || req.Data == nil {
		return nil, appV1.ErrorBadRequest("invalid parameter")
	}

	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	// 强制注入作者与初始待审状态，防客户端伪造 CreatedBy 或自审绕过审核（STATUS_APPROVED）。
	req.Data.CreatedBy = trans.Ptr(operator.UserId)
	req.Data.Status = commentV1.Comment_STATUS_PENDING.Enum()

	// rating 范围校验：仅允许 1-5，其他值（含 0、越界）拒绝。
	// nil 透传（回复评论不带评分）。
	if req.Data.Rating != nil {
		rv := *req.Data.Rating
		if rv < 1 || rv > 5 {
			return nil, appV1.ErrorBadRequest("rating must be between 1 and 5")
		}
	}

	return s.commentClient.Create(ctx, req)
}

func (s *CommentService) Update(ctx context.Context, req *commentV1.UpdateCommentRequest) (*emptypb.Empty, error) {
	if req == nil || req.Data == nil {
		return nil, appV1.ErrorBadRequest("invalid parameter")
	}

	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	// IDOR 防护：仅作者可改自己的评论。
	if err := s.ensureCommentOwner(ctx, req.GetId(), operator.GetUserId()); err != nil {
		return nil, err
	}

	// 防自审绕过：前台买家更新评论不得修改 status。
	req.Data.Status = nil
	if req.UpdateMask != nil {
		filtered := make([]string, 0, len(req.UpdateMask.Paths))
		for _, p := range req.UpdateMask.Paths {
			if p != "status" {
				filtered = append(filtered, p)
			}
		}
		req.UpdateMask.Paths = filtered
	}

	req.Data.Id = trans.Ptr(req.GetId())
	req.Data.UpdatedBy = trans.Ptr(operator.GetUserId())
	if req.UpdateMask != nil {
		req.UpdateMask.Paths = append(req.UpdateMask.Paths, "updated_by")
	}

	return s.commentClient.Update(ctx, req)
}

func (s *CommentService) Delete(ctx context.Context, req *commentV1.DeleteCommentRequest) (*emptypb.Empty, error) {
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	// IDOR 防护：仅作者可删自己的评论。
	if err := s.ensureCommentOwner(ctx, req.GetId(), operator.GetUserId()); err != nil {
		return nil, err
	}

	return s.commentClient.Delete(ctx, req)
}

// GetProductRating 商品评分聚合（只读，匿名可读——白名单登记）。
// 纯透传到 core，core 仅统计 STATUS_APPROVED 的评论。
func (s *CommentService) GetProductRating(ctx context.Context, req *commentV1.GetProductRatingRequest) (*commentV1.ProductRatingSummary, error) {
	return s.commentClient.GetProductRating(ctx, req)
}

// GetProductReviewSummary 评论 AI 摘要（只读，匿名可读——白名单登记）。
// LLM 生成在 core 完成（含缓存），本层只做形状转换。
func (s *CommentService) GetProductReviewSummary(ctx context.Context, req *appV1.GetProductReviewSummaryRequest) (*appV1.ProductReviewSummaryResponse, error) {
	resp, err := s.commentClient.GetProductReviewSummary(ctx, &commentV1.GetProductReviewSummaryRequest{
		ProductId: req.GetProductId(),
	})
	if err != nil {
		return nil, err
	}
	return &appV1.ProductReviewSummaryResponse{
		Summary:      resp.GetSummary(),
		CommentCount: resp.GetCommentCount(),
		Available:    resp.GetAvailable(),
	}, nil
}

// ensureCommentOwner 校验指定评论的 created_by 是否等于操作者 userID，不等返回 Forbidden。
func (s *CommentService) ensureCommentOwner(ctx context.Context, commentID int64, userID int64) error {
	resp, err := s.commentClient.Get(ctx, &commentV1.GetCommentRequest{
		QueryBy: &commentV1.GetCommentRequest_Id{Id: commentID},
	})
	if err != nil {
		return err
	}
	if resp == nil || resp.GetCreatedBy() != userID {
		return commentV1.ErrorForbidden("you can only modify your own comments")
	}
	return nil
}
