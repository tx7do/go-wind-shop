package service

import (
	"context"
	"strconv"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"go-wind-shop/pkg/logx"
	"google.golang.org/protobuf/types/known/emptypb"

	"go-wind-shop/app/core/service/internal/data"

	catalogV1 "go-wind-shop/api/gen/go/catalog/service/v1"
)

type SkuPriceService struct {
	catalogV1.UnimplementedSkuPriceServiceServer

	log *logx.Helper

	repo *data.SkuPriceRepo
}

func NewSkuPriceService(ctx *bootstrap.Context, repo *data.SkuPriceRepo) *SkuPriceService {
	return &SkuPriceService{
		log:  logx.New(ctx.NewLoggerHelper("sku-price/service/core-service")),
		repo: repo,
	}
}

func (s *SkuPriceService) List(ctx context.Context, req *paginationV1.PagingRequest) (*catalogV1.ListSkuPriceResponse, error) {
	return s.repo.List(ctx, req)
}

func (s *SkuPriceService) Get(ctx context.Context, req *catalogV1.GetSkuPriceRequest) (*catalogV1.SkuPrice, error) {
	return s.repo.Get(ctx, req)
}

func validateSkuPrice(data *catalogV1.SkuPrice) error {
	if data.Amount != nil {
		v, err := strconv.ParseInt(*data.Amount, 10, 64)
		if err != nil || v <= 0 {
			return catalogV1.ErrorBadRequest("sku price amount must be a positive integer string")
		}
	}
	return nil
}

func (s *SkuPriceService) Create(ctx context.Context, req *catalogV1.CreateSkuPriceRequest) (*emptypb.Empty, error) {
	if req == nil || req.Data == nil {
		return nil, catalogV1.ErrorBadRequest("invalid parameter")
	}
	if err := validateSkuPrice(req.Data); err != nil {
		return nil, err
	}

	if err := s.repo.Create(ctx, req); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (s *SkuPriceService) Update(ctx context.Context, req *catalogV1.UpdateSkuPriceRequest) (*emptypb.Empty, error) {
	if req == nil || req.Data == nil {
		return nil, catalogV1.ErrorBadRequest("invalid parameter")
	}
	if err := validateSkuPrice(req.Data); err != nil {
		return nil, err
	}

	if err := s.repo.Update(ctx, req); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (s *SkuPriceService) Delete(ctx context.Context, req *catalogV1.DeleteSkuPriceRequest) (*emptypb.Empty, error) {
	if err := s.repo.Delete(ctx, req); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}
