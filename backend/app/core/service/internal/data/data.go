package data

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"go-wind-shop/pkg/logx"

	"github.com/go-kratos/kratos/v2/registry"

	opensearchCrud "github.com/tx7do/go-crud/opensearch"
	"github.com/tx7do/go-utils/password"
	gwLog "github.com/tx7do/go-wind/log"

	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"github.com/tx7do/kratos-bootstrap/database/meilisearch"
	"github.com/tx7do/kratos-bootstrap/database/typesense"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	bRegistry "github.com/tx7do/kratos-bootstrap/registry"
	redisx "go-wind-shop/pkg/redisx"

	"github.com/redis/go-redis/v9"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/jackc/pgx/v5/stdlib"
	_ "github.com/lib/pq"

	"go-wind-shop/pkg/oss"
)

// NewRedisClient 创建Redis客户端
func NewRedisClient(ctx *bootstrap.Context) (*redis.Client, func(), error) {
	cfg := ctx.GetConfig()
	if cfg == nil {
		return nil, func() {}, nil
	}

	l := logx.New(ctx.NewLoggerHelper("redis/data/core-service"))

	cli := redisx.NewClient(cfg.Data, l)

	return cli, func() {
		if err := cli.Close(); err != nil {
			l.Error(err)
		}
	}, nil
}

// resolveSearchEngine 决定启用的搜索引擎：
//  1. 环境变量 SEARCH_ENGINE（meilisearch / opensearch / typesense）优先级最高
//  2. 未指定时按 data 配置中已启用的节点自动选择（meilisearch → opensearch → typesense）
func resolveSearchEngine(dataCfg *conf.Data, envEngine string) (string, error) {
	engine := strings.ToLower(strings.TrimSpace(envEngine))
	if engine != "" {
		switch engine {
		case SearchEngineMeilisearch, SearchEngineOpenSearch, SearchEngineTypesense:
			return engine, nil
		default:
			return "", fmt.Errorf("unsupported SEARCH_ENGINE %q (allowed: %s, %s, %s)",
				envEngine, SearchEngineMeilisearch, SearchEngineOpenSearch, SearchEngineTypesense)
		}
	}

	if dataCfg == nil {
		return "", errors.New("data config is nil")
	}
	if dataCfg.Meilisearch != nil {
		return SearchEngineMeilisearch, nil
	}
	if dataCfg.Opensearch != nil {
		return SearchEngineOpenSearch, nil
	}
	if dataCfg.Typesense != nil {
		return SearchEngineTypesense, nil
	}

	return "", errors.New("no search engine configured (set meilisearch, opensearch, or typesense in data config)")
}

// NewProductSearchBackend 创建可切换的商品搜索引擎后端（OpenSearch / Meilisearch / Typesense）。
func NewProductSearchBackend(ctx *bootstrap.Context) (ProductSearchBackend, func(), error) {
	cfg := ctx.GetConfig()
	if cfg == nil {
		return nil, func() {}, nil
	}

	l := logx.New(ctx.NewLoggerHelper("search/data/core-service"))
	engine, err := resolveSearchEngine(cfg.Data, os.Getenv("SEARCH_ENGINE"))
	if err != nil {
		return nil, func() {}, err
	}

	switch engine {
	case SearchEngineOpenSearch:
		if cfg.Data == nil || cfg.Data.Opensearch == nil {
			return nil, func() {}, errors.New("opensearch config is nil")
		}
		cli, err := newOpenSearchClient(ctx.NewLoggerHelper("opensearch/data/core-service"), cfg)
		if err != nil {
			return nil, func() {}, err
		}
		l.Infof("search engine initialized: %s", engine)
		return newOpenSearchProductBackend(ctx, cli), func() {}, nil

	case SearchEngineMeilisearch:
		if cfg.Data == nil || cfg.Data.Meilisearch == nil {
			return nil, func() {}, errors.New("meilisearch config is nil")
		}
		cli, err := meilisearch.NewClient(ctx.NewLoggerHelper("meilisearch/data/core-service"), cfg)
		if err != nil {
			return nil, func() {}, err
		}
		l.Infof("search engine initialized: %s", engine)
		return newMeilisearchProductBackend(ctx, cli), func() {
			cli.Close()
		}, nil

	case SearchEngineTypesense:
		if cfg.Data == nil || cfg.Data.Typesense == nil {
			return nil, func() {}, errors.New("typesense config is nil")
		}
		cli, err := typesense.NewClient(ctx.NewLoggerHelper("typesense/data/core-service"), cfg)
		if err != nil {
			return nil, func() {}, err
		}
		l.Infof("search engine initialized: %s", engine)
		return newTypesenseProductBackend(ctx, cli), func() {
			cli.Close()
		}, nil

	default:
		return nil, func() {}, fmt.Errorf("unsupported search engine: %s", engine)
	}
}

// newOpenSearchClient 直接装配 go-crud/opensearch 客户端。
// 说明：kratos-bootstrap/database/opensearch@v0.1.3 仍将 kratos/v2/log.Logger
// 传入 go-crud/opensearch@v0.0.9 的 WithLogger(go-wind/log.Logger)，存在上游签名冲突，
// 因此在此本地桥接 logger 装配客户端（与 database/meilisearch、database/typesense 一致）。
func newOpenSearchClient(logger *bLogger.Helper, cfg *conf.Bootstrap) (*opensearchCrud.Client, error) {
	osCfg := cfg.Data.Opensearch
	var options []opensearchCrud.Option

	if logger != nil {
		options = append(options, opensearchCrud.WithLogger(windLoggerBridge{h: logger}))
	}
	if len(osCfg.GetAddresses()) > 0 {
		options = append(options, opensearchCrud.WithAddresses(osCfg.GetAddresses()...))
	}
	if osCfg.GetUsername() != "" {
		options = append(options, opensearchCrud.WithUsername(osCfg.GetUsername()))
	}
	if osCfg.GetPassword() != "" {
		options = append(options, opensearchCrud.WithPassword(osCfg.GetPassword()))
	}
	if osCfg.RetryOnStatus != nil {
		retryOnStatus := make([]int, 0, len(osCfg.GetRetryOnStatus()))
		for _, status := range osCfg.GetRetryOnStatus() {
			retryOnStatus = append(retryOnStatus, int(status))
		}
		options = append(options, opensearchCrud.WithRetryOnStatus(retryOnStatus...))
	}
	if osCfg.DisableRetry != nil {
		options = append(options, opensearchCrud.WithDisableRetry(osCfg.GetDisableRetry()))
	}
	if osCfg.EnableRetryOnTimeout != nil {
		options = append(options, opensearchCrud.WithEnableRetryOnTimeout(osCfg.GetEnableRetryOnTimeout()))
	}
	if osCfg.MaxRetries != nil {
		options = append(options, opensearchCrud.WithMaxRetries(int(osCfg.GetMaxRetries())))
	}
	if osCfg.CompressRequestBody != nil {
		options = append(options, opensearchCrud.WithCompressRequestBody(osCfg.GetCompressRequestBody()))
	}
	if osCfg.DiscoverNodesOnStart != nil {
		options = append(options, opensearchCrud.WithDiscoverNodesOnStart(osCfg.GetDiscoverNodesOnStart()))
	}
	if osCfg.DiscoverNodesInterval != nil {
		options = append(options, opensearchCrud.WithDiscoverNodesInterval(osCfg.GetDiscoverNodesInterval().AsDuration()))
	}
	if osCfg.EnableMetrics != nil {
		options = append(options, opensearchCrud.WithEnableMetrics(osCfg.GetEnableMetrics()))
	}
	if osCfg.EnableDebugLogger != nil {
		options = append(options, opensearchCrud.WithEnableDebugLogger(osCfg.GetEnableDebugLogger()))
	}
	if osCfg.Tls != nil {
		caData, err := loadOpenSearchCACert(osCfg.Tls)
		if err != nil {
			return nil, err
		}
		options = append(options, opensearchCrud.WithCACert(caData))
	}

	return opensearchCrud.NewOpenSearchClient(options...)
}

func loadOpenSearchCACert(cfg *conf.TLS) ([]byte, error) {
	if cfg == nil {
		return nil, nil
	}
	if cfg.File != nil {
		caPath := cfg.File.GetCaPath()
		if caPath == "" {
			return nil, errors.New("CA path is empty")
		}
		return os.ReadFile(caPath)
	}
	if cfg.Config != nil {
		return cfg.Config.CaPem, nil
	}
	return nil, errors.New("invalid TLS config: no CA certificate found")
}

type windLoggerBridge struct {
	h *bLogger.Helper
}

func (b windLoggerBridge) Debug(ctx context.Context, msg string, args ...any) {
	b.h.Debugf(ctx, msg, args...)
}

func (b windLoggerBridge) Info(ctx context.Context, msg string, args ...any) {
	b.h.Infof(ctx, msg, args...)
}

func (b windLoggerBridge) Warn(ctx context.Context, msg string, args ...any) {
	b.h.Warnf(ctx, msg, args...)
}

func (b windLoggerBridge) Error(ctx context.Context, msg string, args ...any) {
	b.h.Errorf(ctx, msg, args...)
}

func (b windLoggerBridge) Enabled(_ gwLog.Level) bool {
	return true
}

func (b windLoggerBridge) With(_ ...any) gwLog.Logger {
	return b
}

// NewDiscovery 创建服务发现客户端
func NewDiscovery(ctx *bootstrap.Context) registry.Discovery {
	cfg := ctx.GetConfig()
	if cfg == nil {
		return nil
	}

	ret, err := bRegistry.NewDiscovery(cfg.Registry)
	if err != nil {
		return nil
	}
	return ret
}

func NewMinIoClient(ctx *bootstrap.Context) *oss.MinIOClient {
	return oss.NewMinIoClient(ctx.GetConfig(), ctx.GetLogger())
}

func NewPasswordCrypto() password.Crypto {
	crypto, err := password.CreateCrypto("bcrypt")
	if err != nil {
		panic(err)
	}
	return crypto
}
