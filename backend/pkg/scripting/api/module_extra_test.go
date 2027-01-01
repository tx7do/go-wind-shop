package api

import (
	"context"
	"errors"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/eventbus"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
)

func TestModuleCache_Full(t *testing.T) {
	logger := bLogger.NewHelper(bLogger.NopLogger())

	// nil client returns empty module
	empty := ModuleCache(nil, logger)
	assert.Equal(t, "cache", empty.Name)
	assert.Empty(t, empty.Funcs)

	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	defer func() { _ = rdb.Close() }()

	mod := ModuleCache(rdb, logger)
	getFn := mod.Funcs["get"].(func(string) (any, error))
	setFn := mod.Funcs["set"].(func(string, any, ...int) (bool, error))
	delFn := mod.Funcs["delete"].(func(string) (bool, error))
	existsFn := mod.Funcs["exists"].(func(string) (bool, error))
	expireFn := mod.Funcs["expire"].(func(string, int) (bool, error))
	incrFn := mod.Funcs["incr"].(func(string) (int64, error))
	decrFn := mod.Funcs["decr"].(func(string) (int64, error))
	incrbyFn := mod.Funcs["incrby"].(func(string, int) (int64, error))
	ttlFn := mod.Funcs["ttl"].(func(string) (int64, error))
	keysFn := mod.Funcs["keys"].(func(string) ([]string, error))
	hgetFn := mod.Funcs["hget"].(func(string, string) (any, error))
	hsetFn := mod.Funcs["hset"].(func(string, string, string) (bool, error))
	hgetallFn := mod.Funcs["hgetall"].(func(string) (map[string]string, error))

	// get missing
	v, err := getFn("missing")
	require.NoError(t, err)
	assert.Nil(t, v)

	// set/get string, nil, map with TTL
	ok, err := setFn("s", "hello")
	require.NoError(t, err)
	assert.True(t, ok)
	v, err = getFn("s")
	require.NoError(t, err)
	assert.Equal(t, "hello", v)

	ok, err = setFn("n", nil)
	require.NoError(t, err)
	assert.True(t, ok)

	ok, err = setFn("obj", map[string]any{"k": "v"}, 60)
	require.NoError(t, err)
	assert.True(t, ok)
	v, err = getFn("obj")
	require.NoError(t, err)
	assert.Equal(t, map[string]any{"k": "v"}, v)

	// exists / expire / ttl
	ok, err = existsFn("s")
	require.NoError(t, err)
	assert.True(t, ok)
	ok, err = expireFn("s", 120)
	require.NoError(t, err)
	assert.True(t, ok)
	ttl, err := ttlFn("s")
	require.NoError(t, err)
	assert.Greater(t, ttl, int64(0))
	ttl, err = ttlFn("missing")
	require.NoError(t, err)
	assert.Equal(t, int64(-2), ttl)

	// incr / decr / incrby
	n, err := incrFn("cnt")
	require.NoError(t, err)
	assert.Equal(t, int64(1), n)
	n, err = incrbyFn("cnt", 5)
	require.NoError(t, err)
	assert.Equal(t, int64(6), n)
	n, err = decrFn("cnt")
	require.NoError(t, err)
	assert.Equal(t, int64(5), n)

	// keys
	keys, err := keysFn("*")
	require.NoError(t, err)
	assert.Contains(t, keys, "s")

	// hash ops
	v, err = hgetFn("h", "missing")
	require.NoError(t, err)
	assert.Nil(t, v)
	ok, err = hsetFn("h", "f1", "v1")
	require.NoError(t, err)
	assert.True(t, ok)
	v, err = hgetFn("h", "f1")
	require.NoError(t, err)
	assert.Equal(t, "v1", v)
	all, err := hgetallFn("h")
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"f1": "v1"}, all)

	// delete
	ok, err = delFn("s")
	require.NoError(t, err)
	assert.True(t, ok)

	// JSON marshal failure branch
	_, err = setFn("bad", make(chan int))
	assert.Error(t, err)

	// error injection branch
	mr.SetError("ERR boom")
	_, err = getFn("x")
	assert.Error(t, err)
	_, err = setFn("x", "y")
	assert.Error(t, err)
	_, err = delFn("x")
	assert.Error(t, err)
	_, err = existsFn("x")
	assert.Error(t, err)
	_, err = expireFn("x", 10)
	assert.Error(t, err)
	_, err = ttlFn("x")
	assert.Error(t, err)
	_, err = hgetFn("x", "f")
	assert.Error(t, err)
	_, err = hsetFn("x", "f", "v")
	assert.Error(t, err)
}

func TestModuleEventBus_AndHandler(t *testing.T) {
	logger := bLogger.NewHelper(bLogger.NopLogger())
	mgr := eventbus.NewManager(bLogger.NopLogger())
	defer mgr.Close()

	// nil guards
	assert.Empty(t, ModuleEventBus(nil, mgr, logger).Funcs)
	assert.Empty(t, ModuleEventBus(nil, nil, logger).Funcs)

	// direct jsEventBusHandler.Handle with Go func
	var received map[string]any
	h := &jsEventBusHandler{
		funcValue: func(ev map[string]any) error {
			received = ev
			return nil
		},
		logger: logger,
	}
	err := h.Handle(context.Background(), eventbus.NewEvent("order.created", map[string]any{"id": 1}))
	require.NoError(t, err)
	assert.Equal(t, "order.created", received["type"])

	// handler returning error
	hErr := &jsEventBusHandler{
		funcValue: func(ev map[string]any) error {
			return errors.New("handler fail")
		},
		logger: logger,
	}
	err = hErr.Handle(context.Background(), eventbus.NewEvent("order.failed", nil))
	assert.Error(t, err)

	// handler with non-func and nil engine returns nil
	hNil := &jsEventBusHandler{funcValue: "not-a-func"}
	assert.NoError(t, hNil.Handle(context.Background(), eventbus.NewEvent("noop", nil)))
}

func TestModuleOSS_Helpers(t *testing.T) {
	assert.Equal(t, "abc", trimEtag(`"abc"`))
	assert.Equal(t, "abc", trimEtag("abc"))
	assert.Equal(t, "content_type required", errInvalid("content_type required").Error())
	assert.Empty(t, ModuleOSS(nil, bLogger.NewHelper(bLogger.NopLogger())).Funcs)
}
