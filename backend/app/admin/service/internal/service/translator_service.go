package service

import (
	"context"

	"github.com/tx7do/go-utils/trans"
	"github.com/tx7do/go-utils/translator"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	adminV1 "go-wind-shop/api/gen/go/admin/service/v1"
	translatorV1 "go-wind-shop/api/gen/go/translator/service/v1"
	"go-wind-shop/pkg/logx"
	"go-wind-shop/pkg/translator/mdprotect"
)

type TranslatorService struct {
	adminV1.TranslatorServiceHTTPServer

	log        *logx.Helper
	translator translator.Translator
}

func NewTranslatorService(
	ctx *bootstrap.Context,
	translator translator.Translator,
) *TranslatorService {
	return &TranslatorService{
		log:        logx.New(ctx.NewLoggerHelper("translator/service/admin-service")),
		translator: translator,
	}
}

func (s *TranslatorService) Translate(_ context.Context, req *translatorV1.TranslateRequest) (*translatorV1.TranslateResponse, error) {
	// 先遮蔽代码块/行内代码/URL，防止翻译引擎破坏 Markdown 与超链接结构
	content, restore := mdprotect.Protect(req.GetContent())

	targetContent, err := s.translator.Translate(content, req.GetSourceLanguage(), req.GetTargetLanguage())
	if err != nil {
		s.log.Errorf("translator.Translate err: %+v", err)
		return nil, adminV1.ErrorInternalServerError("翻译失败")
	}

	return &translatorV1.TranslateResponse{
		TranslatedContent: trans.Ptr(restore(targetContent)),
		RawContent:        req.Content,
	}, nil
}
