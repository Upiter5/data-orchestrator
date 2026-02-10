package handlers

import (
	handlers "data-orchestrator/internal/api/handlers"
	models "data-orchestrator/internal/api/models/L3"
	config "data-orchestrator/internal/config"
	services_l3 "data-orchestrator/internal/services/L3"

	"github.com/gin-gonic/gin"
	"github.com/go-resty/resty/v2"
)

type TextCoreHandler struct {
	*handlers.Handler
}

func NewTextCoreHandler(cfg *config.Config) *TextCoreHandler {
	return &TextCoreHandler{
		Handler: handlers.NewHandler(cfg),
	}
}

// =============================================================================
// Text
// =============================================================================

// GenerateScriptPartsHandler godoc
// @Summary Text core generate script parts handler
// @Description Генерирует части скрипта на основе данных о компании и воронке
// @Tags text-core
// @Accept json
// @Produce json
// @Param request body models.ScriptPartsGenerationRequest true "Text core generate script parts request"
// @Success 200 {object} models.ScriptPartsResponse "Script parts"
// @Router /text-core/generate-script [post]
func (h *TextCoreHandler) GenerateScriptPartsHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req models.ScriptPartsGenerationRequest) (
		*models.ScriptPartsResponse, *resty.Response, error,
	) {
		service := services_l3.NewTextCoreService(h.Config)
		return service.GenerateScriptParts(req)
	})
}

// ComposeScriptHandler godoc
// @Summary Text core compose script handler
// @Description Собирает финальный скрипт из готовых частей
// @Tags text-core
// @Accept json
// @Produce json
// @Param request body models.ScriptRequest true "Text core compose script request"
// @Success 200 {object} models.ScriptResponse "Script"
// @Router /text-core/generate-script/compose [post]
func (h *TextCoreHandler) ComposeScriptHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req models.ScriptRequest) (
		*models.ScriptResponse, *resty.Response, error,
	) {
		service := services_l3.NewTextCoreService(h.Config)
		return service.ComposeScript(req)
	})
}

// GenerateTextMessageHandler godoc
// @Summary Text core generate text message handler
// @Description Please consult text-core documentation.
// @Tags text-core
// @Accept json
// @Produce json
// @Param request body models.TextGenerateRequest true "Text core generate text message request"
// @Success 200 {object} models.TextGenerateResponse "Text"
// @Router /text-core/text/generate [post]
func (h *TextCoreHandler) GenerateTextMessageHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req models.TextGenerateRequest) (
		*models.TextGenerateResponse, *resty.Response, error,
	) {
		service := services_l3.NewTextCoreService(h.Config)
		return service.GenerateTextMessage(req)
	})
}

// CreateSummaryHandler godoc
// @Summary Text core create summary handler
// @Description Please consult text-core documentation.
// @Tags text-core
// @Accept json
// @Produce json
// @Param request body models.CreateSummaryRequest true "Text core create summary request"
// @Success 200 {object} models.CreateSummaryResponse "Text"
// @Router /text-core/summary [post]
func (h *TextCoreHandler) CreateSummaryHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req models.CreateSummaryRequest) (
		*models.CreateSummaryResponse, *resty.Response, error,
	) {
		service := services_l3.NewTextCoreService(h.Config)
		return service.CreateSummary(req)
	})
}
