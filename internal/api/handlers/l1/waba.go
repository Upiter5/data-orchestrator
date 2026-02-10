package handlers

import (
	handlers "data-orchestrator/internal/api/handlers"
	models "data-orchestrator/internal/api/models/L1"
	"data-orchestrator/internal/config"
	"data-orchestrator/internal/logger"
	services_l1 "data-orchestrator/internal/services/L1/base_integrations"
	"net/http"

	"github.com/gin-gonic/gin"
	resty "github.com/go-resty/resty/v2"
)

type WabaHandler struct {
	*handlers.Handler
	svc *services_l1.WabaService
}

func NewWabaHandler(cfg *config.Config) *WabaHandler {
	return &WabaHandler{Handler: handlers.NewHandler(cfg), svc: services_l1.NewWabaService(cfg)}
}

// ============= Integration checks and values =============

// NewIntegrationHandler godoc
// @Summary Waba check waba api key handler
// @Description Please consult waba documentation.
// @Tags waba
// @Accept json
// @Produce json
// @Param request body models.CheckWabaApiKeyRequest true "Waba check waba api key request"
// @Success 200 {string} string ""
// @Router /waba/integration/check/waba_api_key [post]
func (h *WabaHandler) CheckWabaApiKeyHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req models.CheckWabaApiKeyRequest) (*struct{}, *resty.Response, error) {
		return h.svc.CheckWabaApiKey(req)
	})
}

// CheckWhatsappBusinessAccountIdHandler godoc
// @Summary Waba check whatsapp business account id handler
// @Description Please consult waba documentation.
// @Tags waba
// @Accept json
// @Produce json
// @Param request body models.CheckWhatsappBusinessAccountIdRequest true "Waba check whatsapp business account id request"
// @Success 200 {string} string ""
// @Router /waba/integration/check/whatsapp_business_account_id [post]
func (h *WabaHandler) CheckWhatsappBusinessAccountIdHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req models.CheckWhatsappBusinessAccountIdRequest) (*struct{}, *resty.Response, error) {
		return h.svc.CheckWhatsappBusinessAccountId(req)
	})
}

// GetAllPhonesHandler godoc
// @Summary Waba get all phones handler
// @Description Please consult waba documentation.
// @Tags waba
// @Accept json
// @Produce json
// @Param request body models.GetAllPhonesRequest true "Waba get all phones request"
// @Success 200 {string} string ""
// @Router /waba/integration/value/phones [post]
func (h *WabaHandler) GetAllPhonesHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req models.GetAllPhonesRequest) (*[]models.OrchestratorWebhookMetadata, *resty.Response, error) {
		return h.svc.GetAllPhones(req)
	})
}

// RegisterCertHandler godoc
// @Summary Waba register cert handler
// @Description Please consult waba documentation.
// @Tags waba
// @Accept json
// @Produce json
// @Param request body models.CertRegister true "Waba register cert request"
// @Success 200 {string} string ""
// @Router /waba/integration/cert/register [post]
func (h *WabaHandler) RegisterCertHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req models.CertRegister) (*struct{}, *resty.Response, error) {
		return h.svc.RegisterCert(req)
	})
}

// GenerateWebhookMetadataHandler godoc
// @Summary Waba generate webhook metadata handler
// @Description Please consult waba documentation.
// @Tags waba
// @Accept json
// @Produce json
// @Param request body models.WhatsappBusinessAccountId true "Waba generate webhook metadata request"
// @Success 200 {string} string ""
// @Router /waba/integration/webhook/generate_metadata [post]
func (h *WabaHandler) GenerateWebhookMetadataHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req models.WhatsappBusinessAccountId) (*models.WebhookMetadata, *resty.Response, error) {
		return h.svc.GenerateWebhookMetadata(req)
	})
}

// ============= Chat =============

// SendFirstTemplateMessageHandler godoc
// @Summary Waba send first template message handler
// @Description Please consult waba documentation.
// @Tags waba
// @Accept json
// @Produce json
// @Param request body models.WabaTemplateMessage true "Waba send first template message request"
// @Success 200 {string} string ""
// @Router /waba/chat/send_first_template_message [post]
func (h *WabaHandler) SendFirstTemplateMessageHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req models.WabaTemplateMessage) (*struct{}, *resty.Response, error) {
		return h.svc.SendFirstTemplateMessage(req)
	})
}

// SendTextMessageHandler godoc
// @Summary Waba send text message handler
// @Description Please consult waba documentation.
// @Tags waba
// @Accept json
// @Produce json
// @Param request body models.WabaTextMessage true "Waba send text message request"
// @Success 200 {string} string ""
// @Router /waba/chat/send_text_message [post]
func (h *WabaHandler) SendTextMessageHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req models.WabaTextMessage) (*struct{}, *resty.Response, error) {
		return h.svc.SendTextMessage(req)
	})
}

// ============= Webhooks =============

// ReceiveMessageHandler godoc
// @Summary Waba receive message handler
// @Description Please consult waba documentation.
// @Tags waba
// @Accept json
// @Produce json
// @Param request body models.IncomingMessage true "Waba receive message request"
// @Success 200 {string} string ""
// @Router /waba/whatsapp/receive [post]
func (h *WabaHandler) ReceiveMessageHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req models.IncomingMessage
		if err := c.ShouldBindJSON(&req); err != nil {
			c.String(http.StatusBadRequest, err.Error())
			return
		}

		logger.Logger.Info("Incoming message", "request body", req)

		err := h.svc.ReceiveMessage(req)
		if err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}
	}
}

// WebhookRegistrationSuccessHandler godoc
// @Summary Waba webhook registration success handler
// @Description Please consult waba documentation.
// @Tags waba
// @Accept json
// @Produce json
// @Param request body models.WebhookRegistrationSuccess true "Waba webhook registration success request"
// @Success 200 {string} string ""
// @Router /waba/whatsapp/webhook_registration_success [post]
func (h *WabaHandler) WebhookRegistrationSuccessHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req models.WebhookRegistrationSuccess
		if err := c.ShouldBindJSON(&req); err != nil {
			c.String(http.StatusBadRequest, err.Error())
			return
		}

		logger.Logger.Info("Webhook registration success", "request body", req)

		// For now just 200 OK; extend to mark integration state if needed
		c.String(http.StatusOK, "")
	}
}

// GetContactsHandler godoc
// @Summary Waba get contacts handler
// @Description Please consult waba documentation.
// @Tags waba
// @Accept json
// @Produce json
// @Param request body models.GetContactsRequest true "Waba get contacts request"
// @Router /waba/ui/get_contacts [post]
// @Success 200 {object} models.GetContactsResponse "Waba get contacts response"
func (h *WabaHandler) GetContactsHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req models.GetContactsRequest) (*models.GetContactsResponse, *resty.Response, error) {
		return h.svc.GetContacts(req)
	})
}

// GetDialogsHandler godoc
// @Summary Waba get dialogs handler
// @Description Please consult waba documentation.
// @Tags waba
// @Accept json
// @Produce json
// @Param request body models.GetDialogsRequest true "Waba get dialogs request"
// @Success 200 {object} models.GetDialogsResponse "Waba get dialogs response"
// @Router /waba/ui/get_dialogs [post]
func (h *WabaHandler) GetDialogsHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req models.GetDialogsRequest) (*models.GetDialogsResponse, *resty.Response, error) {
		return h.svc.GetDialogs(req)
	})
}

// GetAllTemplatesHandler godoc
// @Summary Waba get all templates handler
// @Description Please consult waba documentation.
// @Tags waba
// @Accept json
// @Produce json
// @Param request body models.GetAllTemplatesRequest true "Waba get all templates request"
// @Success 200 {object} []string "Waba get all templates response"
// @Router /waba/integration/value/templates [post]
func (h *WabaHandler) GetAllTemplatesHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req models.GetAllTemplatesRequest) (*[]string, *resty.Response, error) {
		return h.svc.GetAllTemplates(req)
	})
}
