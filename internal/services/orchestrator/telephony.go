package orchestrator

import (
	integModels "data-orchestrator/internal/api/models/L2/integrations-operator"
	textModels "data-orchestrator/internal/api/models/L2/text-operator"
	telephonyModels "data-orchestrator/internal/api/models/orchestrator"
	"data-orchestrator/internal/config"
	"data-orchestrator/internal/logger"
	base_services "data-orchestrator/internal/services/L1/base_integrations"
)

// TelephonyService содержит бизнес-логику для работы с телефонией
type TelephonyService struct {
	*base_services.BaseIntegrationsService
}

// NewTelephonyService создает новый экземпляр TelephonyService
func NewTelephonyService(cfg *config.Config) *TelephonyService {
	return &TelephonyService{
		BaseIntegrationsService: base_services.NewBaseIntegrationsService(cfg),
	}
}

// ProcessIncomingCallStart обрабатывает начало входящего звонка
func (s *TelephonyService) ProcessIncomingCallStart(req telephonyModels.TelephonyIncomingCallStartRequest) (*telephonyModels.TelephonyIncomingCallStartResponse, error) {
	// Find base integration and stage by provided gateway (we use base integration ID as gateway)
	baseIntegration, _, err := s.IntegrationsOperatorService.GetBaseIntegrationByID(
		integModels.BaseIntegrationGetByIDRequest{BaseIntegrationID: req.Gateway},
	)
	if err != nil {
		return nil, err
	}

	stage, err := s.FunnelOperatorService.GetStageByBaseIntegrationID(baseIntegration.ID)
	if err != nil || stage == nil {
		return nil, err
	}

	// Find or create client by phone and get task
	client, err := s.FindClientByContact(req.Phone, baseIntegration.UserID, "PHONE")
	if err != nil {
		return nil, err
	}

	task, err := s.FindProgressingTaskByClientAndStage(client, stage)
	if err != nil {
		return nil, err
	}

	// Compose instructions from stage script
	script, err := s.GetStageScript(stage)
	if err != nil {
		return nil, err
	}

	return &telephonyModels.TelephonyIncomingCallStartResponse{
		CallID:       task.ID.String(),
		Scenario:     stage.ID.String(),
		Instructions: script.SaleScript,
	}, nil
}

// ProcessIncomingCallFinish обрабатывает завершение входящего звонка
func (s *TelephonyService) ProcessIncomingCallFinish(req telephonyModels.TelephonyIncomingCallFinishRequest) error {
	// Append dialog messages to task
	// We accept roles as-is: "user" / "assistant" / "system"
	for _, d := range req.Dialog {
		_, _, err := s.TextOperatorService.AddMessages(textModels.TaskDescriptionAddMessagesRequest{
			TaskID: req.CallID,
			Messages: []textModels.TaskDescriptionCreateMessageRequest{
				{Content: d.Text, DescriptionRole: d.Role},
			},
		})
		if err != nil {
			logger.Logger.Error("failed to append dialog message", "error", err)
		}
	}
	return nil
}

// GetActiveTrunks получает активные транки для телефонии
func (s *TelephonyService) GetActiveTrunks() (*telephonyModels.TelephonyGiveMeTrunksResponse, error) {
	// Получаем все активные телефонийные интеграции
	isActive := true
	integrations, _, err := s.IntegrationsOperatorService.GetBaseIntegrationsTelephone(
		integModels.BaseIntegrationsGetRequest{
			IsActive: &isActive,
		},
	)
	if err != nil {
		return nil, err
	}

	// Преобразуем в формат для TAPI
	var trunks []telephonyModels.TelephonyTrunk
	for _, integration := range *integrations {
		trunks = append(trunks, telephonyModels.TelephonyTrunk{
			Gateway:    integration.BaseIntegrationID.String(),
			Username:   *integration.Username,
			Password:   *integration.Password,
			FromUser:   *integration.FromUser,
			FromDomain: *integration.FromDomain,
			Proxy:      *integration.Proxy,
		})
	}

	return &telephonyModels.TelephonyGiveMeTrunksResponse{Trunks: trunks}, nil
}
