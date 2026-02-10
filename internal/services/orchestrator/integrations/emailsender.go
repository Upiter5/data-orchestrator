package integrations

import (
	"fmt"
	"net/http"

	integModels "data-orchestrator/internal/api/models/L2/integrations-operator"
	emailsenderModels "data-orchestrator/internal/api/models/orchestrator"
	"data-orchestrator/internal/config"
	"data-orchestrator/internal/logger"
	"data-orchestrator/internal/services"
	base_services "data-orchestrator/internal/services/L1/base_integrations"
)

// EmailSenderService обрабатывает прямые прокси-запросы к внешнему сервису EmailSender
type EmailSenderService struct {
	*base_services.BaseIntegrationsService
	*services.Service
}

// NewEmailSenderService создает новый экземпляр EmailSenderService
func NewEmailSenderService(cfg *config.Config) *EmailSenderService {
	return &EmailSenderService{
		BaseIntegrationsService: base_services.NewBaseIntegrationsService(cfg),
		Service:                 services.NewService(cfg.BaseURL.L1.EmailSender),
	}
}

// ProcessSendEmail обрабатывает прямой запрос на отправку Email письма
func (s *EmailSenderService) ProcessSendEmail(req emailsenderModels.EmailSenderSendRequest) error {
	op := "EmailSenderService.ProcessSendEmail"
	log := logger.Logger.With("op", op)

	// 2 возвращаемое значение *resty.Response реализует интерфейс Error, и компилятор ругается,
	// поэтому настоящую ошибку (err1) мы назвали err1, а второе возвращаемое значение пропускаем
	// Как я понял, это из-за того, что кто-то вторым аргументом указал *resty.Response, хотя он должен вроде идти
	// 3им аргументом как в примере ниже в строке ~80 с "_, _, err = s.SchedulerOperatorService.CompleteTaskByID..."
	integration, _, err := s.IntegrationsOperatorService.GetBaseIntegrationEmailSenderByID(
		integModels.BaseIntegrationGetByIDRequest{BaseIntegrationID: req.IntegrationID},
	)
	if err != nil {
		log.Error("failed to get emailsender integration credentials", "error", err, "integration_id", req.IntegrationID)
		return fmt.Errorf("%s: failed to get integration: %w", op, err)
	}

	payload := map[string]any{
		"smtp_host":      integration.SmtpHost,
		"smtp_port":      integration.SmtpPort,
		"smtp_username":  integration.SmtpUsername,
		"smtp_password":  integration.SmtpPassword,
		"smtp_start_tls": integration.SmtpStartTLS,
		"recipients":     req.Recipients,
		"subject":        req.Subject,
		"body":           req.Body,
	}

	delete(payload, "smtp_password")
	log.Info("sending direct email via external service", "payload", payload)
	payload["smtp_password"] = integration.SmtpPassword

	_, _, err = services.RestCall[map[string]any, any](s.Client, http.MethodPost, "/send-email", payload)
	if err != nil {
		log.Error("failed to send email via external service", "error", err)
		return fmt.Errorf("%s: failed to execute external request: %w", op, err)
	}

	return nil
}

// ProcessCheckEmails обрабатывает прямой запрос на проверку входящих писем
func (s *EmailSenderService) ProcessCheckEmails(req emailsenderModels.EmailSenderCheckRequest) (*emailsenderModels.EmailSenderCheckResponse, error) {
	op := "EmailSenderService.ProcessCheckEmails"
	log := logger.Logger.With("op", op)

	integration, _, err := s.IntegrationsOperatorService.GetBaseIntegrationEmailSenderByID(
		integModels.BaseIntegrationGetByIDRequest{BaseIntegrationID: req.IntegrationID},
	)
	if err != nil {
		log.Error("failed to get credentials", "error", err, "integration_id", req.IntegrationID)
		return nil, fmt.Errorf("%s: failed to get integration: %w", op, err)
	}

	payload := map[string]any{
		"imap_host":     integration.ImapHost,
		"imap_port":     integration.ImapPort,
		"imap_username": integration.ImapUsername,
		"imap_password": integration.ImapPassword,
	}

	delete(payload, "imap_password")
	log.Info("checking emails via external service", "payload", payload)
	payload["imap_password"] = integration.ImapPassword

	type checkResponse struct {
		Count int `json:"new_messages_count"`
	}

	result, _, err := services.RestCall[map[string]any, checkResponse](s.Client, http.MethodPost, "/check-emails", payload)
	if err != nil {
		log.Error("failed to check emails via external service", "error", err)
		return nil, fmt.Errorf("%s: failed to execute external request: %w", op, err)
	}

	return &emailsenderModels.EmailSenderCheckResponse{Status: "ok", NewMessagesCount: result.Count}, nil
}
