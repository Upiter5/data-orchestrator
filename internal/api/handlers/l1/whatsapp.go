package handlers

import (
	handlers "data-orchestrator/internal/api/handlers"
	models "data-orchestrator/internal/api/models/L1"
	config "data-orchestrator/internal/config"
	services_l1 "data-orchestrator/internal/services/L1/base_integrations"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-resty/resty/v2"
)

type WhatsAppHandler struct {
	*handlers.Handler
}

func NewWhatsAppHandler(cfg *config.Config) *WhatsAppHandler {
	return &WhatsAppHandler{
		Handler: handlers.NewHandler(cfg),
	}
}

// =============================================================================
// Devices
// =============================================================================

// NewIntegrationHandler godoc
// @Summary Whatsapp master new integration handler
// @Description Please consult whatsapp-master documentation.
// @Tags whatsapp-master
// @Accept json
// @Produce json
// @Param request body models.WhatsappNewIntegrationRequest true "Whatsapp master new integration request"
// @Success 200 {string} string ""
// @Router /whatsapp-master/new_integration [post]
func (h *WhatsAppHandler) NewIntegrationHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req models.WhatsappNewIntegrationRequest) (
		*struct{}, *resty.Response, error,
	) {
		service := services_l1.NewWhatsAppService(h.Config)
		return service.NewIntegration(req)
	})
}

// StartIntegrationHandler godoc
// @Summary Whatsapp master start integration handler
// @Description Please consult whatsapp-master documentation.
// @Tags whatsapp-master
// @Accept json
// @Produce json
// @Param phone_number path string true "Phone number"
// @Success 200 {string} string ""
// @Router /whatsapp-master/start_integration/{phone_number} [post]
func (h *WhatsAppHandler) StartIntegrationHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req models.WhatsappStartIntegrationRequest) (
		*struct{}, *resty.Response, error,
	) {
		service := services_l1.NewWhatsAppService(h.Config)
		return service.StartIntegration(req)
	})
}

// StopIntegrationHandler godoc
// @Summary Whatsapp master stop integration handler
// @Description Please consult whatsapp-master documentation.
// @Tags whatsapp-master
// @Accept json
// @Produce json
// @Param phone_number path string true "Phone number"
// @Success 204 {string} string ""
// @Router /whatsapp-master/stop_integration/{phone_number} [post]
func (h *WhatsAppHandler) StopIntegrationHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req models.WhatsappStopIntegrationRequest) (
		*struct{}, *resty.Response, error,
	) {
		service := services_l1.NewWhatsAppService(h.Config)
		return service.StopIntegration(req)
	})
}

// LoginIntegrationHandler godoc
// @Summary [NOT FOR DIRECT USE] Whatsapp master login integration handler
// @Description Please consult whatsapp-master documentation.
// @Tags whatsapp-master
// @Accept json
// @Produce json
// @Success 204 {string} string ""
// @Router /whatsapp-master/create [get]
func (h *WhatsAppHandler) LoginIntegrationHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var request models.WhatsappLoginIntegrationRequest
		if err := c.ShouldBindUri(&request); err != nil {
			c.String(http.StatusBadRequest, "Path parameters error: "+err.Error())
			return
		}

		service := services_l1.NewWhatsAppService(h.Config)
		handlers.WebSocketProxyHandler(service.Client, "/create")(c)
	}
}

// RemoveIntegrationHandler godoc
// @Summary Whatsapp master remove integration handler
// @Description Please consult whatsapp-master documentation.
// @Tags whatsapp-master
// @Accept json
// @Produce json
// @Param phone_number path string true "Phone number"
// @Success 204 {string} string ""
// @Router /whatsapp-master/remove_integration/{phone_number} [delete]
func (h *WhatsAppHandler) RemoveIntegrationHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req models.WhatsappRemoveIntegrationRequest) (
		*struct{}, *resty.Response, error,
	) {
		service := services_l1.NewWhatsAppService(h.Config)
		return service.RemoveIntegration(req)
	})
}

// GetIntegrationCountHandler godoc
// @Summary Whatsapp master get integrations count handler
// @Description Please consult whatsapp-master documentation.
// @Tags whatsapp-master
// @Accept json
// @Produce json
// @Success 200 {object} models.WhatsappIntegrationCountResponse "Integrations count"
// @Router /whatsapp-master/worker/integration_count [get]
func (h *WhatsAppHandler) GetIntegrationCountHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(struct{}) (
		*models.WhatsappIntegrationCountResponse, *resty.Response, error,
	) {
		service := services_l1.NewWhatsAppService(h.Config)
		return service.GetIntegrationCount()
	})
}

// =============================================================================

// ReceiveMessageHandler godoc
// @Summary Whatsapp master receive message handler
// @Description Used by whatsapp-master to report of received messages
// @Tags whatsapp-master
// @Accept json
// @Produce json
// @Param request body models.MessageWhatsappReceived true "Whatsapp master receive message request"
// @Success 200 {string} string ""
// @Failure 400 {string} string ""
// @Failure 500 {string} string ""
// @Router /whatsapp-master/receive [post]
func (h *WhatsAppHandler) ReceiveMessageHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var request models.MessageWhatsappReceived
		if err := c.ShouldBindJSON(&request); err != nil {
			c.String(http.StatusBadRequest, "Request body error: "+err.Error())
			return
		}

		service := services_l1.NewWhatsAppService(h.Config)
		err := service.ReceiveMessage(request)
		if err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}
		c.String(http.StatusOK, "")
	}
}
