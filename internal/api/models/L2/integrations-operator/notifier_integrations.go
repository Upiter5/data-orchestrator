package models

import (
	"time"

	"github.com/gofrs/uuid"
)

// =============================================================================
// Requests
// =============================================================================

type NotifierIntegrationGetRequest struct {
	UserID                *string `form:"user_id"`
	StageID               *string `form:"stage_id"`
	NotifierIntegrationID *string `form:"notifier_integration_id"`
}

type NotifierIntegrationGetByIDRequest struct {
	NotifierIntegrationID string `json:"-" uri:"notifier_integration_id" binding:"uuid"`
}
type NotifierIntegrationTelegramGetRequest struct {
	NotifierIntegrationID *string `form:"notifier_integration_id"`
	ChatID                *string `form:"chat_id"`
	UserID                *string `form:"user_id"`
}

type NotifierIntegrationDeleteRequest struct {
	NotifierIntegrationID string `json:"-" uri:"notifier_integration_id" binding:"uuid"`
}

type NotifierIntegrationTelegramCreateRequest struct {
	UserID uuid.UUID `json:"user_id"`
	Name   string    `json:"name"`
	ChatID int64     `json:"chat_id"`
}

type NotifierIntegrationEmailCreateRequest struct {
	UserID uuid.UUID `json:"user_id"`
	Name   string    `json:"name"`
	Email  string    `json:"email"`
}

type NotifierIntegrationCRMCreateRequest struct {
	UserID       uuid.UUID `json:"user_id"`
	Name         string    `json:"name"`
	RedirectURI  string    `json:"redirect_uri"`
	ClientID     string    `json:"client_id"`
	ClientSecret string    `json:"client_secret"`
	AuthCode     string    `json:"auth_code"`
	Subdomain    string    `json:"subdomain"`
}

// =============================================================================
// Responses
// =============================================================================
type NotifierIntegrationResponse struct {
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at"`
	ID        uuid.UUID  `json:"id"`

	UserID                  uuid.UUID `json:"user_id"`
	Name                    string    `json:"name"`
	NotifierIntegrationType string    `json:"notifier_integration_type"`
}

type NotifierIntegrationTelegramResponse struct {
	NotifierIntegrationID   uuid.UUID `json:"notifier_integration_id"`
	NotifierIntegrationType string    `json:"notifier_integration_type"`

	ChatID int64 `json:"chat_id"`
}

type NotifierIntegrationEmailResponse struct {
	NotifierIntegrationID   uuid.UUID `json:"notifier_integration_id"`
	NotifierIntegrationType string    `json:"notifier_integration_type"`

	Email *string `json:"email,omitempty"`
}

type NotifierIntegrationCRMResponse struct {
	NotifierIntegrationID   uuid.UUID `json:"notifier_integration_id"`
	NotifierIntegrationType string    `json:"notifier_integration_type"`

	RedirectURI  *string `json:"redirect_uri,omitempty"`
	ClientID     *string `json:"client_id,omitempty"`
	ClientSecret *string `json:"client_secret,omitempty"`
	AuthCode     *string `json:"auth_code,omitempty"`
	Subdomain    *string `json:"subdomain,omitempty"`
}
