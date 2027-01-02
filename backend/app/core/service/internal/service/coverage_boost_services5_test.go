package service

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"

	notifyV1 "go-wind-shop/api/gen/go/notification/service/v1"
	storageV1 "go-wind-shop/api/gen/go/storage/service/v1"
	"go-wind-shop/app/core/service/internal/data"
	"go-wind-shop/app/core/service/internal/data/channel"
	"go-wind-shop/pkg/oss"
)

func newCoreFakeMinIO(t *testing.T) *oss.MinIOClient {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodHead:
			w.WriteHeader(http.StatusOK)
		case http.MethodPut, http.MethodPost:
			w.Header().Set("ETag", `"etag"`)
			w.WriteHeader(http.StatusOK)
		case http.MethodGet:
			if r.URL.Query().Has("location") {
				w.Header().Set("Content-Type", "application/xml")
				_, _ = w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?><LocationConstraint>us-east-1</LocationConstraint>`))
				return
			}
			w.Header().Set("Content-Length", "5")
			w.Header().Set("Last-Modified", "Mon, 02 Jan 2006 15:04:05 GMT")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("hello"))
		default:
			w.WriteHeader(http.StatusOK)
		}
	}))
	t.Cleanup(srv.Close)
	u, err := url.Parse(srv.URL)
	require.NoError(t, err)
	cfg := &conf.Bootstrap{
		Oss: &conf.OSS{
			Minio: &conf.OSS_MinIO{
				Endpoint:  u.Host,
				AccessKey: "minio",
				SecretKey: "minio",
				UseSsl:    false,
			},
		},
	}
	bCtx := newTestBootstrapContext()
	return oss.NewMinIoClient(cfg, bCtx.GetLogger())
}

func TestCoreFileTransferService_FullCoverage(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()
	mc := newCoreFakeMinIO(t)
	fileRepo := data.NewFileRepo(bCtx, env.entClient)
	svc := NewFileTransferService(bCtx, mc, fileRepo)

	// UploadFile guards
	_, err := svc.UploadFile(env.ctx, &storageV1.UploadFileRequest{})
	assert.Error(t, err)
	_, err = svc.UploadFile(env.ctx, &storageV1.UploadFileRequest{Source: &storageV1.UploadFileRequest_Presign{}})
	assert.Error(t, err)
	_, err = svc.UploadFile(env.ctx, &storageV1.UploadFileRequest{Source: &storageV1.UploadFileRequest_File{File: []byte("x")}})
	assert.Error(t, err)
	_, err = svc.UploadFile(env.ctx, &storageV1.UploadFileRequest{
		StorageObject: &storageV1.StorageObject{},
		Source:        &storageV1.UploadFileRequest_File{File: []byte("x")},
	})
	assert.Error(t, err)
	_, err = svc.UploadFile(env.ctx, &storageV1.UploadFileRequest{
		StorageObject: &storageV1.StorageObject{},
		Mime:          trans.Ptr("image/png"),
		Source:        &storageV1.UploadFileRequest_File{File: []byte("x")},
	})
	assert.Error(t, err)

	// Direct upload happy path (auto bucket & object name)
	upResp, err := svc.UploadFile(env.ctx, &storageV1.UploadFileRequest{
		StorageObject:  &storageV1.StorageObject{FileDirectory: trans.Ptr("test/")},
		Mime:           trans.Ptr("image/png"),
		SourceFileName: trans.Ptr("a.png"),
		TenantId:       trans.Ptr(int64(0)),
		UserId:         trans.Ptr(int64(1)),
		Source:         &storageV1.UploadFileRequest_File{File: []byte("hello")},
	})
	require.NoError(t, err)
	assert.NotEmpty(t, upResp.GetObjectName())

	// DownloadFile: StorageObject, URL (empty/200/404), FileId (missing), unknown
	_, err = svc.DownloadFile(env.ctx, &storageV1.DownloadFileRequest{})
	assert.Error(t, err)
	_, err = svc.DownloadFile(env.ctx, &storageV1.DownloadFileRequest{Selector: &storageV1.DownloadFileRequest_DownloadUrl{DownloadUrl: ""}})
	assert.Error(t, err)
	_, err = svc.DownloadFile(env.ctx, &storageV1.DownloadFileRequest{Selector: &storageV1.DownloadFileRequest_FileId{FileId: 999999}})
	assert.Error(t, err)

	dlSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/ok" {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("core-dl"))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer dlSrv.Close()
	dlResp, err := svc.DownloadFile(env.ctx, &storageV1.DownloadFileRequest{Selector: &storageV1.DownloadFileRequest_DownloadUrl{DownloadUrl: dlSrv.URL + "/ok"}})
	require.NoError(t, err)
	assert.Equal(t, []byte("core-dl"), dlResp.GetFile())
	_, err = svc.DownloadFile(env.ctx, &storageV1.DownloadFileRequest{Selector: &storageV1.DownloadFileRequest_DownloadUrl{DownloadUrl: dlSrv.URL + "/404"}})
	assert.Error(t, err)

	_, err = svc.DownloadFile(env.ctx, &storageV1.DownloadFileRequest{Selector: &storageV1.DownloadFileRequest_StorageObject{
		StorageObject: &storageV1.StorageObject{BucketName: trans.Ptr("images"), ObjectName: trans.Ptr("test/a.png")},
	}})
	require.NoError(t, err)
}

func TestNotificationService_ExtraGuardsAndUnregistered(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()
	reg := channel.NewRegistry()
	svc := NewNotificationService(
		bCtx,
		data.NewNotificationDeliveryRepo(bCtx, env.entClient),
		data.NewNotificationRuleRepo(bCtx, env.entClient),
		data.NewNotificationTemplateRepo(bCtx, env.entClient),
		reg,
	)

	// Empty target
	_, err := svc.SendDirect(env.ctx, nil)
	assert.Error(t, err)
	_, err = svc.SendDirect(env.ctx, &notifyV1.SendDirectNotificationRequest{})
	assert.Error(t, err)

	// Empty title/content
	_, err = svc.SendDirect(env.ctx, &notifyV1.SendDirectNotificationRequest{Target: "u@x.com"})
	assert.Error(t, err)

	// No enabled routing rule and unspecified channel
	_, err = svc.SendDirect(env.ctx, &notifyV1.SendDirectNotificationRequest{
		Target:    "u@x.com",
		Title:     "Hello",
		Content:   "World",
		EventType: notifyV1.EventType_MONITOR_ALERT,
	})
	assert.Error(t, err)

	// Explicit channel but unregistered sender -> records FAILED delivery
	resp, err := svc.SendDirect(env.ctx, &notifyV1.SendDirectNotificationRequest{
		Target:    "u@x.com",
		Title:     "Hello",
		Content:   "World",
		Channel:   notifyV1.Channel_EMAIL.Enum(),
		EventType: notifyV1.EventType_MONITOR_ALERT,
	})
	assert.Error(t, err)
	require.NotNil(t, resp)
	assert.Equal(t, notifyV1.DeliveryStatus_FAILED, resp.GetStatus())
}
