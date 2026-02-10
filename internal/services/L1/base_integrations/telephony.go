package services

import (
	models "data-orchestrator/internal/api/models/L1"
	integModels "data-orchestrator/internal/api/models/L2/integrations-operator"
	schedModels "data-orchestrator/internal/api/models/L2/scheduler-operator"
	textModels "data-orchestrator/internal/api/models/L2/text-operator"
	textCoreModels "data-orchestrator/internal/api/models/L3"
	orchModels "data-orchestrator/internal/api/models/orchestrator"
	"data-orchestrator/internal/config"
	"data-orchestrator/internal/logger"
	"data-orchestrator/internal/services"
	"data-orchestrator/internal/services/L2/funnel_operator"
	l3_services "data-orchestrator/internal/services/L3"
	"fmt"
	"math"
	"net/http"

	"github.com/gofrs/uuid"
)

// TelephonyService интегрирует L1 телефонию (tapi) в общий интерфейс BaseIntegration.
// Для HTTP-запросов к tapi используем BaseURL.L3.Audio (см. config).
type TelephonyService struct {
	*services.Service
	*BaseIntegrationsService
	textCore *l3_services.TextCoreService

	funnelService *funnel_operator.FunnelOperatorService
}

func NewTelephonyService(cfg *config.Config) *TelephonyService {
	return &TelephonyService{
		BaseIntegrationsService: NewBaseIntegrationsService(cfg),
		Service:                 services.NewService(cfg.BaseURL.L3.Audio),

		funnelService: funnel_operator.NewFunnelOperatorService(cfg),

		textCore: l3_services.NewTextCoreService(cfg),
	}
}

// ===== Реализация BaseIntegration =====

func (s *TelephonyService) StartupIntegration(integration *integModels.BaseIntegrationResponse) error {
	logger.Logger.Info("TelephonyService StartupIntegration")

	logger.Logger.Info("telephony integration started successfully")
	return nil
}

func (s *TelephonyService) ShutdownIntegration(integration *integModels.BaseIntegrationResponse) error {
	logger.Logger.Info("TelephonyService ShutdownIntegration")

	logger.Logger.Info("telephony integration shutdown successfully")
	return nil
}

func (s *TelephonyService) HandleIncomingCall(call *models.IncomingCallRequest) (*models.TapiOutgoingCallRequest, error) {
	logger.Logger.Info("TelephonyService HandleIncomingCall", "phone", call.Phone, "gateway", call.Gateway)

	// Get sip trunk by integration id received (to get integration id)
	trunk, _, err := s.IntegrationsOperatorService.GetBaseIntegrationTelephone(integModels.BaseIntegrationGetByIDRequest{
		BaseIntegrationID: call.Gateway,
	})
	if err != nil {
		logger.Logger.Error("trunk not found", "error", err)
		return nil, err
	}

	// Get base integration, primarily for user id.
	baseIntegration, _, err := s.IntegrationsOperatorService.GetBaseIntegrationByID(integModels.BaseIntegrationGetByIDRequest{
		BaseIntegrationID: trunk.BaseIntegrationID.String(),
	})
	if err != nil {
		logger.Logger.Error("integration not found", "error", err)
		return nil, err
	}

	logger.Logger.Info("SIP trunk received", "trunk", trunk)
	logger.Logger.Info("Base integration received", "integration", baseIntegration)

	client, err := s.FindClientByContact(call.Phone, baseIntegration.UserID, "TELEPHONE")
	if err != nil {
		logger.Logger.Error("client not found", "error", err)
		return nil, err
	}

	// Based on integration id, get stage that this integration is connected to.
	stage, err := s.funnelService.GetStageByBaseIntegrationID(baseIntegration.ID)
	if err != nil {
		logger.Logger.Error("stage not found", "error", err)
		return nil, err
	}
	logger.Logger.Info("stage received", "stage", stage)

	task, err := s.FindProgressingTaskByClientAndStage(client, stage)
	if err != nil {
		logger.Logger.Error("task not found", "error", err)
		return nil, err
	}

	logger.Logger.Info("task created", "task", task)

	// Get script
	script, err := s.GetScriptFromStage(stage)
	if err != nil {
		logger.Logger.Error("script not found", "error", err)
		return nil, err
	}

	return &models.TapiOutgoingCallRequest{
		TaskId:       task.ID.String(),
		CallId:       task.ID.String(),
		Phone:        call.Phone,
		Instructions: script,
		Gateway:      baseIntegration.ID.String(),

		// Basically unused variables
		Scenario:    task.ID.String(),
		Temperature: 0.0,
		Voice:       "default_female",
	}, nil
}

func (s *TelephonyService) StartTask(task *schedModels.TaskResponse) error {
	logger.Logger.Info("TelephonyService StartTask")

	user, err := s.GetTaskOwner(task)
	if err != nil {
		logger.Logger.Error("task owner not found", "error", err)
		return err
	}

	stage, err := s.GetStageFromTask(task)
	if err != nil {
		logger.Logger.Error("stage not found", "error", err)
		return err
	}

	baseIntegration, err := s.GetBaseIntegrationFromStage(stage)
	if err != nil {
		logger.Logger.Error("base integration not found", "error", err)
		return err
	}

	err = s.ConsumeUserPlanResource(user, baseIntegration, map[string]int{"MINUTE": 10, "MESSAGE": 0}, true)
	if err != nil {
		logger.Logger.Error("not enough minutes", "error", err)
		return err
	}

	// Получаем SIP-транк для этой интеграции
	sipTrunk, err := s.getSipTrunkByIntegrationID(baseIntegration.ID)
	if err != nil {
		logger.Logger.Error("sip trunk not found for integration", "integration_id", baseIntegration.ID, "error", err)
		return fmt.Errorf("sip trunk not found: %w", err)
	}

	// Получаем контакт клиента типа TELEPHONE
	contact, err := s.FindContactByClientID(task.ClientID.String(), "TELEPHONE")
	if err != nil {
		logger.Logger.Error("phone contact not found", "error", err)
		return err
	}

	// Получаем скрипт стадии как инструкции
	script, err := s.GetScriptFromStage(stage)
	if err != nil {
		logger.Logger.Error("script not found", "error", err)
		return err
	}

	// Таймаут на запрос: 10 минут
	// oldTimeout := s.Client.GetClient().Timeout
	// s.Client.SetTimeout(10 * time.Minute)
	// defer s.Client.SetTimeout(oldTimeout)

	payload := models.TapiOutgoingCallRequest{
		TaskId:       task.ID.String(),
		CallId:       task.ID.String(),
		Phone:        contact.Contact,
		Instructions: script,
		// Gateway:      "3458b2b4-5b48-4891-8904-01abdbf02bea", // Use predefined trunk because loading new ones in is a pain
		Gateway: sipTrunk.BaseIntegrationID.String(), // ✅ Используем base_integration_id как gateway

		// Basically unused variables
		Scenario:    task.ID.String(),
		Temperature: 0.0,
		Voice:       "default_female",
	}

	// Starting task will not return its result, thus we only expect 200 OK from the result
	_, _, callErr := services.RestCall[models.TapiOutgoingCallRequest, struct{}](s.Client, http.MethodPost, "/call/outgoing_call_request", payload)
	if callErr != nil {
		logger.Logger.Error("tapi call failed", "error", callErr)
		// t := time.Now().Add(180 * time.Minute)
		// s.RescheduleTaskByID(schedModels.TaskRescheduleRequest{
		// 	TaskID:   task.ID.String(),
		// 	NotifyAt: &t,
		// })
		_ = s.AddMessageToTask(task, "TAPI_ERROR: call request failed or timed out", "system")
		return nil
	}

	logger.Logger.Info("outgoing call initiated successfully", "phone", contact.Contact, "gateway", sipTrunk.BaseIntegrationID.String())
	return nil
}

func (s *TelephonyService) FinishTask(task *schedModels.TaskResponse) (*orchModels.TaskFinishConclusion, error) {
	logger.Logger.Info("TelephonyService FinishTask")

	// Эта функция вызывается шедулером спустя какое-то время неактивности.
	// Она должна завершить задачу, если она не была завершена ранее.
	// Но если задача не была завершена ранее (через CompleteCall), значит что-то пошло не так.
	// В таком случае мы должны завершить задачу с ошибкой.

	_, resErr, _ := s.FailTaskByID(schedModels.TaskFailRequest{
		TaskID: task.ID.String(),
	})
	if resErr != nil {
		logger.Logger.Error("failed to fail task", "error", resErr)
		return nil, resErr
	}

	return &orchModels.TaskFinishConclusion{
		IsLead:           false, // По умолчанию, можно доработать логику определения лида
		Reason:           "Internal error",
		ShouldReschedule: false,
	}, nil
}

func (s *TelephonyService) CompleteCall(request models.CompleteCallRequest) error {
	logger.Logger.Info("TelephonyService CompleteCall", "request", request)

	_, _, err := s.AddMessages(textModels.TaskDescriptionAddMessagesRequest{
		TaskID:   request.TaskId,
		Messages: request.Description,
	})
	if err != nil {
		logger.Logger.Error("failed to add messages to task", "error", err)
		return err
	}

	task, _, err := s.GetTaskByID(schedModels.TaskGetByIDRequest{TaskID: request.TaskId})
	if err != nil {
		logger.Logger.Error("failed to get task", "error", err)
		return err
	}

	user, err := s.GetTaskOwner(task)
	if err != nil {
		logger.Logger.Error("user not found", "error", err)
		return err
	}

	stage, err := s.GetStageFromTask(task)
	if err != nil {
		logger.Logger.Error("stage not found", "error", err)
		return err
	}

	baseIntegration, err := s.GetBaseIntegrationFromStage(stage)
	if err != nil {
		logger.Logger.Error("base integration not found", "error", err)
		return err
	}

	script, err := s.GetStageScript(stage)
	if err != nil {
		logger.Logger.Error("script not found", "error", err)
		return err
	}

	// Get history of sent messages
	dialog := s.BuildDialogFromTask(task)

	summarization, _, err := s.textCore.CreateSummary(textCoreModels.CreateSummaryRequest{
		Dialog: dialog.Dialog,
		Aim:    script.SaleScript,
	})
	if err != nil {
		logger.Logger.Error("text generation failed", "error", err)
		return err
	}

	err = s.ConsumeUserPlanResource(user, baseIntegration, map[string]int{
		"MINUTE":  int(math.Ceil(request.Duration)),
		"MESSAGE": 0,
	}, false)
	if err != nil {
		logger.Logger.Error("not enough minutes", "error", err)
		// Even if there are not enough minutes we still have to complete the task
	}

	_, resErr, _ := s.CompleteTaskByID(schedModels.TaskCompleteRequest{
		TaskID: request.TaskId,

		Result:        &summarization.Reason,
		IsLead:        &summarization.Lead,
		Duration:      &request.Duration,
		RecordingLink: &request.RecordingLink,
	})
	if resErr != nil {
		logger.Logger.Error("failed to complete task", "error", resErr)
		return resErr
	}

	return nil
}

// ===== Вспомогательные методы =====

// getSipTrunkByIntegrationID получает SIP-транк по ID интеграции
func (s *TelephonyService) getSipTrunkByIntegrationID(integrationID uuid.UUID) (*integModels.BaseIntegrationTelephoneResponse, error) {
	// Вызываем L2 integrations-operator для получения SIP-транка
	sipTrunk, _, err := s.IntegrationsOperatorService.GetBaseIntegrationTelephone(integModels.BaseIntegrationGetByIDRequest{
		BaseIntegrationID: integrationID.String(),
	})
	if err != nil {
		return nil, err
	}
	return sipTrunk, nil
}
