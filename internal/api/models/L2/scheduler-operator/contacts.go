package models

import (
	"time"

	"github.com/gofrs/uuid"
)

type ContactModel struct {
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
	ID        uuid.UUID `db:"id"`

	ClientID    uuid.UUID `db:"client_id"`
	Contact     string    `db:"contact"`
	ContactType string    `db:"contact_type"`
}

type ContactGetRequest struct {
	ClientID    *string `form:"client_id"`
	ContactType *string `form:"contact_type" enums:"EMAIL,TELEPHONE,TELEGRAM,WHATSAPP"`
	Contact     *string `form:"contact"`
	UserID      *string `form:"user_id"`
}

type ContactCreateRequest struct {
	ClientID    uuid.UUID `json:"client_id" default:"00000000-0000-0000-0000-000000000000"`
	Contact     string    `json:"contact"`
	ContactType string    `json:"contact_type" enums:"EMAIL,TELEPHONE,TELEGRAM,WHATSAPP"`
}

type ContactGetByIDRequest struct {
	ContactID string `json:"-" uri:"contact_id"`
}

type ContactDeleteRequest struct {
	ContactID string `json:"-" uri:"contact_id"`
}

type ContactEditRequest struct {
	ContactID   string  `json:"-" uri:"contact_id"`
	Contact     *string `json:"contact"`
	ContactType *string `json:"contact_type" enums:"EMAIL,TELEPHONE,TELEGRAM,WHATSAPP"`
}

type ContactResponse struct {
	CreatedAt time.Time `json:"created_at" default:"1970-01-01T00:00:00Z"`
	UpdatedAt time.Time `json:"updated_at" default:"1970-01-01T00:00:00Z"`
	ID        uuid.UUID `json:"id" default:"00000000-0000-0000-0000-000000000000"`

	ClientID    uuid.UUID `json:"client_id" default:"00000000-0000-0000-0000-000000000000"`
	Contact     string    `json:"contact"`
	ContactType string    `json:"contact_type" enums:"EMAIL,TELEPHONE,TELEGRAM,WHATSAPP"`
}
