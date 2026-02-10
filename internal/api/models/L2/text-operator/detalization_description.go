package models

import (
	"time"

	"github.com/gofrs/uuid"
)

type DetalizationDescriptionModel struct {
	ID        uuid.UUID `db:"id"`
	CreatedAt time.Time `db:"created_at"`

	DetalizationID  uuid.UUID `db:"detalization_id"`
	Context         string    `db:"context"`
	DescriptionRole string    `db:"description_role"`

	IsFarewell   bool `db:"is_farewell"`
	IsSuccessful bool `db:"is_successful"`
}

type DetalizationDescriptionCreateRequest struct {
	ClientID uuid.UUID `json:"client_id"`
	StageID  uuid.UUID `json:"stage_id"`

	Context         string `json:"context"`
	DescriptionRole string `json:"description_role"`

	IsFarewell   bool `json:"is_farewell"`
	IsSuccessful bool `json:"is_successful"`
}

type DetalizationDescriptionResponse struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`

	DetalizationID  uuid.UUID `json:"detalization_id"`
	Context         string    `json:"context"`
	DescriptionRole string    `json:"description_role"`

	IsFarewell   bool `json:"is_farewell"`
	IsSuccessful bool `json:"is_successful"`
}
