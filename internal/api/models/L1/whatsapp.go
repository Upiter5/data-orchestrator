package models

import "github.com/gofrs/uuid"

type WhatsappNewIntegrationRequest struct {
	UserID      uuid.UUID `json:"user_id"`
	Name        string    `json:"name"`
	PhoneNumber string    `json:"phone_number"`
}

type WhatsappStartIntegrationRequest struct {
	JID string `json:"jid"`
}

type WhatsappStopIntegrationRequest struct {
	JID string `json:"jid"`
}

type WhatsappLoginIntegrationRequest struct {
}

type WhatsappRemoveIntegrationRequest struct {
	PhoneNumber string `json:"-" uri:"phone_number"`
}

type WhatsappIntegrationCountResponse struct {
	IntegrationCount float64 `json:"integration_count"`
}

type WhatsappLoginIntegrationWsResponse struct {
	Event string `json:"event"`
	Error string `json:"error,omitempty"`
	Code  string `json:"code,omitempty"`
	JID   string `json:"jid,omitempty"`
}
