package handlers

import (
	handlers "data-orchestrator/internal/api/handlers"
	models_l1 "data-orchestrator/internal/api/models/L1"
	integrationsModels "data-orchestrator/internal/api/models/L2/integrations-operator"
	userModels "data-orchestrator/internal/api/models/L2/user-operator"
	models_l3 "data-orchestrator/internal/api/models/L3"
	config "data-orchestrator/internal/config"
	services_l2 "data-orchestrator/internal/services/L2"
	services_l3 "data-orchestrator/internal/services/L3"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
)

type ChatHandler struct {
	*handlers.Handler
}

func NewChatHandler(cfg *config.Config) *ChatHandler {
	return &ChatHandler{
		Handler: handlers.NewHandler(cfg),
	}
}

// ChatInputHandler godoc
// @Summary Chat input handler
// @Description When L1 chat integration receives a message from a client, this endpoint must be called to process the message.
// @Tags chat
// @Accept json
// @Produce json
// @Param message body models.TextInput true "Message details"
// @Success 201 {string} string "Received"
// @Failure 400 {string} string "Invalid request format"
// @Failure 402 {string} string "Not enough messages"
// @Failure 500 {string} string "Internal server error"
// @Router /chat/input [post]
func (h *ChatHandler) ChatInputHandler(c *gin.Context) {
	var data models_l1.TextInput
	if err := c.BindJSON(&data); err != nil {
		c.String(http.StatusBadRequest, err.Error())
		return
	}

	// Step 1: Check if user has message tokens to generate new responses
	userOperatorService := services_l2.NewUserOperatorService(h.Config)
	balance, _, err := userOperatorService.GetUserResources(userModels.UserResourcesRequest{
		UserID: data.SenderID,
	})
	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}

	messages, err := decimal.NewFromString(balance.Messages)
	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}

	_, err = decimal.NewFromString(balance.Minutes)
	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}

	if messages.LessThanOrEqual(decimal.NewFromInt(0)) {
		c.String(http.StatusPaymentRequired, "Not enough messages")
		return
	}

	// Step 2: Find integration (Be it telegram, whatsapp, or anything else?)
	integrationsOperatorService := services_l2.NewIntegrationsOperatorService(h.Config)
	_, _, err = integrationsOperatorService.GetBaseIntegrationTelegram(
		integrationsModels.BaseIntegrationGetByIDRequest{BaseIntegrationID: data.SenderID},
	)
	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}

	// Step 3: Ask L2 Text Operator to record client message to the database
	textOperatorService := services_l2.NewTextOperatorService(h.Config)
	err = textOperatorService.RecordClientMessage(data.SenderID, data.Message)
	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}
	time.Sleep(2 * time.Second)

	c.String(http.StatusOK, "Received")

	go func() {
		time.Sleep(5 * time.Second)

		// Step 4: Ask L3 Text Core to generate response
		textCoreService := services_l3.NewTextCoreService(h.Config)
		_, err := textCoreService.GenerateTextMessage(models_l3.TextRequest{
			Messages: []models_l3.TextMessage{},
			Model:    "gpt-3.5-turbo",
		})
		if err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}

		// Step 5: Ask L1 Telegram Operator to send response to the client
		// telegramService := services_l1.NewTelegramService(h.Config)
		// _, err = telegramService.SendMessage(data.SenderID, response)
		// if err != nil {
		// 	c.String(http.StatusInternalServerError, err.Error())
		// 	return
		// }
	}()
}
