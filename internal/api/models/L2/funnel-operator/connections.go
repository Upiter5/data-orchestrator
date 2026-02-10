package models

import (
	"time"

	"github.com/gofrs/uuid"
)

type StageNotifierIntegrationGetByFunnelIDRequest struct {
	StageID string `json:"-" uri:"stage_id"`
}

type StageNotifierIntegrationConnectRequest struct {
	StageID               string    `json:"-" uri:"stage_id"`
	NotifierIntegrationID uuid.UUID `json:"notifier_integration_id"`
}

type StageNotifierIntegrationDisconnectRequest struct {
	StageID               string    `json:"-" uri:"stage_id"`
	NotifierIntegrationID uuid.UUID `json:"notifier_integration_id"`
}

type StageNotifierIntegrationConnectionResponse struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	StageID               uuid.UUID `json:"stage_id"`
	NotifierIntegrationID uuid.UUID `json:"notifier_integration_id"`
}
