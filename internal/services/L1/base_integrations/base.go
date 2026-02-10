package services

import (
	funnelModels "data-orchestrator/internal/api/models/L2/funnel-operator"
	integrationsModels "data-orchestrator/internal/api/models/L2/integrations-operator"
	schedulerModels "data-orchestrator/internal/api/models/L2/scheduler-operator"
	textModels "data-orchestrator/internal/api/models/L2/text-operator"
	userModels "data-orchestrator/internal/api/models/L2/user-operator"
	textCoreModels "data-orchestrator/internal/api/models/L3"
	orchestratorModels "data-orchestrator/internal/api/models/orchestrator"
	"data-orchestrator/internal/config"
	"data-orchestrator/internal/logger"
	"data-orchestrator/internal/services/L2/funnel_operator"
	"data-orchestrator/internal/services/L2/integrations_operator"
	"data-orchestrator/internal/services/L2/scheduler_operator"
	"data-orchestrator/internal/services/L2/text_operator"
	"data-orchestrator/internal/services/L2/user_operator"
	l3_services "data-orchestrator/internal/services/L3"
	"errors"
	"time"

	"github.com/gofrs/uuid"
)

const IN_PROGRESS = "IN_PROGRESS"

func GetOneOrNil[T any](slice *[]T) *T {
	if slice == nil || len(*slice) == 0 {
		return nil
	}
	return &(*slice)[0]
}

type BaseIntegration interface {
	StartTask(task *schedulerModels.TaskResponse) error
	FinishTask(task *schedulerModels.TaskResponse) (*orchestratorModels.TaskFinishConclusion, error)
	StartupIntegration(integration *integrationsModels.BaseIntegrationResponse) error
	ShutdownIntegration(integration *integrationsModels.BaseIntegrationResponse) error
}

type BaseIntegrationsService struct {
	*config.Config

	*integrations_operator.IntegrationsOperatorService
	*funnel_operator.FunnelOperatorService
	*scheduler_operator.SchedulerOperatorService
	*text_operator.TextOperatorService
	*user_operator.UserOperatorService

	*l3_services.TextCoreService
}

func NewBaseIntegrationsService(cfg *config.Config) *BaseIntegrationsService {
	return &BaseIntegrationsService{
		Config: cfg,

		IntegrationsOperatorService: integrations_operator.NewIntegrationsOperatorService(cfg),
		FunnelOperatorService:       funnel_operator.NewFunnelOperatorService(cfg),
		SchedulerOperatorService:    scheduler_operator.NewSchedulerOperatorService(cfg),
		TextOperatorService:         text_operator.NewTextOperatorService(cfg),
		UserOperatorService:         user_operator.NewUserOperatorService(cfg),

		TextCoreService: l3_services.NewTextCoreService(cfg),
	}
}

func (s *BaseIntegrationsService) GetStageFromTask(task *schedulerModels.TaskResponse) (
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

func (s *BaseIntegrationsService) GetStageScript(stage *funnelModels.StageResponse) (
	*funnelModels.StageScriptResponse, error,
) {
	script, err, _ := s.FunnelOperatorService.GetStageScript(funnelModels.StageGetScriptRequest{
		StageID: stage.ID.String(),
	})
	if err != nil {
		logger.Logger.Error("stage script not found", "error", err)
		return nil, err
	}
	return script, nil
}

func (s *BaseIntegrationsService) GetBaseIntegrationFromStage(stage *funnelModels.StageResponse) (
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

func (s *BaseIntegrationsService) FindStageFromBaseIntegration(baseIntegration *integrationsModels.BaseIntegrationResponse) (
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

func (s *BaseIntegrationsService) FindContactByClientID(clientID string, contactType string) (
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

func (s *BaseIntegrationsService) FindClientByContact(contact string, userID uuid.UUID, contactType string) (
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
	var youngest *schedulerModels.ContactResponse = nil
	for _, v := range *contacts {
		if youngest == nil || v.CreatedAt.After(youngest.CreatedAt) {
			youngest = &v
		}
	}
	if youngest == nil {
		logger.Logger.Error("contact not found, creating new client")

		clients, _, err := s.SchedulerOperatorService.CreateClient(schedulerModels.ClientsCreateRequest{
			UserID: userID,
			Clients: []schedulerModels.ClientCreateRequest{{
				Name: contact,
				Contacts: &[]schedulerModels.ClientContactCreateRequest{{
					Contact:     contact,
					ContactType: contactType,
				}},
			}},
		})
		if err != nil {
			logger.Logger.Error("failed to create new client", "error", err)
			return nil, err
		}

		client := GetOneOrNil(clients)
		if client == nil {
			logger.Logger.Error("client not found after being created")
			return nil, errors.New("client not found after being created")
		}

		return client, nil
	}

	client, _, err := s.SchedulerOperatorService.GetClientByID(schedulerModels.ClientGetByIDRequest{
		ClientID: youngest.ClientID.String(),
	})
	if err != nil {
		logger.Logger.Error("client not found", "error", err)
		return nil, err
	}
	return client, nil
}

func (s *BaseIntegrationsService) FindProgressingTaskByClientAndStage(client *schedulerModels.ClientResponse, stage *funnelModels.StageResponse) (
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

	for _, t := range tasks.Tasks {
		if t.TaskStatus == IN_PROGRESS {
			return &t, nil
		}
	}
	logger.Logger.Info("task created/in_progress not found. creating a new one.")

	taskStatus := "IN_PROGRESS"
	task, _, err := s.SchedulerOperatorService.CreateTask(schedulerModels.TaskCreateRequest{
		ClientID:            client.ID,
		StageID:             stage.ID,
		NotifyAt:            time.Now(),
		TaskStatus:          &taskStatus,
		NotificationPurpose: "INCOMING MESSAGE",
	})
	if err != nil {
		logger.Logger.Error("task not created", "error", err)
		return nil, err
	}
	if task == nil {
		logger.Logger.Error("task not found")
		return nil, errors.New("task not found")
	}
	return task, nil
}

func (s *BaseIntegrationsService) GetScriptFromStage(stage *funnelModels.StageResponse) (
	string, error,
) {
	parts, resErr, _ := s.FunnelOperatorService.GetStageScript(funnelModels.StageGetScriptRequest{
		StageID: stage.ID.String(),
	})
	if resErr != nil {
		logger.Logger.Error("script not found", "error", resErr)
		return "", resErr
	}

	script, _, err := s.TextCoreService.ComposeScript(textCoreModels.ScriptRequest{
		DialogContext:  parts.DialogContext,
		SaleScript:     parts.SaleScript,
		ServiceContext: parts.ServiceContext,
	})
	if err != nil {
		logger.Logger.Error("script not found", "error", err)
		return "", err
	}
	return script.TextScript, nil
}

func (s *BaseIntegrationsService) BuildDialogFromTask(task *schedulerModels.TaskResponse) textCoreModels.TextGenerateRequest {
	messages, _, err := s.TextOperatorService.GetDialogByTaskID(textModels.TaskDescriptionGetByIDRequest{
		TaskID: task.ID.String(),
	})
	if err != nil {
		logger.Logger.Error("dialog not found", "error", err)
		return textCoreModels.TextGenerateRequest{}
	}
	var res = []textCoreModels.TextMessage{}
	for _, v := range *messages {
		res = append(res, textCoreModels.TextMessage{
			Role:    v.DescriptionRole,
			Context: v.Content,
		})
	}
	return textCoreModels.TextGenerateRequest{
		Dialog: res,
	}
}

func (s *BaseIntegrationsService) AppendPromptToDialog(dialog *textCoreModels.TextGenerateRequest, prompt string) textCoreModels.TextGenerateRequest {
	messages := []textCoreModels.TextMessage{
		{
			Role:    "system",
			Context: prompt,
		},
		{
			Role:    "user",
			Context: "Здравствуйте, зачем пишете?",
		},
	}
	dialog.Dialog = append(messages, dialog.Dialog...)
	return *dialog
}

func (s *BaseIntegrationsService) AddMessageToTask(task *schedulerModels.TaskResponse, message string, role string) error {
	_, _, err := s.TextOperatorService.AddMessages(textModels.TaskDescriptionAddMessagesRequest{
		TaskID: task.ID.String(),
		Messages: []textModels.TaskDescriptionCreateMessageRequest{
			{
				Content:         message,
				DescriptionRole: role,
			},
		},
	})
	return err
}

func (s *BaseIntegrationsService) GetTaskOwner(task *schedulerModels.TaskResponse) (
	*userModels.UserResponse, error,
) {
	stage, err := s.GetStageFromTask(task)
	if err != nil {
		logger.Logger.Error("stage not found", "error", err)
		return nil, err
	}

	funnel, resErr, _ := s.FunnelOperatorService.GetFunnelByID(funnelModels.FunnelGetByIDRequest{
		FunnelID: stage.FunnelID.String(),
	})
	if resErr != nil {
		logger.Logger.Error("funnel not found", "error", resErr)
		return nil, resErr
	}

	user, _, err := s.UserOperatorService.GetUserByID(userModels.GetUserByIDRequest{
		UserID: funnel.UserID.String(),
	})
	if err != nil {
		logger.Logger.Error("user not found", "error", err)
		return nil, err
	}

	return user, nil
}

func (s *BaseIntegrationsService) ConsumeUserPlanResource(
	user *userModels.UserResponse, baseIntegration *integrationsModels.BaseIntegrationResponse, resources map[string]int, dry bool,
) error {
	_, _, err := s.UserOperatorService.ConsumePlan(userModels.ConsumePlanRequest{
		UserID:            user.ID.String(),
		BaseIntegrationID: baseIntegration.ID,
		Dry:               dry,
		Resources:         resources,
	})
	return err
}
