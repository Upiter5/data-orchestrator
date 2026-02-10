package services

import (
	l1Models "data-orchestrator/internal/api/models/L1"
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
	"errors"
	"net/http"

	"github.com/go-resty/resty/v2"
)

// WabaService is a thin client around the provided FastAPI service (WhatsApp Business API).
// It implements the BaseIntegration interface and provides methods for managing WABA integrations,
// sending messages, and handling webhooks.
type WabaService struct {
	*services.Service
	*BaseIntegrationsService

	funnelService    *funnel_operator.FunnelOperatorService
	schedulerService *scheduler_operator.SchedulerOperatorService
	textService      *text_operator.TextOperatorService
	textCore         *l3_services.TextCoreService
}

// NewWabaService creates a new instance of WabaService with the provided configuration.
// It initializes all required services including funnel, scheduler, text, and text core services.
func NewWabaService(cfg *config.Config) *WabaService {
	base := cfg.BaseURL.L1.Waba
	return &WabaService{
		Service:                 services.NewService(base),
		BaseIntegrationsService: NewBaseIntegrationsService(cfg),
		funnelService:           funnel_operator.NewFunnelOperatorService(cfg),
		schedulerService:        scheduler_operator.NewSchedulerOperatorService(cfg),
		textService:             text_operator.NewTextOperatorService(cfg),
		textCore:                l3_services.NewTextCoreService(cfg),
	}
}

// =============================================================================
// Base functions (BaseIntegration interface implementation)
// =============================================================================

// StartTask implements the BaseIntegration interface.
// It processes a scheduled task by finding the associated stage, integration, and client,
// then generates and sends an AI-generated message to the client via WABA.
func (s *WabaService) StartTask(
	task *schedulerModels.TaskResponse,
) error {
	logger.Logger.Info("WabaService StartTask")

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

	// Get WABA integration data
	baseIntegrationID := integration.ID.String()
	waba, resp, err := s.IntegrationsOperatorService.GetBaseIntegrationWABA(integrationsModels.BaseIntegrationWABAGetRequest{
		BaseIntegrationID: &baseIntegrationID,
	})
	if err != nil {
		logger.Logger.Error("WABA integration not found", "error", err)
		return err
	}

	if resp.StatusCode() == http.StatusNotFound {
		logger.Logger.Error("WABA integration not found")
		return errors.New("WABA integration not found")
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
	if len(messages.Dialog) == 0 {
		// Send first template message
		s.SendFirstTemplateMessageToTask(task, l1Models.WabaTemplateMessage{
			WabaApiKey:    waba.WabaAPIKey,
			PhoneNumberID: waba.PhoneNumberID,
			To:            contact.Contact,
			TemplateName:  "template", // TODO: add template name choosing
		})
		// Return nil to skip message generation and sending
		return nil
	}
	dialog := s.AppendPromptToDialog(&messages, script)

	// Generate messages to send
	msg, _, err := s.textCore.GenerateTextMessage(dialog)
	if err != nil {
		logger.Logger.Error("text generation failed", "error", err)
		return err
	}

	if err := s.SendTextMessageToTask(task, l1Models.WabaTextMessage{
		WabaApiKey:    waba.WabaAPIKey,
		PhoneNumberID: waba.PhoneNumberID,
		To:            contact.Contact,
		Body:          msg.Message,
	}); err != nil {
		logger.Logger.Error("message not sent", "error", err)
		return err
	}
	return nil
}

// FinishTask implements the BaseIntegration interface.
// It analyzes the conversation dialog and determines if the client is a lead
// and whether the task should be rescheduled.
func (s *WabaService) FinishTask(
	task *schedulerModels.TaskResponse,
) (*orchestratorModels.TaskFinishConclusion, error) {
	logger.Logger.Info("WabaService FinishTask")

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
		ShouldReschedule: false,
	}, nil
}

// StartupIntegration implements the BaseIntegration interface.
// For WABA integrations, no startup is required as they are stateless API-based integrations.
func (s *WabaService) StartupIntegration(integration *integrationsModels.BaseIntegrationResponse) error {
	logger.Logger.Info("WabaService StartupIntegration")
	// WABA integrations don't need startup like WhatsApp sessions
	// They are always ready to use with valid API keys
	return nil
}

// ShutdownIntegration implements the BaseIntegration interface.
// For WABA integrations, no shutdown is required as they are stateless API-based integrations.
func (s *WabaService) ShutdownIntegration(integration *integrationsModels.BaseIntegrationResponse) error {
	logger.Logger.Info("WabaService ShutdownIntegration")
	// WABA integrations don't need shutdown like WhatsApp sessions
	// They are stateless API-based integrations
	return nil
}

// ============= Integration checks and values =============

// CheckWabaApiKey validates a WABA API key by making a request to the L1 service.
func (s *WabaService) CheckWabaApiKey(data l1Models.CheckWabaApiKeyRequest) (*struct{}, *resty.Response, error) {
	return services.RestCall[l1Models.CheckWabaApiKeyRequest, struct{}](
		s.Client, http.MethodPost, "/integration/check/waba_api_key", data,
	)
}

// CheckWhatsappBusinessAccountId validates a WhatsApp Business Account ID by making a request to the L1 service.
func (s *WabaService) CheckWhatsappBusinessAccountId(data l1Models.CheckWhatsappBusinessAccountIdRequest) (*struct{}, *resty.Response, error) {
	return services.RestCall[l1Models.CheckWhatsappBusinessAccountIdRequest, struct{}](
		s.Client, http.MethodPost, "/integration/check/whatsapp_business_account_id", data,
	)
}

// GetAllPhones retrieves all phone numbers associated with a WABA integration.
func (s *WabaService) GetAllPhones(data l1Models.GetAllPhonesRequest) (*[]l1Models.OrchestratorWebhookMetadata, *resty.Response, error) {
	return services.RestCall[l1Models.GetAllPhonesRequest, []l1Models.OrchestratorWebhookMetadata](
		s.Client, http.MethodPost, "/integration/value/phones", data,
	)
}

// RegisterCert registers a certificate for WABA webhook verification.
func (s *WabaService) RegisterCert(data l1Models.CertRegister) (*struct{}, *resty.Response, error) {
	return services.RestCall[l1Models.CertRegister, struct{}](
		s.Client, http.MethodPost, "/integration/cert/register", data,
	)
}

// GenerateWebhookMetadata generates webhook metadata for WABA integration.
func (s *WabaService) GenerateWebhookMetadata(data l1Models.WhatsappBusinessAccountId) (*l1Models.WebhookMetadata, *resty.Response, error) {
	return services.RestCall[l1Models.WhatsappBusinessAccountId, l1Models.WebhookMetadata](
		s.Client, http.MethodPost, "/integration/webhook/generate_metadata", data,
	)
}

// ============= Chat =============

// SendFirstTemplateMessage sends template messages to multiple phone numbers with rate limiting.
// It respects the phonesPerDuration and duration parameters to avoid hitting API limits.
func (s *WabaService) SendFirstTemplateMessage(data l1Models.WabaTemplateMessage) (*struct{}, *resty.Response, error) {
	logger.Logger.Info("send first template message success", "phone", data.To)
	return services.RestCall[l1Models.WabaTemplateMessage, struct{}](
		s.Client, http.MethodPost, "/chat/send_first_template_message", l1Models.WabaTemplateMessage{
			WabaApiKey:    data.WabaApiKey,
			PhoneNumberID: data.PhoneNumberID,
			To:            data.To,
			TemplateName:  data.TemplateName,
		},
	)
}

func (s *WabaService) SendFirstTemplateMessageToTask(task *schedulerModels.TaskResponse, data l1Models.WabaTemplateMessage) error {
	logger.Logger.Info("send first template message success", "phone", data.To)

	_, resp, err := s.SendFirstTemplateMessage(data)
	if err != nil {
		logger.Logger.Error("send first template message failed", "error", err)
		return err
	}

	if resp != nil && resp.StatusCode() != http.StatusOK {
		logger.Logger.Error("message not sent", "error", resp.StatusCode())
		return errors.New("message not sent")
	}

	if err := s.AddMessageToTask(task, "mock", "assistant"); err != nil { // TODO: get template message and add it to task
		logger.Logger.Error("message was not added to task", "error", err)
		return err
	}

	return nil
}

// SendTextMessage sends a text message via WABA API.
func (s *WabaService) SendTextMessage(data l1Models.WabaTextMessage) (*struct{}, *resty.Response, error) {
	return services.RestCall[l1Models.WabaTextMessage, struct{}](
		s.Client, http.MethodPost, "/chat/send_text_message", data,
	)
}

// SendTextMessageToTask sends a text message and adds it to the task dialog history.
func (s *WabaService) SendTextMessageToTask(task *schedulerModels.TaskResponse, msg l1Models.WabaTextMessage) error {
	logger.Logger.Info("WabaService SendTextMessageToTask", "task_id", task.ID, "msg", msg)

	_, resp, err := s.SendTextMessage(msg)
	if err != nil {
		logger.Logger.Error("message not sent", "error", err)
		return err
	}

	if resp != nil && resp.StatusCode() != http.StatusOK {
		logger.Logger.Error("message not sent", "error", resp.StatusCode())
		return errors.New("message not sent")
	}

	if err := s.AddMessageToTask(task, msg.Body, "assistant"); err != nil {
		logger.Logger.Error("message was not added to task", "error", err)
		return err
	}

	return nil
}

// ============= Webhooks =============

// ReceiveMessage handles incoming messages from WABA webhooks.
// It processes the message, finds the associated task, and generates an AI response.
func (s *WabaService) ReceiveMessage(msg l1Models.IncomingMessage) error {
	logger.Logger.Info("WabaService ReceiveMessage", "msg", msg)

	waba, resp, err := s.IntegrationsOperatorService.GetBaseIntegrationWABA(
		integrationsModels.BaseIntegrationWABAGetRequest{
			PhoneNumberID: &msg.PhoneNumberID,
		})
	if err != nil {
		logger.Logger.Error("integration not found by phone_number_id", "error", err)
		return err
	}
	if resp.StatusCode() == http.StatusNotFound {
		logger.Logger.Error("integration not found")
		return errors.New("integration not found")
	}

	baseIntegration, _, err := s.IntegrationsOperatorService.GetBaseIntegrationByID(
		integrationsModels.BaseIntegrationGetByIDRequest{
			BaseIntegrationID: waba.BaseIntegrationID.String(),
		})
	if err != nil {
		logger.Logger.Error("base integration not found", "error", err)
		return err
	}

	client, err := s.FindClientByContact(msg.MessageFrom, baseIntegration.UserID, "WHATSAPP")
	if err != nil {
		logger.Logger.Error("client not found", "error", err)
		return err
	}

	stage, err := s.funnelService.GetStageByBaseIntegrationID(baseIntegration.ID)
	if err != nil {
		logger.Logger.Error("stage not found", "error", err)
		return err
	}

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

	if err := s.AddMessageToTask(task, msg.Body, "user"); err != nil {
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
	if err := s.SendTextMessageToTask(task, l1Models.WabaTextMessage{
		WabaApiKey:    waba.WabaAPIKey,
		PhoneNumberID: msg.PhoneNumberID,
		To:            msg.MessageFrom,
		Body:          textCoreMessage.Message,
	}); err != nil {
		logger.Logger.Error("message not sent", "error", err)
		return err
	}

	logger.Logger.Info("WABA message saved to dialog and response sent", "task_id", task.ID)

	return nil
}

// GetContacts retrieves all contacts for a WABA integration.
func (s *WabaService) GetContacts(request l1Models.GetContactsRequest) (*l1Models.GetContactsResponse, *resty.Response, error) {
	return services.RestCall[l1Models.GetContactsRequest, l1Models.GetContactsResponse](
		s.Client, http.MethodPost, "/ui/get_contacts", l1Models.GetContactsRequest{
			PhoneNumberID: request.PhoneNumberID,
			WabaApiKey:    request.WabaApiKey,
		},
	)
}

// GetDialogs retrieves all dialogs (conversations) for a WABA integration.
// It first gets all contacts, then fetches the dialog for each contact.
func (s *WabaService) GetDialogs(request l1Models.GetDialogsRequest) (*l1Models.GetDialogsResponse, *resty.Response, error) {
	contacts, contactsResp, err := s.GetContacts(l1Models.GetContactsRequest{
		PhoneNumberID: request.PhoneNumberID,
		WabaApiKey:    request.WabaApiKey,
	})
	if err != nil {
		logger.Logger.Error("contacts not found", "error", err)
		return nil, contactsResp, err
	}

	var res = l1Models.GetDialogsResponse{}
	var lastResponse *resty.Response

	for _, d := range contacts.Contacts {
		resp, respHttp, err := services.RestCall[l1Models.GetDialogRequest, []l1Models.WabaDialogMessage](
			s.Client, http.MethodPost, "/ui/get_dialog", l1Models.GetDialogRequest{
				PhoneNumberID: request.PhoneNumberID,
				WabaApiKey:    request.WabaApiKey,
				OtherPhone:    d.Phone,
			},
		)
		lastResponse = respHttp

		if err != nil {
			logger.Logger.Error("dialog not found", "error", err)
			return nil, respHttp, err
		}
		if respHttp != nil && respHttp.StatusCode() != http.StatusOK {
			logger.Logger.Error("dialog not found", "error", respHttp.StatusCode())
			return nil, respHttp, errors.New("dialog request failed")
		}
		if resp != nil {
			res.Dialogs = append(res.Dialogs, l1Models.WabaDialogResponse{
				Phone:  d.Phone,
				Dialog: *resp,
			})
		}
	}

	if lastResponse != nil {
		return &res, lastResponse, nil
	}
	return &res, contactsResp, nil
}

// GetAllTemplates retrieves all available message templates for a WABA integration.
func (s *WabaService) GetAllTemplates(request l1Models.GetAllTemplatesRequest) (*[]string, *resty.Response, error) {
	return services.RestCall[l1Models.GetAllTemplatesRequest, []string](
		s.Client, http.MethodPost, "/integration/value/templates", request,
	)
}
