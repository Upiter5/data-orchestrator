package handlers

import (
	handlers "data-orchestrator/internal/api/handlers"
	textModels "data-orchestrator/internal/api/models/L2/text-operator"
	config "data-orchestrator/internal/config"
	"data-orchestrator/internal/services/L2/text_operator"

	"github.com/gin-gonic/gin"
	"github.com/go-resty/resty/v2"
)

type TextOperatorHandler struct {
	*handlers.Handler
	TextOperatorService *text_operator.TextOperatorService
}

func NewTextOperatorHandler(cfg *config.Config) *TextOperatorHandler {
	return &TextOperatorHandler{
		Handler:             handlers.NewHandler(cfg),
		TextOperatorService: text_operator.NewTextOperatorService(cfg),
	}
}

// GetDetalizationByClientAndStageHandler godoc
// @Summary Text operator get detalization by client and stage handler
// @Description Please consult text-operator documentation.
// @Tags text-operator
// @Accept json
// @Produce json
// @Param query query models.DetalizationGetByClientAndStageRequest true "Get detalization by client and stage request"
// @Success 200 {object} []models.DetalizationResponse "Detalization"
// @Router /text-operator/detalization [get]
func (h *TextOperatorHandler) GetDetalizationByClientAndStageHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req textModels.DetalizationGetByClientAndStageRequest) (
		*[]textModels.DetalizationResponse, *resty.Response, error,
	) {
		return h.TextOperatorService.GetDetalizationByClientAndStage(req)
	})
}

// AddMessageHandler godoc
// @Summary Text operator add message handler
// @Description Please consult text-operator documentation.
// @Tags text-operator
// @Accept json
// @Produce json
// @Param request body models.DetalizationDescriptionCreateRequest true "Text operator add message request"
// @Success 200 {object} models.DetalizationResponse "Detalization"
// @Router /text-operator/detalization [post]
func (h *TextOperatorHandler) AddMessageHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req textModels.DetalizationDescriptionCreateRequest) (
		*textModels.DetalizationResponse, *resty.Response, error,
	) {
		return h.TextOperatorService.AddMessage(req)
	})
}

// GetDetalizationByIDHandler godoc
// @Summary Text operator get detalization by id handler
// @Description Please consult text-operator documentation.
// @Tags text-operator
// @Accept json
// @Produce json
// @Param detalization_id path string true "Detalization ID"
// @Success 200 {object} models.DetalizationResponse "Detalization"
// @Router /text-operator/detalization/{detalization_id} [get]
func (h *TextOperatorHandler) GetDetalizationByIDHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req textModels.DetalizationGetByIDRequest) (
		*textModels.DetalizationResponse, *resty.Response, error,
	) {
		return h.TextOperatorService.GetDetalizationByID(req)
	})
}

// GetDialogByIDHandler godoc
// @Summary Text operator get dialog by id handler
// @Description Please consult text-operator documentation.
// @Tags text-operator
// @Accept json
// @Produce json
// @Param task_id path string true "Task ID"
// @Success 200 {object} []models.TaskDescriptionResponse "Dialog"
// @Router /text-operator/dialogs/{task_id} [get]
func (h *TextOperatorHandler) GetDialogByIDHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req textModels.TaskDescriptionGetByIDRequest) (
		*[]textModels.TaskDescriptionResponse, *resty.Response, error,
	) {
		return h.TextOperatorService.GetDialogByTaskID(req)
	})
}

// AddMessagesHandler godoc
// @Summary Text operator add messages handler
// @Description Please consult text-operator documentation.
// @Tags text-operator
// @Accept json
// @Produce json
// @Param task_id path string true "Task ID"
// @Param request body models.TaskDescriptionAddMessagesRequest true "Text operator add messages request"
// @Success 200 {object} []models.TaskDescriptionResponse "Dialog"
// @Router /text-operator/dialogs/{task_id} [post]
func (h *TextOperatorHandler) AddMessagesHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req textModels.TaskDescriptionAddMessagesRequest) (
		*[]textModels.TaskDescriptionResponse, *resty.Response, error,
	) {
		return h.TextOperatorService.AddMessages(req)
	})
}
