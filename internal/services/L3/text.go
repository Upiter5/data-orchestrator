package services

import (
	models "data-orchestrator/internal/api/models/L3"
	"data-orchestrator/internal/config"
	"data-orchestrator/internal/services"
	"net/http"

	"github.com/go-resty/resty/v2"
)

type TextCoreService struct {
	*services.Service
}

func NewTextCoreService(cfg *config.Config) *TextCoreService {
	return &TextCoreService{
		Service: services.NewService(cfg.BaseURL.L3.Text),
	}
}

// GenerateScriptParts - генерирует части скрипта на основе данных о компании и воронке
func (s *TextCoreService) GenerateScriptParts(data models.ScriptPartsGenerationRequest) (
	*models.ScriptPartsResponse, *resty.Response, error,
) {
	return services.RestCall[
		models.ScriptPartsGenerationRequest, models.ScriptPartsResponse,
	](s.Client, http.MethodPost, "/generate_script", data)
}

// ComposeScript - собирает финальный скрипт из готовых частей
func (s *TextCoreService) ComposeScript(data models.ScriptRequest) (
	*models.ScriptResponse, *resty.Response, error,
) {
	return services.RestCall[
		models.ScriptRequest, models.ScriptResponse,
	](s.Client, http.MethodPost, "/generate_script/compose", data)
}

func (s *TextCoreService) GenerateTextMessage(data models.TextGenerateRequest) (
	*models.TextGenerateResponse, *resty.Response, error,
) {
	return services.RestCall[
		models.TextGenerateRequest, models.TextGenerateResponse,
	](s.Client, http.MethodPost, "/text/generate", data)
}

func (s *TextCoreService) CreateSummary(data models.CreateSummaryRequest) (
	*models.CreateSummaryResponse, *resty.Response, error,
) {
	return services.RestCall[
		models.CreateSummaryRequest, models.CreateSummaryResponse,
	](s.Client, http.MethodPost, "/summary", data)
}
