package service

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"go-wind-shop/pkg/logx"
	"google.golang.org/protobuf/types/known/emptypb"

	adminV1 "go-wind-shop/api/gen/go/admin/service/v1"
	taskV1 "go-wind-shop/api/gen/go/task/service/v1"
	"go-wind-shop/pkg/middleware/auth"
)

// BackupArchiveService 平台逻辑备份档案 BFF 面（仅平台超级管理员）。
type BackupArchiveService struct {
	adminV1.BackupArchiveServiceHTTPServer

	log          *logx.Helper
	client       taskV1.BackupArchiveServiceClient
	tokenChecker auth.AccessTokenChecker
}

func NewBackupArchiveService(
	ctx *bootstrap.Context,
	client taskV1.BackupArchiveServiceClient,
	tokenChecker auth.AccessTokenChecker,
) *BackupArchiveService {
	return &BackupArchiveService{
		log:          logx.New(ctx.NewLoggerHelper("backup-archive/service/admin-service")),
		client:       client,
		tokenChecker: tokenChecker,
	}
}

func (s *BackupArchiveService) ListBackupArchives(ctx context.Context, req *taskV1.ListBackupArchivesRequest) (*taskV1.ListBackupArchivesResponse, error) {
	if err := requirePlatformAdmin(ctx, s.log, "backup archive management"); err != nil {
		return nil, err
	}
	return s.client.ListBackupArchives(ctx, req)
}

func (s *BackupArchiveService) VerifyBackupArchive(ctx context.Context, req *taskV1.VerifyBackupArchiveRequest) (*taskV1.VerifyBackupArchiveResponse, error) {
	if err := requirePlatformAdmin(ctx, s.log, "backup archive management"); err != nil {
		return nil, err
	}
	return s.client.VerifyBackupArchive(ctx, req)
}

func (s *BackupArchiveService) TriggerBackupArchive(ctx context.Context, req *taskV1.TriggerBackupArchiveRequest) (*taskV1.TriggerBackupArchiveResponse, error) {
	if err := requirePlatformAdmin(ctx, s.log, "backup archive management"); err != nil {
		return nil, err
	}
	return s.client.TriggerBackupArchive(ctx, req)
}

func (s *BackupArchiveService) DeleteBackupArchive(ctx context.Context, req *taskV1.DeleteBackupArchiveRequest) (*emptypb.Empty, error) {
	if err := requirePlatformAdmin(ctx, s.log, "backup archive management"); err != nil {
		return nil, err
	}
	return s.client.DeleteBackupArchive(ctx, req)
}

// ServeDownload 手动注册的受鉴权下载端点：GET /admin/v1/backup-archives:download?key=...
func (s *BackupArchiveService) ServeDownload(w http.ResponseWriter, r *http.Request) error {
	authHeader := r.Header.Get("Authorization")
	if !strings.HasPrefix(authHeader, "Bearer ") {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte("unauthorized"))
		return nil
	}
	token := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
	valid, payload := s.tokenChecker.IsValidAccessToken(r.Context(), token, false)
	if !valid || payload == nil {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte("unauthorized"))
		return nil
	}
	if payload.TenantId != nil && *payload.TenantId != 0 {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte("forbidden"))
		return nil
	}

	key := strings.TrimSpace(r.URL.Query().Get("key"))
	if key == "" {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte("key is required"))
		return nil
	}

	resp, err := s.client.DownloadBackupArchive(r.Context(), &taskV1.DownloadBackupArchiveRequest{Key: key})
	if err != nil {
		s.log.Errorf("download backup archive failed: key=%s err=%s", key, err.Error())
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte("download failed"))
		return nil
	}

	fileName := resp.GetFileName()
	if fileName == "" {
		fileName = "backup.json.gz"
	}
	contentType := resp.GetContentType()
	if contentType == "" {
		contentType = "application/gzip"
	}

	w.Header().Set("Content-Type", contentType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, fileName))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(resp.GetFile())
	return nil
}
