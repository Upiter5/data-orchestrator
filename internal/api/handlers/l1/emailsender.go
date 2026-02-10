package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"data-orchestrator/internal/api/handlers"
	emailsenderModels "data-orchestrator/internal/api/models/orchestrator"
	"data-orchestrator/internal/config"
	orchestratorService "data-orchestrator/internal/services/orchestrator/integrations"
)

// EmailSenderHandler обрабатывает HTTP-запросы для сервиса EmailSender
type EmailSenderHandler struct {
	*handlers.Handler
	emailSenderService orchestratorService.EmailSenderServiceInterface
}

// NewEmailSenderHandler создает новый экземпляр EmailSenderHandler.
func NewEmailSenderHandler(cfg *config.Config) *EmailSenderHandler {
	return &EmailSenderHandler{
		Handler:            handlers.NewHandler(cfg),
		emailSenderService: orchestratorService.NewEmailSenderService(cfg),
	}
}

// SendEmailHandler godoc
// @Summary      Send an email
// @Description  Accepts email data, processes it, and sends it via the emailsender service.
// @Tags         emailsender
// @Accept       json
// @Produce      json
// @Param        request body models.EmailSenderSendRequest true "Email sending request"
// @Success      200 {object} models.EmailSenderSendResponse "Email sent successfully"
// @Failure      400 {object} models.Error "Invalid request format"
// @Failure      500 {object} models.Error "Internal server error"
// @Router       /emailsender/send-email [post]
func (h *EmailSenderHandler) SendEmailHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req emailsenderModels.EmailSenderSendRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			h.Error(c, http.StatusBadRequest, "ERR_BAD_REQUEST", err.Error(), nil)
			return
		}

		err := h.emailSenderService.ProcessSendEmail(req)
		if err != nil {
			h.Error(c, http.StatusInternalServerError, "ERR_INTERNAL", err.Error(), nil)
			return
		}

		// При успехе возвращаем пустой ответ со статусом 200 OK
		c.Status(http.StatusOK)
	}
}

// CheckEmailsHandler godoc
// @Summary      Check for incoming emails
// @Description  Initiates a check for new emails for a specific integration.
// @Tags         emailsender
// @Accept       json
// @Produce      json
// @Param        request body models.EmailSenderCheckRequest true "Email checking request"
// @Success      200 {object} models.EmailSenderCheckResponse "Result of the email check"
// @Failure      400 {object} models.Error "Invalid request format"
// @Failure      500 {object} models.Error "Internal server error"
// @Router      /emailsender/check-incoming [post]
func (h *EmailSenderHandler) CheckEmailsHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req emailsenderModels.EmailSenderCheckRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			h.Error(c, http.StatusBadRequest, "ERR_BAD_REQUEST", err.Error(), nil)
			return
		}

		response, err := h.emailSenderService.ProcessCheckEmails(req)
		if err != nil {
			h.Error(c, http.StatusInternalServerError, "ERR_INTERNAL", err.Error(), nil)
			return
		}

		c.JSON(http.StatusOK, response)
	}
}
