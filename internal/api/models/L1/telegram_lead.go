package models

type TelegramLeadLoginWsRequest struct {
	Event string `json:"event"`
}

type TelegramLeadLoginWsResponse struct {
	Event  string  `json:"event"`
	Name   *string `json:"name,omitempty"`
	ChatID *int64  `json:"chat_id,omitempty"`
	Code   *string `json:"code,omitempty"`
}

type TelegramLeadNotifyRequest struct {
	ChatID  int64  `json:"chat_id"`
	Message string `json:"message"`
}
