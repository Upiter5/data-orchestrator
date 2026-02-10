package models

// EmailSenderSendRequest запрос на отправку письма через оркестратор
// Используется для разовой отправки писем, не инициированной задачей воронки
type EmailSenderSendRequest struct {
	IntegrationID string   `json:"integration_id" binding:"required"` // IntegrationID - уникальный идентификатор используемой интеграции EmailSender
	Recipients    []string `json:"recipients" binding:"required"`     // Recipients - список адресов электронной почты получателей
	Subject       string   `json:"subject"`                           // Subject - тема письма
	Body          string   `json:"body" binding:"required"`           // Body - HTML или текстовое содержимое письма
}

// EmailSenderSendResponse определяет ответ после успешного запроса на отправку письма
type EmailSenderSendResponse struct {
	Status  string `json:"status"`            // Status указывает результат операции, например, "ok"
	Message string `json:"message,omitempty"` // Message предоставляет дополнительную информацию об операции
}

// EmailSenderCheckRequest запрос на проверку входящих писем
type EmailSenderCheckRequest struct {
	IntegrationID string `json:"integration_id" binding:"required"` // IntegrationID - уникальный идентификатор используемой для проверки почты интеграции EmailSender
}

// EmailSenderCheckResponse возвращает информацию о новых письмах
type EmailSenderCheckResponse struct {
	Status           string `json:"status"`             // Status указывает результат операции, например, "ok"
	NewMessagesCount int    `json:"new_messages_count"` // NewMessagesCount - количество найденных новых, непрочитанных писем
}
