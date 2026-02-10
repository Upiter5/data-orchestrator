package handlers

import (
	handlers "data-orchestrator/internal/api/handlers"
	models "data-orchestrator/internal/api/models/L1"
	config "data-orchestrator/internal/config"

	"github.com/gin-gonic/gin"
)

type TelephoneHandler struct {
	*handlers.Handler
}

func NewTelephoneHandler(cfg *config.Config) *TelephoneHandler {
	return &TelephoneHandler{
		Handler: handlers.NewHandler(cfg),
	}
}

// TelephoneInputHandler godoc
// @Summary Telephone input handler
// @Description When L1 telephone integration receives a message from a client, this endpoint must be called to process the message.
// @Description Currently functions as ping
// @Tags telephone
// @Accept json
// @Produce json
// @Param message body models.TextInput true "Message details"
// @Success 201 {object} models.TextOutput "Message successfully sent"
// @Failure 400 {string} string "Invalid request format"
// @Failure 500 {string} string "Internal server error"
// @Router /telephone/input [post]
func (h *TelephoneHandler) TelephoneInputHandler(c *gin.Context) {
	var data models.TextInput
	if err := c.BindJSON(&data); err != nil {
		c.String(400, err.Error())
		return
	}

	c.IndentedJSON(201, &models.TextOutput{
		ReceiverID: data.ReceiverID,
		SenderID:   data.SenderID,
		Message:    data.Message,
	})
	return
}
