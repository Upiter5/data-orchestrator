package models

type TextInput struct {
	SenderID   string `json:"sender_id"`
	ReceiverID string `json:"receiver_id"`
	Message    string `json:"message"`
	ChatType   string `json:"chat_type"`
}

type MessageWhatsappReceived struct {
	JID     string `json:"jid"`
	From    string `json:"from"`
	Message string `json:"message"`
}

type MessageWhatsappSendRequest struct {
	JID     string `json:"jid"`
	To      string `json:"to"`
	Message string `json:"message"`
}

type TextOutput struct {
	ReceiverID string `json:"receiver_id"`
	SenderID   string `json:"sender_id"`
	Message    string `json:"message"`
}
