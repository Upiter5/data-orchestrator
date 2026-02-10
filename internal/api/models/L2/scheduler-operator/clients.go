package models

import (
	"data-orchestrator/internal/api/models"
	"time"

	"github.com/gofrs/uuid"
)

type ClientModel struct {
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
	ID        uuid.UUID `db:"id"`

	UserID      uuid.UUID `db:"user_id"`
	Name        string    `db:"name"`
	SystemNotes *string   `db:"system_notes"`
}

type ClientGetByUserIDRequest struct {
	UserID string `form:"user_id"`

	Page    int    `form:"page"`
	PerPage int    `form:"per_page"`
	OrderBy string `form:"order_by"`
	Desc    bool   `form:"desc"`
}

type ClientsCreateRequest struct {
	UserID  uuid.UUID             `json:"user_id"`
	Clients []ClientCreateRequest `json:"clients"`
}

type ClientCreateRequest struct {
	Name     string                        `json:"name"`
	Contacts *[]ClientContactCreateRequest `json:"contacts,omitempty"`
}

type ClientContactCreateRequest struct {
	Contact     string `json:"contact"`
	ContactType string `json:"contact_type" enums:"EMAIL,TELEPHONE,TELEGRAM,WHATSAPP"`
}

type ClientGetByIDRequest struct {
	ClientID string `json:"-" uri:"client_id"`
}

type ClientDeleteRequest struct {
	ClientID string `json:"-" uri:"client_id"`
}

type ClientEditRequest struct {
	ClientID    string  `uri:"client_id"`
	Name        *string `json:"name,omitempty"`
	SystemNotes *string `json:"system_notes,omitempty"`
}

type ClientResponse struct {
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	ID        uuid.UUID `json:"id"`

	UserID      uuid.UUID `json:"user_id"`
	Name        string    `json:"name"`
	SystemNotes *string   `json:"system_notes,omitempty"`
}

type PaginatedClientResponse struct {
	Clients  []ClientResponse          `json:"clients"`
	Metadata models.PaginationMetadata `json:"metadata"`
}
