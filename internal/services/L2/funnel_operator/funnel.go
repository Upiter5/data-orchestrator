package funnel_operator

import (
	"data-orchestrator/internal/api/models"
	funnelModels "data-orchestrator/internal/api/models/L2/funnel-operator"
	textModels "data-orchestrator/internal/api/models/L3"
	"data-orchestrator/internal/config"
	"data-orchestrator/internal/logger"
	"data-orchestrator/internal/services"
	"data-orchestrator/internal/services/L2/integrations_operator"
	l3_services "data-orchestrator/internal/services/L3"
	"errors"
	"net/http"

	"github.com/go-resty/resty/v2"
	"github.com/gofrs/uuid"
)

type FunnelOperatorService struct {
	*services.Service
	textCore                    *l3_services.TextCoreService
	integrationsOperatorService *integrations_operator.IntegrationsOperatorService
}

func NewFunnelOperatorService(cfg *config.Config) *FunnelOperatorService {
	return &FunnelOperatorService{
		Service:                     services.NewService(cfg.BaseURL.L2.Funnel),
		textCore:                    l3_services.NewTextCoreService(cfg),
		integrationsOperatorService: integrations_operator.NewIntegrationsOperatorService(cfg),
	}
}

// =============================================================================
// Funnels
// =============================================================================

func (s *FunnelOperatorService) GetFunnels(data funnelModels.FunnelGetRequest) (
	*funnelModels.FunnelsListResponse, *models.Error, *resty.Response,
) {
	return services.RestCallV2[
		funnelModels.FunnelGetRequest, funnelModels.FunnelsListResponse,
	](s.Client, http.MethodGet, "/api/v1/funnels", data)
}

func (s *FunnelOperatorService) CreateFunnel(data funnelModels.FunnelCreateRequest) (
	*funnelModels.FunnelResponse, *models.Error, *resty.Response,
) {
	return services.RestCallV2[
		funnelModels.FunnelCreateRequest, funnelModels.FunnelResponse,
	](s.Client, http.MethodPost, "/api/v1/funnels", data)
}

func (s *FunnelOperatorService) GetFunnelByID(data funnelModels.FunnelGetByIDRequest) (
	*funnelModels.FunnelResponse, *models.Error, *resty.Response,
) {
	return services.RestCallV2[
		funnelModels.FunnelGetByIDRequest, funnelModels.FunnelResponse,
	](s.Client, http.MethodGet, "/api/v1/funnels/"+data.FunnelID, data)
}

func (s *FunnelOperatorService) EditFunnel(data funnelModels.FunnelEditRequest) (
	*funnelModels.FunnelResponse, *models.Error, *resty.Response,
) {
	return services.RestCallV2[
		funnelModels.FunnelEditRequest, funnelModels.FunnelResponse,
	](s.Client, http.MethodPut, "/api/v1/funnels/"+data.FunnelID, data)
}

func (s *FunnelOperatorService) DeleteFunnel(data funnelModels.FunnelDeleteRequest) (
	*struct{}, *models.Error, *resty.Response,
) {
	return services.RestCallV2[
		funnelModels.FunnelDeleteRequest, struct{},
	](s.Client, http.MethodDelete, "/api/v1/funnels/"+data.FunnelID, data)
}

func (s *FunnelOperatorService) ActivateFunnel(data funnelModels.FunnelActivateRequest) (
	*struct{}, *models.Error, *resty.Response,
) {
	return services.RestCallV2[
		funnelModels.FunnelActivateRequest, struct{},
	](s.Client, http.MethodPost, "/api/v1/funnels/"+data.FunnelID+"/activate", data)
}

func (s *FunnelOperatorService) DeactivateFunnel(data funnelModels.FunnelDeactivateRequest) (
	*struct{}, *models.Error, *resty.Response,
) {
	return services.RestCallV2[
		funnelModels.FunnelDeactivateRequest, struct{},
	](s.Client, http.MethodPost, "/api/v1/funnels/"+data.FunnelID+"/deactivate", data)
}

func (s *FunnelOperatorService) GetFunnelFreeConnections(data funnelModels.FunnelFreeConnectionsRequest) (
	*[]funnelModels.StageResponse, *models.Error, *resty.Response,
) {
	return services.RestCallV2[
		funnelModels.FunnelFreeConnectionsRequest, []funnelModels.StageResponse,
	](s.Client, http.MethodGet, "/api/v1/funnels/"+data.FunnelID+"/free-connections", data)
}

// =============================================================================
// Stages
// =============================================================================

func (s *FunnelOperatorService) GetStages(data funnelModels.StagesGetRequest) (
	*[]funnelModels.StageResponse, *models.Error, *resty.Response,
) {
	return services.RestCallV2[
		funnelModels.StagesGetRequest, []funnelModels.StageResponse,
	](s.Client, http.MethodGet, "/api/v1/stages", data)
}

func (s *FunnelOperatorService) CreateStage(data funnelModels.StageCreateRequest) (
	*funnelModels.StageResponse, *models.Error, *resty.Response,
) {
	m, err, res := services.RestCallV2[
		funnelModels.StageCreateRequest, funnelModels.StageResponse,
	](s.Client, http.MethodPost, "/api/v1/stages", data)

	// if err == nil {
	// 	s.RecalculateStageScript(m.ID)
	// }

	return m, err, res
}

func (s *FunnelOperatorService) GetStageByID(data funnelModels.StageGetByIDRequest) (
	*funnelModels.StageResponse, *models.Error, *resty.Response,
) {
	return services.RestCallV2[
		funnelModels.StageGetByIDRequest, funnelModels.StageResponse,
	](s.Client, http.MethodGet, "/api/v1/stages/"+data.StageID, data)
}

func (s *FunnelOperatorService) EditStage(data funnelModels.StageEditRequest) (
	*funnelModels.StageResponse, *models.Error, *resty.Response,
) {
	return services.RestCallV2[
		funnelModels.StageEditRequest, funnelModels.StageResponse,
	](s.Client, http.MethodPut, "/api/v1/stages/"+data.StageID, data)
}

func (s *FunnelOperatorService) DeleteStage(data funnelModels.StageDeleteRequest) (
	*struct{}, *models.Error, *resty.Response,
) {
	return services.RestCallV2[
		funnelModels.StageDeleteRequest, struct{},
	](s.Client, http.MethodDelete, "/api/v1/stages/"+data.StageID, data)
}

func (s *FunnelOperatorService) ConnectStage(data funnelModels.StageConnectRequest) (
	*struct{}, *models.Error, *resty.Response,
) {
	return services.RestCallV2[
		funnelModels.StageConnectRequest, struct{},
	](s.Client, http.MethodPatch, "/api/v1/stages/"+data.StageID+"/next", data)
}

func (s *FunnelOperatorService) DisconnectStage(data funnelModels.StageDisconnectRequest) (
	*struct{}, *models.Error, *resty.Response,
) {
	return services.RestCallV2[
		funnelModels.StageDisconnectRequest, struct{},
	](s.Client, http.MethodDelete, "/api/v1/stages/"+data.StageID+"/next", data)
}

// =============================================================================
// Connections
// =============================================================================

func (s *FunnelOperatorService) GetStageNotifierIntegrationConnections(data funnelModels.StageNotifierIntegrationGetByFunnelIDRequest) (
	*[]funnelModels.StageNotifierIntegrationConnectionResponse, *models.Error, *resty.Response,
) {
	return services.RestCallV2[
		funnelModels.StageNotifierIntegrationGetByFunnelIDRequest, []funnelModels.StageNotifierIntegrationConnectionResponse,
	](s.Client, http.MethodGet, "/api/v1/stages/"+data.StageID+"/notifiers", data)
}

func (s *FunnelOperatorService) ConnectNotifierIntegrationToStage(data funnelModels.StageNotifierIntegrationConnectRequest) (
	*struct{}, *models.Error, *resty.Response,
) {
	return services.RestCallV2[
		funnelModels.StageNotifierIntegrationConnectRequest, struct{},
	](s.Client, http.MethodPost, "/api/v1/stages/"+data.StageID+"/notifiers", data)
}

func (s *FunnelOperatorService) DisconnectNotifierIntegrationFromStage(data funnelModels.StageNotifierIntegrationDisconnectRequest) (
	*struct{}, *models.Error, *resty.Response,
) {
	return services.RestCallV2[
		funnelModels.StageNotifierIntegrationDisconnectRequest, struct{},
	](s.Client, http.MethodDelete, "/api/v1/stages/"+data.StageID+"/notifiers", data)
}

// =============================================================================
// Scripts
// =============================================================================

func (s *FunnelOperatorService) GetStageScript(data funnelModels.StageGetScriptRequest) (
	*funnelModels.StageScriptResponse, *models.Error, *resty.Response,
) {
	return services.RestCallV2[
		funnelModels.StageGetScriptRequest, funnelModels.StageScriptResponse,
	](s.Client, http.MethodGet, "/api/v1/stages/"+data.StageID+"/script", data)
}

func (s *FunnelOperatorService) UpdateStageScript(data funnelModels.StageUpdateScriptRequest) (
	*funnelModels.StageScriptResponse, *models.Error, *resty.Response,
) {
	return services.RestCallV2[
		funnelModels.StageUpdateScriptRequest, funnelModels.StageScriptResponse,
	](s.Client, http.MethodPut, "/api/v1/stages/"+data.StageID+"/script", data)
}

// =============================================================================
// Helpers
// =============================================================================

func (s *FunnelOperatorService) GetStageByBaseIntegrationID(baseIntegrationID uuid.UUID) (*funnelModels.StageResponse, error) {
	id := baseIntegrationID.String()
	stages, err, _ := s.GetStages(funnelModels.StagesGetRequest{
		BaseIntegrationID: &id,
	})
	if err != nil {
		logger.Logger.Error("stages not found", "error", err)
		return nil, err
	}
	if stages == nil || len(*stages) == 0 {
		return nil, errors.New("stage not found")
	}
	return &(*stages)[0], nil
}

// RegenerateStageScript - регенерирует скрипт стадии с дополнительными параметрами от пользователя
func (s *FunnelOperatorService) RegenerateStageScript(stageID uuid.UUID, data funnelModels.StageRegenerateScriptRequest) (*funnelModels.StageScriptResponse, *models.Error) {
	// Получаем стадию
	stage, resErr, _ := s.GetStageByID(funnelModels.StageGetByIDRequest{
		StageID: stageID.String(),
	})
	if resErr != nil {
		return nil, &models.Error{
			Code:    "ERR_NOT_FOUND",
			Message: "stage not found",
		}
	}

	// Получаем воронку стадии
	funnel, resErr, _ := s.GetFunnelByID(funnelModels.FunnelGetByIDRequest{
		FunnelID: stage.FunnelID.String(),
	})
	if resErr != nil {
		return nil, &models.Error{
			Code:    "ERR_NOT_FOUND",
			Message: "funnel not found",
		}
	}

	// Генерируем части скрипта через text-core
	scriptParts, _, err := s.textCore.GenerateScriptParts(textModels.ScriptPartsGenerationRequest{
		Company:              funnel.Company,
		Sales:                funnel.Sales,
		Products:             funnel.Products,
		CommunicationChannel: data.CommunicationChannel,
		ClientBefore:         data.ClientBefore,
		ClientAfter:          data.ClientAfter,
		ClientCurrent:        data.ClientCurrent,
	})
	if err != nil {
		logger.Logger.Error("script parts generation failed", "error", err)
		return nil, &models.Error{
			Code:    "ERR_GENERATION_FAILED",
			Message: "script parts generation failed",
		}
	}

	// Обновляем скрипт в стадии
	_, resErr, _ = s.UpdateStageScript(funnelModels.StageUpdateScriptRequest{
		StageID:        stageID.String(),
		ServiceContext: scriptParts.ServiceContext,
		DialogContext:  scriptParts.DialogContext,
		SaleScript:     scriptParts.SaleScript,
	})

	if resErr != nil {
		logger.Logger.Error("script update failed", "error", err)
		return nil, &models.Error{
			Code:    "ERR_INTERNAL",
			Message: "script update failed",
		}
	}

	logger.Logger.Info("script regenerated", "stage_id", stageID)

	return &funnelModels.StageScriptResponse{
		ServiceContext: scriptParts.ServiceContext,
		DialogContext:  scriptParts.DialogContext,
		SaleScript:     scriptParts.SaleScript,
	}, nil
}
