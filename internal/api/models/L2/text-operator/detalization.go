package models

import (
	"time"

	"github.com/gofrs/uuid"
)

type DetalizationGetByIDRequest struct {
	DetalizationID string `uri:"detalization_id" binding:"uuid"`
}

type DetalizationGetByClientAndStageRequest struct {
	ClientID *string `form:"client_id"`
	StageID  *string `form:"stage_id"`
}

type DetalizationResponse struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	StageID uuid.UUID `json:"stage_id"`

	ClientID     uuid.UUID `json:"client_id"`
	DialogStatus string    `json:"dialog_status"`
	Result       *string   `json:"result,omitempty"`
	IsLead       *bool     `json:"is_lead,omitempty"`

	Duration      *float64 `json:"duration,omitempty"`
	RecordingLink *string  `json:"recording_link,omitempty"`

	ReminderCount *int `json:"reminder_count,omitempty"`

	Description []DetalizationDescriptionResponse `json:"description"`
}
