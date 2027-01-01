package resetcode

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestStore(t *testing.T) (*Store, *miniredis.Miniredis) {
	t.Helper()
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })
	return New(rdb), mr
}

func TestStore_GenerateAndVerifySuccess(t *testing.T) {
	s, _ := newTestStore(t)
	ctx := context.Background()

	assert.Equal(t, 10*time.Minute, s.TTL())

	code, err := s.Generate(ctx, "Alice@Example.com")
	require.NoError(t, err)
	assert.Len(t, code, 6)

	// Case-insensitive match
	ok, err := s.Verify(ctx, "alice@example.com", code)
	require.NoError(t, err)
	assert.True(t, ok)

	// One-time use: second verify fails
	ok, err = s.Verify(ctx, "alice@example.com", code)
	require.NoError(t, err)
	assert.False(t, ok)
}

func TestStore_NoCodeAndTooManyAttempts(t *testing.T) {
	s, _ := newTestStore(t)
	ctx := context.Background()

	ok, err := s.Verify(ctx, "missing@example.com", "123456")
	require.NoError(t, err)
	assert.False(t, ok)

	code, err := s.Generate(ctx, "bob@example.com")
	require.NoError(t, err)
	wrong := "000000"
	if code == wrong {
		wrong = "999999"
	}

	for i := 0; i < MaxAttempts-1; i++ {
		ok, err := s.Verify(ctx, "bob@example.com", wrong)
		require.NoError(t, err)
		assert.False(t, ok)
	}

	// MaxAttempts-th wrong attempt invalidates the code
	ok, err = s.Verify(ctx, "bob@example.com", wrong)
	assert.False(t, ok)
	assert.ErrorIs(t, err, ErrTooManyAttempts)

	// Even correct code no longer works
	ok, err = s.Verify(ctx, "bob@example.com", code)
	require.NoError(t, err)
	assert.False(t, ok)
}

func TestNormalizeEmail(t *testing.T) {
	assert.Equal(t, "alice@example.com", normalizeEmail("ALICE@Example.COM"))
}
