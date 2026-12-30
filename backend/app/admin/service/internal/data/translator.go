package data

import (
	"os"
	"strings"

	"github.com/tx7do/go-utils/translator"
	"github.com/tx7do/go-utils/translator/baidu"
	"github.com/tx7do/go-utils/translator/google"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
)

// NewTranslator 创建翻译器（供 admin 一键翻译使用）。
// 引擎与凭据由环境变量控制，全部缺省时默认使用 google v1 免费接口：
//
//	TRANSLATOR_PROVIDER    = google | baidu（默认 google）
//	TRANSLATOR_VERSION     = v1 | v2 | v3（google 专用）
//	TRANSLATOR_API_KEY     = google 官方 API key（v2/v3 必填）
//	BAIDU_TRANSLATE_APP_ID = 百度通用翻译 appid（provider=baidu 必填）
//	BAIDU_TRANSLATE_SECRET = 百度通用翻译密钥（provider=baidu 必填）
func NewTranslator(_ *bootstrap.Context) translator.Translator {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("TRANSLATOR_PROVIDER"))) {
	case "baidu":
		return baidu.NewTranslator(
			strings.TrimSpace(os.Getenv("BAIDU_TRANSLATE_APP_ID")),
			strings.TrimSpace(os.Getenv("BAIDU_TRANSLATE_SECRET")),
		)
	}

	opts := []google.Option{google.WithVersion("v1")}
	if v := strings.TrimSpace(os.Getenv("TRANSLATOR_VERSION")); v != "" {
		opts[0] = google.WithVersion(v)
	}
	if k := strings.TrimSpace(os.Getenv("TRANSLATOR_API_KEY")); k != "" {
		opts = append(opts, google.WithApiKey(k))
	}
	return google.NewTranslator(opts...)
}
