package redisx

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	"google.golang.org/protobuf/types/known/durationpb"

	"go-wind-shop/pkg/logx"
)

func TestNewClient(t *testing.T) {
	logger := logx.NewFromLogger(bLogger.NewStdLogger())
	cfg := &conf.Data{
		Redis: &conf.Data_Redis{
			Addr:          "127.0.0.1:6379",
			Password:      "secret",
			Db:            2,
			DialTimeout:   durationpb.New(time.Second),
			ReadTimeout:   durationpb.New(2 * time.Second),
			WriteTimeout:  durationpb.New(3 * time.Second),
			EnableTracing: true,
			EnableMetrics: true,
		},
	}

	rdb := NewClient(cfg, logger)
	require.NotNil(t, rdb)
	assert.Equal(t, "127.0.0.1:6379", rdb.Options().Addr)
	assert.Equal(t, 2, rdb.Options().DB)
	assert.NoError(t, rdb.Close())
}
