package models

import (
	"time"

	"github.com/gofrs/uuid"
)

type StageCreateRequest struct {
	UserID uuid.UUID `json:"user_id"`

	Name              string     `json:"name"`
	FunnelID          uuid.UUID  `json:"funnel_id"`
	BaseIntegrationID *uuid.UUID `json:"base_integration_id,omitempty"`

	WorkHoursStart      time.Time `json:"work_hours_start"`
	WorkHoursEnd        time.Time `json:"work_hours_end"`
	ReminderDelayDays   int       `json:"reminder_delay_days"`
	MaxReminderAttempts int       `json:"max_reminder_attempts"`
	DelayBetweenActions int       `json:"delay_between_actions"`
}

type StageGetByIDRequest struct {
	StageID string `json:"-" uri:"stage_id"`
}

type StageGetScriptRequest struct {
	StageID string `json:"-" uri:"stage_id"`
}

// form doesn't seem to support uuid.UUID
type StagesGetRequest struct {
	FunnelID          *string `form:"funnel_id"`
	BaseIntegrationID *string `form:"base_integration_id"`
}

type StageEditRequest struct {
	StageID string  `json:"-" uri:"stage_id"`
	Name    *string `json:"name,omitempty"`

	BaseIntegrationID *uuid.UUID `json:"base_integration_id,omitempty"`

	WorkHoursStart      *time.Time `json:"work_hours_start,omitempty"`
	WorkHoursEnd        *time.Time `json:"work_hours_end,omitempty"`
	ReminderDelayDays   *int       `json:"reminder_delay_days,omitempty"`
	MaxReminderAttempts *int       `json:"max_reminder_attempts,omitempty"`
	DelayBetweenActions *int       `json:"delay_between_actions,omitempty"`
}

type StageUpdateScriptRequest struct {
	StageID string `json:"-" uri:"stage_id"`

	ServiceContext string `json:"service_context"`
	DialogContext  string `json:"dialog_context"`
	SaleScript     string `json:"sale_script"`
}

// StageRegenerateScriptRequest - запрос для регенерации скрипта стадии
type StageRegenerateScriptRequest struct {
	ClientBefore         string `json:"client_before"`
	ClientAfter          string `json:"client_after"`
	ClientCurrent        string `json:"client_current"`
	CommunicationChannel string `json:"communication_channel"`
}

type StageDeleteRequest struct {
	StageID string `json:"-" uri:"stage_id"`
}

type StageConnectRequest struct {
	StageID     string    `json:"-" uri:"stage_id"`
	NextStageID uuid.UUID `json:"next_stage_id"`
}

type StageDisconnectRequest struct {
	StageID string `json:"-" uri:"stage_id"`
}

type StageResponse struct {
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	ID        uuid.UUID `json:"id"`

	Name              string     `json:"name"`
	FunnelID          uuid.UUID  `json:"funnel_id"`
	NextStageID       *uuid.UUID `json:"next_stage_id"`
	BaseIntegrationID *uuid.UUID `json:"base_integration_id"`

	WorkHoursStart      time.Time `json:"work_hours_start"`
	WorkHoursEnd        time.Time `json:"work_hours_end"`
	ReminderDelayDays   int       `json:"reminder_delay_days"`
	MaxReminderAttempts int       `json:"max_reminder_attempts"`
	DelayBetweenActions int       `json:"delay_between_actions"`
}

type StageScriptResponse struct {
	ServiceContext string `json:"service_context"`
	DialogContext  string `json:"dialog_context"`
	SaleScript     string `json:"sale_script"`
}

type GetFunnelsResponseStage struct {
	ID              uuid.UUID  `json:"id"`
	NextStageID     *uuid.UUID `json:"next_stage_id,omitempty"`
	Name            string     `json:"name"`
	IntegrationID   *uuid.UUID `json:"integration_id"`
	IntegrationName *string    `json:"integration_name"`
	IntegrationType *string    `json:"integration_type"`
}
