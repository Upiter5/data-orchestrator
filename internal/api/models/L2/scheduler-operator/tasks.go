package models

import (
	"data-orchestrator/internal/api/models"
	"time"

	"github.com/gofrs/uuid"
)

type TasksGetRequest struct {
	StageID  *string `form:"stage_id"`
	ClientID *string `form:"client_id"`

	Page    *int    `form:"page"`
	PerPage *int    `form:"per_page"`
	OrderBy *string `form:"order_by"`
	Desc    *bool   `form:"desc"`
}

type TaskCreateRequest struct {
	StageID  uuid.UUID `json:"stage_id"`
	NotifyAt time.Time `json:"notify_at"`
	ClientID uuid.UUID `json:"client_id"`

	NotificationPurpose string  `json:"notification_purpose"`
	AttachmentLink      *string `json:"attachment_link"`
	TaskStatus          *string `json:"task_status"`
}

type TaskDeleteRequest struct {
	TaskID string `json:"-" uri:"task_id"`
}

type TaskGetByIDRequest struct {
	TaskID string `json:"-" uri:"task_id"`
}

type TaskQueueGetRequest struct {
	InactiveFor *int `form:"inactive_for"`
}

type TaskEditRequest struct {
	TaskID   string     `json:"-" uri:"task_id"`
	NotifyAt *time.Time `json:"notify_at,omitempty"`

	NotificationPurpose *string `json:"notification_purpose,omitempty"`
	AttachmentLink      *string `json:"attachment_link,omitempty"`
}

type TaskAcceptRequest struct {
	TaskID string `json:"-" uri:"task_id"`
}

type TaskCompleteRequest struct {
	TaskID string `json:"-" uri:"task_id"`

	Result        *string  `json:"result"`
	IsLead        *bool    `json:"is_lead"`
	Duration      *float64 `json:"duration"`
	RecordingLink *string  `json:"recording_link"`
}

type TaskFailRequest struct {
	TaskID string `json:"-" uri:"task_id"`

	Reason *string `json:"reason"`
	Status *string `json:"status"`
}

type TaskRescheduleRequest struct {
	TaskID   string     `json:"-" uri:"task_id"`
	NotifyAt *time.Time `json:"notify_at,omitempty"`
}

type TaskResponse struct {
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	ID        uuid.UUID `json:"id"`

	StageID    uuid.UUID `json:"stage_id"`
	NotifyAt   time.Time `json:"notify_at"`
	ClientID   uuid.UUID `json:"client_id"`
	TaskStatus string    `json:"task_status"`

	NotificationPurpose string  `json:"notification_purpose"`
	AttachmentLink      *string `json:"attachment_link,omitempty"`

	Result        *string  `json:"result,omitempty"`
	IsLead        *bool    `json:"is_lead,omitempty"`
	Duration      *float64 `json:"duration,omitempty"`
	RecordingLink *string  `json:"recording_link,omitempty"`
}

type PaginatedTaskResponse struct {
	Tasks    []TaskResponse            `json:"tasks"`
	Metadata models.PaginationMetadata `json:"metadata"`
}
