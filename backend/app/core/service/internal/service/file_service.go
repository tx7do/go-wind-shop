package service

import (
	"context"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"go-wind-shop/pkg/logx"
	"google.golang.org/protobuf/types/known/emptypb"

	"go-wind-shop/app/core/service/internal/data"

	storageV1 "go-wind-shop/api/gen/go/storage/service/v1"

	"go-wind-shop/pkg/oss"
)

type FileService struct {
	storageV1.UnimplementedFileServiceServer

	log *logx.Helper

	fileRepo *data.FileRepo
	mc       *oss.MinIOClient
}

func NewFileService(
	ctx *bootstrap.Context,
	fileRepo *data.FileRepo,
	mc *oss.MinIOClient,
) *FileService {
	return &FileService{
		log:      logx.New(ctx.NewLoggerHelper("file/service/core-service")),
		fileRepo: fileRepo,
		mc:       mc,
	}
}

func (s *FileService) List(ctx context.Context, req *paginationV1.PagingRequest) (*storageV1.ListFileResponse, error) {
	return s.fileRepo.List(ctx, req)
}

func (s *FileService) Get(ctx context.Context, req *storageV1.GetFileRequest) (*storageV1.File, error) {
	return s.fileRepo.Get(ctx, req)
}

func (s *FileService) Create(ctx context.Context, req *storageV1.CreateFileRequest) (*storageV1.File, error) {
	if req == nil || req.Data == nil {
		return nil, storageV1.ErrorBadRequest("invalid parameter")
	}

	return s.fileRepo.Create(ctx, req)
}

func (s *FileService) Update(ctx context.Context, req *storageV1.UpdateFileRequest) (*emptypb.Empty, error) {
	if req == nil || req.Data == nil {
		return nil, storageV1.ErrorBadRequest("invalid parameter")
	}

	if err := s.fileRepo.Update(ctx, req); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (s *FileService) Delete(ctx context.Context, req *storageV1.DeleteFileRequest) (*emptypb.Empty, error) {
	if req == nil || req.GetId() == 0 {
		return nil, storageV1.ErrorBadRequest("invalid parameter")
	}

	f, err := s.fileRepo.Get(ctx, &storageV1.GetFileRequest{
		QueryBy: &storageV1.GetFileRequest_Id{Id: req.GetId()},
	})
	if err != nil {
		return nil, err
	}

	// 先删对象存储再删 DB 记录：若对象删除失败，DB 记录保留可供重试，
	// 避免先删 DB 后对象删除失败产生永久孤儿对象。
	if s.mc != nil {
		if err = s.mc.DeleteFile(ctx,
			f.GetBucketName(),
			f.GetFileDirectory()+"/"+f.GetSaveFileName(),
		); err != nil {
			return nil, err
		}
	}

	if err = s.fileRepo.Delete(ctx, req); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}
