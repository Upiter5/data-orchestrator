package models

import (
	"time"

	"github.com/gofrs/uuid"
	decimal "github.com/shopspring/decimal"
)

type ApplyPlanToUserRequest struct {
	UserID    string         `json:"-" uri:"user_id"`
	PlanID    uuid.UUID      `json:"plan_id"`
	Resources map[string]int `json:"resources"`
}

type ResourceSpendRequest struct {
	Resources map[string]int `json:"resources"`
}

type GetUserActivePlanRequest struct {
	UserID string `json:"-" uri:"user_id"`
}

type GetPlanByIDRequest struct {
	PlanID string `json:"-" uri:"plan_id"`
}

type ConsumePlanRequest struct {
	UserID            string         `json:"-" uri:"user_id"`
	Resources         map[string]int `json:"resources"`
	BaseIntegrationID uuid.UUID      `json:"base_integration_id"`
	Dry               bool           `json:"dry"`
}

type PlanResponse struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Name      string                     `json:"name"`
	Tokens    int                        `json:"tokens"`
	Overspend map[string]decimal.Decimal `json:"overspend"`

	DurationDays int                        `json:"duration_days"`
	IsActive     bool                       `json:"is_active"`
	MinResources map[string]decimal.Decimal `json:"min_resources"`
	Prices       map[string]decimal.Decimal `json:"prices"`
}

type ActivePlanResponse struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	UserID    uuid.UUID `json:"user_id"`
	PlanID    uuid.UUID `json:"plan_id"`
	ExpiresAt time.Time `json:"expires_at"`

	OverspendLeft decimal.Decimal `json:"overspend_left"`
	Currency      string          `json:"currency"`

	Resources map[string]ActivePlanResourceResponse `json:"resources"`
}

type ActivePlanResourceResponse struct {
	Current decimal.Decimal `json:"current"`
	Total   decimal.Decimal `json:"total"`
}
