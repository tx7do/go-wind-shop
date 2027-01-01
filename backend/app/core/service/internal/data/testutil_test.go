package data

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

var dataTestDBCounter int64

func newTestBootstrapContext() *bootstrap.Context {
	return bootstrap.NewContextWithParam(context.Background(), nil, nil, bLogger.NewStdLogger())
}

type testEntEnv struct {
	client    *ent.Client
	entClient *entCrud.EntClient[*ent.Client]
	ctx       context.Context
	bctx      *bootstrap.Context
}

func newTestEntEnv(t *testing.T) *testEntEnv {
	t.Helper()
	seq := atomic.AddInt64(&dataTestDBCounter, 1)
	dsn := fmt.Sprintf("file:datart_%d_%s?mode=memory&cache=shared&_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)", seq, strings.ReplaceAll(t.Name(), "/", "_"))
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		t.Fatalf("open sqlite failed: %v", err)
	}
	db.SetMaxOpenConns(1)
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

	entClient := entCrud.NewEntClient(client, baseDrv)
	ctx := viewer.WithContext(context.Background(), appViewer.NewSystemViewer())
	return &testEntEnv{
		client:    client,
		entClient: entClient,
		ctx:       ctx,
		bctx:      newTestBootstrapContext(),
	}
}
