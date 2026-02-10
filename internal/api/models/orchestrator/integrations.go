package models

import (
	"github.com/gofrs/uuid"
)

type IntegrationsCreateRequest struct {
	UserID uuid.UUID `json:"user_id"`
	Name   string    `json:"name"`
}
