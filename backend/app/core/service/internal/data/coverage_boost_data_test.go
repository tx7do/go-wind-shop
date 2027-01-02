package data

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	entCrud "github.com/tx7do/go-crud/entgo"

	"go-wind-shop/app/core/service/internal/data/ent"
)

type dataStubQueryResult struct {
	cols []string
	rows [][]driver.Value
	err  error
}

type dataStubDBHandler struct {
	mu      sync.Mutex
	onQuery func(query string, args []driver.NamedValue) dataStubQueryResult
	onExec  func(query string, args []driver.NamedValue) (driver.Result, error)
}

var (
	dataStubDriverOnce sync.Once
	dataStubRegistry   sync.Map
	dataStubSeq        int64
)

type dataStubSQLDriver struct{}

func (dataStubSQLDriver) Open(name string) (driver.Conn, error) {
	h, ok := dataStubRegistry.Load(name)
	if !ok {
		return nil, fmt.Errorf("stub handler %q not found", name)
	}
	return &dataStubConn{h: h.(*dataStubDBHandler)}, nil
}

type dataStubConn struct{ h *dataStubDBHandler }

func (c *dataStubConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("unsupported") }
func (c *dataStubConn) Close() error                        { return nil }
func (c *dataStubConn) Begin() (driver.Tx, error)           { return &dataStubTx{}, nil }
func (c *dataStubConn) BeginTx(context.Context, driver.TxOptions) (driver.Tx, error) {
	return &dataStubTx{}, nil
}

func (c *dataStubConn) ExecContext(_ context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	c.h.mu.Lock()
	fn := c.h.onExec
	c.h.mu.Unlock()
	if fn != nil {
		return fn(query, args)
	}
	return driver.RowsAffected(1), nil
}

func (c *dataStubConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	c.h.mu.Lock()
	fn := c.h.onQuery
	c.h.mu.Unlock()
	if fn == nil {
		return &dataStubRows{}, nil
	}
	res := fn(query, args)
	if res.err != nil {
		return nil, res.err
	}
	return &dataStubRows{cols: res.cols, rows: res.rows}, nil
}

type dataStubTx struct{}

func (dataStubTx) Commit() error   { return nil }
func (dataStubTx) Rollback() error { return nil }

type dataStubRows struct {
	cols []string
	rows [][]driver.Value
	idx  int
}

func (r *dataStubRows) Columns() []string { return r.cols }
func (r *dataStubRows) Close() error      { return nil }
func (r *dataStubRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.rows) {
		return io.EOF
	}
	copy(dest, r.rows[r.idx])
	r.idx++
	return nil
}

func openDataStubDB(t *testing.T, h *dataStubDBHandler) *sql.DB {
	t.Helper()
	dataStubDriverOnce.Do(func() {
		sql.Register("cov_data_stub_pg", dataStubSQLDriver{})
	})
	name := fmt.Sprintf("dstub_%d", atomic.AddInt64(&dataStubSeq, 1))
	dataStubRegistry.Store(name, h)
	t.Cleanup(func() { dataStubRegistry.Delete(name) })
	db, err := sql.Open("cov_data_stub_pg", name)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestAiKnowledgeRepo_VectorSQL_StubPG(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()

	var failExec, failQuery bool
	var rowCount int64 = 100
	h := &dataStubDBHandler{
		onExec: func(query string, args []driver.NamedValue) (driver.Result, error) {
			if failExec {
				return nil, errors.New("exec fail")
			}
			return driver.RowsAffected(1), nil
		},
		onQuery: func(query string, args []driver.NamedValue) dataStubQueryResult {
			if failQuery {
				return dataStubQueryResult{err: errors.New("query fail")}
			}
			switch {
			case strings.Contains(query, "FROM sys_ai_chunks c") && strings.Contains(query, "1 - (c.embedding"):
				return dataStubQueryResult{
					cols: []string{"content", "chunk_index", "doc_id", "score"},
					rows: [][]driver.Value{{"hello chunk", int64(0), int64(1), float64(0.92)}},
				}
			case strings.Contains(query, "SELECT c.id, c.content FROM sys_ai_chunks"):
				return dataStubQueryResult{
					cols: []string{"id", "content"},
					rows: [][]driver.Value{{int64(10), []byte("chunk body")}},
				}
			case strings.Contains(strings.ToUpper(query), "COUNT(*)"):
				return dataStubQueryResult{cols: []string{"count"}, rows: [][]driver.Value{{rowCount}}}
			case strings.Contains(query, "pg_attribute"), strings.Contains(query, "format_type"):
				return dataStubQueryResult{cols: []string{"dim"}, rows: [][]driver.Value{{int64(AiEmbeddingDimensions)}}}
			case strings.Contains(strings.ToLower(query), "reltuples"):
				return dataStubQueryResult{cols: []string{"reltuples"}, rows: [][]driver.Value{{rowCount}}}
			default:
				return dataStubQueryResult{}
			}
		},
	}
	stubDB := openDataStubDB(t, h)
	stubEC := entCrud.NewEntClient[*ent.Client](env.client, entsql.OpenDB(dialect.Postgres, stubDB))
	repo := NewAiKnowledgeRepo(bCtx, stubEC)

	// InsertChunks: mismatch, empty, success, exec failure
	assert.Error(t, repo.InsertChunks(env.ctx, 1, 1, []string{"a"}, nil))
	assert.NoError(t, repo.InsertChunks(env.ctx, 1, 1, nil, nil))
	assert.NoError(t, repo.InsertChunks(env.ctx, 1, 1, []string{"c1", "c2"}, []string{"[0.1]", "[0.2]"}))
	failExec = true
	assert.Error(t, repo.InsertChunks(env.ctx, 1, 1, []string{"c1"}, []string{"[0.1]"}))
	failExec = false

	// SearchChunks: default topK, success, query failure
	hits, err := repo.SearchChunks(env.ctx, 1, 2, "[0.1,0.2]", 0)
	require.NoError(t, err)
	require.Len(t, hits, 1)
	assert.Equal(t, "hello chunk", hits[0].Content)

	failQuery = true
	_, err = repo.SearchChunks(env.ctx, 1, 2, "[0.1,0.2]", 3)
	assert.Error(t, err)
	failQuery = false

	// ListChunkRefsByBase: success + query failure
	refs, err := repo.ListChunkRefsByBase(env.ctx, 2)
	require.NoError(t, err)
	require.Len(t, refs, 1)
	assert.Equal(t, "chunk body", refs[0].Content)

	failQuery = true
	_, err = repo.ListChunkRefsByBase(env.ctx, 2)
	assert.Error(t, err)
	failQuery = false

	// UpdateChunkEmbedding: success + exec failure
	assert.NoError(t, repo.UpdateChunkEmbedding(env.ctx, 10, "[0.1,0.2]"))
	failExec = true
	assert.Error(t, repo.UpdateChunkEmbedding(env.ctx, 10, "[0.1,0.2]"))
	failExec = false

	// MigrateVectorColumn: normal + large table (triggers HNSW) + error
	assert.NoError(t, repo.MigrateVectorColumn(env.ctx))
	rowCount = int64(HnswIndexRowThreshold) + 10
	assert.NoError(t, repo.MigrateVectorColumn(env.ctx))
	failExec = true
	assert.Error(t, repo.MigrateVectorColumn(env.ctx))
}
