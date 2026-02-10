package handlers

import (
	l1m "data-orchestrator/internal/api/models/L1"
	om "data-orchestrator/internal/api/models/orchestrator"
	"data-orchestrator/internal/logger"
	services "data-orchestrator/internal/services/L1/base_integrations"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"net/http"
)

// CreateBaseIntegrationTelegramUserbotHandler godoc
// @Summary Integrations operator create base integration telegram userbot handler (WS)
// @Description WS: на вход {name, user_id}; проксируем события QR/ERROR; по SUCCESS создаём интеграцию
// @Tags integrations
// @Accept json
// @Produce json
// @Router /integrations/base/telegram-userbot [get]
func (h *IntegrationsHandler) CreateBaseIntegrationTelegramHandler(c *gin.Context) {
	upgrader := websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool { return true },
	}
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		h.Error(c, http.StatusInternalServerError, "ERR_CONNECTION", err.Error(), nil)
		return
	}
	tgService := services.NewTelegramUserBotService(h.Config)

	go func() {
		defer conn.Close()

		for {
			// 1) получаем {name, user_id} из первого сообщения по WS
			var req om.IntegrationsCreateRequest
			if err := conn.ReadJSON(&req); err != nil {
				logger.Logger.Error("telegram ws: read json failed", "error", err)
				return
			}

			// 2) стартуем интеграцию (внутри: POST /login, открытие SSE stream, чтение событий)
			ch, e, closer := tgService.CreateIntegration(req.UserID, req.Name)
			if e != nil {
				// единый стиль ошибок
				msg := e.Message
				_ = conn.WriteJSON(l1m.TelegramLoginWsResponse{Event: "ERROR", Message: &msg})
				return
			}
			defer func() {
				if closer != nil {
					_ = closer.Close()
				}
			}()

			// 3) проксируем поток событий обратно в WS-клиент
			for resp := range ch {
				if err := conn.WriteJSON(resp); err != nil {
					logger.Logger.Error("telegram ws: write json failed", "error", err)
					return
				}
				// как только пришёл SUCCESS — CreateIntegration уже создала базовую интеграцию и закрыла канал
				if resp.Event == "SUCCESS" {
					return
				}
			}
		}
	}()
}
