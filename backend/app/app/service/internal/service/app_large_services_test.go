package service

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"github.com/tx7do/kratos-transport/transport/sse"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"

	aiV1 "go-wind-shop/api/gen/go/ai/service/v1"
	appV1 "go-wind-shop/api/gen/go/app/service/v1"
	authenticationV1 "go-wind-shop/api/gen/go/authentication/service/v1"
	paymentV1 "go-wind-shop/api/gen/go/payment/service/v1"
	storageV1 "go-wind-shop/api/gen/go/storage/service/v1"
)

// --- AiChatService ---

type recordingPublisher struct {
	events []string
}

func (p *recordingPublisher) Publish(_ context.Context, _ sse.StreamID, ev *sse.Event) {
	p.events = append(p.events, string(ev.Event))
}

type stubAiChatStream struct {
	grpc.ClientStream
	frames []*aiV1.ChatStreamFrame
	idx    int
}

func (s *stubAiChatStream) Recv() (*aiV1.ChatStreamFrame, error) {
	if s.idx >= len(s.frames) {
		return nil, io.EOF
	}
	f := s.frames[s.idx]
	s.idx++
	return f, nil
}
func (s *stubAiChatStream) Header() (metadata.MD, error) { return nil, nil }
func (s *stubAiChatStream) Trailer() metadata.MD         { return nil }
func (s *stubAiChatStream) CloseSend() error             { return nil }
func (s *stubAiChatStream) Context() context.Context     { return context.Background() }

type stubAiChatClient struct {
	aiV1.AiChatServiceClient
	stream  grpc.ServerStreamingClient[aiV1.ChatStreamFrame]
	genResp *aiV1.GenerateResponse
	genErr  error
}

func (c *stubAiChatClient) Chat(context.Context, *aiV1.ChatRequest, ...grpc.CallOption) (grpc.ServerStreamingClient[aiV1.ChatStreamFrame], error) {
	return c.stream, nil
}
func (c *stubAiChatClient) Generate(context.Context, *aiV1.GenerateRequest, ...grpc.CallOption) (*aiV1.GenerateResponse, error) {
	return c.genResp, c.genErr
}

type stubAiAuthClient struct {
	authenticationV1.AuthenticationServiceClient
	valResp *authenticationV1.ValidateTokenResponse
	valErr  error
	tokens  *authenticationV1.GetAccessTokensResponse
}

func (c *stubAiAuthClient) ValidateToken(context.Context, *authenticationV1.ValidateTokenRequest, ...grpc.CallOption) (*authenticationV1.ValidateTokenResponse, error) {
	return c.valResp, c.valErr
}
func (c *stubAiAuthClient) GetAccessTokens(context.Context, *authenticationV1.GetAccessTokensRequest, ...grpc.CallOption) (*authenticationV1.GetAccessTokensResponse, error) {
	return c.tokens, nil
}

func TestAppAiChatService_Coverage(t *testing.T) {
	bctx := newTestAppCtx()
	aiCli := &stubAiChatClient{}
	authCli := &stubAiAuthClient{
		tokens: &authenticationV1.GetAccessTokensResponse{AccessTokens: []string{"tok-1"}},
	}
	svc := NewAiChatService(bctx, aiCli, authCli)
	svc.RegisterAiChatPublisher(nil) // noop ignored
	pub := &recordingPublisher{}
	svc.RegisterAiChatPublisher(pub)

	// HandleAuthorize
	authCli.valErr = errors.New("boom")
	assert.Error(t, svc.HandleAuthorize(nil, "t"))
	authCli.valErr = nil
	authCli.valResp = &authenticationV1.ValidateTokenResponse{IsBlocked: true}
	assert.Error(t, svc.HandleAuthorize(nil, "t"))
	authCli.valResp = &authenticationV1.ValidateTokenResponse{IsValid: false}
	assert.Error(t, svc.HandleAuthorize(nil, "t"))
	authCli.valResp = &authenticationV1.ValidateTokenResponse{IsValid: true}
	assert.NoError(t, svc.HandleAuthorize(nil, "t"))

	// Chat unauthed
	_, err := svc.Chat(context.Background(), &aiV1.ChatRequest{})
	assert.Error(t, err)

	// Chat chunk + tool + done
	ctx := newAuthedCtx(10, 2)
	aiCli.stream = &stubAiChatStream{
		frames: []*aiV1.ChatStreamFrame{
			{Frame: &aiV1.ChatStreamFrame_Chunk{Chunk: &aiV1.ChatChunkEvent{}}},
			{Frame: &aiV1.ChatStreamFrame_Tool{Tool: &aiV1.ChatToolEvent{}}},
			{Frame: &aiV1.ChatStreamFrame_Done{Done: &aiV1.ChatResponse{Conversation: &aiV1.AiConversation{Id: trans.Ptr(int64(99))}}}},
		},
	}
	resp, err := svc.Chat(ctx, &aiV1.ChatRequest{})
	require.NoError(t, err)
	assert.Equal(t, int64(99), resp.GetConversation().GetId())
	assert.Equal(t, []string{appSseEventAIChatChunk, appSseEventAIChatTool}, pub.events)

	// Chat EOF without done frame
	aiCli.stream = &stubAiChatStream{}
	_, err = svc.Chat(ctx, &aiV1.ChatRequest{})
	assert.Error(t, err)

	// RewriteSearchQuery
	_, err = svc.RewriteSearchQuery(ctx, &appV1.RewriteSearchQueryRequest{Query: "   "})
	assert.Error(t, err)

	rw, err := svc.RewriteSearchQuery(ctx, &appV1.RewriteSearchQueryRequest{Query: "手机"})
	require.NoError(t, err)
	assert.False(t, rw.GetRewritten())

	aiCli.genErr = errors.New("llm down")
	rw, err = svc.RewriteSearchQuery(ctx, &appV1.RewriteSearchQueryRequest{Query: "适合跑步的轻便运动鞋"})
	require.NoError(t, err)
	assert.False(t, rw.GetRewritten())

	aiCli.genErr = nil
	aiCli.genResp = &aiV1.GenerateResponse{Text: "not json at all"}
	rw, err = svc.RewriteSearchQuery(ctx, &appV1.RewriteSearchQueryRequest{Query: "适合跑步的轻便运动鞋"})
	require.NoError(t, err)
	assert.False(t, rw.GetRewritten())

	aiCli.genResp = &aiV1.GenerateResponse{Text: `prefix {"keywords":["运动鞋","跑步","","运动鞋","透气","轻便","多余"]} suffix`}
	rw, err = svc.RewriteSearchQuery(ctx, &appV1.RewriteSearchQueryRequest{Query: "适合跑步的轻便运动鞋"})
	require.NoError(t, err)
	assert.True(t, rw.GetRewritten())
	assert.Equal(t, []string{"运动鞋", "跑步", "透气", "轻便"}, rw.GetKeywords())
}

// --- FileTransferService ---

func TestAppFileTransferService_Coverage(t *testing.T) {
	bctx := newTestAppCtx()
	svc := NewFileTransferService(bctx, nil, nil)

	// parseKey
	d, n, e := parseKey("")
	assert.Equal(t, "", d+n+e)
	d, n, e = parseKey("/images/logo/")
	assert.Equal(t, "images/logo", d)
	assert.Equal(t, "", n)
	assert.Equal(t, "", e)
	d, n, e = parseKey("/.env")
	assert.Equal(t, "", d)
	assert.Equal(t, ".env", n)
	assert.Equal(t, "", e)
	d, n, e = parseKey("a/b/README")
	assert.Equal(t, "a/b", d)
	assert.Equal(t, "README", n)
	assert.Equal(t, "", e)
	d, n, e = parseKey("/a/b/photo.PNG")
	assert.Equal(t, "a/b", d)
	assert.Equal(t, "photo", n)
	assert.Equal(t, "png", e)

	// UploadFile guards
	ctx := newAuthedCtx(1, 0)
	_, err := svc.UploadFile(ctx, &storageV1.UploadFileRequest{})
	assert.Error(t, err)
	_, err = svc.UploadFile(ctx, &storageV1.UploadFileRequest{Source: &storageV1.UploadFileRequest_File{File: []byte("x")}})
	assert.Error(t, err)
	_, err = svc.UploadFile(ctx, &storageV1.UploadFileRequest{
		StorageObject: &storageV1.StorageObject{},
		Source:        &storageV1.UploadFileRequest_File{File: []byte("x")},
	})
	assert.Error(t, err)
	_, err = svc.UploadFile(ctx, &storageV1.UploadFileRequest{
		StorageObject: &storageV1.StorageObject{},
		Mime:          trans.Ptr("text/plain"),
		Source:        &storageV1.UploadFileRequest_File{File: []byte("x")},
	})
	assert.Error(t, err)
	_, err = svc.UploadFile(context.Background(), &storageV1.UploadFileRequest{
		StorageObject:  &storageV1.StorageObject{},
		Mime:           trans.Ptr("text/plain"),
		SourceFileName: trans.Ptr("a.txt"),
		Source:         &storageV1.UploadFileRequest_File{File: []byte("x")},
	})
	assert.Error(t, err)

	// presigned guards
	_, err = svc.UploadFile(ctx, &storageV1.UploadFileRequest{Source: &storageV1.UploadFileRequest_Presign{Presign: &storageV1.PresignOption{}}})
	assert.Error(t, err)
	_, err = svc.UploadFile(ctx, &storageV1.UploadFileRequest{
		StorageObject: &storageV1.StorageObject{},
		Source:        &storageV1.UploadFileRequest_Presign{Presign: &storageV1.PresignOption{}},
	})
	assert.Error(t, err)
	_, err = svc.UploadFile(ctx, &storageV1.UploadFileRequest{
		StorageObject: &storageV1.StorageObject{},
		Mime:          trans.Ptr("image/png"),
		Source:        &storageV1.UploadFileRequest_Presign{Presign: &storageV1.PresignOption{}},
	})
	assert.Error(t, err)

	// DownloadFile guards + downloadFileFromURL
	_, err = svc.DownloadFile(ctx, &storageV1.DownloadFileRequest{})
	assert.Error(t, err)
	_, err = svc.DownloadFile(ctx, &storageV1.DownloadFileRequest{Selector: &storageV1.DownloadFileRequest_DownloadUrl{DownloadUrl: ""}})
	assert.Error(t, err)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/ok" {
			_, _ = w.Write([]byte("file-bytes"))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer ts.Close()

	dl, err := svc.DownloadFile(ctx, &storageV1.DownloadFileRequest{
		Selector: &storageV1.DownloadFileRequest_DownloadUrl{DownloadUrl: ts.URL + "/ok"},
	})
	require.NoError(t, err)
	assert.Equal(t, []byte("file-bytes"), dl.GetFile())

	_, err = svc.DownloadFile(ctx, &storageV1.DownloadFileRequest{
		Selector: &storageV1.DownloadFileRequest_DownloadUrl{DownloadUrl: ts.URL + "/missing"},
	})
	assert.Error(t, err)
}

// --- PaymentTransactionService extra coverage ---

type stubAppPayTxClientExtra struct {
	paymentV1.PaymentTransactionServiceClient
	intentResp *paymentV1.CreatePaymentIntentResponse
}

func (c *stubAppPayTxClientExtra) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*paymentV1.ListPaymentTransactionResponse, error) {
	return &paymentV1.ListPaymentTransactionResponse{}, nil
}
func (c *stubAppPayTxClientExtra) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*paymentV1.CountPaymentTransactionResponse, error) {
	return &paymentV1.CountPaymentTransactionResponse{Count: 2}, nil
}
func (c *stubAppPayTxClientExtra) Get(context.Context, *paymentV1.GetPaymentTransactionRequest, ...grpc.CallOption) (*paymentV1.PaymentTransaction, error) {
	return &paymentV1.PaymentTransaction{}, nil
}
func (c *stubAppPayTxClientExtra) CreatePaymentIntent(context.Context, *paymentV1.CreatePaymentIntentRequest, ...grpc.CallOption) (*paymentV1.CreatePaymentIntentResponse, error) {
	return c.intentResp, nil
}

type stubAppPayChannelCfgClient struct {
	paymentV1.PaymentChannelConfigServiceClient
	err error
}

func (c *stubAppPayChannelCfgClient) ResolveEnabledChannel(context.Context, *paymentV1.ResolveEnabledChannelRequest, ...grpc.CallOption) (*paymentV1.PaymentChannelConfig, error) {
	return nil, c.err
}

func TestAppPaymentTransactionService_ExtraCoverage(t *testing.T) {
	bctx := newTestAppCtx()
	txCli := &stubAppPayTxClientExtra{
		intentResp: &paymentV1.CreatePaymentIntentResponse{
			Transaction: &paymentV1.PaymentTransaction{
				Id:       trans.Ptr(int64(77)),
				Status:   paymentV1.PaymentTransaction_PENDING.Enum(),
				Amount:   trans.Ptr(int64(1000)),
				Currency: trans.Ptr("CNY"),
			},
			Channel: &paymentV1.PaymentChannelConfig{
				Id:      trans.Ptr(int64(1)),
				Channel: paymentV1.PaymentChannelType_PAYMENT_CHANNEL_MOCK.Enum(),
			},
			Subject: "order-77",
		},
	}
	chCli := &stubAppPayChannelCfgClient{err: errors.New("no channel")}
	svc := NewPaymentTransactionService(bctx, txCli, chCli)
	ctx := newAuthedCtx(10, 1)

	_, err := svc.List(ctx, &paginationV1.PagingRequest{})
	assert.NoError(t, err)
	cnt, err := svc.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Equal(t, int64(2), cnt.GetCount())
	_, err = svc.Get(ctx, &paymentV1.GetPaymentTransactionRequest{})
	assert.NoError(t, err)

	// CreatePaymentIntent guards + MOCK success
	_, err = svc.CreatePaymentIntent(ctx, nil)
	assert.Error(t, err)
	_, err = svc.CreatePaymentIntent(context.Background(), &paymentV1.CreatePaymentIntentRequest{OrderId: 1, ChannelId: 1})
	assert.Error(t, err)
	out, err := svc.CreatePaymentIntent(ctx, &paymentV1.CreatePaymentIntentRequest{OrderId: 1, ChannelId: 1})
	require.NoError(t, err)
	assert.Equal(t, paymentV1.PayType_PAY_TYPE_MOCK, out.GetPayType())
	assert.Equal(t, int64(77), out.GetTransactionId())

	// HandleNotify
	status, _ := svc.HandleNotify(ctx, "unknown", nil)
	assert.Equal(t, http.StatusNotFound, status)
	status, _ = svc.HandleNotify(ctx, "alipay", nil)
	assert.Equal(t, http.StatusInternalServerError, status)

	// Helpers
	st, body := svc.ackNotify(paymentV1.PaymentChannelType_PAYMENT_CHANNEL_ALIPAY_PAGE)
	assert.Equal(t, 200, st)
	assert.Equal(t, "success", body)
	st, body = svc.ackNotify(paymentV1.PaymentChannelType_PAYMENT_CHANNEL_WECHAT_NATIVE)
	assert.Equal(t, 200, st)
	assert.Contains(t, body, "SUCCESS")
	st, _ = svc.ackNotify(paymentV1.PaymentChannelType_PAYMENT_CHANNEL_MOCK)
	assert.Equal(t, 200, st)

	st, body = svc.failNotify(paymentV1.PaymentChannelType_PAYMENT_CHANNEL_ALIPAY_PAGE, "err")
	assert.Equal(t, 500, st)
	assert.Equal(t, "failure", body)
	st, body = svc.failNotify(paymentV1.PaymentChannelType_PAYMENT_CHANNEL_WECHAT_H5, "err")
	assert.Equal(t, 500, st)
	assert.Contains(t, body, "FAIL")
	st, _ = svc.failNotify(paymentV1.PaymentChannelType_PAYMENT_CHANNEL_MOCK, "err")
	assert.Equal(t, 500, st)

	assert.Equal(t, "127.0.0.1", clientIPFromContext(context.Background()))
	assert.Equal(t, "alipay", channelSlug(paymentV1.PaymentChannelType_PAYMENT_CHANNEL_ALIPAY_PAGE))
	assert.Equal(t, "wechat", channelSlug(paymentV1.PaymentChannelType_PAYMENT_CHANNEL_WECHAT_NATIVE))
	assert.Equal(t, "wechat-h5", channelSlug(paymentV1.PaymentChannelType_PAYMENT_CHANNEL_WECHAT_H5))
	assert.Equal(t, "mock", channelSlug(paymentV1.PaymentChannelType_PAYMENT_CHANNEL_MOCK))

	_, ok := channelTypeBySlug("alipay")
	assert.True(t, ok)
	_, ok = channelTypeBySlug("wechat")
	assert.True(t, ok)
	_, ok = channelTypeBySlug("wechat-h5")
	assert.True(t, ok)
	_, ok = channelTypeBySlug("mock")
	assert.False(t, ok)

	t.Setenv(envPaymentNotifyBaseURL, "")
	assert.Contains(t, svc.notifyURL(paymentV1.PaymentChannelType_PAYMENT_CHANNEL_ALIPAY_PAGE), "http://localhost:10700/app/v1/payments/notify/alipay")
}
