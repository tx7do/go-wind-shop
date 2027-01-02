package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	"google.golang.org/grpc"

	authenticationV1 "go-wind-shop/api/gen/go/authentication/service/v1"
	storageV1 "go-wind-shop/api/gen/go/storage/service/v1"
	"go-wind-shop/pkg/middleware/auth"
	"go-wind-shop/pkg/oss"
	"go-wind-shop/pkg/sseevent"
)

type stubAdminFileClient struct {
	storageV1.FileServiceClient
	getResp *storageV1.File
	getErr  error
}

func (s *stubAdminFileClient) Create(context.Context, *storageV1.CreateFileRequest, ...grpc.CallOption) (*storageV1.File, error) {
	return &storageV1.File{}, nil
}
func (s *stubAdminFileClient) Get(context.Context, *storageV1.GetFileRequest, ...grpc.CallOption) (*storageV1.File, error) {
	return s.getResp, s.getErr
}

type stubAdminAuthClient struct {
	authenticationV1.AuthenticationServiceClient
	tokens []string
}

func (s *stubAdminAuthClient) GetAccessTokens(context.Context, *authenticationV1.GetAccessTokensRequest, ...grpc.CallOption) (*authenticationV1.GetAccessTokensResponse, error) {
	return &authenticationV1.GetAccessTokensResponse{AccessTokens: s.tokens}, nil
}

func newAdminFakeMinIO(t *testing.T) *oss.MinIOClient {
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
	bCtx := bootstrap.NewContextWithParam(context.Background(), nil, nil, bLogger.NopLogger())
	return oss.NewMinIoClient(cfg, bCtx.GetLogger())
}

func TestAdminFileTransferService_ExtraPaths(t *testing.T) {
	bCtx := bootstrap.NewContextWithParam(context.Background(), nil, nil, bLogger.NopLogger())
	mc := newAdminFakeMinIO(t)
	fileStub := &stubAdminFileClient{
		getResp: &storageV1.File{
			BucketName:    trans.Ptr("images"),
			FileDirectory: trans.Ptr("a/"),
			SaveFileName:  trans.Ptr("b.png"),
		},
	}
	svc := NewFileTransferService(bCtx, mc, fileStub)
	ctx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{UserId: 1, TenantId: trans.Ptr(int64(0))})

	// directUploadFile happy path
	upResp, err := svc.UploadFile(ctx, &storageV1.UploadFileRequest{
		StorageObject:  &storageV1.StorageObject{BucketName: trans.Ptr("images"), ObjectName: trans.Ptr("a/b.png")},
		Mime:           trans.Ptr("image/png"),
		SourceFileName: trans.Ptr("b.png"),
		Source:         &storageV1.UploadFileRequest_File{File: []byte("hello")},
	})
	require.NoError(t, err)
	assert.NotEmpty(t, upResp.GetObjectName())

	// DownloadFile URL 200 & 404
	dlSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/ok" {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("admin-dl"))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer dlSrv.Close()
	dlResp, err := svc.DownloadFile(ctx, &storageV1.DownloadFileRequest{Selector: &storageV1.DownloadFileRequest_DownloadUrl{DownloadUrl: dlSrv.URL + "/ok"}})
	require.NoError(t, err)
	assert.Equal(t, []byte("admin-dl"), dlResp.GetFile())
	_, err = svc.DownloadFile(ctx, &storageV1.DownloadFileRequest{Selector: &storageV1.DownloadFileRequest_DownloadUrl{DownloadUrl: dlSrv.URL + "/404"}})
	assert.Error(t, err)
}

func TestAdminAiAgentSSE_Guards(t *testing.T) {
	svc := &AiAgentService{}
	svc.StartAgentRunSubscriber(nil, nil)
	svc.pushAgentRunFrames(context.Background(), &stubAdminAuthClient{tokens: []string{"t1"}}, sseevent.AgentRunEvent{UserID: 1, Frame: []byte(`{}`)})
}
