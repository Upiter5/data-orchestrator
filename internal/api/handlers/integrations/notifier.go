package handlers

import (
	l1_models "data-orchestrator/internal/api/models/L1"
	om "data-orchestrator/internal/api/models/orchestrator"
	"data-orchestrator/internal/logger"
	services "data-orchestrator/internal/services/L1/notifier_integrations"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

// CreateNotifierIntegrationTelegram godoc
// @Summary Integrations operator create notifier integration telegram handler
// @Description Please consult integrations-operator documentation.
// @Tags integrations
// @Accept json
// @Produce json
// @Param request body models.IntegrationsCreateRequest true "Notifier integration telegram create request"
// @Success 200 {string} string ""
// @Router /integrations/notifier/telegram [get]
func (h *IntegrationsHandler) CreateNotifierIntegrationTelegramHandler(c *gin.Context) {
	upgrader := websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool { return true },
	}
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		h.Error(c, http.StatusInternalServerError, "ERR_CONNECTION", err.Error(), nil)
		return
	}

	telegramNotifierService := services.NewTelegramNotifierService(h.Config)

	go func() {
		defer conn.Close()

		for {
			// Receive name for the integration we will create.
			var req om.IntegrationsCreateRequest
			if err := conn.ReadJSON(&req); err != nil {
				logger.Logger.Error("read json failed", "error", err)
				return
			}

			ch, send, e, ws := telegramNotifierService.CreateIntegration(req.UserID, req.Name)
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

			for {
				var msg l1_models.TelegramLeadLoginWsRequest
				if err := conn.ReadJSON(&msg); err != nil {
					logger.Logger.Error("read from user ws failed", "error", err)
					return
				}
				send(msg.Event)
			}
		}
	}()
}
