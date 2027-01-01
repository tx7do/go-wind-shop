package api

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	lua "github.com/yuin/gopher-lua"
)

type stubVMManager struct {
	dedicated int
}

func (s *stubVMManager) MarkVMDedicated(_ *lua.LState) {
	s.dedicated++
}

func TestTaskRegistryAndInvoke(t *testing.T) {
	// Reset registry for clean test isolation
	globalTaskRegistry.mu.Lock()
	globalTaskRegistry.handlers = make(map[string]*LuaTaskHandler)
	globalTaskRegistry.mu.Unlock()

	logger := bLogger.NewHelper(bLogger.NopLogger())
	vm := &stubVMManager{}

	L := lua.NewState()
	defer L.Close()

	// LoaderTask with nil engine returns empty table
	nilLoader := LoaderTask(nil, logger)
	assert.Equal(t, 1, nilLoader(L))
	tbl, ok := L.Get(-1).(*lua.LTable)
	require.True(t, ok)
	assert.Equal(t, lua.LNil, tbl.RawGetString("register_handler"))
	L.Pop(1)

	// RegisterTask wires global + preload
	RegisterTask(L, vm, logger)

	err := L.DoString(`
		task.register_handler("my_task", "Test task", function(params)
			if params.fail then
				error("boom")
			end
			last_result = tostring(params.a) .. ":" .. tostring(params.b) .. ":" .. tostring(params.flag)
		end, {
			required = {"a"},
			optional = {b = "default_b", n = 42, flag = true, other = nil},
			timeout_secs = 5,
			max_retries = 3,
			priority = 8,
		})
	`)
	require.NoError(t, err)
	assert.Equal(t, 1, vm.dedicated)

	handlers := GetRegisteredHandlers()
	require.Contains(t, handlers, "my_task")

	h, ok := GetHandler("my_task")
	require.True(t, ok)
	assert.Equal(t, "Test task", h.Description)
	assert.Equal(t, 5, h.TimeoutSecs)
	assert.Equal(t, 3, h.MaxRetries)
	assert.Equal(t, 8, h.Priority)
	assert.Equal(t, []string{"a"}, h.Required)

	// Missing handler
	err = InvokeHandler(context.Background(), "nonexistent", nil)
	assert.Error(t, err)

	// Missing required param
	err = InvokeHandler(context.Background(), "my_task", map[string]any{})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "missing required params")

	// Valid invocation
	err = InvokeHandler(context.Background(), "my_task", map[string]any{"a": "hello"})
	require.NoError(t, err)
	assert.Equal(t, "hello:default_b:true", L.GetGlobal("last_result").String())

	// Failing invocation
	err = InvokeHandler(context.Background(), "my_task", map[string]any{"a": "x", "fail": true})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "boom")

	// PruneStaleTaskHandlers
	gen := NextTaskGeneration()
	removed := PruneStaleTaskHandlers(gen)
	assert.Equal(t, 1, removed)
	_, ok = GetHandler("my_task")
	assert.False(t, ok)
}
