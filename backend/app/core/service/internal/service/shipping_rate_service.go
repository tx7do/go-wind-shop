package service

import (
	"context"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"go-wind-shop/pkg/logx"
	"google.golang.org/protobuf/types/known/emptypb"

	"go-wind-shop/app/core/service/internal/data"

	shippingV1 "go-wind-shop/api/gen/go/shipping/service/v1"
)

type ShippingRateService struct {
	shippingV1.UnimplementedShippingRateServiceServer

	log *logx.Helper

	repo *data.ShippingRateRepo
}

func NewShippingRateService(ctx *bootstrap.Context, repo *data.ShippingRateRepo) *ShippingRateService {
	return &ShippingRateService{
		log:  logx.New(ctx.NewLoggerHelper("shipping-rate/service/core-service")),
		repo: repo,
	}
}

func (s *ShippingRateService) List(ctx context.Context, req *paginationV1.PagingRequest) (*shippingV1.ListShippingRateResponse, error) {
	return s.repo.List(ctx, req)
}

func (s *ShippingRateService) Count(ctx context.Context, req *paginationV1.PagingRequest) (*shippingV1.CountShippingRateResponse, error) {
	count, err := s.repo.Count(ctx, req)
	if err != nil {
		return nil, err
	}

	return &shippingV1.CountShippingRateResponse{
		Count: int64(count),
	}, nil
}

func (s *ShippingRateService) Get(ctx context.Context, req *shippingV1.GetShippingRateRequest) (*shippingV1.ShippingRate, error) {
	return s.repo.Get(ctx, req)
}

func validateShippingRate(data *shippingV1.ShippingRate) error {
	if data.BaseFee != nil && *data.BaseFee < 0 {
		return shippingV1.ErrorBadRequest("base_fee must be non-negative")
	}
	if data.PerUnitFee != nil && *data.PerUnitFee < 0 {
		return shippingV1.ErrorBadRequest("per_unit_fee must be non-negative")
	}
	return nil
}

func (s *ShippingRateService) Create(ctx context.Context, req *shippingV1.CreateShippingRateRequest) (*emptypb.Empty, error) {
	if req == nil || req.Data == nil {
		return nil, shippingV1.ErrorBadRequest("invalid parameter")
	}
	if err := validateShippingRate(req.Data); err != nil {
		return nil, err
	}

	if err := s.repo.Create(ctx, req); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (s *ShippingRateService) Update(ctx context.Context, req *shippingV1.UpdateShippingRateRequest) (*emptypb.Empty, error) {
	if req == nil || req.Data == nil {
		return nil, shippingV1.ErrorBadRequest("invalid parameter")
	}
	if err := validateShippingRate(req.Data); err != nil {
		return nil, err
	}

	if err := s.repo.Update(ctx, req); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (s *ShippingRateService) Delete(ctx context.Context, req *shippingV1.DeleteShippingRateRequest) (*emptypb.Empty, error) {
	if err := s.repo.Delete(ctx, req); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}
