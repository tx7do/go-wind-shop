package service

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"path"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"go-wind-shop/pkg/logx"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"

	taskV1 "go-wind-shop/api/gen/go/task/service/v1"
	"go-wind-shop/app/core/service/internal/data"
	"go-wind-shop/pkg/oss"
)

const (
	backupBucket            = "backups"
	backupObjectPrefix      = "shop/"
	backupVerifyMaxRawBytes = 256 * 1024 * 1024
	maxBackupDownloadBytes  = 64 * 1024 * 1024
)

var backupNamePattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,48}$`)

type backupPayload struct {
	Name       string         `json:"name"`
	ExportedAt string         `json:"exported_at"`
	Tables     map[string]any `json:"tables"`
}

// BackupArchiveService 平台逻辑备份档案服务（core gRPC 面）。
type BackupArchiveService struct {
	taskV1.UnimplementedBackupArchiveServiceServer

	log        *logx.Helper
	backupRepo *data.BackupRepo
	mc         *oss.MinIOClient
	triggerMu  sync.Mutex
}

func NewBackupArchiveService(
	ctx *bootstrap.Context,
	backupRepo *data.BackupRepo,
	mc *oss.MinIOClient,
) *BackupArchiveService {
	return &BackupArchiveService{
		log:        logx.New(ctx.NewLoggerHelper("backup-archive/service/core-service")),
		backupRepo: backupRepo,
		mc:         mc,
	}
}

func (s *BackupArchiveService) minioSDK() *minio.Client {
	if s.mc == nil {
		return nil
	}
	return s.mc.GetClient()
}

func guardBackupKey(objectKey string) error {
	clean := path.Clean("/" + strings.TrimLeft(objectKey, "/"))[1:]
	if !strings.HasPrefix(clean, backupObjectPrefix) || strings.Contains(clean, "..") {
		return fmt.Errorf("invalid backup object key")
	}
	return nil
}

func backupDisplayName(objectKey string) string {
	name := strings.TrimPrefix(objectKey, backupObjectPrefix)
	if idx := strings.LastIndex(name, "/"); idx >= 0 {
		name = name[idx+1:]
	}
	return name
}

func (s *BackupArchiveService) ensureBucket(ctx context.Context, client *minio.Client) error {
	exists, err := client.BucketExists(ctx, backupBucket)
	if err != nil {
		return err
	}
	if !exists {
		return client.MakeBucket(ctx, backupBucket, minio.MakeBucketOptions{})
	}
	return nil
}

func (s *BackupArchiveService) listRawObjects(ctx context.Context, client *minio.Client) ([]*taskV1.BackupArchiveItem, error) {
	exists, err := client.BucketExists(ctx, backupBucket)
	if err != nil {
		return nil, err
	}
	if !exists {
		return []*taskV1.BackupArchiveItem{}, nil
	}

	opts := minio.ListObjectsOptions{Recursive: true, Prefix: backupObjectPrefix}
	items := make([]*taskV1.BackupArchiveItem, 0, 16)
	for obj := range client.ListObjects(ctx, backupBucket, opts) {
		if obj.Err != nil {
			return nil, obj.Err
		}
		if obj.Key == "" || strings.HasSuffix(obj.Key, "/") {
			continue
		}
		ct := obj.ContentType
		if ct == "" && strings.HasSuffix(strings.ToLower(obj.Key), ".json.gz") {
			ct = "application/gzip"
		}
		items = append(items, &taskV1.BackupArchiveItem{
			Key:          obj.Key,
			FileName:     backupDisplayName(obj.Key),
			Size:         obj.Size,
			ContentType:  ct,
			LastModified: timestamppb.New(obj.LastModified),
			Etag:         strings.Trim(obj.ETag, `"`),
		})
	}
	sort.Slice(items, func(i, j int) bool {
		ti, tj := items[i].GetLastModified(), items[j].GetLastModified()
		if ti == nil || tj == nil {
			return items[i].GetKey() > items[j].GetKey()
		}
		return ti.AsTime().After(tj.AsTime())
	})
	if len(items) > 0 {
		items[0].IsLatest = true
	}
	return items, nil
}

func (s *BackupArchiveService) ListBackupArchives(ctx context.Context, req *taskV1.ListBackupArchivesRequest) (*taskV1.ListBackupArchivesResponse, error) {
	client := s.minioSDK()
	summary := &taskV1.BackupArchiveSummary{
		Bucket:            backupBucket + "/" + backupObjectPrefix,
		CoveredTables:     append([]string(nil), data.BackupCoreTableNames...),
		StorageConfigured: client != nil,
		RetentionEnabled:  false,
		RetentionDays:     0,
	}
	if client == nil {
		return &taskV1.ListBackupArchivesResponse{Items: []*taskV1.BackupArchiveItem{}, Summary: summary}, nil
	}

	allItems, err := s.listRawObjects(ctx, client)
	if err != nil {
		s.log.Errorf("list backup archives failed: %s", err.Error())
		return nil, fmt.Errorf("list backup archives failed: %w", err)
	}

	var totalSize int64
	for _, it := range allItems {
		totalSize += it.GetSize()
	}
	summary.TotalCount = int32(len(allItems))
	summary.TotalSize = totalSize
	if len(allItems) > 0 {
		summary.LatestBackupAt = allItems[0].GetLastModified()
	}

	kw := strings.ToLower(strings.TrimSpace(req.GetKeyword()))
	if kw == "" {
		return &taskV1.ListBackupArchivesResponse{Items: allItems, Summary: summary}, nil
	}
	filtered := make([]*taskV1.BackupArchiveItem, 0, len(allItems))
	for _, it := range allItems {
		if strings.Contains(strings.ToLower(it.GetFileName()), kw) ||
			strings.Contains(strings.ToLower(it.GetKey()), kw) {
			filtered = append(filtered, it)
		}
	}
	return &taskV1.ListBackupArchivesResponse{Items: filtered, Summary: summary}, nil
}

func (s *BackupArchiveService) TriggerBackupArchive(ctx context.Context, req *taskV1.TriggerBackupArchiveRequest) (*taskV1.TriggerBackupArchiveResponse, error) {
	if !s.triggerMu.TryLock() {
		return nil, fmt.Errorf("a backup job is already running")
	}
	defer s.triggerMu.Unlock()

	client := s.minioSDK()
	if client == nil {
		return nil, fmt.Errorf("oss client unavailable")
	}
	if !s.backupRepo.IsConfigured() {
		return nil, fmt.Errorf("backup repo unavailable")
	}

	now := time.Now().UTC()
	name := strings.TrimSpace(req.GetName())
	if name == "" {
		name = "manual-" + now.Format("20060102-150405")
	} else if !backupNamePattern.MatchString(name) {
		return nil, fmt.Errorf("invalid backup name prefix")
	}

	tables, err := s.backupRepo.ExportCoreTables(ctx)
	if err != nil {
		return nil, err
	}

	exportedAt := now.Format(time.RFC3339)
	payload := backupPayload{
		Name:       name,
		ExportedAt: exportedAt,
		Tables:     tables,
	}
	rawBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal backup payload failed: %w", err)
	}

	var gzBuf bytes.Buffer
	gw := gzip.NewWriter(&gzBuf)
	if _, err := gw.Write(rawBytes); err != nil {
		_ = gw.Close()
		return nil, fmt.Errorf("compress backup payload failed: %w", err)
	}
	if err := gw.Close(); err != nil {
		return nil, fmt.Errorf("finalize backup gzip failed: %w", err)
	}

	if err := s.ensureBucket(ctx, client); err != nil {
		return nil, fmt.Errorf("ensure backup bucket failed: %w", err)
	}

	objectKey := fmt.Sprintf("%s%s/%s-%s.json.gz",
		backupObjectPrefix,
		now.Format("2006/01/02"),
		name,
		now.Format("150405"),
	)
	compressed := gzBuf.Bytes()
	_, err = client.PutObject(
		ctx,
		backupBucket,
		objectKey,
		bytes.NewReader(compressed),
		int64(len(compressed)),
		minio.PutObjectOptions{ContentType: "application/gzip"},
	)
	if err != nil {
		return nil, fmt.Errorf("upload backup archive failed: %w", err)
	}

	return &taskV1.TriggerBackupArchiveResponse{
		ObjectKey:      objectKey,
		BackupName:     name,
		RawSize:        int64(len(rawBytes)),
		CompressedSize: int64(len(compressed)),
		ExportedAt:     exportedAt,
		Tables:         append([]string(nil), data.BackupCoreTableNames...),
	}, nil
}

func (s *BackupArchiveService) VerifyBackupArchive(ctx context.Context, req *taskV1.VerifyBackupArchiveRequest) (*taskV1.VerifyBackupArchiveResponse, error) {
	client := s.minioSDK()
	if client == nil {
		return nil, fmt.Errorf("oss client unavailable")
	}
	key := req.GetKey()
	if err := guardBackupKey(key); err != nil {
		return nil, err
	}

	obj, err := client.GetObject(ctx, backupBucket, key, minio.GetObjectOptions{})
	if err != nil {
		return nil, fmt.Errorf("get backup object failed: %w", err)
	}
	defer obj.Close()

	compressed, err := io.ReadAll(io.LimitReader(obj, maxBackupDownloadBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read backup object failed: %w", err)
	}
	if len(compressed) == 0 {
		return &taskV1.VerifyBackupArchiveResponse{Key: key, Valid: false, ErrorMessage: "empty archive"}, nil
	}
	if len(compressed) > maxBackupDownloadBytes {
		return &taskV1.VerifyBackupArchiveResponse{Key: key, Valid: false, ErrorMessage: "archive exceeds size limit"}, nil
	}

	sum := sha256.Sum256(compressed)
	shaHex := hex.EncodeToString(sum[:])

	gr, err := gzip.NewReader(bytes.NewReader(compressed))
	if err != nil {
		return &taskV1.VerifyBackupArchiveResponse{
			Key: key, Valid: false, Sha256: shaHex, CompressedSize: int64(len(compressed)), ErrorMessage: "invalid gzip stream: " + err.Error(),
		}, nil
	}
	defer gr.Close()

	raw, err := io.ReadAll(io.LimitReader(gr, backupVerifyMaxRawBytes+1))
	if err != nil {
		return &taskV1.VerifyBackupArchiveResponse{
			Key: key, Valid: false, Sha256: shaHex, CompressedSize: int64(len(compressed)), ErrorMessage: "decompress failed: " + err.Error(),
		}, nil
	}
	if len(raw) > backupVerifyMaxRawBytes {
		return &taskV1.VerifyBackupArchiveResponse{
			Key: key, Valid: false, Sha256: shaHex, CompressedSize: int64(len(compressed)), ErrorMessage: "decompressed payload exceeds limit",
		}, nil
	}

	var doc struct {
		Name       string                     `json:"name"`
		ExportedAt string                     `json:"exported_at"`
		Tables     map[string]json.RawMessage `json:"tables"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return &taskV1.VerifyBackupArchiveResponse{
			Key: key, Valid: false, Sha256: shaHex, RawSize: int64(len(raw)), CompressedSize: int64(len(compressed)), ErrorMessage: "invalid json payload: " + err.Error(),
		}, nil
	}

	stats := make([]*taskV1.BackupArchiveTableStat, 0, len(doc.Tables))
	missing := make([]string, 0)
	for _, tableName := range data.BackupCoreTableNames {
		rawTable, ok := doc.Tables[tableName]
		if !ok {
			missing = append(missing, tableName)
			continue
		}
		var rows []json.RawMessage
		if err := json.Unmarshal(rawTable, &rows); err != nil {
			missing = append(missing, tableName)
			continue
		}
		stats = append(stats, &taskV1.BackupArchiveTableStat{
			Name:     tableName,
			RowCount: int64(len(rows)),
		})
	}

	resp := &taskV1.VerifyBackupArchiveResponse{
		Key:            key,
		Valid:          len(missing) == 0,
		Sha256:         shaHex,
		RawSize:        int64(len(raw)),
		CompressedSize: int64(len(compressed)),
		ExportedAt:     doc.ExportedAt,
		BackupName:     doc.Name,
		Tables:         stats,
		MissingTables:  missing,
	}
	if len(missing) > 0 {
		resp.ErrorMessage = "missing tables: " + strings.Join(missing, ", ")
	}
	return resp, nil
}

func (s *BackupArchiveService) DeleteBackupArchive(ctx context.Context, req *taskV1.DeleteBackupArchiveRequest) (*emptypb.Empty, error) {
	client := s.minioSDK()
	if client == nil {
		return nil, fmt.Errorf("oss client unavailable")
	}
	key := req.GetKey()
	if err := guardBackupKey(key); err != nil {
		return nil, err
	}

	items, err := s.listRawObjects(ctx, client)
	if err != nil {
		return nil, fmt.Errorf("list backups failed: %w", err)
	}
	if len(items) > 0 && items[0].GetKey() == key {
		return nil, fmt.Errorf("cannot delete the latest backup archive")
	}

	if err := client.RemoveObject(ctx, backupBucket, key, minio.RemoveObjectOptions{}); err != nil {
		return nil, fmt.Errorf("delete backup object failed: %w", err)
	}
	return &emptypb.Empty{}, nil
}

func (s *BackupArchiveService) DownloadBackupArchive(ctx context.Context, req *taskV1.DownloadBackupArchiveRequest) (*taskV1.DownloadBackupArchiveResponse, error) {
	client := s.minioSDK()
	if client == nil {
		return nil, fmt.Errorf("oss client unavailable")
	}
	key := req.GetKey()
	if err := guardBackupKey(key); err != nil {
		return nil, err
	}

	obj, err := client.GetObject(ctx, backupBucket, key, minio.GetObjectOptions{})
	if err != nil {
		return nil, fmt.Errorf("get backup object failed: %w", err)
	}
	defer obj.Close()

	buf, err := io.ReadAll(io.LimitReader(obj, maxBackupDownloadBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read backup object failed: %w", err)
	}
	if len(buf) == 0 {
		return nil, fmt.Errorf("backup object not found")
	}
	if len(buf) > maxBackupDownloadBytes {
		return nil, fmt.Errorf("backup object exceeds size limit")
	}

	return &taskV1.DownloadBackupArchiveResponse{
		ContentType: "application/gzip",
		FileName:    backupDisplayName(key),
		File:        buf,
	}, nil
}
