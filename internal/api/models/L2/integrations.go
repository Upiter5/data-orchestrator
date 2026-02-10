package models

type FindTelegramIntegrationRequest struct {
	Token string `json:"token"`
}

type FindTelegramIntegrationResponse struct {
	IntegrationID string `json:"integration_id"`
}
