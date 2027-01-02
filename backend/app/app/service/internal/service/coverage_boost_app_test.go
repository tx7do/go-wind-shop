package service

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	khttp "github.com/go-kratos/kratos/v2/transport/http"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	"google.golang.org/grpc"

	authenticationV1 "go-wind-shop/api/gen/go/authentication/service/v1"
	paymentV1 "go-wind-shop/api/gen/go/payment/service/v1"
	storageV1 "go-wind-shop/api/gen/go/storage/service/v1"
	"go-wind-shop/pkg/middleware/auth"
	"go-wind-shop/pkg/oss"
)

type stubAppPayTxClient struct {
	paymentV1.PaymentTransactionServiceClient
	intentResp *paymentV1.CreatePaymentIntentResponse
	intentErr  error
	getResp    *paymentV1.PaymentTransaction
	getErr     error
	confirmErr error
}

func (s *stubAppPayTxClient) CreatePaymentIntent(context.Context, *paymentV1.CreatePaymentIntentRequest, ...grpc.CallOption) (*paymentV1.CreatePaymentIntentResponse, error) {
	return s.intentResp, s.intentErr
}
func (s *stubAppPayTxClient) Get(context.Context, *paymentV1.GetPaymentTransactionRequest, ...grpc.CallOption) (*paymentV1.PaymentTransaction, error) {
	return s.getResp, s.getErr
}
func (s *stubAppPayTxClient) ConfirmPayment(context.Context, *paymentV1.ConfirmPaymentRequest, ...grpc.CallOption) (*paymentV1.ConfirmPaymentResponse, error) {
	return &paymentV1.ConfirmPaymentResponse{Status: paymentV1.PaymentTransaction_SUCCEEDED}, s.confirmErr
}

type stubAppChannelCfgClient struct {
	paymentV1.PaymentChannelConfigServiceClient
	cfg *paymentV1.PaymentChannelConfig
	err error
}

func (s *stubAppChannelCfgClient) ResolveEnabledChannel(context.Context, *paymentV1.ResolveEnabledChannelRequest, ...grpc.CallOption) (*paymentV1.PaymentChannelConfig, error) {
	return s.cfg, s.err
}

type stubAppFileClient struct {
	storageV1.FileServiceClient
	createErr error
	getResp   *storageV1.File
	getErr    error
}

func (s *stubAppFileClient) Create(context.Context, *storageV1.CreateFileRequest, ...grpc.CallOption) (*storageV1.File, error) {
	return &storageV1.File{}, s.createErr
}
func (s *stubAppFileClient) Get(context.Context, *storageV1.GetFileRequest, ...grpc.CallOption) (*storageV1.File, error) {
	return s.getResp, s.getErr
}

func newAppFakeMinIO(t *testing.T) *oss.MinIOClient {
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

func TestAppPaymentTransactionService_ExtraPaths(t *testing.T) {
	bCtx := bootstrap.NewContextWithParam(context.Background(), nil, nil, bLogger.NopLogger())
	ctx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{UserId: 7, TenantId: trans.Ptr(int64(1))})

	// CreatePaymentIntent MOCK success
	txStub := &stubAppPayTxClient{
		intentResp: &paymentV1.CreatePaymentIntentResponse{
			Transaction: &paymentV1.PaymentTransaction{
				Id:       trans.Ptr(int64(10)),
				Amount:   trans.Ptr(int64(9900)),
				Currency: trans.Ptr("CNY"),
				Status:   trans.Ptr(paymentV1.PaymentTransaction_PENDING),
			},
			Channel: &paymentV1.PaymentChannelConfig{
				Id:      trans.Ptr(int64(1)),
				Channel: trans.Ptr(paymentV1.PaymentChannelType_PAYMENT_CHANNEL_MOCK),
			},
			Subject: "Test Order",
		},
		getResp: &paymentV1.PaymentTransaction{
			Id:            trans.Ptr(int64(10)),
			Amount:        trans.Ptr(int64(9900)),
			PaymentMethod: trans.Ptr(paymentV1.PaymentMethod_MOCK),
		},
	}
	cfgStub := &stubAppChannelCfgClient{err: errors.New("not configured")}
	svc := NewPaymentTransactionService(bCtx, txStub, cfgStub)

	// Direct Create forbidden
	_, err := svc.Create(ctx, &paymentV1.CreatePaymentTransactionRequest{})
	assert.Error(t, err)

	// CreatePaymentIntent validation + MOCK success
	_, err = svc.CreatePaymentIntent(ctx, nil)
	assert.Error(t, err)
	out, err := svc.CreatePaymentIntent(ctx, &paymentV1.CreatePaymentIntentRequest{OrderId: 1, ChannelId: 1})
	require.NoError(t, err)
	assert.Equal(t, paymentV1.PayType_PAY_TYPE_MOCK, out.GetPayType())

	// MockConfirmPayment validation + success + non-mock forbidden
	_, err = svc.MockConfirmPayment(ctx, nil)
	assert.Error(t, err)
	resp, err := svc.MockConfirmPayment(ctx, &paymentV1.MockConfirmPaymentRequest{TransactionId: 10})
	require.NoError(t, err)
	assert.Equal(t, paymentV1.PaymentTransaction_SUCCEEDED, resp.GetStatus())

	txStub.getResp.PaymentMethod = trans.Ptr(paymentV1.PaymentMethod_WECHAT)
	_, err = svc.MockConfirmPayment(ctx, &paymentV1.MockConfirmPaymentRequest{TransactionId: 10})
	assert.Error(t, err)

	// HandleNotify unknown channel + resolve error
	code, _ := svc.HandleNotify(context.Background(), "unknown", httptest.NewRequest(http.MethodPost, "/", nil))
	assert.Equal(t, http.StatusNotFound, code)
	code, _ = svc.HandleNotify(context.Background(), "wechat", httptest.NewRequest(http.MethodPost, "/", nil))
	assert.Equal(t, http.StatusInternalServerError, code)

	// ackNotify / failNotify / channelSlug / channelTypeBySlug / notifyURL
	for _, ch := range []paymentV1.PaymentChannelType{
		paymentV1.PaymentChannelType_PAYMENT_CHANNEL_ALIPAY_PAGE,
		paymentV1.PaymentChannelType_PAYMENT_CHANNEL_WECHAT_NATIVE,
		paymentV1.PaymentChannelType_PAYMENT_CHANNEL_WECHAT_H5,
		paymentV1.PaymentChannelType_PAYMENT_CHANNEL_MOCK,
	} {
		c, _ := svc.ackNotify(ch)
		assert.Equal(t, http.StatusOK, c)
		c, _ = svc.failNotify(ch, "err")
		assert.Equal(t, http.StatusInternalServerError, c)
		assert.NotEmpty(t, svc.notifyURL(ch))
		assert.NotEmpty(t, channelSlug(ch))
	}
	for _, slug := range []string{"alipay", "wechat", "wechat-h5"} {
		_, ok := channelTypeBySlug(slug)
		assert.True(t, ok)
	}
	_, ok := channelTypeBySlug("mock")
	assert.False(t, ok)

	// clientIPFromContext
	assert.Equal(t, "127.0.0.1", clientIPFromContext(context.Background()))
	_, _ = khttp.RequestFromServerContext(context.Background())
	_ = strings.TrimSpace("x")
}

func TestAppFileTransferService_FullCoverage(t *testing.T) {
	bCtx := bootstrap.NewContextWithParam(context.Background(), nil, nil, bLogger.NopLogger())
	mc := newAppFakeMinIO(t)
	fileStub := &stubAppFileClient{
		getResp: &storageV1.File{
			BucketName:    trans.Ptr("images"),
			FileDirectory: trans.Ptr("a/"),
			SaveFileName:  trans.Ptr("b.png"),
		},
	}
	svc := NewFileTransferService(bCtx, mc, fileStub)
	ctx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{UserId: 1, TenantId: trans.Ptr(int64(2))})

	// parseKey edge cases
	f, n, e := parseKey("")
	assert.Empty(t, f+n+e)
	f, n, e = parseKey("/dir/sub/")
	assert.Equal(t, "dir/sub", f)
	assert.Empty(t, n+e)
	f, n, e = parseKey(".env")
	assert.Equal(t, ".env", n)
	assert.Empty(t, e)
	f, n, e = parseKey("a/b/README")
	assert.Equal(t, "a/b", f)
	assert.Equal(t, "README", n)
	assert.Empty(t, e)
	f, n, e = parseKey("a/b/pic.PNG")
	assert.Equal(t, "a/b", f)
	assert.Equal(t, "pic", n)
	assert.Equal(t, "png", e)

	// UploadFile guards
	_, err := svc.UploadFile(ctx, &storageV1.UploadFileRequest{})
	assert.Error(t, err)
	_, err = svc.UploadFile(ctx, &storageV1.UploadFileRequest{Source: &storageV1.UploadFileRequest_File{File: []byte("hi")}})
	assert.Error(t, err)
	_, err = svc.UploadFile(ctx, &storageV1.UploadFileRequest{
		StorageObject: &storageV1.StorageObject{},
		Source:        &storageV1.UploadFileRequest_File{File: []byte("hi")},
	})
	assert.Error(t, err)
	_, err = svc.UploadFile(ctx, &storageV1.UploadFileRequest{
		StorageObject: &storageV1.StorageObject{},
		Mime:          trans.Ptr("image/png"),
		Source:        &storageV1.UploadFileRequest_File{File: []byte("hi")},
	})
	assert.Error(t, err)

	// directUploadFile happy path
	upResp, err := svc.UploadFile(ctx, &storageV1.UploadFileRequest{
		StorageObject:  &storageV1.StorageObject{BucketName: trans.Ptr("images"), ObjectName: trans.Ptr("a/b.png")},
		Mime:           trans.Ptr("image/png"),
		SourceFileName: trans.Ptr("b.png"),
		Source:         &storageV1.UploadFileRequest_File{File: []byte("hello")},
	})
	require.NoError(t, err)
	assert.NotEmpty(t, upResp.GetObjectName())

	// presignedUploadFile guards + put/post/default
	_, err = svc.UploadFile(ctx, &storageV1.UploadFileRequest{Source: &storageV1.UploadFileRequest_Presign{Presign: &storageV1.PresignOption{}}})
	assert.Error(t, err)
	_, err = svc.UploadFile(ctx, &storageV1.UploadFileRequest{
		StorageObject: &storageV1.StorageObject{},
		Source:        &storageV1.UploadFileRequest_Presign{Presign: &storageV1.PresignOption{}},
	})
	assert.Error(t, err)
	for _, method := range []string{"put", "post", "other"} {
		pr, perr := svc.UploadFile(ctx, &storageV1.UploadFileRequest{
			StorageObject:  &storageV1.StorageObject{BucketName: trans.Ptr("images")},
			SourceFileName: trans.Ptr("c.png"),
			Source: &storageV1.UploadFileRequest_Presign{Presign: &storageV1.PresignOption{
				ContentType: trans.Ptr("image/png"),
				Method:      trans.Ptr(method),
			}},
		})
		if perr == nil && method == "put" {
			assert.NotNil(t, pr)
		}
	}

	// DownloadFile: URL (empty, 200, 404), FileId, StorageObject, unknown
	_, err = svc.DownloadFile(ctx, &storageV1.DownloadFileRequest{})
	assert.Error(t, err)
	_, err = svc.DownloadFile(ctx, &storageV1.DownloadFileRequest{Selector: &storageV1.DownloadFileRequest_DownloadUrl{DownloadUrl: ""}})
	assert.Error(t, err)

	dlSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/ok" {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("payload"))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer dlSrv.Close()
	dlResp, err := svc.DownloadFile(ctx, &storageV1.DownloadFileRequest{Selector: &storageV1.DownloadFileRequest_DownloadUrl{DownloadUrl: dlSrv.URL + "/ok"}})
	require.NoError(t, err)
	assert.Equal(t, []byte("payload"), dlResp.GetFile())
	_, err = svc.DownloadFile(ctx, &storageV1.DownloadFileRequest{Selector: &storageV1.DownloadFileRequest_DownloadUrl{DownloadUrl: dlSrv.URL + "/404"}})
	assert.Error(t, err)

	_, err = svc.DownloadFile(ctx, &storageV1.DownloadFileRequest{Selector: &storageV1.DownloadFileRequest_FileId{FileId: 1}})
	require.NoError(t, err)
	fileStub.getErr = errors.New("not found")
	_, err = svc.DownloadFile(ctx, &storageV1.DownloadFileRequest{Selector: &storageV1.DownloadFileRequest_FileId{FileId: 1}})
	assert.Error(t, err)
}
