package integrations

// QRRequest представляет тело запроса к сервису Telegram
type QRRequest struct {
	UserID string `json:"user_id"`
}

// QRResponse представляет тело ответа от сервиса Telegram
type QRResponse struct {
	QRLink    string `json:"qr_link"`
	SessionID string `json:"session_id"`
}
