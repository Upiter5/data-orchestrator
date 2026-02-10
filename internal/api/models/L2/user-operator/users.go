package models

import (
	"time"

	"github.com/gofrs/uuid"
)

type GetUserByIDRequest struct {
	UserID string `uri:"user_id" binding:"required,uuid"`
}
type EditUserByIDRequest struct {
	UserID      string  `json:"-" uri:"user_id" binding:"required,uuid"`
	LegalName   *string `json:"legal_name,omitempty"`
	CountryCode *string `json:"country_code,omitempty"`
}

type CreateUserRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type UserResponse struct {
	CreatedAt              time.Time  `json:"created_at"`
	UpdatedAt              time.Time  `json:"updated_at"`
	ID                     uuid.UUID  `json:"id"`
	ActivePlanID           *uuid.UUID `json:"active_plan_id,omitempty"`
	Email                  string     `json:"email"`
	PhoneNumber            string     `json:"phone_number"`
	IsAdmin                bool       `json:"is_admin"`
	IsEmailConfirmed       bool       `json:"is_email_confirmed"`
	IsPhoneNumberConfirmed bool       `json:"is_phone_number_confirmed"`
	LegalName              string     `json:"legal_name"`
	CountryCode            *string    `json:"country_code"`
}
