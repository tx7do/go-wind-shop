package service

import (
	"bytes"
	"compress/gzip"
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	entCrud "github.com/tx7do/go-crud/entgo"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"

	aiV1 "go-wind-shop/api/gen/go/ai/service/v1"
	permissionV1 "go-wind-shop/api/gen/go/permission/service/v1"
	taskV1 "go-wind-shop/api/gen/go/task/service/v1"
	"go-wind-shop/app/core/service/internal/data"
	"go-wind-shop/app/core/service/internal/data/ent"
	"go-wind-shop/app/core/service/internal/data/ent/aiprovider"
	"go-wind-shop/app/core/service/internal/data/ent/menu"
	"go-wind-shop/pkg/oss"
	"go-wind-shop/pkg/task"
)

// ── Minimal in-process stub database/sql/driver for Postgres raw SQL tests ──

type stubQueryResult struct {
	cols []string
	rows [][]driver.Value
	err  error
}

type stubDBHandler struct {
	mu      sync.Mutex
	onQuery func(query string, args []driver.NamedValue) stubQueryResult
	onExec  func(query string, args []driver.NamedValue) (driver.Result, error)
}

var (
	stubDriverOnce sync.Once
	stubRegistry   sync.Map
	stubSeq        int64
)

type stubSQLDriver struct{}

func (stubSQLDriver) Open(name string) (driver.Conn, error) {
	h, ok := stubRegistry.Load(name)
	if !ok {
		return nil, fmt.Errorf("stub handler %q not found", name)
	}
	return &stubConn{h: h.(*stubDBHandler)}, nil
}

type stubConn struct{ h *stubDBHandler }

func (c *stubConn) Prepare(query string) (driver.Stmt, error) { return nil, errors.New("unsupported") }
func (c *stubConn) Close() error                              { return nil }
func (c *stubConn) Begin() (driver.Tx, error)                 { return &stubTx{}, nil }
func (c *stubConn) BeginTx(context.Context, driver.TxOptions) (driver.Tx, error) {
	return &stubTx{}, nil
}

func (c *stubConn) ExecContext(_ context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	c.h.mu.Lock()
	fn := c.h.onExec
	c.h.mu.Unlock()
	if fn != nil {
		return fn(query, args)
	}
	return driver.RowsAffected(1), nil
}

func (c *stubConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	c.h.mu.Lock()
	fn := c.h.onQuery
	c.h.mu.Unlock()
	if fn == nil {
		return &stubRows{}, nil
	}
	res := fn(query, args)
	if res.err != nil {
		return nil, res.err
	}
	return &stubRows{cols: res.cols, rows: res.rows}, nil
}

type stubTx struct{}

func (stubTx) Commit() error   { return nil }
func (stubTx) Rollback() error { return nil }

type stubRows struct {
	cols []string
	rows [][]driver.Value
	idx  int
}

func (r *stubRows) Columns() []string { return r.cols }
func (r *stubRows) Close() error      { return nil }
func (r *stubRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.rows) {
		return io.EOF
	}
	copy(dest, r.rows[r.idx])
	r.idx++
	return nil
}

func openStubDB(t *testing.T, h *stubDBHandler) *sql.DB {
	t.Helper()
	stubDriverOnce.Do(func() {
		sql.Register("cov_stub_pg", stubSQLDriver{})
	})
	name := fmt.Sprintf("stub_%d", atomic.AddInt64(&stubSeq, 1))
	stubRegistry.Store(name, h)
	t.Cleanup(func() { stubRegistry.Delete(name) })
	db, err := sql.Open("cov_stub_pg", name)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	return db
}

// ── BackupArchiveService with fake MinIO httptest server ──

type fakeMinIOStore struct {
	mu           sync.Mutex
	bucketExists bool
	objects      map[string][]byte
	modTimes     map[string]time.Time
}

func newFakeMinIOClient(t *testing.T, store *fakeMinIOStore) *oss.MinIOClient {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := strings.TrimPrefix(r.URL.Path, "/")
		store.mu.Lock()
		defer store.mu.Unlock()

		switch r.Method {
		case http.MethodHead:
			if !strings.Contains(p, "/") {
				if store.bucketExists {
					w.WriteHeader(http.StatusOK)
				} else {
					w.WriteHeader(http.StatusNotFound)
				}
				return
			}
			key := strings.TrimPrefix(p, backupBucket+"/")
			if dataBytes, ok := store.objects[key]; ok {
				w.Header().Set("Content-Type", "application/gzip")
				w.Header().Set("Content-Length", fmt.Sprintf("%d", len(dataBytes)))
				w.Header().Set("ETag", `"etag-1"`)
				w.Header().Set("Last-Modified", store.modTimes[key].UTC().Format(http.TimeFormat))
				w.WriteHeader(http.StatusOK)
				return
			}
			w.WriteHeader(http.StatusNotFound)

		case http.MethodPut:
			if !strings.Contains(p, "/") {
				store.bucketExists = true
				w.WriteHeader(http.StatusOK)
				return
			}
			body, _ := io.ReadAll(r.Body)
			if strings.Contains(r.Header.Get("X-Amz-Content-Sha256"), "STREAMING-") {
				var decoded []byte
				rest := body
				for len(rest) > 0 {
					idx := bytes.Index(rest, []byte("\r\n"))
					if idx < 0 {
						break
					}
					hdr := string(rest[:idx])
					if semi := strings.IndexByte(hdr, ';'); semi >= 0 {
						hdr = hdr[:semi]
					}
					var sz int
					if _, err := fmt.Sscanf(hdr, "%x", &sz); err != nil || sz == 0 {
						break
					}
					rest = rest[idx+2:]
					if len(rest) < sz {
						break
					}
					decoded = append(decoded, rest[:sz]...)
					rest = rest[sz:]
					if bytes.HasPrefix(rest, []byte("\r\n")) {
						rest = rest[2:]
					}
				}
				body = decoded
			}
			key := strings.TrimPrefix(p, backupBucket+"/")
			store.objects[key] = body
			store.modTimes[key] = time.Now().UTC()
			w.Header().Set("ETag", `"etag-put"`)
			w.WriteHeader(http.StatusOK)

		case http.MethodDelete:
			key := strings.TrimPrefix(p, backupBucket+"/")
			delete(store.objects, key)
			delete(store.modTimes, key)
			w.WriteHeader(http.StatusNoContent)

		case http.MethodGet:
			if r.URL.Query().Has("location") {
				w.Header().Set("Content-Type", "application/xml")
				_, _ = w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?><LocationConstraint>us-east-1</LocationConstraint>`))
				return
			}
			if r.URL.Query().Get("list-type") == "2" {
				w.Header().Set("Content-Type", "application/xml")
				var sb strings.Builder
				sb.WriteString(`<?xml version="1.0" encoding="UTF-8"?><ListBucketResult><Name>backups</Name><IsTruncated>false</IsTruncated>`)
				for k, v := range store.objects {
					lm := store.modTimes[k].UTC().Format("2006-01-02T15:04:05.000Z")
					fmt.Fprintf(&sb, `<Contents><Key>%s</Key><LastModified>%s</LastModified><ETag>"e"</ETag><Size>%d</Size></Contents>`, k, lm, len(v))
				}
				sb.WriteString(`</ListBucketResult>`)
				_, _ = w.Write([]byte(sb.String()))
				return
			}
			key := strings.TrimPrefix(p, backupBucket+"/")
			if dataBytes, ok := store.objects[key]; ok {
				w.Header().Set("Content-Type", "application/gzip")
				w.Header().Set("Content-Length", fmt.Sprintf("%d", len(dataBytes)))
				w.Header().Set("ETag", `"etag-get"`)
				w.Header().Set("Last-Modified", store.modTimes[key].UTC().Format(http.TimeFormat))
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write(dataBytes)
				return
			}
			w.WriteHeader(http.StatusNotFound)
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
				AccessKey: "minioadmin",
				SecretKey: "minioadmin",
				UseSsl:    false,
			},
		},
	}
	bCtx := newTestBootstrapContext()
	mc := oss.NewMinIoClient(cfg, bCtx.GetLogger())
	require.NotNil(t, mc)
	require.NotNil(t, mc.GetClient())
	return mc
}

func makeGzipBytes(t *testing.T, raw []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	gw := gzip.NewWriter(&buf)
	_, err := gw.Write(raw)
	require.NoError(t, err)
	require.NoError(t, gw.Close())
	return buf.Bytes()
}

func TestBackupArchiveService_FullLifecycleWithFakeMinIO(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()
	backupRepo := data.NewBackupRepo(bCtx, env.entClient)

	store := &fakeMinIOStore{
		bucketExists: false,
		objects:      map[string][]byte{},
		modTimes:     map[string]time.Time{},
	}
	mc := newFakeMinIOClient(t, store)
	svc := NewBackupArchiveService(bCtx, backupRepo, mc)

	// List when bucket doesn't exist yet -> empty
	listResp, err := svc.ListBackupArchives(env.ctx, &taskV1.ListBackupArchivesRequest{})
	require.NoError(t, err)
	assert.True(t, listResp.GetSummary().GetStorageConfigured())
	assert.Empty(t, listResp.GetItems())

	// Trigger with invalid name
	_, err = svc.TriggerBackupArchive(env.ctx, &taskV1.TriggerBackupArchiveRequest{Name: trans.Ptr("bad name/!")})
	assert.Error(t, err)

	// Trigger valid backup (creates bucket + uploads gzip)
	trigResp, err := svc.TriggerBackupArchive(env.ctx, &taskV1.TriggerBackupArchiveRequest{Name: trans.Ptr("nightly")})
	require.NoError(t, err)
	assert.Contains(t, trigResp.GetObjectKey(), "shop/")
	assert.Greater(t, trigResp.GetCompressedSize(), int64(0))

	// Seed an older backup object + malformed objects
	olderKey := "shop/2025/01/01/old-000000.json.gz"
	store.mu.Lock()
	store.objects[olderKey] = makeGzipBytes(t, []byte(`{"name":"old","exported_at":"2025-01-01T00:00:00Z","tables":{"users":"not-an-array"}}`))
	store.modTimes[olderKey] = time.Now().Add(-24 * time.Hour)
	store.objects["shop/bad.json.gz"] = []byte("not-gzip")
	store.modTimes["shop/bad.json.gz"] = time.Now().Add(-48 * time.Hour)
	store.objects["shop/badjson.json.gz"] = makeGzipBytes(t, []byte(`{invalid-json`))
	store.modTimes["shop/badjson.json.gz"] = time.Now().Add(-72 * time.Hour)
	store.objects["shop/empty.json.gz"] = []byte{}
	store.modTimes["shop/empty.json.gz"] = time.Now().Add(-96 * time.Hour)
	store.mu.Unlock()

	// List all + keyword filter
	listResp, err = svc.ListBackupArchives(env.ctx, &taskV1.ListBackupArchivesRequest{})
	require.NoError(t, err)
	assert.Equal(t, int32(5), listResp.GetSummary().GetTotalCount())
	assert.True(t, listResp.GetItems()[0].GetIsLatest())

	kwResp, err := svc.ListBackupArchives(env.ctx, &taskV1.ListBackupArchivesRequest{Keyword: trans.Ptr("nightly")})
	require.NoError(t, err)
	assert.Len(t, kwResp.GetItems(), 1)

	// Verify valid backup
	verResp, err := svc.VerifyBackupArchive(env.ctx, &taskV1.VerifyBackupArchiveRequest{Key: trigResp.GetObjectKey()})
	require.NoError(t, err)
	assert.True(t, verResp.GetValid(), "error: %s missing: %v", verResp.GetErrorMessage(), verResp.GetMissingTables())
	assert.NotEmpty(t, verResp.GetSha256())

	// Verify missing tables / invalid table json
	verOld, err := svc.VerifyBackupArchive(env.ctx, &taskV1.VerifyBackupArchiveRequest{Key: olderKey})
	require.NoError(t, err)
	assert.False(t, verOld.GetValid())
	assert.NotEmpty(t, verOld.GetMissingTables())

	// Verify invalid gzip
	verBadGz, err := svc.VerifyBackupArchive(env.ctx, &taskV1.VerifyBackupArchiveRequest{Key: "shop/bad.json.gz"})
	require.NoError(t, err)
	assert.False(t, verBadGz.GetValid())
	assert.Contains(t, verBadGz.GetErrorMessage(), "invalid gzip")

	// Verify invalid json
	verBadJSON, err := svc.VerifyBackupArchive(env.ctx, &taskV1.VerifyBackupArchiveRequest{Key: "shop/badjson.json.gz"})
	require.NoError(t, err)
	assert.False(t, verBadJSON.GetValid())
	assert.Contains(t, verBadJSON.GetErrorMessage(), "invalid json")

	// Verify empty
	verEmpty, err := svc.VerifyBackupArchive(env.ctx, &taskV1.VerifyBackupArchiveRequest{Key: "shop/empty.json.gz"})
	require.NoError(t, err)
	assert.False(t, verEmpty.GetValid())
	assert.Equal(t, "empty archive", verEmpty.GetErrorMessage())

	// Download valid + empty + bad key
	dlResp, err := svc.DownloadBackupArchive(env.ctx, &taskV1.DownloadBackupArchiveRequest{Key: trigResp.GetObjectKey()})
	require.NoError(t, err)
	assert.Equal(t, "application/gzip", dlResp.GetContentType())
	assert.NotEmpty(t, dlResp.GetFile())

	_, err = svc.DownloadBackupArchive(env.ctx, &taskV1.DownloadBackupArchiveRequest{Key: "shop/empty.json.gz"})
	assert.Error(t, err)
	_, err = svc.DownloadBackupArchive(env.ctx, &taskV1.DownloadBackupArchiveRequest{Key: "other/x.gz"})
	assert.Error(t, err)
	_, err = svc.VerifyBackupArchive(env.ctx, &taskV1.VerifyBackupArchiveRequest{Key: "other/x.gz"})
	assert.Error(t, err)

	// Delete latest rejected
	_, err = svc.DeleteBackupArchive(env.ctx, &taskV1.DeleteBackupArchiveRequest{Key: trigResp.GetObjectKey()})
	assert.Error(t, err)
	// Delete invalid key rejected
	_, err = svc.DeleteBackupArchive(env.ctx, &taskV1.DeleteBackupArchiveRequest{Key: "other/x.gz"})
	assert.Error(t, err)
	// Delete older succeeds
	_, err = svc.DeleteBackupArchive(env.ctx, &taskV1.DeleteBackupArchiveRequest{Key: olderKey})
	require.NoError(t, err)

	// Default name generation + trigger lock contention
	svc.triggerMu.Lock()
	_, err = svc.TriggerBackupArchive(env.ctx, &taskV1.TriggerBackupArchiveRequest{})
	svc.triggerMu.Unlock()
	assert.Error(t, err)

	trigAuto, err := svc.TriggerBackupArchive(env.ctx, &taskV1.TriggerBackupArchiveRequest{})
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(trigAuto.GetBackupName(), "manual-"))

	// Unconfigured repo error
	unconfSvc := NewBackupArchiveService(bCtx, nil, mc)
	_, err = unconfSvc.TriggerBackupArchive(env.ctx, &taskV1.TriggerBackupArchiveRequest{Name: trans.Ptr("x")})
	assert.Error(t, err)
}

// ── AiChatService.Chat server-streaming test ──

type fakeChatStream struct {
	grpc.ServerStream
	ctx    context.Context
	frames []*aiV1.ChatStreamFrame
}

func (f *fakeChatStream) Context() context.Context { return f.ctx }
func (f *fakeChatStream) Send(frame *aiV1.ChatStreamFrame) error {
	f.frames = append(f.frames, frame)
	return nil
}

func TestAiChatService_ChatStreamingAndGuards(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = fmt.Fprint(w, "data: {\"id\":\"chat-1\",\"object\":\"chat.completion.chunk\",\"created\":1,\"model\":\"gpt-4o-mini\",\"choices\":[{\"index\":0,\"delta\":{\"role\":\"assistant\",\"content\":\"Hello \"},\"finish_reason\":null}]}\n\n")
		_, _ = fmt.Fprint(w, "data: {\"id\":\"chat-1\",\"object\":\"chat.completion.chunk\",\"created\":1,\"model\":\"gpt-4o-mini\",\"choices\":[{\"index\":0,\"delta\":{\"content\":\"World\"},\"finish_reason\":\"stop\"}],\"usage\":{\"prompt_tokens\":5,\"completion_tokens\":2,\"total_tokens\":7}}\n\n")
		_, _ = fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer srv.Close()

	p := env.client.AiProvider.Create().
		SetName("StreamMock").
		SetModelType(aiprovider.ModelTypeCLOUD).
		SetAPIKey("sk-stream").
		SetBaseURL(srv.URL).
		SetModelName("gpt-4o-mini").
		SetSystemPrompt("You are helpful.").
		SetIsDefault(true).
		SetIsEnabled(true).
		SaveX(env.ctx)

	svc := NewAiChatService(
		bCtx,
		data.NewAiConversationRepo(bCtx, env.entClient),
		data.NewAiMessageRepo(bCtx, env.entClient),
		data.NewAiProviderRepo(bCtx, env.entClient),
		data.NewAiUsageLogRepo(bCtx, env.entClient),
		data.NewAiKnowledgeRepo(bCtx, env.entClient),
		data.NewConfigRepo(bCtx, env.entClient, nil),
		env.entClient,
	)

	// Empty content rejected
	stEmpty := &fakeChatStream{ctx: env.ctx}
	err := svc.Chat(&aiV1.ChatRequest{Content: trans.Ptr("")}, stEmpty)
	assert.Error(t, err)

	// Normal streaming chat (uses viewer fallback + explicit operator)
	st := &fakeChatStream{ctx: env.ctx}
	err = svc.Chat(&aiV1.ChatRequest{
		ProviderId:     trans.Ptr(p.ID),
		Content:        trans.Ptr("Hi there"),
		OperatorUserId: trans.Ptr(int64(42)),
	}, st)
	require.NoError(t, err)
	require.NotEmpty(t, st.frames)
	last := st.frames[len(st.frames)-1]
	require.NotNil(t, last.GetDone())
	assert.Equal(t, "Hello World", last.GetDone().GetMessage().GetContent())

	// Second turn reusing conversation + app channel
	convID := last.GetDone().GetConversation().GetId()
	st2 := &fakeChatStream{ctx: env.ctx}
	err = svc.Chat(&aiV1.ChatRequest{
		ConversationId: trans.Ptr(convID),
		Content:        trans.Ptr("Follow up"),
		Channel:        trans.Ptr(channelApp),
		OperatorUserId: trans.Ptr(int64(42)),
	}, st2)
	require.NoError(t, err)
	require.NotNil(t, st2.frames[len(st2.frames)-1].GetDone())
}

// ── AiContentService: GetSafetyInsights, IndexPostWorker, BuildPostSearchIndex, BuildMenuSearchIndex, SemanticSearch, RebuildSearchIndex ──

func TestAiContentService_SafetyInsights_StubPG(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()
	srv := newMockOpenAIServer(t, "Risk is moderate.")
	defer srv.Close()
	seedCloudProvider(t, env, srv.URL)

	h := &stubDBHandler{
		onQuery: func(query string, args []driver.NamedValue) stubQueryResult {
			switch {
			case strings.Contains(query, "sys_login_audit_logs"):
				return stubQueryResult{
					cols: []string{"username", "fails", "last_ip"},
					rows: [][]driver.Value{{"alice", int64(5), "1.2.3.4"}},
				}
			case strings.Contains(query, "SUM(CASE WHEN success = false"):
				return stubQueryResult{
					cols: []string{"user_id", "username", "total", "failed", "night"},
					rows: [][]driver.Value{{int64(1), "bob", int64(10), int64(4), int64(2)}},
				}
			case strings.Contains(query, "action IN ('DELETE','EXPORT','ASSIGN')"):
				return stubQueryResult{
					cols: []string{"username", "action", "resource_type", "created_at"},
					rows: [][]driver.Value{{"admin", "DELETE", "user", time.Now()}},
				}
			default:
				return stubQueryResult{}
			}
		},
	}
	stubDB := openStubDB(t, h)
	stubEC := entCrud.NewEntClient[*ent.Client](env.client, entsql.OpenDB(dialect.Postgres, stubDB))

	svc := NewAiContentService(
		bCtx,
		data.NewAiProviderRepo(bCtx, env.entClient),
		data.NewAiUsageLogRepo(bCtx, env.entClient),
		data.NewAiKnowledgeRepo(bCtx, env.entClient),
		stubEC,
		data.NewMenuRepo(bCtx, env.entClient),
		newTestRoleRepo(bCtx, env),
		newTestUserRepo(bCtx, env),
	)

	// Non-platform user forbidden
	_, err := svc.GetSafetyInsights(newUserCtx(1, 9), &aiV1.SafetyInsightsRequest{})
	assert.Error(t, err)

	// Platform user gets all 4 alert types + LLM summary (zh-CN default)
	resp, err := svc.GetSafetyInsights(env.ctx, &aiV1.SafetyInsightsRequest{})
	require.NoError(t, err)
	assert.Len(t, resp.GetAlerts(), 4)
	assert.Equal(t, "Risk is moderate.", resp.GetSummary())

	// English language path
	respEN, err := svc.GetSafetyInsights(env.ctx, &aiV1.SafetyInsightsRequest{Lang: trans.Ptr("en-US")})
	require.NoError(t, err)
	assert.Equal(t, "Risk is moderate.", respEN.GetSummary())

	// Query error paths
	h.onQuery = func(query string, _ []driver.NamedValue) stubQueryResult {
		if strings.Contains(query, "sys_login_audit_logs") {
			return stubQueryResult{err: errors.New("db fail")}
		}
		return stubQueryResult{}
	}
	_, err = svc.GetSafetyInsights(env.ctx, &aiV1.SafetyInsightsRequest{})
	assert.Error(t, err)

	h.onQuery = func(query string, _ []driver.NamedValue) stubQueryResult {
		if strings.Contains(query, "SUM(CASE WHEN success = false") {
			return stubQueryResult{err: errors.New("db fail")}
		}
		return stubQueryResult{}
	}
	_, err = svc.GetSafetyInsights(env.ctx, &aiV1.SafetyInsightsRequest{})
	assert.Error(t, err)

	h.onQuery = func(query string, _ []driver.NamedValue) stubQueryResult {
		if strings.Contains(query, "action IN ('DELETE','EXPORT','ASSIGN')") {
			return stubQueryResult{err: errors.New("db fail")}
		}
		return stubQueryResult{}
	}
	_, err = svc.GetSafetyInsights(env.ctx, &aiV1.SafetyInsightsRequest{})
	assert.Error(t, err)
}

func TestAiContentService_SearchIndexAndPostWorker_StubPG(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.Contains(r.URL.Path, "embeddings") {
			var req struct {
				Input []string `json:"input"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			dataArr := make([]map[string]any, len(req.Input))
			for i := range req.Input {
				dataArr[i] = map[string]any{"object": "embedding", "index": i, "embedding": []float32{0.1, 0.2, 0.3}}
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"object": "list",
				"data":   dataArr,
				"model":  "text-embedding-3-small",
				"usage":  map[string]any{"prompt_tokens": 3, "total_tokens": 3},
			})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"choices": []map[string]any{}})
	}))
	defer srv.Close()
	seedCloudProvider(t, env, srv.URL)

	// Seed a menu so BuildMenuSearchIndex has docs
	env.client.Menu.Create().
		SetName("Dashboard").
		SetPath("/dashboard").
		SetType(menu.TypeMenu).
		SetStatus(menu.StatusOn).
		SetMeta(&permissionV1.MenuMeta{Title: trans.Ptr("Dashboard")}).
		SaveX(env.ctx)

	longTitle := strings.Repeat("中", 250)
	var postMode string
	h := &stubDBHandler{
		onQuery: func(query string, args []driver.NamedValue) stubQueryResult {
			switch {
			case strings.Contains(query, "post_translations pt") && strings.Contains(query, "WHERE p.id = $1"):
				switch postMode {
				case "norows":
					return stubQueryResult{cols: []string{"tenant_id", "text"}, rows: nil}
				case "empty":
					return stubQueryResult{cols: []string{"tenant_id", "text"}, rows: [][]driver.Value{{int64(0), "   "}}}
				default:
					return stubQueryResult{cols: []string{"tenant_id", "text"}, rows: [][]driver.Value{{int64(1), longTitle}}}
				}
			case strings.Contains(query, "LEFT JOIN post_translations pt"):
				if postMode == "empty" {
					return stubQueryResult{cols: []string{"id", "tenant_id", "text"}, rows: nil}
				}
				return stubQueryResult{
					cols: []string{"id", "tenant_id", "text"},
					rows: [][]driver.Value{
						{int64(1), int64(0), "Post One Summary"},
						{int64(2), int64(1), "Post Two Summary"},
					},
				}
			case strings.Contains(query, "SELECT COUNT(*) FROM sys_ai_search_index"):
				return stubQueryResult{cols: []string{"count"}, rows: [][]driver.Value{{int64(0)}}}
			case strings.Contains(query, "SELECT title, route, item_type"):
				return stubQueryResult{
					cols: []string{"title", "route", "item_type", "score"},
					rows: [][]driver.Value{{"Dashboard", "/dashboard", "menu", float64(0.95)}},
				}
			case strings.Contains(query, "information_schema.columns"), strings.Contains(query, "pg_attribute"), strings.Contains(query, "format_type"):
				return stubQueryResult{cols: []string{"dim"}, rows: [][]driver.Value{{int64(1536)}}}
			default:
				return stubQueryResult{}
			}
		},
	}
	stubDB := openStubDB(t, h)
	stubEC := entCrud.NewEntClient[*ent.Client](env.client, entsql.OpenDB(dialect.Postgres, stubDB))

	svc := NewAiContentService(
		bCtx,
		data.NewAiProviderRepo(bCtx, env.entClient),
		data.NewAiUsageLogRepo(bCtx, env.entClient),
		data.NewAiKnowledgeRepo(bCtx, env.entClient),
		stubEC,
		data.NewMenuRepo(bCtx, env.entClient),
		newTestRoleRepo(bCtx, env),
		newTestUserRepo(bCtx, env),
	)

	// IndexPostWorker cases
	require.NoError(t, svc.IndexPostWorker("ai.post.index", nil))
	require.NoError(t, svc.IndexPostWorker("ai.post.index", &task.AiPostIndexPayload{PostID: 0}))
	require.NoError(t, svc.IndexPostWorker("ai.post.index", &task.AiPostIndexPayload{PostID: 1, Op: "delete"}))
	postMode = "norows"
	require.NoError(t, svc.IndexPostWorker("ai.post.index", &task.AiPostIndexPayload{PostID: 1, Op: "index"}))
	postMode = "empty"
	require.NoError(t, svc.IndexPostWorker("ai.post.index", &task.AiPostIndexPayload{PostID: 1, Op: "index"}))
	postMode = "normal"
	require.NoError(t, svc.IndexPostWorker("ai.post.index", &task.AiPostIndexPayload{PostID: 1, Op: "index"}))

	// BuildPostSearchIndex empty & full
	postMode = "empty"
	cnt, err := svc.BuildPostSearchIndex(env.ctx)
	require.NoError(t, err)
	assert.Equal(t, 0, cnt)

	postMode = "normal"
	cnt, err = svc.BuildPostSearchIndex(env.ctx)
	require.NoError(t, err)
	assert.Equal(t, 2, cnt)

	// BuildMenuSearchIndex & RebuildSearchIndex
	mcnt, err := svc.BuildMenuSearchIndex(env.ctx)
	require.NoError(t, err)
	assert.Greater(t, mcnt, int64(0))

	rebResp, err := svc.RebuildSearchIndex(env.ctx, &emptypb.Empty{})
	require.NoError(t, err)
	assert.Greater(t, rebResp.GetIndexedCount(), uint32(0))

	// SemanticSearch (empty query + platform lazy rebuild + hits)
	emptyResp, err := svc.SemanticSearch(env.ctx, &aiV1.SemanticSearchRequest{Query: "   "})
	require.NoError(t, err)
	assert.Empty(t, emptyResp.GetItems())

	semResp, err := svc.SemanticSearch(env.ctx, &aiV1.SemanticSearchRequest{Query: "dashboard", Limit: trans.Ptr(uint32(5))})
	require.NoError(t, err)
	assert.Len(t, semResp.GetItems(), 1)
	assert.Equal(t, "Dashboard", semResp.GetItems()[0].GetTitle())

	// Regression test: tenant branch placeholder indices and arg ordering
	role := env.client.Role.Create().SetName("TenantUser").SetCode("tenant_user_sem").SetTenantID(7).SaveX(env.ctx)
	perm := env.client.Permission.Create().SetName("SemPerm").SetCode("sem:read").SaveX(env.ctx)
	env.client.RolePermission.Create().SetRoleID(role.ID).SetPermissionID(perm.ID).SetTenantID(7).SaveX(env.ctx)
	m := env.client.Menu.Create().
		SetName("TenantDash").
		SetPath("/t-dash").
		SetType(menu.TypeMenu).
		SetStatus(menu.StatusOn).
		SaveX(env.ctx)
	env.client.PermissionMenu.Create().SetPermissionID(perm.ID).SetMenuID(m.ID).SaveX(env.ctx)
	tu := env.client.User.Create().SetUsername("tenant_sem_u").SetTenantID(7).SaveX(env.ctx)
	env.client.UserRole.Create().SetUserID(tu.ID).SetRoleID(role.ID).SetTenantID(7).SaveX(env.ctx)

	var gotSQL string
	var gotArgs []driver.NamedValue
	prevOnQuery := h.onQuery
	h.onQuery = func(query string, args []driver.NamedValue) stubQueryResult {
		if strings.Contains(query, "SELECT title, route, item_type") {
			gotSQL = query
			gotArgs = args
		}
		return prevOnQuery(query, args)
	}
	tResp, err := svc.SemanticSearch(newUserCtx(tu.ID, 7), &aiV1.SemanticSearchRequest{Query: "dashboard", Limit: trans.Ptr(uint32(5))})
	require.NoError(t, err)
	assert.Len(t, tResp.GetItems(), 1)
	assert.Contains(t, gotSQL, "tenant_id = $3")
	assert.Contains(t, gotSQL, "LIMIT $4")
	require.Len(t, gotArgs, 4)
	assert.Equal(t, int64(7), gotArgs[2].Value)
	assert.Equal(t, int64(5), gotArgs[3].Value)
}

// ── AiChatService.execShopTool + queryRowsAsString with stub PG ──

func TestAiChatService_ExecShopTool_StubPG(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()

	var emptyRows bool
	h := &stubDBHandler{
		onQuery: func(query string, args []driver.NamedValue) stubQueryResult {
			if emptyRows {
				return stubQueryResult{cols: []string{"id"}, rows: nil}
			}
			return stubQueryResult{
				cols: []string{"id", "name", "amount"},
				rows: [][]driver.Value{{int64(1), "Phone", int64(99900)}},
			}
		},
	}
	stubDB := openStubDB(t, h)
	stubEC := entCrud.NewEntClient[*ent.Client](env.client, entsql.OpenDB(dialect.Postgres, stubDB))

	svc := NewAiChatService(bCtx, nil, nil, nil, nil, nil, nil, stubEC)

	// search_products
	out, handled, err := svc.execShopTool(env.ctx, 1, 2, "search_products", `{"keyword":"phone","limit":"5"}`)
	require.NoError(t, err)
	assert.True(t, handled)
	assert.Contains(t, out, "Phone")

	out, handled, err = svc.execShopTool(env.ctx, 1, 2, "search_products", `{}`)
	require.NoError(t, err)
	assert.True(t, handled)
	assert.Contains(t, out, "keyword")

	// get_product_detail
	out, handled, err = svc.execShopTool(env.ctx, 1, 2, "get_product_detail", `{"product_id":"10"}`)
	require.NoError(t, err)
	assert.True(t, handled)
	assert.Contains(t, out, "Phone")

	out, handled, err = svc.execShopTool(env.ctx, 1, 2, "get_product_detail", `{"product_id":"bad"}`)
	require.NoError(t, err)
	assert.True(t, handled)
	assert.Contains(t, out, "非法")

	// query_my_orders
	out, handled, err = svc.execShopTool(env.ctx, 1, 2, "query_my_orders", `{"status":"PAID","limit":"5"}`)
	require.NoError(t, err)
	assert.True(t, handled)
	assert.Contains(t, out, "Phone")

	// query_active_coupons
	out, handled, err = svc.execShopTool(env.ctx, 1, 2, "query_active_coupons", `{"limit":"5"}`)
	require.NoError(t, err)
	assert.True(t, handled)
	assert.Contains(t, out, "Phone")

	// unknown tool
	_, handled, err = svc.execShopTool(env.ctx, 1, 2, "unknown_tool", `{}`)
	assert.False(t, handled)
	assert.Error(t, err)
}
