package models

type TelegramLoginWsResponse struct {
	Event   string  `json:"event"`             // "QR" | "SUCCESS" | "ERROR"
	URL     *string `json:"url,omitempty"`     // для QR
	Message *string `json:"message,omitempty"` // для ошибок/статусов
}
type TelegramLoginIntegrationWsResponse struct {
	Event   string  `json:"event"` // "QR" | "SUCCESS" | "ERROR"
	URL     *string `json:"url,omitempty"`
	Message *string `json:"message,omitempty"`

	SessionID   string  `json:"session_id"`
	SessionData *string `json:"session_data"`
}
