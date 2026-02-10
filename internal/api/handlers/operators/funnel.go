package handlers

import (
	handlers "data-orchestrator/internal/api/handlers"
	"data-orchestrator/internal/api/models"
	funnelModels "data-orchestrator/internal/api/models/L2/funnel-operator"
	config "data-orchestrator/internal/config"
	"data-orchestrator/internal/services/L2/funnel_operator"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-resty/resty/v2"
	"github.com/gofrs/uuid"
)

type FunnelOperatorHandler struct {
	*handlers.Handler
	FunnelOperatorService *funnel_operator.FunnelOperatorService
}

func NewFunnelOperatorHandler(cfg *config.Config) *FunnelOperatorHandler {
	return &FunnelOperatorHandler{
		Handler:               handlers.NewHandler(cfg),
		FunnelOperatorService: funnel_operator.NewFunnelOperatorService(cfg),
	}
}

// =============================================================================
// Funnels
// =============================================================================

// GetFunnelsHandler godoc
// @Summary User operator get funnels handler
// @Description Please consult funnel-operator documentation.
// @Tags funnel-operator
// @Accept json
// @Produce json
// @Param request query models.FunnelGetRequest true "Funnel operator get funnels request"
// @Success 200 {object} models.FunnelsListResponse "Funnel"
// @Router /funnel-operator/funnels [get]
func (h *FunnelOperatorHandler) GetFunnelsHandler() gin.HandlerFunc {
	return handlers.ProxyHandlerV2(func(req funnelModels.FunnelGetRequest) (
		*funnelModels.FunnelsListResponse, *models.Error, *resty.Response,
	) {
		return h.FunnelOperatorService.GetFunnels(req)
	})
}

// CreateFunnelHandler godoc
// @Summary User operator create funnel handler
// @Description Please consult funnel-operator documentation.
// @Tags funnel-operator
// @Accept json
// @Produce json
// @Param request body models.FunnelCreateRequest true "Funnel operator create funnel request"
// @Success 200 {object} models.FunnelResponse "Funnel"
// @Router /funnel-operator/funnels [post]
func (h *FunnelOperatorHandler) CreateFunnelHandler() gin.HandlerFunc {
	return handlers.ProxyHandlerV2(func(req funnelModels.FunnelCreateRequest) (
		*funnelModels.FunnelResponse, *models.Error, *resty.Response,
	) {
		return h.FunnelOperatorService.CreateFunnel(req)
	})
}

// GetFunnelByIDHandler godoc
// @Summary Funnel operator get funnel by id handler
// @Description Please consult funnel-operator documentation.
// @Tags funnel-operator
// @Accept json
// @Produce json
// @Param funnel_id path string true "Funnel ID"
// @Success 200 {object} models.FunnelResponse "Funnel"
// @Router /funnel-operator/funnels/{funnel_id} [get]
func (h *FunnelOperatorHandler) GetFunnelByIDHandler() gin.HandlerFunc {
	return handlers.ProxyHandlerV2(func(req funnelModels.FunnelGetByIDRequest) (
		*funnelModels.FunnelResponse, *models.Error, *resty.Response,
	) {
		return h.FunnelOperatorService.GetFunnelByID(req)
	})
}

// EditFunnelHandler godoc
// @Summary Funnel operator edit funnel handler
// @Description Please consult funnel-operator documentation.
// @Tags funnel-operator
// @Accept json
// @Produce json
// @Param funnel_id path string true "Funnel ID"
// @Param request body models.FunnelEditRequest true "Funnel operator edit funnel request"
// @Success 200 {object} models.FunnelResponse "Funnel"
// @Router /funnel-operator/funnels/{funnel_id} [put]
func (h *FunnelOperatorHandler) EditFunnelHandler() gin.HandlerFunc {
	return handlers.ProxyHandlerV2(func(req funnelModels.FunnelEditRequest) (
		*funnelModels.FunnelResponse, *models.Error, *resty.Response,
	) {
		return h.FunnelOperatorService.EditFunnel(req)
	})
}

// DeleteFunnelHandler godoc
// @Summary Funnel operator delete funnel handler
// @Description Please consult funnel-operator documentation.
// @Tags funnel-operator
// @Accept json
// @Produce json
// @Param funnel_id path string true "Funnel ID"
// @Success 200 {string} string "Funnel deleted successfully"
// @Router /funnel-operator/funnels/{funnel_id} [delete]
func (h *FunnelOperatorHandler) DeleteFunnelHandler() gin.HandlerFunc {
	return handlers.ProxyHandlerV2(func(req funnelModels.FunnelDeleteRequest) (
		*struct{}, *models.Error, *resty.Response,
	) {
		return h.FunnelOperatorService.DeleteFunnel(req)
	})
}

// ActivateFunnelHandler godoc
// @Summary Funnel operator activate funnel handler
// @Description Please consult funnel-operator documentation.
// @Tags funnel-operator
// @Accept json
// @Produce json
// @Param funnel_id path string true "Funnel ID"
// @Success 200 {string} string "Funnel activated successfully"
// @Router /funnel-operator/funnels/{funnel_id}/activate [post]
func (h *FunnelOperatorHandler) ActivateFunnelHandler() gin.HandlerFunc {
	return handlers.ProxyHandlerV2(func(req funnelModels.FunnelActivateRequest) (
		*struct{}, *models.Error, *resty.Response,
	) {
		return h.FunnelOperatorService.ActivateFunnel(req)
	})
}

// DeactivateFunnelHandler godoc
// @Summary Funnel operator deactivate funnel handler
// @Description Please consult funnel-operator documentation.
// @Tags funnel-operator
// @Accept json
// @Produce json
// @Param funnel_id path string true "Funnel ID"
// @Success 200 {string} string "Funnel deactivated successfully"
// @Router /funnel-operator/funnels/{funnel_id}/deactivate [post]
func (h *FunnelOperatorHandler) DeactivateFunnelHandler() gin.HandlerFunc {
	return handlers.ProxyHandlerV2(func(req funnelModels.FunnelDeactivateRequest) (
		*struct{}, *models.Error, *resty.Response,
	) {
		return h.FunnelOperatorService.DeactivateFunnel(req)
	})
}

// GetFunnelFreeConnectionsHandler godoc
// @Summary Funnel operator get funnel free connections handler
// @Description Please consult funnel-operator documentation.
// @Tags funnel-operator
// @Accept json
// @Produce json
// @Param funnel_id path string true "Funnel ID"
// @Param request query models.FunnelFreeConnectionsRequest true "Get funnel free connections request"
// @Success 200 {object} models.StageResponse "Stage"
// @Router /funnel-operator/funnels/{funnel_id}/free-connections [get]
func (h *FunnelOperatorHandler) GetFunnelFreeConnectionsHandler() gin.HandlerFunc {
	return handlers.ProxyHandlerV2(func(req funnelModels.FunnelFreeConnectionsRequest) (
		*[]funnelModels.StageResponse, *models.Error, *resty.Response,
	) {
		return h.FunnelOperatorService.GetFunnelFreeConnections(req)
	})
}

// =============================================================================
// Stages
// =============================================================================

// GetStagesHandler godoc
// @Summary User operator get stages handler
// @Description Please consult funnel-operator documentation.
// @Tags funnel-operator
// @Accept json
// @Produce json
// @Param request query models.StagesGetRequest true "Funnel operator get stages by funnel id request"
// @Success 200 {object} models.StageResponse "Stage"
// @Router /funnel-operator/stages [get]
func (h *FunnelOperatorHandler) GetStagesHandler() gin.HandlerFunc {
	return handlers.ProxyHandlerV2(func(req funnelModels.StagesGetRequest) (
		*[]funnelModels.StageResponse, *models.Error, *resty.Response,
	) {
		return h.FunnelOperatorService.GetStages(req)
	})
}

// CreateStageHandler godoc
// @Summary User operator create stage handler
// @Description Please consult funnel-operator documentation.
// @Tags funnel-operator
// @Accept json
// @Produce json
// @Param request body models.StageCreateRequest true "Funnel operator create stage request"
// @Success 200 {object} models.StageResponse "Stage"
// @Router /funnel-operator/stages [post]
func (h *FunnelOperatorHandler) CreateStageHandler() gin.HandlerFunc {
	return handlers.ProxyHandlerV2(func(req funnelModels.StageCreateRequest) (
		*funnelModels.StageResponse, *models.Error, *resty.Response,
	) {
		return h.FunnelOperatorService.CreateStage(req)
	})
}

// GetStageByIDHandler godoc
// @Summary Funnel operator get stage by id handler
// @Description Please consult funnel-operator documentation.
// @Tags funnel-operator
// @Accept json
// @Produce json
// @Param stage_id path string true "Stage ID"
// @Success 200 {object} models.StageResponse "Stage"
// @Router /funnel-operator/stages/{stage_id} [get]
func (h *FunnelOperatorHandler) GetStageByIDHandler() gin.HandlerFunc {
	return handlers.ProxyHandlerV2(func(req funnelModels.StageGetByIDRequest) (
		*funnelModels.StageResponse, *models.Error, *resty.Response,
	) {
		return h.FunnelOperatorService.GetStageByID(req)
	})
}

// EditStageHandler godoc
// @Summary Funnel operator edit stage handler
// @Description Please consult funnel-operator documentation.
// @Tags funnel-operator
// @Accept json
// @Produce json
// @Param stage_id path string true "Stage ID"
// @Param request body models.StageEditRequest true "Funnel operator edit stage request"
// @Success 200 {object} models.StageResponse "Stage"
// @Router /funnel-operator/stages/{stage_id} [put]
func (h *FunnelOperatorHandler) EditStageHandler() gin.HandlerFunc {
	return handlers.ProxyHandlerV2(func(req funnelModels.StageEditRequest) (
		*funnelModels.StageResponse, *models.Error, *resty.Response,
	) {
		return h.FunnelOperatorService.EditStage(req)
	})
}

// DeleteStageHandler godoc
// @Summary Funnel operator delete stage handler
// @Description Please consult funnel-operator documentation.
// @Tags funnel-operator
// @Accept json
// @Produce json
// @Param stage_id path string true "Stage ID"
// @Success 200 {string} string "Stage deleted successfully"
// @Router /funnel-operator/stages/{stage_id} [delete]
func (h *FunnelOperatorHandler) DeleteStageHandler() gin.HandlerFunc {
	return handlers.ProxyHandlerV2(func(req funnelModels.StageDeleteRequest) (
		*struct{}, *models.Error, *resty.Response,
	) {
		return h.FunnelOperatorService.DeleteStage(req)
	})
}

// ConnectStageHandler godoc
// @Summary Funnel operator connect stage handler
// @Description Please consult funnel-operator documentation.
// @Tags funnel-operator
// @Accept json
// @Produce json
// @Param stage_id path string true "Stage ID"
// @Param request body models.StageConnectRequest true "Funnel operator connect stage request"
// @Success 200 {string} string "Stage connected successfully"
// @Router /funnel-operator/stages/{stage_id}/next [patch]
func (h *FunnelOperatorHandler) ConnectStageHandler() gin.HandlerFunc {
	return handlers.ProxyHandlerV2(func(req funnelModels.StageConnectRequest) (
		*struct{}, *models.Error, *resty.Response,
	) {
		return h.FunnelOperatorService.ConnectStage(req)
	})
}

// DisconnectStageHandler godoc
// @Summary Funnel operator disconnect stage handler
// @Description Please consult funnel-operator documentation.
// @Tags funnel-operator
// @Accept json
// @Produce json
// @Param stage_id path string true "Stage ID"
// @Success 200 {string} string "Stage disconnected successfully"
// @Router /funnel-operator/stages/{stage_id}/next [delete]
func (h *FunnelOperatorHandler) DisconnectStageHandler() gin.HandlerFunc {
	return handlers.ProxyHandlerV2(func(req funnelModels.StageDisconnectRequest) (
		*struct{}, *models.Error, *resty.Response,
	) {
		return h.FunnelOperatorService.DisconnectStage(req)
	})
}

// =============================================================================
// Connections
// =============================================================================

// GetStageNotifierIntegrationConnectionsHandler godoc
// @Summary Funnel operator get stage notifier integration connections handler
// @Description Please consult funnel-operator documentation.
// @Tags funnel-operator
// @Accept json
// @Produce json
// @Param stage_id path string true "Stage ID"
// @Success 200 {object} []models.StageNotifierIntegrationConnectionResponse "Connection"
// @Router /funnel-operator/stages/{stage_id}/integrations [get]
func (h *FunnelOperatorHandler) GetStageNotifierIntegrationConnectionsHandler() gin.HandlerFunc {
	return handlers.ProxyHandlerV2(func(req funnelModels.StageNotifierIntegrationGetByFunnelIDRequest) (
		*[]funnelModels.StageNotifierIntegrationConnectionResponse, *models.Error, *resty.Response,
	) {
		return h.FunnelOperatorService.GetStageNotifierIntegrationConnections(req)
	})
}

// ConnectNotifierIntegrationToStageHandler godoc
// @Summary Funnel operator connect notifier integration to stage handler
// @Description Please consult funnel-operator documentation.
// @Tags funnel-operator
// @Accept json
// @Produce json
// @Param stage_id path string true "Stage ID"
// @Param request body models.StageNotifierIntegrationConnectRequest true "Funnel operator connect integration to stage request"
// @Success 200 {string} string "Connection connected successfully"
// @Router /funnel-operator/stages/{stage_id}/integrations [post]
func (h *FunnelOperatorHandler) ConnectNotifierIntegrationToStageHandler() gin.HandlerFunc {
	return handlers.ProxyHandlerV2(func(req funnelModels.StageNotifierIntegrationConnectRequest) (
		*struct{}, *models.Error, *resty.Response,
	) {
		return h.FunnelOperatorService.ConnectNotifierIntegrationToStage(req)
	})
}

// DisconnectNotifierIntegrationFromStageHandler godoc
// @Summary Funnel operator disconnect notifier integration from stage handler
// @Description Please consult funnel-operator documentation.
// @Tags funnel-operator
// @Accept json
// @Produce json
// @Param stage_id path string true "Stage ID"
// @Param request body models.StageNotifierIntegrationDisconnectRequest true "Funnel operator disconnect integration from stage request"
// @Success 200 {string} string "Connection disconnected successfully"
// @Router /funnel-operator/stages/{stage_id}/integrations [delete]
func (h *FunnelOperatorHandler) DisconnectNotifierIntegrationFromStageHandler() gin.HandlerFunc {
	return handlers.ProxyHandlerV2(func(req funnelModels.StageNotifierIntegrationDisconnectRequest) (
		*struct{}, *models.Error, *resty.Response,
	) {
		return h.FunnelOperatorService.DisconnectNotifierIntegrationFromStage(req)
	})
}

// =============================================================================
// Scripts
// =============================================================================

// GetStageScriptHandler godoc
// @Summary Funnel operator get stage script handler
// @Description Please consult funnel-operator documentation.
// @Tags funnel-operator
// @Accept json
// @Produce json
// @Param stage_id path string true "Stage ID"
// @Success 200 {object} models.StageScriptResponse "Stage script response"
// @Router /funnel-operator/stages/{stage_id}/script [get]
func (h *FunnelOperatorHandler) GetStageScriptHandler() gin.HandlerFunc {
	return handlers.ProxyHandlerV2(func(req funnelModels.StageGetScriptRequest) (
		*funnelModels.StageScriptResponse, *models.Error, *resty.Response,
	) {
		return h.FunnelOperatorService.GetStageScript(req)
	})
}

// UpdateStageScriptHandler godoc
// @Summary Funnel operator update stage script handler
// @Description Please consult funnel-operator documentation.
// @Tags funnel-operator
// @Accept json
// @Produce json
// @Param stage_id path string true "Stage ID"
// @Param request body models.StageUpdateScriptRequest true "Funnel operator update stage script request"
// @Success 200 {object} models.StageScriptResponse "Stage script response"
// @Router /funnel-operator/stages/{stage_id}/script [put]
func (h *FunnelOperatorHandler) UpdateStageScriptHandler() gin.HandlerFunc {
	return handlers.ProxyHandlerV2(func(req funnelModels.StageUpdateScriptRequest) (
		*funnelModels.StageScriptResponse, *models.Error, *resty.Response,
	) {
		return h.FunnelOperatorService.UpdateStageScript(req)
	})
}

// RegenerateStageScriptHandler godoc
// @Summary Funnel operator regenerate stage script handler
// @Description Регенерирует скрипт стадии на основе данных о компании и дополнительных параметров от пользователя
// @Tags funnel-operator
// @Accept json
// @Produce json
// @Param stage_id path string true "Stage ID"
// @Param request body models.StageRegenerateScriptRequest true "Funnel operator regenerate stage script request"
// @Success 200 {object} models.StageScriptResponse "Stage script response"
// @Router /funnel-operator/stages/{stage_id}/script/regenerate [post]
func (h *FunnelOperatorHandler) RegenerateStageScriptHandler(c *gin.Context) {
	stageID, err := uuid.FromString(c.Param("stage_id"))
	if err != nil {
		h.Error(c, http.StatusBadRequest, "ERR_BAD_REQUEST", "Invalid stage ID", nil)
		return
	}

	var request funnelModels.StageRegenerateScriptRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		h.Error(c, http.StatusBadRequest, "ERR_BAD_REQUEST", "Invalid request body", nil)
		return
	}

	script, resErr := h.FunnelOperatorService.RegenerateStageScript(stageID, request)
	if resErr != nil {
		h.Error(c, http.StatusInternalServerError, "ERR_INTERNAL", "Internal server error", nil)
		return
	}

	c.JSON(http.StatusOK, script)
}
