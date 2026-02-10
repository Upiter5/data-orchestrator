package services

import (
	funnelModels "data-orchestrator/internal/api/models/L2/funnel-operator"
	integrationsModels "data-orchestrator/internal/api/models/L2/integrations-operator"
	schedulerModels "data-orchestrator/internal/api/models/L2/scheduler-operator"
	orchestratorModels "data-orchestrator/internal/api/models/orchestrator"
	"data-orchestrator/internal/config"
	"data-orchestrator/internal/logger"
	"data-orchestrator/internal/services/L2/funnel_operator"
	"data-orchestrator/internal/services/L2/integrations_operator"
	"data-orchestrator/internal/services/L2/scheduler_operator"
	"data-orchestrator/internal/services/L2/text_operator"
	"errors"

	"github.com/gofrs/uuid"
)

type NotifierIntegration interface {
	ReportTask(integration *integrationsModels.NotifierIntegrationResponse, task *schedulerModels.TaskResponse, conclusion *orchestratorModels.TaskFinishConclusion) error
}

type NotifierIntegrationsService struct {
	*config.Config

	*integrations_operator.IntegrationsOperatorService
	*funnel_operator.FunnelOperatorService
	*scheduler_operator.SchedulerOperatorService
	*text_operator.TextOperatorService
}

func GetOneOrNil[T any](slice *[]T) *T {
	if slice == nil || len(*slice) == 0 {
		return nil
	}
	return &(*slice)[0]
}

func NewNotifierIntegrationsService(cfg *config.Config) *NotifierIntegrationsService {
	return &NotifierIntegrationsService{
		Config: cfg,

		IntegrationsOperatorService: integrations_operator.NewIntegrationsOperatorService(cfg),
		FunnelOperatorService:       funnel_operator.NewFunnelOperatorService(cfg),
		SchedulerOperatorService:    scheduler_operator.NewSchedulerOperatorService(cfg),
		TextOperatorService:         text_operator.NewTextOperatorService(cfg),
	}
}

func (s *NotifierIntegrationsService) GetStageFromTask(task *schedulerModels.TaskResponse) (
	*funnelModels.StageResponse, error,
) {
	stage, err, _ := s.FunnelOperatorService.GetStageByID(funnelModels.StageGetByIDRequest{
		StageID: task.StageID.String(),
	})
	if err != nil {
		logger.Logger.Error("stage not found", "error", err)
		return nil, err
	}
	return stage, nil
}

func (s *NotifierIntegrationsService) GetBaseIntegrationFromStage(stage *funnelModels.StageResponse) (
	*integrationsModels.BaseIntegrationResponse, error,
) {
	BaseIntegration, _, err := s.IntegrationsOperatorService.GetBaseIntegrationByID(integrationsModels.BaseIntegrationGetByIDRequest{
		BaseIntegrationID: stage.BaseIntegrationID.String(),
	})
	if err != nil {
		logger.Logger.Error("base integration not found", "error", err)
		return nil, err
	}
	return BaseIntegration, nil
}

func (s *NotifierIntegrationsService) FindStageFromBaseIntegration(baseIntegration *integrationsModels.BaseIntegrationResponse) (
	*funnelModels.StageResponse, error,
) {
	id := baseIntegration.ID.String()
	stages, err, _ := s.FunnelOperatorService.GetStages(funnelModels.StagesGetRequest{
		BaseIntegrationID: &id,
	})
	if err != nil {
		logger.Logger.Error("stages not found", "error", err)
		return nil, err
	}
	return GetOneOrNil(stages), nil
}

func (s *NotifierIntegrationsService) FindContactByClientID(clientID string, contactType string) (
	*schedulerModels.ContactResponse, error,
) {
	contacts, _, err := s.SchedulerOperatorService.GetContacts(schedulerModels.ContactGetRequest{
		ClientID:    &clientID,
		ContactType: &contactType,
	})
	if err != nil {
		logger.Logger.Error("contacts not found", "error", err)
		return nil, err
	}
	c := GetOneOrNil(contacts)
	if c == nil {
		logger.Logger.Error("contact not found")
		return nil, errors.New("contact not found")
	}
	return c, nil
}

func (s *NotifierIntegrationsService) FindClientByContact(contact string, userID uuid.UUID, contactType string) (
	*schedulerModels.ClientResponse, error,
) {
	uid := userID.String()
	contacts, _, err := s.SchedulerOperatorService.GetContacts(schedulerModels.ContactGetRequest{
		Contact:     &contact,
		UserID:      &uid,
		ContactType: &contactType,
	})
	if err != nil {
		logger.Logger.Error("contacts not found", "error", err)
		return nil, err
	}
	c := GetOneOrNil(contacts)
	if c == nil {
		logger.Logger.Error("contact not found")
		return nil, errors.New("contact not found")
	}

	client, _, err := s.SchedulerOperatorService.GetClientByID(schedulerModels.ClientGetByIDRequest{
		ClientID: c.ClientID.String(),
	})
	if err != nil {
		logger.Logger.Error("client not found", "error", err)
		return nil, err
	}
	return client, nil
}

func (s *NotifierIntegrationsService) FindTaskByClientAndStage(client *schedulerModels.ClientResponse, stage *funnelModels.StageResponse) (
	*schedulerModels.TaskResponse, error,
) {
	cid := client.ID.String()
	sid := stage.ID.String()
	logger.Logger.Info("client and stage received", "client", client, "stage", stage)
	tasks, _, err := s.SchedulerOperatorService.GetTasks(schedulerModels.TasksGetRequest{
		ClientID: &cid,
		StageID:  &sid,
	})
	if err != nil {
		logger.Logger.Error("tasks not found", "error", err)
		return nil, err
	}
	task := GetOneOrNil(&tasks.Tasks)
	if task == nil {
		logger.Logger.Error("task not found")
		return nil, errors.New("task not found")
	}
	return task, nil
}
