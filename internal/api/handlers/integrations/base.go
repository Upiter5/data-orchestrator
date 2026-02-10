package handlers

import (
	om "data-orchestrator/internal/api/models/orchestrator"
	"data-orchestrator/internal/logger"
	services "data-orchestrator/internal/services/L1/base_integrations"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

// CreateBaseIntegrationWhatsapp godoc
// @Summary Integrations operator create base integration whatsapp handler
// @Description Please consult integrations-operator documentation.
// @Tags integrations
// @Accept json
// @Produce json
// @Param request body models.WhatsappNewIntegrationRequest true "Whatsapp master new integration request"
// @Success 200 {string} string ""
// @Router /integrations/base/whatsapp [get]
func (h *IntegrationsHandler) CreateBaseIntegrationWhatsappHandler(c *gin.Context) {
	upgrader := websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool { return true },
	}
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		h.Error(c, http.StatusInternalServerError, "ERR_CONNECTION", err.Error(), nil)
		return
	}

	whatsappService := services.NewWhatsAppService(h.Config)

	go func() {
		defer conn.Close()

		for {
			// Receive name for the integration we will create.
			var req om.IntegrationsCreateRequest
			if err := conn.ReadJSON(&req); err != nil {
				logger.Logger.Error("read json failed", "error", err)
				return
			}

			ch, e, ws := whatsappService.CreateIntegration(req.UserID, req.Name)
			if e != nil {
				h.Error(c, http.StatusInternalServerError, "ERR_CONNECTION", e.Message, nil)
				return
			}
			defer ws.Close()

			go func() {
				for resp := range ch {
					if err := conn.WriteJSON(resp); err != nil {
						logger.Logger.Error("write json failed", "error", err)
						return
					}
				}
			}()
		}
	}()
}
