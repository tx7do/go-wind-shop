//go:build integration

package data

import (
	"context"
	"database/sql"
	"os"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"

	"go-wind-shop/pkg/resetcode"
)

// Run with:
//   go test -tags=integration -v ./app/core/service/internal/data
// Environment overrides:
//   TEST_REDIS_ADDR     (required to run Redis test, e.g. 127.0.0.1:6379)
//   TEST_REDIS_PASSWORD (optional)
//   TEST_POSTGRES_DSN   (optional; skipped if unset)

func TestIntegration_RedisAndResetCode(t *testing.T) {
	addr := os.Getenv("TEST_REDIS_ADDR")
	if addr == "" {
		t.Skip("TEST_REDIS_ADDR not set")
	}
	rdb := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: os.Getenv("TEST_REDIS_PASSWORD"),
	})
	t.Cleanup(func() { _ = rdb.Close() })

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	require.NoError(t, rdb.Ping(ctx).Err())

	store := resetcode.New(rdb)
	email := "integration-smoke@example.com"
	code, err := store.Generate(ctx, email)
	require.NoError(t, err)
	ok, err := store.Verify(ctx, email, code)
	require.NoError(t, err)
	require.True(t, ok)
}

func TestIntegration_PostgresPing(t *testing.T) {
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("TEST_POSTGRES_DSN not set")
	}
	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	require.NoError(t, db.PingContext(ctx))
}
