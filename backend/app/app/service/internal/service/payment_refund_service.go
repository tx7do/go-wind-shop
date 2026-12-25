package service

import (
	"context"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"go-wind-shop/pkg/logx"
	"google.golang.org/protobuf/types/known/emptypb"

	appV1 "go-wind-shop/api/gen/go/app/service/v1"
	paymentV1 "go-wind-shop/api/gen/go/payment/service/v1"

	"go-wind-shop/pkg/middleware/auth"
)

type PaymentRefundService struct {
	appV1.PaymentRefundServiceHTTPServer

	log *logx.Helper

	paymentRefundServiceClient paymentV1.PaymentRefundServiceClient
}

func NewPaymentRefundService(
	ctx *bootstrap.Context,
	paymentRefundServiceClient paymentV1.PaymentRefundServiceClient,
) *PaymentRefundService {
	return &PaymentRefundService{
		log:                        logx.New(ctx.NewLoggerHelper("payment-refund/service/app-service")),
		paymentRefundServiceClient: paymentRefundServiceClient,
	}
}

func (s *PaymentRefundService) List(ctx context.Context, req *paginationV1.PagingRequest) (*paymentV1.ListPaymentRefundResponse, error) {
	return s.paymentRefundServiceClient.List(ctx, req)
}

func (s *PaymentRefundService) Count(ctx context.Context, req *paginationV1.PagingRequest) (*paymentV1.CountPaymentRefundResponse, error) {
	return s.paymentRefundServiceClient.Count(ctx, req)
}

func (s *PaymentRefundService) Get(ctx context.Context, req *paymentV1.GetPaymentRefundRequest) (*paymentV1.PaymentRefund, error) {
	return s.paymentRefundServiceClient.Get(ctx, req)
}

func (s *PaymentRefundService) Create(ctx context.Context, req *paymentV1.CreatePaymentRefundRequest) (*emptypb.Empty, error) {
	if req == nil || req.Data == nil {
		return nil, appV1.ErrorBadRequest("invalid parameter")
	}

	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	req.Data.CreatedBy = trans.Ptr(operator.UserId)
	// 安全防护：强制初始状态为 PENDING，严禁买家伪造 SUCCEEDED 跳过审批与网关退款。
	req.Data.Status = paymentV1.PaymentRefund_PENDING.Enum()

	return s.paymentRefundServiceClient.Create(ctx, req)
}
