package integrations

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
)

// URL сервиса Telegram, на который будет отправлен запрос
const telegramServiceURL = "telegram-master.telegram-master.svc.cluster.local/chat/qr"

// CreateTelegramIntegration отправляет запрос к сервису для создания интеграции
func CreateTelegramIntegration(userID string) (string, string, error) {
	log.Printf("Отправка запроса на создание интеграции для пользователя %s в Telegram", userID)

	reqBody := QRRequest{UserID: userID}
	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return "", "", fmt.Errorf("ошибка кодирования тела запроса: %w", err)
	}

	resp, err := http.Post(telegramServiceURL, "application/json", bytes.NewBuffer(jsonBody))
	if err != nil {
		return "", "", fmt.Errorf("ошибка при отправке запроса в Telegram-сервис: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return "", "", fmt.Errorf("Telegram-master вернул ошибку, статус: %d, тело: %s", resp.StatusCode, string(respBody))
	}

	var respData QRResponse
	if err := json.NewDecoder(resp.Body).Decode(&respData); err != nil {
		return "", "", fmt.Errorf("ошибка декодирования ответа от Telegram-сервиса: %w", err)
	}

	if respData.QRLink == "" {
		log.Printf("Получена пустая ссылка на QR-код для пользователя %s", userID)
		return "", "", fmt.Errorf("в ответе от Telegram-сервиса отсутствует ссылка на QR-код")
	}

	if respData.SessionID == "" {
		log.Printf("Получена пустая сессия %s пользователя %s", respData.SessionID, userID)
		return "", "", fmt.Errorf("в ответе от Telegram-master отсутствует session_id")
	}

	log.Println("QR-код и session_id успешно получены.")
	return respData.QRLink, respData.SessionID, nil
}
