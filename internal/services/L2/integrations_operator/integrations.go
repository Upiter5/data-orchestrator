package integrations_operator

import (
	models "data-orchestrator/internal/api/models/L2/integrations-operator"
	"data-orchestrator/internal/config"
	"data-orchestrator/internal/services"

	"net/http"

	"github.com/go-resty/resty/v2"
)

type IntegrationsOperatorService struct {
	*services.Service
}

func NewIntegrationsOperatorService(cfg *config.Config) *IntegrationsOperatorService {
	return &IntegrationsOperatorService{
		Service: services.NewService(cfg.BaseURL.L2.Integrations),
	}
}

// =============================================================================
// Base integrations
// =============================================================================

func (s *IntegrationsOperatorService) GetBaseIntegrationsByUserID(data models.BaseIntegrationGetByUserIDRequest) (
	*[]models.BaseIntegrationResponse, *resty.Response, error,
) {
	return services.RestCall[
		models.BaseIntegrationGetByUserIDRequest, []models.BaseIntegrationResponse,
	](s.Client, http.MethodGet, "/api/v1/base", data)
}

func (s *IntegrationsOperatorService) GetBaseIntegrationByID(data models.BaseIntegrationGetByIDRequest) (
	*models.BaseIntegrationResponse, *resty.Response, error,
) {
	return services.RestCall[
		models.BaseIntegrationGetByIDRequest, models.BaseIntegrationResponse,
	](s.Client, http.MethodGet, "/api/v1/base/"+data.BaseIntegrationID, data)
}

func (s *IntegrationsOperatorService) DeleteBaseIntegration(data models.BaseIntegrationDeleteRequest) (
	*string, *resty.Response, error,
) {
	return services.RestCall[
		models.BaseIntegrationDeleteRequest, string,
	](s.Client, http.MethodDelete, "/api/v1/base/"+data.BaseIntegrationID, data)
}

// =============================================================================
// Create base integrations
// =============================================================================

func (s *IntegrationsOperatorService) CreateBaseIntegrationTelegramBot(data models.BaseIntegrationTelegramBotCreateRequest) (
	*models.BaseIntegrationResponse, *resty.Response, error,
) {
	return services.RestCall[
		models.BaseIntegrationTelegramBotCreateRequest, models.BaseIntegrationResponse,
	](s.Client, http.MethodPost, "/api/v1/base/telegram-bot", data)
}

func (s *IntegrationsOperatorService) CreateBaseIntegrationWidget(data models.BaseIntegrationWidgetCreateRequest) (
	*models.BaseIntegrationResponse, *resty.Response, error,
) {
	return services.RestCall[
		models.BaseIntegrationWidgetCreateRequest, models.BaseIntegrationResponse,
	](s.Client, http.MethodPost, "/api/v1/base/widget", data)
}

// =============================================================================
// Get typed base integrations
// =============================================================================

func (s *IntegrationsOperatorService) GetBaseIntegrationTelegramBot(data models.BaseIntegrationGetByIDRequest) (
	*models.BaseIntegrationTelegramBotResponse, *resty.Response, error,
) {
	return services.RestCall[
		models.BaseIntegrationGetByIDRequest, models.BaseIntegrationTelegramBotResponse,
	](s.Client, http.MethodGet, "/api/v1/base/"+data.BaseIntegrationID+"/telegram-bot", data)
}

func (s *IntegrationsOperatorService) GetBaseIntegrationTelephone(data models.BaseIntegrationGetByIDRequest) (
	*models.BaseIntegrationTelephoneResponse, *resty.Response, error,
) {
	return services.RestCall[
		models.BaseIntegrationGetByIDRequest, models.BaseIntegrationTelephoneResponse,
	](s.Client, http.MethodGet, "/api/v1/base/telephone/"+data.BaseIntegrationID, data)
}

func (s *IntegrationsOperatorService) GetBaseIntegrationWidget(data models.BaseIntegrationGetByIDRequest) (
	*models.BaseIntegrationWidgetResponse, *resty.Response, error,
) {
	return services.RestCall[
		models.BaseIntegrationGetByIDRequest, models.BaseIntegrationWidgetResponse,
	](s.Client, http.MethodGet, "/api/v1/base/"+data.BaseIntegrationID+"/widget", data)
}

// =============================================================================
// Telegram Userbot
// =============================================================================

func (s *IntegrationsOperatorService) CreateBaseIntegrationTelegramUserbot(data models.BaseIntegrationTelegramUserbotCreateRequest) (
	*models.BaseIntegrationResponse, *resty.Response, error,
) {
	return services.RestCall[
		models.BaseIntegrationTelegramUserbotCreateRequest, models.BaseIntegrationResponse,
	](s.Client, http.MethodPost, "/api/v1/base/telegram-userbot", data)
}

func (s *IntegrationsOperatorService) GetBaseIntegrationTelegramUserbot(data models.BaseIntegrationTelegramUserbotGetRequest) (
	*[]models.BaseIntegrationTelegramUserbotResponse, *resty.Response, error,
) {
	return services.RestCall[
		models.BaseIntegrationTelegramUserbotGetRequest, []models.BaseIntegrationTelegramUserbotResponse,
	](s.Client, http.MethodGet, "/api/v1/base/telegram-userbot", data)
}

func (s *IntegrationsOperatorService) EditBaseIntegrationTelegramUserbot(data models.BaseIntegrationTelegramUserbotEditRequest) (
	*models.BaseIntegrationResponse, *resty.Response, error,
) {
	return services.RestCall[
		models.BaseIntegrationTelegramUserbotEditRequest, models.BaseIntegrationResponse,
	](s.Client, http.MethodPut, "/api/v1/base/telegram-userbot", data)
}

func (s *IntegrationsOperatorService) DeleteBaseIntegrationTelegramUserbot(data models.BaseIntegrationTelegramUserbotDeleteRequest) (
	*string, *resty.Response, error,
) {
	return services.RestCall[
		models.BaseIntegrationTelegramUserbotDeleteRequest, string,
	](s.Client, http.MethodDelete, "/api/v1/base/telegram-userbot", data)
}

// =============================================================================
// Whatsapp
// =============================================================================

func (s *IntegrationsOperatorService) CreateBaseIntegrationWhatsApp(data models.BaseIntegrationWhatsAppCreateRequest) (
	*models.BaseIntegrationResponse, *resty.Response, error,
) {
	return services.RestCall[
		models.BaseIntegrationWhatsAppCreateRequest, models.BaseIntegrationResponse,
	](s.Client, http.MethodPost, "/api/v1/base/whatsapp", data)
}

func (s *IntegrationsOperatorService) GetBaseIntegrationWhatsApp(data models.BaseIntegrationWhatsAppGetRequest) (
	*[]models.BaseIntegrationWhatsAppResponse, *resty.Response, error,
) {
	return services.RestCall[
		models.BaseIntegrationWhatsAppGetRequest, []models.BaseIntegrationWhatsAppResponse,
	](s.Client, http.MethodGet, "/api/v1/base/whatsapp", data)
}

func (s *IntegrationsOperatorService) EditBaseIntegrationWhatsApp(data models.BaseIntegrationWhatsAppEditRequest) (
	*models.BaseIntegrationResponse, *resty.Response, error,
) {
	return services.RestCall[
		models.BaseIntegrationWhatsAppEditRequest, models.BaseIntegrationResponse,
	](s.Client, http.MethodPut, "/api/v1/base/whatsapp", data)
}

func (s *IntegrationsOperatorService) DeleteBaseIntegrationWhatsApp(data models.BaseIntegrationWhatsAppDeleteRequest) (
	*string, *resty.Response, error,
) {
	return services.RestCall[
		models.BaseIntegrationWhatsAppDeleteRequest, string,
	](s.Client, http.MethodDelete, "/api/v1/base/whatsapp", data)
}

// =============================================================================
// Telephone
// =============================================================================

func (s *IntegrationsOperatorService) CreateBaseIntegrationTelephone(data models.BaseIntegrationTelephoneCreateRequest) (
	*models.BaseIntegrationResponse, *resty.Response, error,
) {
	return services.RestCall[
		models.BaseIntegrationTelephoneCreateRequest, models.BaseIntegrationResponse,
	](s.Client, http.MethodPost, "/api/v1/base/telephone", data)
}

func (s *IntegrationsOperatorService) EditBaseIntegrationTelephone(data models.BaseIntegrationTelephoneEditRequest) (
	*models.BaseIntegrationResponse, *resty.Response, error,
) {
	return services.RestCall[
		models.BaseIntegrationTelephoneEditRequest, models.BaseIntegrationResponse,
	](s.Client, http.MethodPut, "/api/v1/base/telephone", data)
}

func (s *IntegrationsOperatorService) GetBaseIntegrationsTelephone(data models.BaseIntegrationsGetRequest) (
	*[]models.BaseIntegrationTelephoneResponse, *resty.Response, error,
) {
	return services.RestCall[
		models.BaseIntegrationsGetRequest, []models.BaseIntegrationTelephoneResponse,
	](s.Client, http.MethodGet, "/api/v1/base/telephone", data)
}

func (s *IntegrationsOperatorService) DeleteBaseIntegrationTelephone(data models.BaseIntegrationDeleteRequest) (
	*string, *resty.Response, error,
) {
	return services.RestCall[
		models.BaseIntegrationDeleteRequest, string,
	](s.Client, http.MethodDelete, "/api/v1/base/telephone/"+data.BaseIntegrationID, data)
}

// =============================================================================
// WABA (WhatsApp Business API)
// =============================================================================

func (s *IntegrationsOperatorService) CreateBaseIntegrationWABA(data models.BaseIntegrationWABACreateRequest) (
	*models.BaseIntegrationResponse, *resty.Response, error,
) {
	return services.RestCall[
		models.BaseIntegrationWABACreateRequest, models.BaseIntegrationResponse,
	](s.Client, http.MethodPost, "/api/v1/base/waba", data)
}

func (s *IntegrationsOperatorService) GetBaseIntegrationWABA(data models.BaseIntegrationWABAGetRequest) (
	*models.BaseIntegrationWABAResponse, *resty.Response, error,
) {
	return services.RestCall[
		models.BaseIntegrationWABAGetRequest, models.BaseIntegrationWABAResponse,
	](s.Client, http.MethodGet, "/api/v1/base/waba", data)
}

func (s *IntegrationsOperatorService) EditBaseIntegrationWABA(data models.BaseIntegrationWabaEditRequest) (
	*models.BaseIntegrationWABAResponse, *resty.Response, error,
) {
	return services.RestCall[
		models.BaseIntegrationWabaEditRequest, models.BaseIntegrationWABAResponse,
	](s.Client, http.MethodPut, "/api/v1/base/waba", data)
}

func (s *IntegrationsOperatorService) DeleteBaseIntegrationWABA(data models.BaseIntegrationWabaDeleteRequest) (
	*models.BaseIntegrationWABAResponse, *resty.Response, error,
) {
	return services.RestCall[
		models.BaseIntegrationWabaDeleteRequest, models.BaseIntegrationWABAResponse,
	](s.Client, http.MethodDelete, "/api/v1/base/waba", data)
}

// =============================================================================
// Notifier Integrations
// =============================================================================

func (s *IntegrationsOperatorService) GetNotifierIntegrations(data models.NotifierIntegrationGetRequest) (
	*[]models.NotifierIntegrationResponse, *resty.Response, error,
) {
	return services.RestCall[
		models.NotifierIntegrationGetRequest, []models.NotifierIntegrationResponse,
	](s.Client, http.MethodGet, "/api/v1/notifier", data)
}

func (s *IntegrationsOperatorService) GetNotifierIntegrationByID(data models.NotifierIntegrationGetByIDRequest) (
	*models.NotifierIntegrationResponse, *resty.Response, error,
) {
	return services.RestCall[
		models.NotifierIntegrationGetByIDRequest, models.NotifierIntegrationResponse,
	](s.Client, http.MethodGet, "/api/v1/notifier/"+data.NotifierIntegrationID, data)
}

func (s *IntegrationsOperatorService) DeleteNotifierIntegration(data models.NotifierIntegrationDeleteRequest) (
	*string, *resty.Response, error,
) {
	return services.RestCall[
		models.NotifierIntegrationDeleteRequest, string,
	](s.Client, http.MethodDelete, "/api/v1/notifier/"+data.NotifierIntegrationID, data)
}

// =============================================================================
// Telegram
// =============================================================================

func (s *IntegrationsOperatorService) GetNotifierIntegrationsTelegram(data models.NotifierIntegrationGetRequest) (
	*[]models.NotifierIntegrationTelegramResponse, *resty.Response, error,
) {
	return services.RestCall[
		models.NotifierIntegrationGetRequest, []models.NotifierIntegrationTelegramResponse,
	](s.Client, http.MethodGet, "/api/v1/notifier/telegram", data)
}

func (s *IntegrationsOperatorService) CreateNotifierIntegrationTelegram(data models.NotifierIntegrationTelegramCreateRequest) (
	*models.NotifierIntegrationResponse, *resty.Response, error,
) {
	return services.RestCall[
		models.NotifierIntegrationTelegramCreateRequest, models.NotifierIntegrationResponse,
	](s.Client, http.MethodPost, "/api/v1/notifier/telegram", data)
}

// =============================================================================
// EmailSender
// =============================================================================

// CreateBaseIntegrationEmailSender создает новую интеграцию с EmailSender
func (s *IntegrationsOperatorService) CreateBaseIntegrationEmailSender(data models.BaseIntegrationEmailSenderCreateRequest) (
	*models.BaseIntegrationResponse, *resty.Response, error,
) {
	return services.RestCall[
		models.BaseIntegrationEmailSenderCreateRequest, models.BaseIntegrationResponse,
	](s.Client, http.MethodPost, "/api/v1/base/emailsender", data)
}

// GetBaseIntegrationsEmailSender получает список всех интеграций EmailSender
func (s *IntegrationsOperatorService) GetBaseIntegrationsEmailSender(data models.BaseIntegrationsEmailSenderGetRequest) (
	*[]models.BaseIntegrationEmailSenderResponse, *resty.Response, error,
) {
	return services.RestCall[
		models.BaseIntegrationsEmailSenderGetRequest, []models.BaseIntegrationEmailSenderResponse,
	](s.Client, http.MethodGet, "/api/v1/base/emailsender", data)
}

// GetBaseIntegrationEmailSenderByID получает интеграцию EmailSender по ID
func (s *IntegrationsOperatorService) GetBaseIntegrationEmailSenderByID(data models.BaseIntegrationGetByIDRequest) (
	*models.BaseIntegrationEmailSenderResponse, *resty.Response, error,
) {
	return services.RestCall[
		models.BaseIntegrationGetByIDRequest, models.BaseIntegrationEmailSenderResponse,
	](s.Client, http.MethodGet, "/api/v1/base/emailsender/"+data.BaseIntegrationID, data)
}

// EditBaseIntegrationEmailSender редактирует существующую интеграцию EmailSender
func (s *IntegrationsOperatorService) EditBaseIntegrationEmailSender(data models.BaseIntegrationEmailSenderEditRequest) (
	*models.BaseIntegrationResponse, *resty.Response, error,
) {
	return services.RestCall[
		models.BaseIntegrationEmailSenderEditRequest, models.BaseIntegrationResponse,
	](s.Client, http.MethodPut, "/api/v1/base/emailsender/"+data.BaseIntegrationID, data)
}

// =============================================================================
// Bitrix
// =============================================================================

func (s *IntegrationsOperatorService) CreateBitrixLead(data models.BitrixLeadCreateRequest) (
	*models.BitrixLeadCreateResponse, *resty.Response, error,
) {
	return services.RestCall[
		models.BitrixLeadCreateRequest,
		models.BitrixLeadCreateResponse,
	](s.Client, http.MethodPost, "/api/v1/bitrix/lead", data)
}
