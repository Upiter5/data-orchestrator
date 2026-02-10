package orchestrator

import (
	funnelModels "data-orchestrator/internal/api/models/L2/funnel-operator"
	integrationsModels "data-orchestrator/internal/api/models/L2/integrations-operator"
	schedulerModels "data-orchestrator/internal/api/models/L2/scheduler-operator"
	"data-orchestrator/internal/config"
	"data-orchestrator/internal/logger"
	base_services "data-orchestrator/internal/services/L1/base_integrations"
	notifier_services "data-orchestrator/internal/services/L1/notifier_integrations"
	"data-orchestrator/internal/services/L2/funnel_operator"
	"data-orchestrator/internal/services/L2/integrations_operator"
	"data-orchestrator/internal/services/L2/scheduler_operator"
	"errors"

	"github.com/gofrs/uuid"
)

type TaskService struct {
	*config.Config

	*scheduler_operator.SchedulerOperatorService
	*funnel_operator.FunnelOperatorService
	*integrations_operator.IntegrationsOperatorService
}

func NewTaskService(cfg *config.Config) *TaskService {
	return &TaskService{
		Config: cfg,

		SchedulerOperatorService:    scheduler_operator.NewSchedulerOperatorService(cfg),
		FunnelOperatorService:       funnel_operator.NewFunnelOperatorService(cfg),
		IntegrationsOperatorService: integrations_operator.NewIntegrationsOperatorService(cfg),
	}
}

func (s *TaskService) GetTaskIntegrationType(taskID uuid.UUID) (*schedulerModels.TaskResponse, string, error) {
	task, _, err := s.SchedulerOperatorService.GetTaskByID(
		schedulerModels.TaskGetByIDRequest{TaskID: taskID.String()},
	)
	if err != nil {
		return nil, "", err
	}

	stage, resErr, _ := s.FunnelOperatorService.GetStageByID(
		funnelModels.StageGetByIDRequest{StageID: task.StageID.String()},
	)
	if resErr != nil {
		return task, "", resErr
	}

	if stage.BaseIntegrationID == nil {
		return task, "", errors.New("base integration not found")
	}

	integration, _, err := s.IntegrationsOperatorService.GetBaseIntegrationByID(
		integrationsModels.BaseIntegrationGetByIDRequest{BaseIntegrationID: stage.BaseIntegrationID.String()},
	)
	if err != nil {
		return task, "", err
	}

	return task, integration.BaseIntegrationType, nil
}

func (s *TaskService) StartTask(taskID uuid.UUID) error {
	// Mark task as "Starting up"
	_, resErr, _ := s.SchedulerOperatorService.StartTaskByID(schedulerModels.TaskGetByIDRequest{TaskID: taskID.String()})
	if resErr != nil {
		logger.Logger.Error("Failed to start task through scheduler-operator", "error", resErr)
		return resErr
	}

	task, integrationType, err := s.GetTaskIntegrationType(taskID)
	if err != nil {
		logger.Logger.Error("Failed to get task", "error", err)
		return err
	}

	var service base_services.BaseIntegration
	switch integrationType {
	case "TELEGRAM_BOT":
		service = base_services.NewTelegramUserBotService(s.Config)
	case "WHATSAPP":
		service = base_services.NewWhatsAppService(s.Config)
	case "WABA":
		service = base_services.NewWabaService(s.Config)
	case "TELEPHONE":
		service = base_services.NewTelephonyService(s.Config)
	}
	err = service.StartTask(task)

	// Decide whether we "progress" it or "fail"
	if err != nil {
		logger.Logger.Error("Failed to start task", "error", err)

		_, resErr, _ := s.SchedulerOperatorService.FailTaskByID(schedulerModels.TaskFailRequest{
			TaskID: taskID.String(),
		})
		if resErr != nil {
			logger.Logger.Error("Failed to fail task through scheduler-operator", "error", resErr)
			return resErr
		}
		return err
	}

	_, resErr, _ = s.SchedulerOperatorService.AcceptTaskByID(schedulerModels.TaskGetByIDRequest{TaskID: taskID.String()})
	if resErr != nil {
		logger.Logger.Error("Failed to accept task through scheduler-operator", "error", resErr)
		return resErr
	}

	return nil
}

func (s *TaskService) FinishTask(taskID uuid.UUID) error {
	task, integrationType, err := s.GetTaskIntegrationType(taskID)
	if err != nil {
		logger.Logger.Error("Failed to get task", "error", err)
		if task != nil { // something went wrong, for example stage was deleted
			_, resErr, _ := s.SchedulerOperatorService.FailTaskByID(schedulerModels.TaskFailRequest{
				TaskID: taskID.String(),
			})
			if resErr != nil {
				logger.Logger.Error("Failed to fail task on error through scheduler-operator", "error", resErr)
				return resErr
			}
		}
		return err
	}

	// Select integration based on the string type
	var service base_services.BaseIntegration
	switch integrationType {
	case "TELEGRAM_BOT":
		service = base_services.NewTelegramUserBotService(s.Config)
	case "WHATSAPP":
		service = base_services.NewWhatsAppService(s.Config)
	case "WABA":
		service = base_services.NewWabaService(s.Config)
	case "TELEPHONE":
		service = base_services.NewTelephonyService(s.Config)
	}

	// Try to finish the task (get conclusion and stuff)
	conclusion, err := service.FinishTask(task)
	if err != nil {
		logger.Logger.Error("Failed to finish task through integration", "error", err)

		_, resErr, _ := s.SchedulerOperatorService.FailTaskByID(schedulerModels.TaskFailRequest{
			TaskID: taskID.String(),
		})
		if resErr != nil {
			logger.Logger.Error("Failed to fail task through scheduler-operator", "error", resErr)
			return resErr
		}
		return err
	}

	// Send the data to all connected notifier integrations
	stageID := task.StageID.String()
	integrations, _, err := s.IntegrationsOperatorService.GetNotifierIntegrations(
		integrationsModels.NotifierIntegrationGetRequest{
			StageID: &stageID,
		},
	)
	if err != nil {
		logger.Logger.Error("Failed to get notifier integrations", "error", err)
		return err
	}

	for _, integration := range *integrations {
		var service notifier_services.NotifierIntegration
		switch integration.NotifierIntegrationType {
		case "TELEGRAM":
			service = notifier_services.NewTelegramNotifierService(s.Config)
		}

		err = service.ReportTask(&integration, task, conclusion)
		if err != nil {
			logger.Logger.Error("Failed to report task through notifier-integrations", "error", err)
			// Should we return if here? Task was completed, it's just the notifier that failed
		}
	}

	_, resErr, _ := s.SchedulerOperatorService.CompleteTaskByID(schedulerModels.TaskCompleteRequest{
		TaskID: taskID.String(),

		Result: &conclusion.Reason,
		IsLead: &conclusion.IsLead,
	})
	if resErr != nil {
		logger.Logger.Error("Failed to complete task through scheduler-operator", "error", resErr)
		return resErr
	}

	return nil
}

func (s *TaskService) StartupIntegrationsOfFunnel(funnelID uuid.UUID) error {
	funnel, resErr, _ := s.FunnelOperatorService.GetFunnelByID(
		funnelModels.FunnelGetByIDRequest{FunnelID: funnelID.String()},
	)
	if resErr != nil {
		logger.Logger.Error("Failed to get funnel", "error", resErr)
		return resErr
	}

	id := funnel.ID.String()
	stages, resErr, _ := s.FunnelOperatorService.GetStages(
		funnelModels.StagesGetRequest{
			FunnelID: &id,
		},
	)
	if resErr != nil {
		logger.Logger.Error("Failed to get stages", "error", resErr)
		return resErr
	}

	for _, stage := range *stages {
		integration, _, err := s.IntegrationsOperatorService.GetBaseIntegrationByID(
			integrationsModels.BaseIntegrationGetByIDRequest{BaseIntegrationID: stage.BaseIntegrationID.String()},
		)
		if err != nil {
			logger.Logger.Error("Failed to get base integration", "error", err)
			return err
		}
		var service base_services.BaseIntegration
		switch integration.BaseIntegrationType {
		case "TELEGRAM_BOT":
			service = base_services.NewTelegramUserBotService(s.Config)
		case "WHATSAPP":
			service = base_services.NewWhatsAppService(s.Config)
		case "WABA":
			service = base_services.NewWabaService(s.Config)
		case "TELEPHONE":
			service = base_services.NewTelephonyService(s.Config)
		}
		err = service.StartupIntegration(integration)
		if err != nil {
			logger.Logger.Error("Failed to startup integration", "error", err)
			return err
		}
	}

	return nil
}

func (s *TaskService) ShutdownIntegrationsOfFunnel(funnelID uuid.UUID) error {
	funnel, resErr, _ := s.FunnelOperatorService.GetFunnelByID(
		funnelModels.FunnelGetByIDRequest{FunnelID: funnelID.String()},
	)
	if resErr != nil {
		logger.Logger.Error("Failed to get funnel", "error", resErr)
		return resErr
	}

	id := funnel.ID.String()
	stages, resErr, _ := s.FunnelOperatorService.GetStages(
		funnelModels.StagesGetRequest{
			FunnelID: &id,
		},
	)
	if resErr != nil {
		logger.Logger.Error("Failed to get stages", "error", resErr)
		return resErr
	}

	for _, stage := range *stages {
		integration, _, err := s.IntegrationsOperatorService.GetBaseIntegrationByID(
			integrationsModels.BaseIntegrationGetByIDRequest{BaseIntegrationID: stage.BaseIntegrationID.String()},
		)
		if err != nil {
			logger.Logger.Error("Failed to get base integration", "error", err)
			return err
		}
		var service base_services.BaseIntegration
		switch integration.BaseIntegrationType {
		case "TELEGRAM_BOT":
			service = base_services.NewTelegramUserBotService(s.Config)
		case "WHATSAPP":
			service = base_services.NewWhatsAppService(s.Config)
		case "WABA":
			service = base_services.NewWabaService(s.Config)
		case "TELEPHONE":
			service = base_services.NewTelephonyService(s.Config)
		}
		err = service.ShutdownIntegration(integration)
		if err != nil {
			logger.Logger.Error("Failed to shutdown integration", "error", err)
			return err
		}
	}

	return nil
}
