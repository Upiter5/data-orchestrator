package models

import (
	"data-orchestrator/internal/api/models"
	"time"

	"github.com/gofrs/uuid"
)

type FunnelCreateRequest struct {
	UserID   uuid.UUID `json:"user_id"`
	Name     string    `json:"name"`
	Company  string    `json:"company"`
	Sales    string    `json:"sales"`
	Products string    `json:"products"`
}

type FunnelDeleteRequest struct {
	FunnelID string `json:"-" uri:"funnel_id"`
}
type FunnelGetRequest struct {
	UserID  *string `form:"user_id"`
	Page    int     `form:"page"`
	PerPage int     `form:"per_page"`
	OrderBy string  `form:"order_by"`
	Desc    bool    `form:"desc"`
	Name    string  `form:"name"`
}

type FunnelGetByIDRequest struct {
	FunnelID string `json:"-" uri:"funnel_id"`
}

type FunnelFreeConnectionsRequest struct {
	FunnelID string  `json:"-" uri:"funnel_id"`
	StageID  *string `form:"stage_id"`
}

type FunnelActivateRequest struct {
	FunnelID string `json:"-" uri:"funnel_id"`
}

type FunnelDeactivateRequest struct {
	FunnelID string `json:"-" uri:"funnel_id"`
}

type FunnelEditRequest struct {
	FunnelID string  `json:"-" uri:"funnel_id"`
	Name     *string `json:"name,omitempty"`
	Company  *string `json:"company,omitempty"`
	Sales    *string `json:"sales,omitempty"`
	Products *string `json:"products,omitempty"`
}

type FunnelResponse struct {
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	ID           uuid.UUID `json:"id"`
	Name         string    `json:"name"`
	FunnelStatus string    `json:"funnel_status" enums:"ACTIVE,INACTIVE"`
	UserID       uuid.UUID `json:"user_id"`
	Company      string    `json:"company"`
	Sales        string    `json:"sales"`
	Products     string    `json:"products"`
}

type GetFunnelsResponse struct {
	CreatedAt    time.Time                 `json:"created_at"`
	UpdatedAt    time.Time                 `json:"updated_at"`
	ID           uuid.UUID                 `json:"id"`
	Name         string                    `json:"name"`
	FunnelStatus string                    `json:"funnel_status" enums:"ACTIVE,INACTIVE"`
	UserID       uuid.UUID                 `json:"user_id"`
	Company      string                    `json:"company"`
	Sales        string                    `json:"sales"`
	Products     string                    `json:"products"`
	Stages       []GetFunnelsResponseStage `json:"stages"`
}

type FunnelsListResponse struct {
	Funnels  []FunnelResponse          `json:"funnels"`
	Metadata models.PaginationMetadata `json:"metadata"`
}
