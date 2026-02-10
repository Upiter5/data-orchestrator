package services

import (
	"data-orchestrator/internal/api/models"
	whatsappModels "data-orchestrator/internal/api/models/L1"
	integrationsModels "data-orchestrator/internal/api/models/L2/integrations-operator"
	schedulerModels "data-orchestrator/internal/api/models/L2/scheduler-operator"
	textCoreModels "data-orchestrator/internal/api/models/L3"
	orchestratorModels "data-orchestrator/internal/api/models/orchestrator"
	"data-orchestrator/internal/config"
	"data-orchestrator/internal/logger"
	"data-orchestrator/internal/services"
	"data-orchestrator/internal/services/L2/funnel_operator"
	"data-orchestrator/internal/services/L2/scheduler_operator"
	"data-orchestrator/internal/services/L2/text_operator"
	l3_services "data-orchestrator/internal/services/L3"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/go-resty/resty/v2"
	"github.com/gofrs/uuid"
	"github.com/gorilla/websocket"
)

type WhatsAppService struct {
	*services.Service
	*BaseIntegrationsService

	funnelService    *funnel_operator.FunnelOperatorService
	schedulerService *scheduler_operator.SchedulerOperatorService
	textService      *text_operator.TextOperatorService
	textCore         *l3_services.TextCoreService
}

func NewWhatsAppService(cfg *config.Config) *WhatsAppService {
	return &WhatsAppService{
		BaseIntegrationsService: NewBaseIntegrationsService(cfg),
		Service:                 services.NewService(cfg.BaseURL.L1.WhatsApp),

		funnelService:    funnel_operator.NewFunnelOperatorService(cfg),
		schedulerService: scheduler_operator.NewSchedulerOperatorService(cfg),
		textService:      text_operator.NewTextOperatorService(cfg),
		textCore:         l3_services.NewTextCoreService(cfg),
	}
}

// =============================================================================
// User interface
// =============================================================================

func (s *WhatsAppService) CreateIntegration(
	userID uuid.UUID, name string,
) (<-chan whatsappModels.WhatsappLoginIntegrationWsResponse, *models.Error, *websocket.Conn) {
	ch, e, ws := s.CreateIntegrationWs()
	if e != nil {
		return nil, e, nil
	}

	res := make(chan whatsappModels.WhatsappLoginIntegrationWsResponse)
	go func() {
		defer close(res)
		defer ws.Close()
		for resp := range ch {
			if resp.Event == "SUCCESS" {
				_, _, err := s.IntegrationsOperatorService.CreateBaseIntegrationWhatsApp(integrationsModels.BaseIntegrationWhatsAppCreateRequest{
					UserID: userID,
					Name:   name,

					JID:         resp.JID,
					PhoneNumber: resp.JID,
					IsLoggedIn:  true,
					IsActive:    false,
				})
				if err != nil {
					logger.Logger.Error("integration not created", "error", err)
				}
				res <- resp
				return // stop reading once we have a final status
			} else {
				res <- resp
			}
		}
	}()

	return res, e, ws
}

// =============================================================================
// Base functions
// =============================================================================

func (s *WhatsAppService) StartTask(
	task *schedulerModels.TaskResponse,
) error {
	logger.Logger.Info("WhatsAppService StartTask")

	stage, err := s.GetStageFromTask(task)
	if err != nil {
		logger.Logger.Error("stage not found", "error", err)
		return err
	}

	integration, err := s.GetBaseIntegrationFromStage(stage)
	if err != nil {
		logger.Logger.Error("base integration not found", "error", err)
		return err
	}

	// Get whatsapp integration data (for JID)
	baseIntegrationID := integration.ID.String()
	res, _, err := s.IntegrationsOperatorService.GetBaseIntegrationWhatsApp(integrationsModels.BaseIntegrationWhatsAppGetRequest{
		BaseIntegrationID: &baseIntegrationID,
	})
	if err != nil {
		logger.Logger.Error("whatsapp integration not found", "error", err)
		return err
	}
	whatsapp := GetOneOrNil(res)
	if whatsapp == nil {
		logger.Logger.Error("whatsapp integration not found")
		return errors.New("whatsapp integration not found")
	}

	// Get client data (who should we message)
	contact, err := s.FindContactByClientID(task.ClientID.String(), "WHATSAPP")
	if err != nil {
		logger.Logger.Error("contact not found", "error", err)
		return err
	}

	// Get script
	script, err := s.GetScriptFromStage(stage)
	if err != nil {
		logger.Logger.Error("script not found", "error", err)
		return err
	}

	// Get history of sent messages
	messages := s.BuildDialogFromTask(task)
	dialog := s.AppendPromptToDialog(&messages, script)

	// Generate messages to send
	msg, _, err := s.textCore.GenerateTextMessage(dialog)
	if err != nil {
		logger.Logger.Error("text generation failed", "error", err)
		return err
	}

	if err := s.SendMessage(task, whatsappModels.MessageWhatsappSendRequest{
		JID:     whatsapp.JID,
		To:      contact.Contact,
		Message: msg.Message,
	}); err != nil {
		logger.Logger.Error("message not sent", "error", err)
		return err
	}
	return nil
}

func (s *WhatsAppService) FinishTask(
	task *schedulerModels.TaskResponse,
) (*orchestratorModels.TaskFinishConclusion, error) {
	logger.Logger.Info("WhatsAppService FinishTask")

	stage, err := s.GetStageFromTask(task)
	if err != nil {
		logger.Logger.Error("stage not found", "error", err)
		return nil, err
	}

	script, err := s.GetStageScript(stage)
	if err != nil {
		logger.Logger.Error("script not found", "error", err)
		return nil, err
	}

	// Get history of sent messages
	messages := s.BuildDialogFromTask(task)

	summarization, _, err := s.textCore.CreateSummary(textCoreModels.CreateSummaryRequest{
		Dialog: messages.Dialog,
		Aim:    script.SaleScript,
	})
	if err != nil {
		logger.Logger.Error("text generation failed", "error", err)
		return nil, err
	}

	logger.Logger.Info("Summarization results", "summarization", summarization)

	// Logic here
	return &orchestratorModels.TaskFinishConclusion{
		IsLead:           summarization.Lead,
		Reason:           summarization.Reason,
		ShouldReschedule: false,
	}, nil
}

func (s *WhatsAppService) ReceiveMessage(
	msg whatsappModels.MessageWhatsappReceived,
) error {
	logger.Logger.Info("WhatsAppService ReceiveMessage")

	// Get whatsapp integration by JID received (to get integration id)
	res, _, err := s.IntegrationsOperatorService.GetBaseIntegrationWhatsApp(integrationsModels.BaseIntegrationWhatsAppGetRequest{
		JID: &msg.JID,
	})
	if err != nil {
		logger.Logger.Error("whatsapp integration not found", "error", err)
		return err
	}
	whatsapp := GetOneOrNil(res)
	if whatsapp == nil {
		logger.Logger.Error("whatsapp integration not found")
		return errors.New("whatsapp integration not found")
	}

	// Get base integration, primarily for user id.
	baseIntegration, _, err := s.IntegrationsOperatorService.GetBaseIntegrationByID(integrationsModels.BaseIntegrationGetByIDRequest{
		BaseIntegrationID: whatsapp.BaseIntegrationID.String(),
	})
	if err != nil {
		logger.Logger.Error("integration not found", "error", err)
		return err
	}

	logger.Logger.Info("WhatsApp integration received", "whatsapp", whatsapp)
	logger.Logger.Info("Base integration received", "integration", baseIntegration)

	client, err := s.FindClientByContact(msg.From, baseIntegration.UserID, "WHATSAPP")
	if err != nil {
		logger.Logger.Error("client not found", "error", err)
		return err
	}

	// Based on integration id, get stage that this integration is connected to.
	stage, err := s.funnelService.GetStageByBaseIntegrationID(baseIntegration.ID)
	if err != nil {
		logger.Logger.Error("stage not found", "error", err)
		return err
	}
	logger.Logger.Info("stage received", "stage", stage)

	task, err := s.FindProgressingTaskByClientAndStage(client, stage)
	if err != nil {
		logger.Logger.Error("task not found", "error", err)
		return err
	}

	// Get script
	script, err := s.GetScriptFromStage(stage)
	if err != nil {
		logger.Logger.Error("script not found", "error", err)
		return err
	}

	if err := s.AddMessageToTask(task, msg.Message, "user"); err != nil {
		logger.Logger.Error("message was not added to task", "error", err)
		return err
	}

	// Get history of sent messages
	messages := s.BuildDialogFromTask(task)
	dialog := s.AppendPromptToDialog(&messages, script)

	// Generate message to send
	textCoreMessage, _, err := s.textCore.GenerateTextMessage(dialog)
	if err != nil {
		logger.Logger.Error("text generation failed", "error", err)
		return err
	}

	logger.Logger.Info("text core message received", "message", textCoreMessage)

	// Send message to L1
	if err := s.SendMessage(task, whatsappModels.MessageWhatsappSendRequest{
		JID:     msg.JID,
		To:      msg.From,
		Message: textCoreMessage.Message,
	}); err != nil {
		logger.Logger.Error("message not sent", "error", err)
		return err
	}

	return nil
}

func (s *WhatsAppService) SendMessage(
	task *schedulerModels.TaskResponse,
	msg whatsappModels.MessageWhatsappSendRequest,
) error {
	logger.Logger.Info("WhatsAppService SendMessage")

	_, _, err := s.RequestSendMessage(msg)
	if err != nil {
		logger.Logger.Error("message not sent", "error", err)
		return err
	}

	if err := s.AddMessageToTask(task, msg.Message, "assistant"); err != nil {
		logger.Logger.Error("message was not added to task", "error", err)
		return err
	}

	return nil
}

func (s *WhatsAppService) StartupIntegration(integration *integrationsModels.BaseIntegrationResponse) error {
	logger.Logger.Info("WhatsAppService StartupIntegration")

	id := integration.ID.String()
	integrations, _, err := s.IntegrationsOperatorService.GetBaseIntegrationWhatsApp(integrationsModels.BaseIntegrationWhatsAppGetRequest{
		BaseIntegrationID: &id,
	})
	if err != nil {
		logger.Logger.Error("whatsapp integration not found", "error", err)
		return err
	}
	whatsapp := GetOneOrNil(integrations)
	if whatsapp == nil {
		logger.Logger.Error("whatsapp integration not found")
		return errors.New("whatsapp integration not found")
	}
	_, _, err = s.StartIntegration(whatsappModels.WhatsappStartIntegrationRequest{
		JID: whatsapp.JID,
	})
	if err != nil {
		logger.Logger.Error("whatsapp integration not started", "error", err)
		return err
	}

	return nil
}

func (s *WhatsAppService) ShutdownIntegration(integration *integrationsModels.BaseIntegrationResponse) error {
	logger.Logger.Info("WhatsAppService ShutdownIntegration")

	id := integration.ID.String()
	integrations, _, err := s.IntegrationsOperatorService.GetBaseIntegrationWhatsApp(integrationsModels.BaseIntegrationWhatsAppGetRequest{
		BaseIntegrationID: &id,
	})

	logger.Logger.Info("whatsapp integrations received", "integrations", integrations)

	if err != nil {
		logger.Logger.Error("whatsapp integration not found", "error", err)
		return err
	}
	whatsapp := GetOneOrNil(integrations)
	logger.Logger.Info("whatsapp integration received", "whatsapp", whatsapp)
	if whatsapp == nil {
		logger.Logger.Error("whatsapp integration not found")
		return errors.New("whatsapp integration not found")
	}
	logger.Logger.Info("stopping whatsapp integration", "whatsapp", whatsapp)
	go func() {
		_, _, err = s.StopIntegration(whatsappModels.WhatsappStopIntegrationRequest{
			JID: whatsapp.JID,
		})
		logger.Logger.Info("whatsapp integration stopped", "whatsapp", whatsapp)
		if err != nil {
			logger.Logger.Error("whatsapp integration not stopped", "error", err)
			return
			//return err
		}
		logger.Logger.Info("whatsapp integration stopped successfully", "whatsapp", whatsapp)
	}()

	return nil
}

// =============================================================================
// Helper
// =============================================================================

func (s *WhatsAppService) FindOrCreateClientByPhone(userID uuid.UUID, phone string) (*schedulerModels.ClientResponse, error) {
	id := userID.String()
	contactType := "WHATSAPP"
	contacts, _, err := s.schedulerService.GetContacts(schedulerModels.ContactGetRequest{
		UserID:      &id,
		ContactType: &contactType,
		Contact:     &phone,
	})
	if err == nil && contacts != nil && len(*contacts) > 0 { // Found existing client
		contact := GetOneOrNil(contacts)
		client, _, err := s.schedulerService.GetClientByID(schedulerModels.ClientGetByIDRequest{
			ClientID: contact.ClientID.String(),
		})
		if err != nil {
			logger.Logger.Error("client not found, which is strange", "error", err)
			return nil, err
		}
		return client, nil
	}

	// Create client
	client, _, err := s.schedulerService.CreateClient(schedulerModels.ClientsCreateRequest{
		UserID: userID,
		Clients: []schedulerModels.ClientCreateRequest{
			{
				Name: phone,
				Contacts: &[]schedulerModels.ClientContactCreateRequest{
					{
						ContactType: contactType,
						Contact:     phone,
					},
				},
			},
		},
	})
	if err != nil {
		logger.Logger.Error("client not created", "error", err)
		return nil, err
	}
	res := GetOneOrNil(client)
	if res == nil {
		logger.Logger.Error("client not created, which is strange")
		return nil, errors.New("client not created, which is strange")
	}
	return res, nil
}

// =============================================================================
// Handlers
// =============================================================================

func (s *WhatsAppService) NewIntegration(data whatsappModels.WhatsappNewIntegrationRequest) (
	*struct{}, *resty.Response, error,
) {
	return services.RestCall[
		whatsappModels.WhatsappNewIntegrationRequest, struct{},
	](s.Client, http.MethodPost, "/new_integration", data)
}

func (s *WhatsAppService) StartIntegration(data whatsappModels.WhatsappStartIntegrationRequest) (
	*struct{}, *resty.Response, error,
) {
	return services.RestCall[
		whatsappModels.WhatsappStartIntegrationRequest, struct{},
	](s.Client, http.MethodPost, "/start", data)
}

func (s *WhatsAppService) StopIntegration(data whatsappModels.WhatsappStopIntegrationRequest) (
	*struct{}, *resty.Response, error,
) {
	return services.RestCall[
		whatsappModels.WhatsappStopIntegrationRequest, struct{},
	](s.Client, http.MethodPost, "/stop", data)
}

func (s *WhatsAppService) CreateIntegrationWs() (
	<-chan whatsappModels.WhatsappLoginIntegrationWsResponse, *models.Error, *websocket.Conn,
) {
	// Create channel for responses
	respChan := make(chan whatsappModels.WhatsappLoginIntegrationWsResponse)

	// Build WebSocket URL
	url := strings.Replace(s.BaseURL, "http", "ws", 1)
	c, _, err := websocket.DefaultDialer.Dial(url+"/create", nil)
	if err != nil {
		logger.Logger.Error("dial error:", "error", err)
		close(respChan)
		return nil, &models.Error{Code: "ERR_CONNECTION", Message: err.Error()}, nil
	}

	// Read messages in a goroutine
	go func() {
		defer close(respChan)
		defer c.Close()

		for {
			_, msg, err := c.ReadMessage()
			if err != nil {
				logger.Logger.Error("read error:", "error", err)
				return
			}

			var parsed whatsappModels.WhatsappLoginIntegrationWsResponse
			if err := json.Unmarshal(msg, &parsed); err != nil {
				logger.Logger.Error("json parse error:", "error", err)
				continue // skip malformed messages
			}

			// Push parsed response into channel
			respChan <- parsed
		}
	}()

	return respChan, nil, c
}

func (s *WhatsAppService) RemoveIntegration(data whatsappModels.WhatsappRemoveIntegrationRequest) (
	*struct{}, *resty.Response, error,
) {
	return services.RestCall[
		whatsappModels.WhatsappRemoveIntegrationRequest, struct{},
	](s.Client, http.MethodDelete, "/remove_integration/"+data.PhoneNumber, data)
}

func (s *WhatsAppService) RequestSendMessage(data whatsappModels.MessageWhatsappSendRequest) (
	*struct{}, *resty.Response, error,
) {
	return services.RestCall[
		whatsappModels.MessageWhatsappSendRequest, struct{},
	](s.Client, http.MethodPost, "/send", data)
}

func (s *WhatsAppService) GetIntegrationCount() (
	*whatsappModels.WhatsappIntegrationCountResponse, *resty.Response, error,
) {
	return services.RestCall[
		struct{}, whatsappModels.WhatsappIntegrationCountResponse,
	](s.Client, http.MethodGet, "/worker/integration_count", struct{}{})
}
