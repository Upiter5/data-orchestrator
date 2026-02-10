package handlers

import (
	handlers "data-orchestrator/internal/api/handlers"
	integrationsModels "data-orchestrator/internal/api/models/L2/integrations-operator"
	models "data-orchestrator/internal/api/models/L2/integrations-operator"
	config "data-orchestrator/internal/config"
	"data-orchestrator/internal/services/L2/integrations_operator"

	"github.com/gin-gonic/gin"
	"github.com/go-resty/resty/v2"
)

type IntegrationsOperatorHandler struct {
	*handlers.Handler
	IntegrationsOperatorService *integrations_operator.IntegrationsOperatorService
}

func NewIntegrationsOperatorHandler(cfg *config.Config) *IntegrationsOperatorHandler {
	return &IntegrationsOperatorHandler{
		Handler:                     handlers.NewHandler(cfg),
		IntegrationsOperatorService: integrations_operator.NewIntegrationsOperatorService(cfg),
	}
}

// =============================================================================
// Base integrations
// =============================================================================

// GetBaseIntegrationsByUserIDHandler godoc
// @Summary User operator get base integrations by user id handler
// @Description Please consult integrations-operator documentation.
// @Tags integrations-operator
// @Accept json
// @Produce json
// @Param request query models.BaseIntegrationGetByUserIDRequest true "Integrations operator get base integrations by user id request"
// @Success 200 {object} []models.BaseIntegrationResponse "Base integration"
// @Router /integrations-operator/base [get]
func (h *IntegrationsOperatorHandler) GetBaseIntegrationsByUserIDHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req integrationsModels.BaseIntegrationGetByUserIDRequest) (
		*[]integrationsModels.BaseIntegrationResponse, *resty.Response, error,
	) {
		return h.IntegrationsOperatorService.GetBaseIntegrationsByUserID(req)
	})
}

// GetBaseIntegrationByIDHandler godoc
// @Summary User operator get base integration by id handler
// @Description Please consult integrations-operator documentation.
// @Tags integrations-operator
// @Accept json
// @Produce json
// @Param base_integration_id path string true "Base integration ID"
// @Success 200 {object} models.BaseIntegrationResponse "Base integration"
// @Router /integrations-operator/base/{base_integration_id} [get]
func (h *IntegrationsOperatorHandler) GetBaseIntegrationByIDHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req integrationsModels.BaseIntegrationGetByIDRequest) (
		*integrationsModels.BaseIntegrationResponse, *resty.Response, error,
	) {
		return h.IntegrationsOperatorService.GetBaseIntegrationByID(req)
	})
}

// DeleteBaseIntegrationHandler godoc
// @Summary User operator delete base integration handler
// @Description Please consult integrations-operator documentation.
// @Tags integrations-operator
// @Accept json
// @Produce json
// @Param base_integration_id path string true "Base integration ID"
// @Success 200 {string} string "Base integration deleted successfully"
// @Router /integrations-operator/base/{base_integration_id} [delete]
func (h *IntegrationsOperatorHandler) DeleteBaseIntegrationHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req integrationsModels.BaseIntegrationDeleteRequest) (
		*string, *resty.Response, error,
	) {
		return h.IntegrationsOperatorService.DeleteBaseIntegration(req)
	})
}

// =============================================================================
// Create base integrations
// =============================================================================

// CreateBaseIntegrationTelegramBotHandler godoc
// @Summary User operator create base integration telegram bot handler
// @Description Please consult integrations-operator documentation.
// @Tags integrations-operator
// @Accept json
// @Produce json
// @Param request body models.BaseIntegrationTelegramBotCreateRequest true "Integrations operator create base integration telegram bot request"
// @Success 200 {object} models.BaseIntegrationResponse "Base integration"
// @Router /integrations-operator/base/telegram-bot [post]
func (h *IntegrationsOperatorHandler) CreateBaseIntegrationTelegramBotHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req integrationsModels.BaseIntegrationTelegramBotCreateRequest) (
		*integrationsModels.BaseIntegrationResponse, *resty.Response, error,
	) {
		return h.IntegrationsOperatorService.CreateBaseIntegrationTelegramBot(req)
	})
}

// CreateBaseIntegrationTelephoneHandler godoc
// @Summary User operator create base integration telephone handler
// @Description Please consult integrations-operator documentation.
// @Tags integrations-operator
// @Accept json
// @Produce json
// @Param request body models.BaseIntegrationTelephoneCreateRequest true "Integrations operator create base integration telephone request"
// @Success 200 {object} models.BaseIntegrationResponse "Base integration"
// @Router /integrations-operator/base/telephone [post]
func (h *IntegrationsOperatorHandler) CreateBaseIntegrationTelephoneHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req integrationsModels.BaseIntegrationTelephoneCreateRequest) (
		*integrationsModels.BaseIntegrationResponse, *resty.Response, error,
	) {
		return h.IntegrationsOperatorService.CreateBaseIntegrationTelephone(req)
	})
}

// CreateBaseIntegrationWidgetHandler godoc
// @Summary User operator create base integration widget handler
// @Description Please consult integrations-operator documentation.
// @Tags integrations-operator
// @Accept json
// @Produce json
// @Param request body models.BaseIntegrationWidgetCreateRequest true "Integrations operator create base integration widget request"
// @Success 200 {object} models.BaseIntegrationResponse "Base integration"
// @Router /integrations-operator/base/widget [post]
func (h *IntegrationsOperatorHandler) CreateBaseIntegrationWidgetHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req integrationsModels.BaseIntegrationWidgetCreateRequest) (
		*integrationsModels.BaseIntegrationResponse, *resty.Response, error,
	) {
		return h.IntegrationsOperatorService.CreateBaseIntegrationWidget(req)
	})
}

// =============================================================================
// Get typed base integrations
// =============================================================================

// GetBaseIntegrationTelegramBotHandler godoc
// @Summary User operator get base integration telegram handler
// @Description Please consult integrations-operator documentation.
// @Tags integrations-operator
// @Accept json
// @Produce json
// @Param base_integration_id path string true "Base integration ID"
// @Success 200 {object} models.BaseIntegrationTelegramBotResponse "Base integration"
// @Router /integrations-operator/base/{base_integration_id}/telegram-bot [get]
func (h *IntegrationsOperatorHandler) GetBaseIntegrationTelegramBotHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req integrationsModels.BaseIntegrationGetByIDRequest) (
		*integrationsModels.BaseIntegrationTelegramBotResponse, *resty.Response, error,
	) {
		return h.IntegrationsOperatorService.GetBaseIntegrationTelegramBot(req)
	})
}

// GetBaseIntegrationTelephoneHandler godoc
// @Summary User operator get base integration telephone handler
// @Description Please consult integrations-operator documentation.
// @Tags integrations-operator
// @Accept json
// @Produce json
// @Param base_integration_id path string true "Base integration ID"
// @Success 200 {object} models.BaseIntegrationTelephoneResponse "Base integration"
// @Router /integrations-operator/base/{base_integration_id}/telephone [get]
func (h *IntegrationsOperatorHandler) GetBaseIntegrationTelephoneHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req integrationsModels.BaseIntegrationGetByIDRequest) (
		*integrationsModels.BaseIntegrationTelephoneResponse, *resty.Response, error,
	) {
		return h.IntegrationsOperatorService.GetBaseIntegrationTelephone(req)
	})
}

// GetBaseIntegrationsTelephoneHandler godoc
// @Summary User operator get base integrations telephone handler
// @Description Please consult integrations-operator documentation.
// @Tags integrations-operator
// @Accept json
// @Produce json
// @Param _ query models.BaseIntegrationsGetRequest true "Request"
// @Success 200 {object} []models.BaseIntegrationTelephoneResponse "Base integration"
// @Router /integrations-operator/base/telephone [get]
func (h *IntegrationsOperatorHandler) GetBaseIntegrationsTelephoneHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req integrationsModels.BaseIntegrationsGetRequest) (
		*[]integrationsModels.BaseIntegrationTelephoneResponse, *resty.Response, error,
	) {
		return h.IntegrationsOperatorService.GetBaseIntegrationsTelephone(req)
	})
}

// EditBaseIntegrationTelephoneHandler godoc
// @Summary User operator edit base integration telephone handler
// @Description Please consult integrations-operator documentation.
// @Tags integrations-operator
// @Accept json
// @Produce json
// @Param base_integration_id path string true "Base integration ID"
// @Param request body models.BaseIntegrationTelephoneEditRequest true "Integrations operator edit base integration telephone request"
// @Success 200 {object} models.BaseIntegrationResponse "Base integration"
// @Router /integrations-operator/base/{base_integration_id}/telephone [put]
func (h *IntegrationsOperatorHandler) EditBaseIntegrationTelephoneHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req integrationsModels.BaseIntegrationTelephoneEditRequest) (
		*integrationsModels.BaseIntegrationResponse, *resty.Response, error,
	) {
		return h.IntegrationsOperatorService.EditBaseIntegrationTelephone(req)
	})
}

// DeleteBaseIntegrationTelephoneHandler godoc
// @Summary [ DEPRECATED! ] User operator delete base integration telephone handler
// @Description Please consult integrations-operator documentation.
// @Tags integrations-operator
// @Accept json
// @Produce json
// @Param base_integration_id path string true "Base integration ID"
// @Success 200 {string} string "Base integration deleted successfully"
// @Router /integrations-operator/base/{base_integration_id}/telephone [delete]
func (h *IntegrationsOperatorHandler) DeleteBaseIntegrationTelephoneHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req integrationsModels.BaseIntegrationDeleteRequest) (
		*string, *resty.Response, error,
	) {
		return h.IntegrationsOperatorService.DeleteBaseIntegrationTelephone(req)
	})
}

// GetBaseIntegrationWidgetHandler godoc
// @Summary User operator get base integration widget handler
// @Description Please consult integrations-operator documentation.
// @Tags integrations-operator
// @Accept json
// @Produce json
// @Param base_integration_id path string true "Base integration ID"
// @Success 200 {object} models.BaseIntegrationWidgetResponse "Base integration"
// @Router /integrations-operator/base/{base_integration_id}/widget [get]
func (h *IntegrationsOperatorHandler) GetBaseIntegrationWidgetHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req integrationsModels.BaseIntegrationGetByIDRequest) (
		*integrationsModels.BaseIntegrationWidgetResponse, *resty.Response, error,
	) {
		return h.IntegrationsOperatorService.GetBaseIntegrationWidget(req)
	})
}

// =============================================================================
// Telegram Userbot
// =============================================================================

// CreateBaseIntegrationTelegramHandler godoc
// @Summary User operator create base integration telegram handler
// @Description Please consult integrations-operator documentation.
// @Tags integrations-operator
// @Accept json
// @Produce json
// @Param request body models.BaseIntegrationTelegramUserbotCreateRequest true "Integrations operator create base integration telegram userbot request"
// @Success 200 {object} models.BaseIntegrationResponse "Base integration"
// @Router /integrations-operator/base/telegram-userbot [post]
func (h *IntegrationsOperatorHandler) CreateBaseIntegrationTelegramUserbotHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req integrationsModels.BaseIntegrationTelegramUserbotCreateRequest) (
		*integrationsModels.BaseIntegrationResponse, *resty.Response, error,
	) {
		return h.IntegrationsOperatorService.CreateBaseIntegrationTelegramUserbot(req)
	})
}

// GetBaseIntegrationTelegramUserbotHandler godoc
// @Summary User operator get base integration telegram userbot handler
// @Description Please consult integrations-operator documentation.
// @Tags integrations-operator
// @Accept json
// @Produce json
// @Param _ query models.BaseIntegrationTelegramUserbotGetRequest true "Request"
// @Success 200 {object} []models.BaseIntegrationTelegramUserbotResponse "Base integration"
// @Router /integrations-operator/base/telegram-userbot [get]
func (h *IntegrationsOperatorHandler) GetBaseIntegrationTelegramUserbotHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req integrationsModels.BaseIntegrationTelegramUserbotGetRequest) (
		*[]integrationsModels.BaseIntegrationTelegramUserbotResponse, *resty.Response, error,
	) {
		return h.IntegrationsOperatorService.GetBaseIntegrationTelegramUserbot(req)
	})
}

// EditBaseIntegrationTelegramUserbotHandler godoc
// @Summary User operator edit base integration telegram userbot handler
// @Description Please consult integrations-operator documentation.
// @Tags integrations-operator
// @Accept json
// @Produce json
// @Param request body models.BaseIntegrationTelegramUserbotEditRequest true "Integrations operator edit base integration telegram userbot request"
// @Success 200 {object} models.BaseIntegrationResponse "Base integration"
// @Router /integrations-operator/base/telegram-userbot [put]
func (h *IntegrationsOperatorHandler) EditBaseIntegrationTelegramUserbotHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req integrationsModels.BaseIntegrationTelegramUserbotEditRequest) (
		*integrationsModels.BaseIntegrationResponse, *resty.Response, error,
	) {
		return h.IntegrationsOperatorService.EditBaseIntegrationTelegramUserbot(req)
	})
}

// DeleteBaseIntegrationTelegramUserbotHandler godoc
// @Summary User operator delete base integration telegram userbot handler
// @Description Please consult integrations-operator documentation.
// @Tags integrations-operator
// @Accept json
// @Produce json
// @Param request body models.BaseIntegrationTelegramUserbotDeleteRequest true "Integrations operator delete base integration telegram userbot request"
// @Success 200 {string} string "Base integration deleted successfully"
// @Router /integrations-operator/base/telegram-userbot [delete]
func (h *IntegrationsOperatorHandler) DeleteBaseIntegrationTelegramUserbotHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req integrationsModels.BaseIntegrationTelegramUserbotDeleteRequest) (
		*string, *resty.Response, error,
	) {
		return h.IntegrationsOperatorService.DeleteBaseIntegrationTelegramUserbot(req)
	})
}

// =============================================================================
// Whatsapp
// =============================================================================

// CreateBaseIntegrationWhatsappHandler godoc
// @Summary User operator create base integration whatsapp handler
// @Description Please consult integrations-operator documentation.
// @Tags integrations-operator
// @Accept json
// @Produce json
// @Param request body models.BaseIntegrationWhatsAppCreateRequest true "Integrations operator create base integration whatsapp request"
// @Success 200 {object} models.BaseIntegrationResponse "Base integration"
// @Router /integrations-operator/base/whatsapp [post]
func (h *IntegrationsOperatorHandler) CreateBaseIntegrationWhatsAppHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req integrationsModels.BaseIntegrationWhatsAppCreateRequest) (
		*integrationsModels.BaseIntegrationResponse, *resty.Response, error,
	) {
		return h.IntegrationsOperatorService.CreateBaseIntegrationWhatsApp(req)
	})
}

// GetBaseIntegrationWhatsAppHandler godoc
// @Summary User operator get base integration whatsapp handler
// @Description Please consult integrations-operator documentation.
// @Tags integrations-operator
// @Accept json
// @Produce json
// @Param _ query models.BaseIntegrationWhatsAppGetRequest true "Request"
// @Success 200 {object} []models.BaseIntegrationWhatsAppResponse "Base integration"
// @Router /integrations-operator/base/whatsapp [get]
func (h *IntegrationsOperatorHandler) GetBaseIntegrationWhatsAppHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req integrationsModels.BaseIntegrationWhatsAppGetRequest) (
		*[]integrationsModels.BaseIntegrationWhatsAppResponse, *resty.Response, error,
	) {
		return h.IntegrationsOperatorService.GetBaseIntegrationWhatsApp(req)
	})
}

// EditBaseIntegrationWhatsAppHandler godoc
// @Summary User operator edit base integration whatsapp handler
// @Description Please consult integrations-operator documentation.
// @Tags integrations-operator
// @Accept json
// @Produce json
// @Param request body models.BaseIntegrationWhatsAppEditRequest true "Integrations operator edit base integration whatsapp request"
// @Success 200 {object} models.BaseIntegrationResponse "Base integration"
// @Router /integrations-operator/base/whatsapp [put]
func (h *IntegrationsOperatorHandler) EditBaseIntegrationWhatsAppHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req integrationsModels.BaseIntegrationWhatsAppEditRequest) (
		*integrationsModels.BaseIntegrationResponse, *resty.Response, error,
	) {
		return h.IntegrationsOperatorService.EditBaseIntegrationWhatsApp(req)
	})
}

// DeleteBaseIntegrationWhatsAppHandler godoc
// @Summary User operator delete base integration whatsapp handler
// @Description Please consult integrations-operator documentation.
// @Tags integrations-operator
// @Accept json
// @Produce json
// @Param request body models.BaseIntegrationWhatsAppDeleteRequest true "Integrations operator delete base integration whatsapp request"
// @Success 200 {string} string "Base integration deleted successfully"
// @Router /integrations-operator/base/whatsapp [delete]
func (h *IntegrationsOperatorHandler) DeleteBaseIntegrationWhatsAppHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req integrationsModels.BaseIntegrationWhatsAppDeleteRequest) (
		*string, *resty.Response, error,
	) {
		return h.IntegrationsOperatorService.DeleteBaseIntegrationWhatsApp(req)
	})
}

// =============================================================================
// Notifier Integrations
// =============================================================================

// GetNotifierIntegrationsHandler godoc
// @Summary User operator get notifier integrations handler
// @Description Please consult integrations-operator documentation.
// @Tags integrations-operator
// @Accept json
// @Produce json
// @Param request query models.NotifierIntegrationGetRequest true "Integrations operator get notifier integrations request"
// @Success 200 {object} []models.NotifierIntegrationResponse "Notifier integration"
// @Router /integrations-operator/notifier [get]
func (h *IntegrationsOperatorHandler) GetNotifierIntegrationsHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req integrationsModels.NotifierIntegrationGetRequest) (
		*[]integrationsModels.NotifierIntegrationResponse, *resty.Response, error,
	) {
		return h.IntegrationsOperatorService.GetNotifierIntegrations(req)
	})
}

// GetNotifierIntegrationByIDHandler godoc
// @Summary User operator get notifier integration by id handler
// @Description Please consult integrations-operator documentation.
// @Tags integrations-operator
// @Accept json
// @Produce json
// @Param notifier_integration_id path string true "Notifier integration ID"
// @Success 200 {object} models.NotifierIntegrationResponse "Notifier integration"
// @Router /integrations-operator/notifier/{notifier_integration_id} [get]
func (h *IntegrationsOperatorHandler) GetNotifierIntegrationByIDHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req integrationsModels.NotifierIntegrationGetByIDRequest) (
		*integrationsModels.NotifierIntegrationResponse, *resty.Response, error,
	) {
		return h.IntegrationsOperatorService.GetNotifierIntegrationByID(req)
	})
}

// DeleteNotifierIntegrationHandler godoc
// @Summary User operator delete notifier integration handler
// @Description Please consult integrations-operator documentation.
// @Tags integrations-operator
// @Accept json
// @Produce json
// @Param notifier_integration_id path string true "Notifier integration ID"
// @Success 200 {string} string "Notifier integration deleted successfully"
// @Router /integrations-operator/notifier/{notifier_integration_id} [delete]
func (h *IntegrationsOperatorHandler) DeleteNotifierIntegrationHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req integrationsModels.NotifierIntegrationDeleteRequest) (
		*string, *resty.Response, error,
	) {
		return h.IntegrationsOperatorService.DeleteNotifierIntegration(req)
	})
}

// =============================================================================
// Telegram
// =============================================================================

// GetNotifierIntegrationsTelegramHandler godoc
// @Summary User operator get notifier integrations telegram handler
// @Description Please consult integrations-operator documentation.
// @Tags integrations-operator
// @Accept json
// @Produce json
// @Param request query models.NotifierIntegrationGetRequest true "Integrations operator get notifier integrations request"
// @Success 200 {object} []models.NotifierIntegrationTelegramResponse "Notifier integration"
// @Router /integrations-operator/notifier/telegram [get]
func (h *IntegrationsOperatorHandler) GetNotifierIntegrationsTelegramHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req integrationsModels.NotifierIntegrationGetRequest) (
		*[]integrationsModels.NotifierIntegrationTelegramResponse, *resty.Response, error,
	) {
		return h.IntegrationsOperatorService.GetNotifierIntegrationsTelegram(req)
	})
}

// CreateNotifierIntegrationTelegramHandler godoc
// @Summary User operator create notifier integrations telegram handler
// @Description Please consult integrations-operator documentation.
// @Tags integrations-operator
// @Accept json
// @Produce json
// @Param request body models.NotifierIntegrationTelegramCreateRequest true "Integrations operator create notifier integrations telegram request"
// @Success 200 {object} models.NotifierIntegrationResponse "Notifier integration"
// @Router /integrations-operator/notifier/telegram [post]
func (h *IntegrationsOperatorHandler) CreateNotifierIntegrationTelegramHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req integrationsModels.NotifierIntegrationTelegramCreateRequest) (
		*integrationsModels.NotifierIntegrationResponse, *resty.Response, error,
	) {
		return h.IntegrationsOperatorService.CreateNotifierIntegrationTelegram(req)
	})
}

// =============================================================================
// Email Sender
// =============================================================================

// CreateBaseIntegrationEmailSenderHandler godoc
// @Summary      Create EmailSender integration
// @Description  Creates a new base integration for EmailSender with SMTP/IMAP credentials.
// @Tags         integrations-operator
// @Accept       json
// @Produce      json
// @Param        request body models.BaseIntegrationEmailSenderCreateRequest true "EmailSender Integration Data"
// @Success      200 {object} models.BaseIntegrationResponse "Successfully created integration"
// @Failure      400 {object} models.Error "Invalid request format"
// @Failure      500 {object} models.Error "Internal server error"
// @Router       /integrations-operator/base/emailsender [post]
func (h *IntegrationsOperatorHandler) CreateBaseIntegrationEmailSenderHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req integrationsModels.BaseIntegrationEmailSenderCreateRequest) (
		*integrationsModels.BaseIntegrationResponse, *resty.Response, error,
	) {
		return h.IntegrationsOperatorService.CreateBaseIntegrationEmailSender(req)
	})
}

// GetBaseIntegrationsEmailSenderHandler godoc
// @Summary      Get all EmailSender integrations
// @Description  Retrieves a list of all EmailSender base integrations, optionally filtered by activity status.
// @Tags         integrations-operator
// @Accept       json
// @Produce      json
// @Param        is_active query bool false "Filter by active status"
// @Success      200 {array} models.BaseIntegrationEmailSenderResponse "List of EmailSender integrations"
// @Failure      500 {object} models.Error "Internal server error"
// @Router       /integrations-operator/base/emailsender [get]
func (h *IntegrationsOperatorHandler) GetBaseIntegrationsEmailSenderHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req integrationsModels.BaseIntegrationsEmailSenderGetRequest) (
		*[]integrationsModels.BaseIntegrationEmailSenderResponse, *resty.Response, error,
	) {
		return h.IntegrationsOperatorService.GetBaseIntegrationsEmailSender(req)
	})
}

// GetBaseIntegrationEmailSenderByIDHandler godoc
// @Summary      Get EmailSender integration by ID
// @Description  Retrieves detailed information about a single EmailSender integration by its unique ID.
// @Tags         integrations-operator
// @Accept       json
// @Produce      json
// @Param        base_integration_id path string true "Base Integration ID"
// @Success      200 {object} models.BaseIntegrationEmailSenderResponse "Detailed EmailSender integration"
// @Failure      404 {object} models.Error "Integration not found"
// @Failure      500 {object} models.Error "Internal server error"
// @Router       /integrations-operator/base/emailsender/{base_integration_id} [get]
func (h *IntegrationsOperatorHandler) GetBaseIntegrationEmailSenderByIDHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req integrationsModels.BaseIntegrationGetByIDRequest) (
		*integrationsModels.BaseIntegrationEmailSenderResponse, *resty.Response, error,
	) {
		return h.IntegrationsOperatorService.GetBaseIntegrationEmailSenderByID(req)
	})
}

// EditBaseIntegrationEmailSenderHandler godoc
// @Summary      Edit EmailSender integration
// @Description  Updates the settings of an existing EmailSender integration.
// @Tags         integrations-operator
// @Accept       json
// @Produce      json
// @Param        base_integration_id path string true "Base Integration ID"
// @Param        request body models.BaseIntegrationEmailSenderEditRequest true "Fields to update"
// @Success      200 {object} models.BaseIntegrationResponse "Successfully updated integration"
// @Failure      400 {object} models.Error "Invalid request format"
// @Failure      404 {object} models.Error "Integration not found"
// @Failure      500 {object} models.Error "Internal server error"
// @Router       /integrations-operator/base/emailsender/{base_integration_id} [put]
func (h *IntegrationsOperatorHandler) EditBaseIntegrationEmailSenderHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req integrationsModels.BaseIntegrationEmailSenderEditRequest) (
		*integrationsModels.BaseIntegrationResponse, *resty.Response, error,
	) {
		return h.IntegrationsOperatorService.EditBaseIntegrationEmailSender(req)
	})
}

// =============================================================================
// WABA (WhatsApp Business API)
// =============================================================================

// CreateBaseIntegrationWABAHandler godoc
// @Summary User operator create base integration waba handler
// @Description Please consult integrations-operator documentation.
// @Tags integrations-operator
// @Accept json
// @Produce json
// @Param request body models.BaseIntegrationWABACreateRequest true "Integrations operator create base integration waba request"
// @Success 200 {object} models.BaseIntegrationResponse "Base integration"
// @Router /integrations-operator/base/waba [post]
func (h *IntegrationsOperatorHandler) CreateBaseIntegrationWABAHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req integrationsModels.BaseIntegrationWABACreateRequest) (
		*integrationsModels.BaseIntegrationResponse, *resty.Response, error,
	) {
		return h.IntegrationsOperatorService.CreateBaseIntegrationWABA(req)
	})
}

// GetBaseIntegrationWABAHandler godoc
// @Summary User operator get base integration waba handler
// @Description Please consult integrations-operator documentation.
// @Tags integrations-operator
// @Accept json
// @Produce json
// @Param request query models.BaseIntegrationWABAGetRequest true "Integrations operator get base integration waba request"
// @Success 200 {object} models.BaseIntegrationWABAResponse "Base integration"
// @Router /integrations-operator/base/waba [get]
func (h *IntegrationsOperatorHandler) GetBaseIntegrationWABAHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req integrationsModels.BaseIntegrationWABAGetRequest) (
		*integrationsModels.BaseIntegrationWABAResponse, *resty.Response, error,
	) {
		return h.IntegrationsOperatorService.GetBaseIntegrationWABA(req)
	})
}

// EditBaseIntegrationWABAHandler godoc
// @Summary User operator edit base integration waba handler
// @Description Please consult integrations-operator documentation.
// @Tags integrations-operator
// @Accept json
// @Produce json
// @Param base_integration_id query string true "Base integration id"
// @Param request body models.BaseIntegrationWabaEditRequest true "Integrations operator edit base integration waba request"
// @Success 200 {object} models.BaseIntegrationWABAResponse "Base integration"
// @Router /integrations-operator/base/waba [put]
func (h *IntegrationsOperatorHandler) EditBaseIntegrationWABAHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req integrationsModels.BaseIntegrationWabaEditRequest) (
		*integrationsModels.BaseIntegrationWABAResponse, *resty.Response, error,
	) {
		return h.IntegrationsOperatorService.EditBaseIntegrationWABA(req)
	})
}

// DeleteBaseIntegrationWABAHandler godoc
// @Summary User operator delete base integration waba handler
// @Description Please consult integrations-operator documentation.
// @Tags integrations-operator
// @Accept json
// @Produce json
// @Param request query models.BaseIntegrationWabaDeleteRequest true "Integrations operator delete base integration waba request"
// @Success 200 {string} string "Base integration deleted successfully"
// @Router /integrations-operator/base/waba [delete]
func (h *IntegrationsOperatorHandler) DeleteBaseIntegrationWABAHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req integrationsModels.BaseIntegrationWabaDeleteRequest) (
		*models.BaseIntegrationWABAResponse, *resty.Response, error,
	) {
		return h.IntegrationsOperatorService.DeleteBaseIntegrationWABA(req)
	})
}

// =============================================================================
// Bitrix
// =============================================================================

// CreateBitrixLeadHandler godoc
// @Summary Integrations operator create Bitrix lead
// @Description Please consult integrations-operator documentation.
// @Tags integrations-operator
// @Accept json
// @Produce json
// @Param request body models.BitrixLeadCreateRequest true "Bitrix lead create request"
// @Success 201 {object} models.BitrixLeadCreateResponse "Bitrix lead created"
// @Router /integrations-operator/bitrix/lead [post]

func (h *IntegrationsOperatorHandler) CreateBitrixLeadHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req integrationsModels.BitrixLeadCreateRequest,
	) (*integrationsModels.BitrixLeadCreateResponse, *resty.Response, error) {
		return h.IntegrationsOperatorService.CreateBitrixLead(req)
	})
}
