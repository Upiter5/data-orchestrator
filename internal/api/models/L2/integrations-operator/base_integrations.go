package models

import (
	"time"

	"github.com/gofrs/uuid"
)

// =============================================================================
// Get requests
// =============================================================================
type BaseIntegrationGetByUserIDRequest struct {
	UserID string `form:"user_id" binding:"uuid"`
}

type BaseIntegrationGetByIDRequest struct {
	BaseIntegrationID string `json:"-" uri:"base_integration_id" binding:"uuid"`
}

// BaseIntegrationDeleteRequest представляет запрос на удаление базовой интеграции
type BaseIntegrationDeleteRequest struct {
	BaseIntegrationID string `json:"-" uri:"base_integration_id" binding:"uuid"`
}

// BaseIntegrationsGetRequest представляет запрос на получение списка базовых интеграций
type BaseIntegrationsGetRequest struct {
	UserID   *string `form:"user_id"`
	IsActive *bool   `form:"is_active"`
}

// =============================================================================
// Typed base integrations requests
// =============================================================================

type BaseIntegrationTelegramBotCreateRequest struct {
	UserID uuid.UUID `json:"user_id"`
	Name   string    `json:"name"`

	Token string `json:"token"`
}

type BaseIntegrationWidgetCreateRequest struct {
	UserID uuid.UUID `json:"user_id"`
	Name   string    `json:"name"`
	Token  string    `json:"token"`
}

type BaseIntegrationTelephoneCreateRequest struct {
	UserID     uuid.UUID `json:"user_id"`
	Name       string    `json:"name"`
	Username   *string   `json:"username"`
	FromUser   *string   `json:"from_user"`
	FromDomain *string   `json:"from_domain"`
	Password   *string   `json:"password"`
	Proxy      *string   `json:"proxy"`
	Port       int       `json:"port"`
	IsActive   bool      `json:"is_active"`
}

type BaseIntegrationTelephoneEditRequest struct {
	BaseIntegrationID string  `json:"-" uri:"base_integration_id" binding:"uuid"`
	Username          *string `json:"username"`
	FromUser          *string `json:"from_user"`
	FromDomain        *string `json:"from_domain"`
	Password          *string `json:"password"`
	Proxy             *string `json:"proxy"`
	Port              *int    `json:"port"`
	IsActive          *bool   `json:"is_active"`
}

// =============================================================================
// Response
// =============================================================================

type BaseIntegrationResponse struct {
	CreatedAt time.Time  `json:"created_at" default:"1970-01-01T00:00:00Z"`
	UpdatedAt time.Time  `json:"updated_at" default:"1970-01-01T00:00:00Z"`
	DeletedAt *time.Time `json:"deleted_at" default:"1970-01-01T00:00:00Z"`
	ID        uuid.UUID  `json:"id" default:"00000000-0000-0000-0000-000000000000"`

	UserID              uuid.UUID `json:"user_id" default:"00000000-0000-0000-0000-000000000000"`
	Name                string    `json:"name"`
	BaseIntegrationType string    `json:"base_integration_type"`
}

type BaseIntegrationTelegramBotResponse struct {
	Token string `json:"token"`
}

type BaseIntegrationWidgetResponse struct {
	Token string `json:"token"`
}

type BaseIntegrationTelephoneResponse struct {
	BaseIntegrationID uuid.UUID `json:"base_integration_id"`
	Username          *string   `json:"username"`
	FromUser          *string   `json:"from_user"`
	FromDomain        *string   `json:"from_domain"`
	Password          *string   `json:"password"`
	Proxy             *string   `json:"proxy"`
	Port              int       `json:"port"`
	IsActive          bool      `json:"is_active"`
}

type BitrixLeadCreateResponse struct {
	LeadID int64 `json:"lead_id"`
}

// =============================================================================
// Telegram Userbot
// =============================================================================

type BaseIntegrationTelegramUserbotGetRequest struct {
	BaseIntegrationID *string `form:"base_integration_id" default:"00000000-0000-0000-0000-000000000000"`
	SessionID         *string `form:"session_id"`
	IntegrationStatus *string `form:"integration_status"`
}
type BaseIntegrationTelegramUserbotCreateRequest struct {
	UserID uuid.UUID `json:"user_id" default:"00000000-0000-0000-0000-000000000000"`
	Name   string    `json:"name"`

	SessionID         string  `json:"session_id"`
	SessionData       *string `json:"session_data"`
	IntegrationStatus string  `json:"integration_status"`
}

type BaseIntegrationTelegramUserbotEditRequest struct {
	SessionID         string  `json:"session_id"`
	SessionData       *string `json:"session_data"`
	IntegrationStatus *string `json:"integration_status"`
}

type BaseIntegrationTelegramUserbotDeleteRequest struct {
	SessionID string `json:"session_id"`
}

type BaseIntegrationTelegramUserbotResponse struct {
	BaseIntegrationID   uuid.UUID `json:"base_integration_id"`
	BaseIntegrationType string    `json:"base_integration_type"`

	SessionID         string  `json:"session_id"`
	SessionData       *string `json:"session_data"`
	IntegrationStatus string  `json:"integration_status"`
}

// =============================================================================
// WhatsApp
// =============================================================================

type BaseIntegrationWhatsAppGetRequest struct {
	BaseIntegrationID *string `form:"base_integration_id"`
	PhoneNumber       *string `form:"phone_number"`
	JID               *string `form:"jid"`
}

type BaseIntegrationWhatsappCreateRequestUser struct {
	UserID uuid.UUID `json:"user_id"`
	Name   string    `json:"name"`
}

type BaseIntegrationWhatsAppCreateRequest struct {
	UserID uuid.UUID `json:"user_id"`
	Name   string    `json:"name"`

	JID          string     `json:"jid"`
	PhoneNumber  string     `json:"phone_number"`
	ClaimedUntil *time.Time `json:"claimed_until"`
	ClaimedBy    *string    `json:"claimed_by"`
	IsActive     bool       `json:"is_active"`
	IsLoggedIn   bool       `json:"is_logged_in"`
}

type BaseIntegrationWhatsAppEditRequest struct {
	PhoneNumber  string     `json:"phone_number"`
	JID          *string    `json:"jid"`
	ClaimedUntil *time.Time `json:"claimed_until"`
	ClaimedBy    *string    `json:"claimed_by"`
	IsActive     *bool      `json:"is_active"`
	IsLoggedIn   *bool      `json:"is_logged_in"`
}

type BaseIntegrationWhatsAppDeleteRequest struct {
	PhoneNumber string `json:"phone_number"`
}

type BaseIntegrationWhatsAppResponse struct {
	BaseIntegrationID   uuid.UUID `json:"base_integration_id"`
	BaseIntegrationType string    `json:"base_integration_type"`

	JID          string     `json:"jid"`
	PhoneNumber  string     `json:"phone_number"`
	ClaimedUntil *time.Time `json:"claimed_until"`
	ClaimedBy    *string    `json:"claimed_by"`
	IsActive     bool       `json:"is_active"`
	IsLoggedIn   bool       `json:"is_logged_in"`
}

// =============================================================================
// EmailSender
// =============================================================================

// BaseIntegrationsEmailSenderGetRequest модель для получения списка интеграций EmailSender
// Позволяет фильтровать по статусу активности
type BaseIntegrationsEmailSenderGetRequest struct {
	IsActive *bool `json:"is_active" form:"is_active"` // Необязательный фильтр для получения только активных (true)
	// или неактивных (false) интеграций у EmailSender
}

// BaseIntegrationEmailSenderCreateRequest модель для создания интеграции с EmailSender
// Содержит все необходимые учетные данные SMTP и IMAP
type BaseIntegrationEmailSenderCreateRequest struct {
	UserID       uuid.UUID `json:"user_id" binding:"required"`       // UserID - идентификатор пользователя, которому принадлежит эта интеграция
	Name         string    `json:"name" binding:"required"`          // Name - определяемое пользователем имя для интеграции для легкой идентификации в UI
	SmtpHost     string    `json:"smtp_host" binding:"required"`     // SmtpHost - имя хоста или IP-адрес SMTP-сервера
	SmtpPort     int       `json:"smtp_port" binding:"required"`     // SmtpPort - номер порта SMTP-сервера
	SmtpUsername string    `json:"smtp_username" binding:"required"` // SmtpUsername - имя пользователя для аутентификации SMTP
	SmtpPassword string    `json:"smtp_password" binding:"required"` // SmtpPassword - пароль для аутентификации SMTP
	SmtpStartTLS bool      `json:"smtp_start_tls"`                   // SmtpStartTLS указывает, следует ли использовать команду STARTTLS
	ImapHost     string    `json:"imap_host" binding:"required"`     // ImapHost - имя хоста или IP-адрес IMAP-сервера
	ImapPort     int       `json:"imap_port" binding:"required"`     // ImapPort - номер порта IMAP-сервера
	ImapUsername string    `json:"imap_username" binding:"required"` // ImapUsername - имя пользователя для аутентификации IMAP
	ImapPassword string    `json:"imap_password" binding:"required"` // ImapPassword - пароль для аутентификации IMAP
}

// BaseIntegrationEmailSenderEditRequest модель для редактирования интеграции с EmailSender
// Все поля являются необязательными, что позволяет выполнять частичные обновления
type BaseIntegrationEmailSenderEditRequest struct {
	BaseIntegrationID string `json:"-" uri:"base_integration_id"` // BaseIntegrationID - уникальный идентификатор редактируемой интеграции
	// Name - определяемое пользователем имя для интеграции.
	Name         *string `json:"name,omitempty"`
	SmtpHost     *string `json:"smtp_host,omitempty"`      // SmtpHost - имя хоста или IP-адрес SMTP-сервера
	SmtpPort     *int    `json:"smtp_port,omitempty"`      // SmtpPort - номер порта SMTP-сервера
	SmtpUsername *string `json:"smtp_username,omitempty"`  // SmtpUsername - имя пользователя для аутентификации SMTP
	SmtpPassword *string `json:"smtp_password,omitempty"`  // SmtpPassword - пароль для аутентификации SMTP
	SmtpStartTLS *bool   `json:"smtp_start_tls,omitempty"` // SmtpStartTLS указывает, следует ли использовать команду STARTTLS
	ImapHost     *string `json:"imap_host,omitempty"`      // ImapHost - имя хоста или IP-адрес IMAP-сервера
	ImapPort     *int    `json:"imap_port,omitempty"`      // ImapPort - номер порта IMAP-сервера
	ImapUsername *string `json:"imap_username,omitempty"`  // ImapUsername - имя пользователя для аутентификации IMAP
	ImapPassword *string `json:"imap_password,omitempty"`  // ImapPassword - пароль для аутентификации IMAP
}

// BaseIntegrationEmailSenderResponse модель ответа для интеграции EmailSender
// Включает все нечувствительные детали конфигурации. Пароль намеренно опущен
type BaseIntegrationEmailSenderResponse struct {
	BaseIntegrationResponse        // Встраивание BaseIntegrationResponse добавляет поля ID, UserID, CreatedAt и т.д
	SmtpHost                string `json:"smtp_host"`      // SmtpHost - имя хоста или IP-адрес SMTP-сервера
	SmtpPort                int    `json:"smtp_port"`      // SmtpPort - номер порта SMTP-сервера
	SmtpUsername            string `json:"smtp_username"`  // SmtpUsername - имя пользователя для аутентификации SMTP
	SmtpStartTLS            bool   `json:"smtp_start_tls"` // SmtpStartTLS указывает, включен ли STARTTLS
	ImapHost                string `json:"imap_host"`      // ImapHost - имя хоста или IP-адрес IMAP-сервера
	ImapPort                int    `json:"imap_port"`      // ImapPort - номер порта IMAP-сервера
	ImapUsername            string `json:"imap_username"`  // ImapUsername - имя пользователя для аутентификации IMAP
	SmtpPassword            string `json:"smtp_password"`  // SmtpPassword - пароль для аутентификации SMTP. Включен для внутреннего межсервисного взаимодействия
	ImapPassword            string `json:"imap_password"`  // ImapPassword - пароль для аутентификации IMAP. Включен для внутреннего межсервисного взаимодействия
}

// =============================================================================
// WABA (WhatsApp Business API)
// =============================================================================

// BaseIntegrationWABAGetRequest represents a request to retrieve WABA integrations.
// It allows filtering by base integration ID and phone number ID.
type BaseIntegrationWABAGetRequest struct {
	BaseIntegrationID *string `form:"base_integration_id"`
	PhoneNumberID     *string `form:"phone_number_id"`
}

// BaseIntegrationWabaEditRequest represents a request to edit an existing WABA integration.
// It contains the WABA API key, phone number ID, and business account ID for updating the integration.
type BaseIntegrationWabaEditRequest struct {
	BaseIntegrationID *string `form:"base_integration_id"`
	WabaAPIKey        string  `json:"waba_api_key"`
	PhoneNumberID     string  `json:"phone_number_id"`
	BusinessAccountID string  `json:"business_account_id"`
}

// BaseIntegrationWabaDeleteRequest represents a request to delete a WABA integration.
// It contains the base integration ID to identify which integration to delete.
type BaseIntegrationWabaDeleteRequest struct {
	BaseIntegrationID *string `form:"base_integration_id"`
}

// BaseIntegrationWABACreateRequest represents a request to create a new WABA integration.
// It contains user information and WABA-specific configuration including API key, phone number ID, and business account ID.
type BaseIntegrationWABACreateRequest struct {
	UserID uuid.UUID `json:"user_id"`
	Name   string    `json:"name"`

	WabaAPIKey        string `json:"waba_api_key"`
	PhoneNumberID     string `json:"phone_number_id"`
	BusinessAccountID string `json:"business_account_id"`
}

// BaseIntegrationWABAResponse represents the response containing WABA integration details.
// It includes the base integration information and WABA-specific configuration data.
type BaseIntegrationWABAResponse struct {
	BaseIntegrationID   uuid.UUID `json:"base_integration_id"`
	BaseIntegrationType string    `json:"base_integration_type"`

	WabaAPIKey        string `json:"waba_api_key"`
	PhoneNumberID     string `json:"phone_number_id"`
	BusinessAccountID string `json:"business_account_id"`
}

// =============================================================================
// Bitrix
// =============================================================================

type BitrixLeadCreateRequest struct {
	UserID        uuid.UUID `json:"user_id"`
	IntegrationID uuid.UUID `json:"integration_id"`
	Name          string    `json:"name"`
	Phone         string    `json:"phone"`
	Email         *string   `json:"email,omitempty"`
	Comments      string    `json:"comments"`
	Source        *string   `json:"source,omitempty"`
}
