package logx

import (
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
)

func TestHelperAndAdapters(t *testing.T) {
	assert.Nil(t, New(nil))

	base := bLogger.NewStdLogger()
	h := NewFromLogger(base)
	require.NotNil(t, h)

	derived := h.WithLogger("module", "test")
	require.NotNil(t, derived)

	h.Debug("d")
	h.Info("i")
	h.Warn("w")
	h.Error("e")
	h.Debugw("dw", "k", "v")
	h.Infow("iw", "k", "v")
	h.Warnw("ww", "k", "v")
	h.Errorw("ew", "k", "v")
	h.Debugf("df %d", 1)
	h.Infof("if %d", 2)
	h.Warnf("wf %d", 3)
	h.Errorf("ef %d", 4)

	kl := h.AsKratosLogger()
	assert.NoError(t, kl.Log(log.LevelDebug, "k", "v"))
	assert.NoError(t, kl.Log(log.LevelInfo, "k", "v"))
	assert.NoError(t, kl.Log(log.LevelWarn, "k", "v"))
	assert.NoError(t, kl.Log(log.LevelError, "k", "v"))

	bkl := AsKratos(base)
	assert.NoError(t, bkl.Log(log.LevelDebug, "k", "v"))
	assert.NoError(t, bkl.Log(log.LevelInfo, "k", "v"))
	assert.NoError(t, bkl.Log(log.LevelWarn, "k", "v"))
	assert.NoError(t, bkl.Log(log.LevelError, "k", "v"))
}
