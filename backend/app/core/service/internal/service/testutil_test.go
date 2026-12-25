package service

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	entCrud "github.com/tx7do/go-crud/entgo"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	_ "modernc.org/sqlite"

	"go-wind-shop/app/core/service/internal/data/ent"
	"go-wind-shop/app/core/service/internal/data/ent/enttest"
	appViewer "go-wind-shop/pkg/entgo/viewer"
)

// sqliteNoForUpdateDriver wraps an Ent SQLite driver so Ent's sql/lock feature
// works in unit tests (SQLite serializes writers via single connection, so we
// switch Dialect() to MySQL after migration — matching "?" placeholders and
// backtick quoting — and strip the emitted " FOR UPDATE" clause).
type sqliteNoForUpdateDriver struct {
	dialect.Driver
	afterMigrate bool
}

func (d *sqliteNoForUpdateDriver) Dialect() string {
	if d.afterMigrate {
		return dialect.MySQL
	}
	return dialect.SQLite
}

func (d *sqliteNoForUpdateDriver) Query(ctx context.Context, query string, args, v any) error {
	return d.Driver.Query(ctx, stripForUpdate(query), args, v)
}

func (d *sqliteNoForUpdateDriver) Tx(ctx context.Context) (dialect.Tx, error) {
	tx, err := d.Driver.Tx(ctx)
	if err != nil {
		return nil, err
	}
	return &sqliteNoForUpdateTx{Tx: tx}, nil
}

func (d *sqliteNoForUpdateDriver) BeginTx(ctx context.Context, opts *sql.TxOptions) (dialect.Tx, error) {
	tx, err := d.Driver.(dialect.ExecQuerier).(*entsql.Driver).BeginTx(ctx, opts)
	if err != nil {
		return nil, err
	}
	return &sqliteNoForUpdateTx{Tx: tx}, nil
}

type sqliteNoForUpdateTx struct {
	dialect.Tx
}

func (t *sqliteNoForUpdateTx) Query(ctx context.Context, query string, args, v any) error {
	return t.Tx.Query(ctx, stripForUpdate(query), args, v)
}

func stripForUpdate(query string) string {
	return strings.ReplaceAll(query, " FOR UPDATE", "")
}

var testDBCounter int64

func newTestBootstrapContext() *bootstrap.Context {
	return bootstrap.NewContextWithParam(context.Background(), nil, nil, bLogger.NewStdLogger())
}

type testEntEnv struct {
	client    *ent.Client
	entClient *entCrud.EntClient[*ent.Client]
	ctx       context.Context // SystemViewer context (bypasses tenant/user privacy for seeding/assertions)
}

func newTestEntEnv(t *testing.T) *testEntEnv {
	t.Helper()
	seq := atomic.AddInt64(&testDBCounter, 1)
	dsn := fmt.Sprintf("file:enttest_%d_%s?mode=memory&cache=shared&_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)", seq, t.Name())
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		t.Fatalf("open sqlite failed: %v", err)
	}
	db.SetMaxOpenConns(1) // in-memory SQLite shared cache works cleanest with single conn
	t.Cleanup(func() {
		_ = db.Close()
	})

	baseDrv := entsql.OpenDB(dialect.SQLite, db)
	drv := &sqliteNoForUpdateDriver{Driver: baseDrv}
	client := enttest.NewClient(t, enttest.WithOptions(ent.Driver(drv)))
	drv.afterMigrate = true
	t.Cleanup(func() {
		_ = client.Close()
	})

	ec := entCrud.NewEntClient[*ent.Client](client, baseDrv)
	return &testEntEnv{
		client:    client,
		entClient: ec,
		ctx:       appViewer.NewSystemViewerContext(context.Background()),
	}
}

func newUserCtx(userId, tenantId int64) context.Context {
	v := appViewer.NewUserViewer(userId, tenantId, 0, "", 0)
	return viewer.WithContext(context.Background(), v)
}
