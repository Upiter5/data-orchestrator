package integrations

import (
	emailsenderModels "data-orchestrator/internal/api/models/orchestrator"
)

// EmailSenderServiceInterface определяет контракт для L1 сервиса emailsender
type EmailSenderServiceInterface interface {
	ProcessSendEmail(req emailsenderModels.EmailSenderSendRequest) error
	ProcessCheckEmails(req emailsenderModels.EmailSenderCheckRequest) (*emailsenderModels.EmailSenderCheckResponse, error)
}
