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
	"google.golang.org/protobuf/types/known/emptypb"

	aiV1 "go-wind-shop/api/gen/go/ai/service/v1"
	authenticationV1 "go-wind-shop/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-shop/api/gen/go/identity/service/v1"
	redisCacheV1 "go-wind-shop/api/gen/go/redis_cache/service/v1"
	serverMonitorV1 "go-wind-shop/api/gen/go/server_monitor/service/v1"
	storageV1 "go-wind-shop/api/gen/go/storage/service/v1"
	taskV1 "go-wind-shop/api/gen/go/task/service/v1"
	translatorV1 "go-wind-shop/api/gen/go/translator/service/v1"
	"go-wind-shop/pkg/middleware/auth"
	"go-wind-shop/pkg/sseevent"
)

// --- Shared small stubs ---

type stubAdminUserProfileClient struct {
	identityV1.UserServiceClient
	lastUpdate *identityV1.UpdateUserRequest
}

func (c *stubAdminUserProfileClient) Get(_ context.Context, req *identityV1.GetUserRequest, _ ...grpc.CallOption) (*identityV1.User, error) {
	return &identityV1.User{Id: trans.Ptr(req.GetId())}, nil
}
func (c *stubAdminUserProfileClient) Update(_ context.Context, req *identityV1.UpdateUserRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	c.lastUpdate = req
	return &emptypb.Empty{}, nil
}

type stubAdminCredClient struct {
	authenticationV1.UserCredentialServiceClient
	lastChange *authenticationV1.ChangeCredentialRequest
}

func (c *stubAdminCredClient) ChangeCredential(_ context.Context, req *authenticationV1.ChangeCredentialRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	c.lastChange = req
	return &emptypb.Empty{}, nil
}

type stubTranslator struct {
	err error
}

func (t *stubTranslator) Translate(s, _, _ string) (string, error) {
	if t.err != nil {
		return "", t.err
	}
	return "TR:" + s, nil
}
func (t *stubTranslator) Detect(string) (string, error) { return "en", nil }

type stubTokenChecker struct {
	valid   bool
	payload *authenticationV1.UserTokenPayload
}

func (c *stubTokenChecker) IsValidAccessToken(context.Context, string, bool) (bool, *authenticationV1.UserTokenPayload) {
	return c.valid, c.payload
}
func (c *stubTokenChecker) IsBlockedAccessToken(context.Context, string) bool { return false }

type stubBackupArchiveClient struct {
	taskV1.BackupArchiveServiceClient
	dlResp *taskV1.DownloadBackupArchiveResponse
	dlErr  error
}

func (c *stubBackupArchiveClient) ListBackupArchives(context.Context, *taskV1.ListBackupArchivesRequest, ...grpc.CallOption) (*taskV1.ListBackupArchivesResponse, error) {
	return &taskV1.ListBackupArchivesResponse{}, nil
}
func (c *stubBackupArchiveClient) VerifyBackupArchive(context.Context, *taskV1.VerifyBackupArchiveRequest, ...grpc.CallOption) (*taskV1.VerifyBackupArchiveResponse, error) {
	return &taskV1.VerifyBackupArchiveResponse{}, nil
}
func (c *stubBackupArchiveClient) TriggerBackupArchive(context.Context, *taskV1.TriggerBackupArchiveRequest, ...grpc.CallOption) (*taskV1.TriggerBackupArchiveResponse, error) {
	return &taskV1.TriggerBackupArchiveResponse{}, nil
}
func (c *stubBackupArchiveClient) DeleteBackupArchive(context.Context, *taskV1.DeleteBackupArchiveRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (c *stubBackupArchiveClient) DownloadBackupArchive(context.Context, *taskV1.DownloadBackupArchiveRequest, ...grpc.CallOption) (*taskV1.DownloadBackupArchiveResponse, error) {
	return c.dlResp, c.dlErr
}

type stubAdminAiStream struct {
	grpc.ClientStream
	frames []*aiV1.ChatStreamFrame
	idx    int
}

func (s *stubAdminAiStream) Recv() (*aiV1.ChatStreamFrame, error) {
	if s.idx >= len(s.frames) {
		return nil, io.EOF
	}
	f := s.frames[s.idx]
	s.idx++
	return f, nil
}
func (s *stubAdminAiStream) Header() (metadata.MD, error) { return nil, nil }
func (s *stubAdminAiStream) Trailer() metadata.MD         { return nil }
func (s *stubAdminAiStream) CloseSend() error             { return nil }
func (s *stubAdminAiStream) Context() context.Context     { return context.Background() }

type stubAdminAiChatClient struct {
	aiV1.AiChatServiceClient
	stream grpc.ServerStreamingClient[aiV1.ChatStreamFrame]
}

func (c *stubAdminAiChatClient) Chat(context.Context, *aiV1.ChatRequest, ...grpc.CallOption) (grpc.ServerStreamingClient[aiV1.ChatStreamFrame], error) {
	return c.stream, nil
}
func (c *stubAdminAiChatClient) Generate(context.Context, *aiV1.GenerateRequest, ...grpc.CallOption) (*aiV1.GenerateResponse, error) {
	return &aiV1.GenerateResponse{Text: "ok"}, nil
}

type stubAdminAiAuthClient struct {
	authenticationV1.AuthenticationServiceClient
	tokens *authenticationV1.GetAccessTokensResponse
	err    error
}

func (c *stubAdminAiAuthClient) GetAccessTokens(context.Context, *authenticationV1.GetAccessTokensRequest, ...grpc.CallOption) (*authenticationV1.GetAccessTokensResponse, error) {
	return c.tokens, c.err
}

type recordingAdminPublisher struct {
	events []string
}

func (p *recordingAdminPublisher) Publish(_ context.Context, _ sse.StreamID, ev *sse.Event) {
	p.events = append(p.events, string(ev.Event))
}

type stubAdminAiAgentClient struct {
	aiV1.AiAgentServiceClient
}

func (c *stubAdminAiAgentClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*aiV1.ListAiAgentAppsResponse, error) {
	return &aiV1.ListAiAgentAppsResponse{}, nil
}
func (c *stubAdminAiAgentClient) Get(context.Context, *aiV1.GetAiAgentAppRequest, ...grpc.CallOption) (*aiV1.AiAgentApp, error) {
	return &aiV1.AiAgentApp{}, nil
}
func (c *stubAdminAiAgentClient) Create(context.Context, *aiV1.CreateAiAgentAppRequest, ...grpc.CallOption) (*aiV1.AiAgentApp, error) {
	return &aiV1.AiAgentApp{}, nil
}
func (c *stubAdminAiAgentClient) Update(context.Context, *aiV1.UpdateAiAgentAppRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (c *stubAdminAiAgentClient) Delete(context.Context, *aiV1.DeleteAiAgentAppRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (c *stubAdminAiAgentClient) ApproveRun(context.Context, *aiV1.ApproveAgentRunRequest, ...grpc.CallOption) (*aiV1.AiAgentRun, error) {
	return &aiV1.AiAgentRun{}, nil
}
func (c *stubAdminAiAgentClient) Run(context.Context, *aiV1.RunAiAgentAppRequest, ...grpc.CallOption) (*aiV1.AiAgentRun, error) {
	return &aiV1.AiAgentRun{}, nil
}
func (c *stubAdminAiAgentClient) ListRuns(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*aiV1.ListAiAgentRunsResponse, error) {
	return &aiV1.ListAiAgentRunsResponse{}, nil
}
func (c *stubAdminAiAgentClient) GetRun(context.Context, *aiV1.GetAiAgentRunRequest, ...grpc.CallOption) (*aiV1.AiAgentRun, error) {
	return &aiV1.AiAgentRun{}, nil
}

type stubServerMonCli struct{ serverMonitorV1.ServerMonitorServiceClient }

func (c *stubServerMonCli) Get(context.Context, *serverMonitorV1.GetServerMonitorRequest, ...grpc.CallOption) (*serverMonitorV1.ServerMonitorInfo, error) {
	return &serverMonitorV1.ServerMonitorInfo{}, nil
}

type stubRedisMonCli struct{ redisCacheV1.RedisCacheMonitorServiceClient }

func (c *stubRedisMonCli) Get(context.Context, *redisCacheV1.GetRedisCacheMonitorRequest, ...grpc.CallOption) (*redisCacheV1.RedisCacheMonitorInfo, error) {
	return &redisCacheV1.RedisCacheMonitorInfo{}, nil
}

// --- Tests ---

func TestAdminUserProfileAndTranslatorAndMonitors(t *testing.T) {
	bctx, _, unauthCtx := newGenAdminCtx()
	ctx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{
		UserId:   42,
		Username: trans.Ptr("admin"),
		TenantId: trans.Ptr(int64(0)),
	})

	// UserProfileService
	uCli := &stubAdminUserProfileClient{}
	cCli := &stubAdminCredClient{}
	upSvc := NewUserProfileService(bctx, uCli, nil, nil, nil, nil, cCli)
	_, err := upSvc.GetUser(unauthCtx, &emptypb.Empty{})
	assert.Error(t, err)
	u, err := upSvc.GetUser(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	assert.Equal(t, int64(42), u.GetId())
	_, err = upSvc.UpdateUser(ctx, &identityV1.UpdateUserRequest{Data: &identityV1.User{}})
	require.NoError(t, err)
	assert.Equal(t, int64(42), uCli.lastUpdate.GetId())
	_, err = upSvc.ChangePassword(ctx, &identityV1.ChangePasswordRequest{OldPassword: "a", NewPassword: "b"})
	require.NoError(t, err)
	assert.Equal(t, "admin", cCli.lastChange.GetIdentifier())

	// TranslatorService
	tr := &stubTranslator{}
	trSvc := NewTranslatorService(bctx, tr)
	resp, err := trSvc.Translate(ctx, &translatorV1.TranslateRequest{Content: trans.Ptr("hello `code`")})
	require.NoError(t, err)
	assert.Contains(t, resp.GetTranslatedContent(), "`code`")
	tr.err = errors.New("fail")
	_, err = trSvc.Translate(ctx, &translatorV1.TranslateRequest{Content: trans.Ptr("hello")})
	assert.Error(t, err)

	// MonitorDashboards
	smSvc := NewServerMonitorService(bctx, &stubServerMonCli{})
	_, err = smSvc.Get(ctx, &serverMonitorV1.GetServerMonitorRequest{})
	assert.NoError(t, err)
	rmSvc := NewRedisCacheMonitorService(bctx, &stubRedisMonCli{})
	_, err = rmSvc.Get(ctx, &redisCacheV1.GetRedisCacheMonitorRequest{})
	assert.NoError(t, err)
}

func TestAdminBackupArchiveService_Coverage(t *testing.T) {
	bctx, ctx, _ := newGenAdminCtx()
	cli := &stubBackupArchiveClient{
		dlResp: &taskV1.DownloadBackupArchiveResponse{File: []byte("gz")},
	}
	checker := &stubTokenChecker{
		valid:   true,
		payload: &authenticationV1.UserTokenPayload{UserId: 1, TenantId: trans.Ptr(int64(0))},
	}
	svc := NewBackupArchiveService(bctx, cli, checker)

	_, err := svc.ListBackupArchives(ctx, &taskV1.ListBackupArchivesRequest{})
	assert.NoError(t, err)
	_, err = svc.VerifyBackupArchive(ctx, &taskV1.VerifyBackupArchiveRequest{})
	assert.NoError(t, err)
	_, err = svc.TriggerBackupArchive(ctx, &taskV1.TriggerBackupArchiveRequest{})
	assert.NoError(t, err)
	_, err = svc.DeleteBackupArchive(ctx, &taskV1.DeleteBackupArchiveRequest{})
	assert.NoError(t, err)

	// ServeDownload: missing auth -> 401
	rec := httptest.NewRecorder()
	_ = svc.ServeDownload(rec, httptest.NewRequest(http.MethodGet, "/dl?key=k1", nil))
	assert.Equal(t, http.StatusUnauthorized, rec.Code)

	// Tenant user -> 403
	checker.payload = &authenticationV1.UserTokenPayload{UserId: 2, TenantId: trans.Ptr(int64(5))}
	req := httptest.NewRequest(http.MethodGet, "/dl?key=k1", nil)
	req.Header.Set("Authorization", "Bearer tok")
	rec = httptest.NewRecorder()
	_ = svc.ServeDownload(rec, req)
	assert.Equal(t, http.StatusForbidden, rec.Code)

	// Platform admin missing key -> 400
	checker.payload = &authenticationV1.UserTokenPayload{UserId: 1, TenantId: trans.Ptr(int64(0))}
	req = httptest.NewRequest(http.MethodGet, "/dl", nil)
	req.Header.Set("Authorization", "Bearer tok")
	rec = httptest.NewRecorder()
	_ = svc.ServeDownload(rec, req)
	assert.Equal(t, http.StatusBadRequest, rec.Code)

	// Platform admin download error -> 502
	cli.dlErr = errors.New("boom")
	req = httptest.NewRequest(http.MethodGet, "/dl?key=k1", nil)
	req.Header.Set("Authorization", "Bearer tok")
	rec = httptest.NewRecorder()
	_ = svc.ServeDownload(rec, req)
	assert.Equal(t, http.StatusBadGateway, rec.Code)

	// Platform admin success -> 200
	cli.dlErr = nil
	req = httptest.NewRequest(http.MethodGet, "/dl?key=k1", nil)
	req.Header.Set("Authorization", "Bearer tok")
	rec = httptest.NewRecorder()
	_ = svc.ServeDownload(rec, req)
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "gz", rec.Body.String())
}

func TestAdminAiChatAndAgentServices_Coverage(t *testing.T) {
	bctx, ctx, unauthCtx := newGenAdminCtx()
	aiCli := &stubAdminAiChatClient{}
	authCli := &stubAdminAiAuthClient{
		tokens: &authenticationV1.GetAccessTokensResponse{AccessTokens: []string{"s1"}},
	}
	pub := &recordingAdminPublisher{}
	chatSvc := NewAiChatService(bctx, aiCli, authCli)
	chatSvc.RegisterAiChatPublisher(nil)
	chatSvc.RegisterAiChatPublisher(pub)

	_, err := chatSvc.Chat(unauthCtx, &aiV1.ChatRequest{})
	assert.Error(t, err)
	aiCli.stream = &stubAdminAiStream{
		frames: []*aiV1.ChatStreamFrame{
			{Frame: &aiV1.ChatStreamFrame_Chunk{Chunk: &aiV1.ChatChunkEvent{}}},
			{Frame: &aiV1.ChatStreamFrame_Tool{Tool: &aiV1.ChatToolEvent{}}},
			{Frame: &aiV1.ChatStreamFrame_Done{Done: &aiV1.ChatResponse{}}},
		},
	}
	_, err = chatSvc.Chat(ctx, &aiV1.ChatRequest{})
	require.NoError(t, err)
	assert.Equal(t, []string{sseEventAIChatChunk, sseEventAIChatTool}, pub.events)

	aiCli.stream = &stubAdminAiStream{}
	_, err = chatSvc.Chat(ctx, &aiV1.ChatRequest{})
	assert.Error(t, err)

	_, err = chatSvc.Generate(unauthCtx, &aiV1.GenerateRequest{})
	assert.Error(t, err)
	gen, err := chatSvc.Generate(ctx, &aiV1.GenerateRequest{})
	require.NoError(t, err)
	assert.Equal(t, "ok", gen.GetText())

	// AiAgentService + SSE helper
	agSvc := NewAiAgentService(bctx, &stubAdminAiAgentClient{})
	agSvc.StartAgentRunSubscriber(nil, authCli)
	agSvc.pushAgentRunFrames(ctx, authCli, sseevent.AgentRunEvent{UserID: 1})
	agSvc.RegisterAiAgentRunPublisher(pub)
	agSvc.pushAgentRunFrames(ctx, authCli, sseevent.AgentRunEvent{UserID: 1, Frame: []byte(`{}`)})

	_, _ = agSvc.List(ctx, &paginationV1.PagingRequest{})
	_, _ = agSvc.Get(ctx, &aiV1.GetAiAgentAppRequest{})
	_, _ = agSvc.Create(ctx, &aiV1.CreateAiAgentAppRequest{})
	_, _ = agSvc.Update(ctx, &aiV1.UpdateAiAgentAppRequest{})
	_, _ = agSvc.Delete(ctx, &aiV1.DeleteAiAgentAppRequest{})
	_, _ = agSvc.ApproveRun(ctx, &aiV1.ApproveAgentRunRequest{})
	_, _ = agSvc.Run(ctx, &aiV1.RunAiAgentAppRequest{})
	_, _ = agSvc.ListRuns(ctx, &paginationV1.PagingRequest{})
	_, _ = agSvc.GetRun(ctx, &aiV1.GetAiAgentRunRequest{})
}

func TestAdminFileTransferService_Coverage(t *testing.T) {
	bctx, ctx, unauthCtx := newGenAdminCtx()
	svc := NewFileTransferService(bctx, nil, nil)

	// parseKey + hashFileContent
	assert.NotEmpty(t, svc.hashFileContent([]byte("abc")))
	d, n, e := parseKey("")
	assert.Equal(t, "", d+n+e)
	d, n, e = parseKey("/dir/")
	assert.Equal(t, "dir", d)
	assert.Equal(t, "", n+e)
	d, n, e = parseKey("/.gitignore")
	assert.Equal(t, ".gitignore", n)
	assert.Equal(t, "", e)
	d, n, e = parseKey("a/file.JPG")
	assert.Equal(t, "a", d)
	assert.Equal(t, "file", n)
	assert.Equal(t, "jpg", e)

	// Guards
	_, err := svc.UploadFile(ctx, &storageV1.UploadFileRequest{})
	assert.Error(t, err)
	_, err = svc.UploadFile(ctx, &storageV1.UploadFileRequest{Source: &storageV1.UploadFileRequest_File{File: []byte("x")}})
	assert.Error(t, err)
	_, err = svc.UploadFile(ctx, &storageV1.UploadFileRequest{StorageObject: &storageV1.StorageObject{}, Source: &storageV1.UploadFileRequest_File{File: []byte("x")}})
	assert.Error(t, err)
	_, err = svc.UploadFile(ctx, &storageV1.UploadFileRequest{StorageObject: &storageV1.StorageObject{}, Mime: trans.Ptr("text/plain"), Source: &storageV1.UploadFileRequest_File{File: []byte("x")}})
	assert.Error(t, err)
	_, err = svc.UploadFile(unauthCtx, &storageV1.UploadFileRequest{StorageObject: &storageV1.StorageObject{}, Mime: trans.Ptr("text/plain"), SourceFileName: trans.Ptr("a.txt"), Source: &storageV1.UploadFileRequest_File{File: []byte("x")}})
	assert.Error(t, err)
	_, err = svc.UploadFile(ctx, &storageV1.UploadFileRequest{Source: &storageV1.UploadFileRequest_Presign{Presign: &storageV1.PresignOption{}}})
	assert.Error(t, err)

	// DownloadFile
	_, err = svc.DownloadFile(ctx, &storageV1.DownloadFileRequest{})
	assert.Error(t, err)
	_, err = svc.DownloadFile(ctx, &storageV1.DownloadFileRequest{Selector: &storageV1.DownloadFileRequest_DownloadUrl{DownloadUrl: ""}})
	assert.Error(t, err)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/ok" {
			_, _ = w.Write([]byte("ok-data"))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer ts.Close()

	dl, err := svc.DownloadFile(ctx, &storageV1.DownloadFileRequest{Selector: &storageV1.DownloadFileRequest_DownloadUrl{DownloadUrl: ts.URL + "/ok"}})
	require.NoError(t, err)
	assert.Equal(t, []byte("ok-data"), dl.GetFile())
	_, err = svc.DownloadFile(ctx, &storageV1.DownloadFileRequest{Selector: &storageV1.DownloadFileRequest_DownloadUrl{DownloadUrl: ts.URL + "/404"}})
	assert.Error(t, err)
}
