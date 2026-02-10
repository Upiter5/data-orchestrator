package models

import (
	"time"

	"github.com/gofrs/uuid"
)

type TaskDescriptionGetByIDRequest struct {
	TaskID string `json:"-" uri:"task_id"`
}

type TaskDescriptionAddMessagesRequest struct {
	TaskID   string                                `json:"-" uri:"task_id"`
	Messages []TaskDescriptionCreateMessageRequest `json:"messages"`
}

type TaskDescriptionCreateMessageRequest struct {
	Content         string `json:"content"`
	DescriptionRole string `json:"description_role"`
}

type TaskDescriptionResponse struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`

	TaskID          uuid.UUID `json:"task_id"`
	Content         string    `json:"content"`
	DescriptionRole string    `json:"description_role"`
}
