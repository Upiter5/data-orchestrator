package services

import (
	"fmt"
	"net/http"

	integModels "data-orchestrator/internal/api/models/L2/integrations-operator"
	schedModels "data-orchestrator/internal/api/models/L2/scheduler-operator"
	textCoreModels "data-orchestrator/internal/api/models/L3"
	orchModels "data-orchestrator/internal/api/models/orchestrator"
	"data-orchestrator/internal/config"
	"data-orchestrator/internal/logger"
	"data-orchestrator/internal/services"

	"github.com/gofrs/uuid"
)

// EmailSenderService интегрирует L1 EmailSender в общий интерфейс BaseIntegration
// Он обрабатывает автоматизированные задачи, инициированные оркестратором, такие как отправка писем на основе этапов воронки
type EmailSenderService struct {
	*services.Service
	*BaseIntegrationsService
}

// NewEmailSenderService создает новый экземпляр EmailSenderService
func NewEmailSenderService(cfg *config.Config) *EmailSenderService {
	return &EmailSenderService{
		BaseIntegrationsService: NewBaseIntegrationsService(cfg),
		Service:                 services.NewService(cfg.BaseURL.L1.EmailSender),
	}
}

// StartupIntegration реализует интерфейс BaseIntegration.
// Для EmailSender при запуске не требуется никаких особых действий, так как почтовый сервер всегда доступен.
// Соединение устанавливается для каждого запроса
func (s *EmailSenderService) StartupIntegration(integration *integModels.BaseIntegrationResponse) error {
	logger.Logger.Info("EmailSenderService StartupIntegration: no action required", "integration_id", integration.ID)
	return nil
}

// ShutdownIntegration реализует интерфейс BaseIntegration.
// Для EmailSender при завершении работы не требуется никаких особых действий
func (s *EmailSenderService) ShutdownIntegration(integration *integModels.BaseIntegrationResponse) error {
	logger.Logger.Info("EmailSenderService ShutdownIntegration: no action required", "integration_id", integration.ID)
	return nil
}

// StartTask инициируется оркестратором для выполнения задачи по отправке электронного письма.
// Он динамически получает получателя, тему и тело из контекста воронки
func (s *EmailSenderService) StartTask(task *schedModels.TaskResponse) error {
	op := "EmailSenderService.StartTask"
	log := logger.Logger.With("op", op, "task_id", task.ID)
	log.Info("Starting task execution")

	// 1. Получаем этап из задачи для понимания контекста
	stage, err := s.GetStageFromTask(task)
	if err != nil {
		log.Error("failed to get stage from task", "error", err)
		return err
	}

	// 2. Получаем базовую интеграцию, связанную с этим этапом
	baseIntegration, err := s.GetBaseIntegrationFromStage(stage)
	if err != nil {
		log.Error("failed to get base integration from stage", "error", err)
		return err
	}

	// 3. Получаем конкретные учетные данные EmailSender
	emailCreds, err := s.getEmailCredsByIntegrationID(baseIntegration.ID)
	if err != nil {
		log.Error("failed to get email credentials", "error", err)
		return err
	}

	// 4. Находим email-контакт клиента
	contact, err := s.FindContactByClientID(task.ClientID.String(), "EMAIL")
	if err != nil {
		log.Error("failed to find client email contact", "client_id", task.ClientID.String(), "error", err)
		return err
	}

	// 5. Получаем скрипт с этапа для использования в качестве содержимого письма
	scriptParts, err := s.GetStageScript(stage)
	if err != nil {
		log.Error("failed to get stage script parts", "error", err)
		return err
	}

	// 6. Собираем промпт для модели из частей скрипта
	composedScript, _, err := s.TextCoreService.ComposeScript(textCoreModels.ScriptRequest{
		DialogContext:  scriptParts.DialogContext,
		SaleScript:     scriptParts.SaleScript,
		ServiceContext: scriptParts.ServiceContext,
	})
	if err != nil {
		log.Error("failed to compose script via text-core", "error", err)
		return err
	}

	// 7. Собираем историю диалога
	dialog := s.BuildDialogFromTask(task)
	finalDialog := s.AppendPromptToDialog(&dialog, composedScript.TextScript)

	// 8. Генерируем текст письма на основе промпта и истории диалога
	generatedText, _, err := s.TextCoreService.GenerateTextMessage(finalDialog)
	if err != nil {
		log.Error("failed to generate text message via text-core", "error", err)
		return err
	}

	emailBody := generatedText.Message
	emailSubject := stage.Name

	payload := map[string]any{
		"smtp_host":      emailCreds.SmtpHost,
		"smtp_port":      emailCreds.SmtpPort,
		"smtp_username":  emailCreds.SmtpUsername,
		"smtp_password":  emailCreds.SmtpPassword,
		"smtp_start_tls": emailCreds.SmtpStartTLS,
		"to":             []string{contact.Contact},
		"subject":        emailSubject,
		"body":           emailBody,
	}

	// Удаляем пароль для логирования, чтобы предотвратить утечку учетных данных
	delete(payload, "smtp_password")
	log.Info("Sending request to external email service", "payload", payload)
	payload["smtp_password"] = emailCreds.SmtpPassword

	_, _, err = services.RestCall[map[string]any, any](s.Client, http.MethodPost, "/send-email", payload)
	if err != nil {
		log.Error("failed to send email via external service", "error", err)
		return err
	}

	s.AddMessageToTask(task, emailBody, "assistant")
	return nil
}

// FinishTask реализует интерфейс BaseIntegration.
// Для задачи по отправке электронной почты достаточно успешного завершения StartTask.
func (s *EmailSenderService) FinishTask(task *schedModels.TaskResponse) (*orchModels.TaskFinishConclusion, error) {
	log := logger.Logger.With("op", "EmailSenderService.FinishTask", "task_id", task.ID)
	log.Info("Finishing task, analyzing dialog history.")

	// 1. Собираем историю диалога из text-operator
	dialog := s.BuildDialogFromTask(task)
	if len(dialog.Dialog) == 0 {
		log.Warn("dialog is empty, cannot analyze. finishing as non-lead.")
		return &orchModels.TaskFinishConclusion{IsLead: false, Reason: "Dialog is empty."}, nil
	}

	// 2. Отправляем диалог в text-core для анализа
	summary, _, err := s.TextCoreService.CreateSummary(textCoreModels.CreateSummaryRequest{
		Dialog: dialog.Dialog,
	})
	if err != nil {
		log.Error("failed to create summary via text-core", "error", err)
		return &orchModels.TaskFinishConclusion{IsLead: false, Reason: "Failed to analyze dialog history."}, nil
	}

	log.Info("Dialog summary received", "is_lead", summary.Lead, "reason", summary.Reason)

	// 3. Возвращаем результат анализа
	return &orchModels.TaskFinishConclusion{
		IsLead:           summary.Lead,
		Reason:           summary.Reason,
		ShouldReschedule: false,
	}, nil
}

// getEmailCredsByIntegrationID вспомогательная функция для получения типизированных данных интеграции EmailSender по ID
func (s *EmailSenderService) getEmailCredsByIntegrationID(integrationID uuid.UUID) (*integModels.BaseIntegrationEmailSenderResponse, error) {
	creds, _, err := s.IntegrationsOperatorService.GetBaseIntegrationEmailSenderByID(integModels.BaseIntegrationGetByIDRequest{
		BaseIntegrationID: integrationID.String(),
	})
	if err != nil {
		return nil, fmt.Errorf("could not get email sender credentials: %w", err)
	}
	return creds, nil
}
