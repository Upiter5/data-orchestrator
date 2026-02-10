package chat

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// BaseIntegrationUpdateRequest представляет тело запроса для обновления базовой интеграции
type BaseIntegrationUpdateRequest struct {
	SessionID         string `json:"session_id"`
	SessionData       string `json:"session_data"`
	IntegrationStatus string `json:"integration_status"`
}

// UploadSessionRequest представляет структуру ВХОДЯЩЕГО JSON-запроса
type UploadSessionRequest struct {
	ID          string `json:"id"`
	SessionData string `json:"session_data"`
	Status      string `json:"status"`
	Type        string `json:"type"`
}

// GetSessionRequest представляет структуру запроса для получения сессий
type GetSessionRequest struct {
	Type        string `json:"type"`
	RequestType string `json:"request_type"`
	SessionID   string `json:"session_id"`
}

// SessionData представляет структуру данных о сессии, полученную от integrations-operator
type SessionData struct {
	SessionID         string `json:"session_id"`
	SessionData       string `json:"session_data"`
	IntegrationStatus string `json:"integration_status"`
}

// GetSessionResponse представляет структуру ответа для получения сессий
type GetSessionResponse struct {
	Sessions []SessionData `json:"sessions"`
}

// UploadSessionHandler обрабатывает запросы на обновление данных сессии
func UploadSessionHandler(c *gin.Context) {
	// 1. Декодируем входящий запрос с помощью Gin
	var req UploadSessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("Ошибка декодирования JSON: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	// 2. Формируем ID интеграции в формате "<type>-<id>"
	integrationID := fmt.Sprintf("%s-%s", req.Type, req.ID)

	// 3. Обновляем сессию через произвольную ручку
	if err := updateBaseIntegrationSession(integrationID, req.SessionData, req.Status); err != nil {
		log.Printf("Не удалось обновить сессию: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update session"})
		return
	}

	// 4. Отправляем успешный ответ
	c.JSON(http.StatusOK, gin.H{"message": "Session updated successfully"})
}

// updateBaseIntegrationSession делает PUT-запрос для обновления данных сессии
func updateBaseIntegrationSession(integrationID, sessionData, status string) error {
	log.Printf("Обновление сессии для интеграции ID: %s", integrationID)

	url := "http://integrations-operator.integrations-operator.svc.cluster.local/integrations-operator/base/telegram-userbot"

	parts := strings.SplitN(integrationID, "-", 2)
	if len(parts) != 2 {
		return fmt.Errorf("некорректный формат integrationID: %s", integrationID)
	}
	sessionID := parts[1]

	reqBody := BaseIntegrationUpdateRequest{
		SessionID:         sessionID,
		SessionData:       sessionData,
		IntegrationStatus: status,
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("ошибка кодирования JSON для обновления сессии: %w", err)
	}

	req, err := http.NewRequest(http.MethodPut, url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return fmt.Errorf("ошибка создания HTTP-запроса: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("ошибка отправки запроса к сервису интеграций: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("сервис интеграций вернул ошибку, статус: %d, тело: %s", resp.StatusCode, string(respBody))
	}

	log.Printf("Сессия для интеграции %s успешно обновлена", integrationID)
	return nil
}

// GetSessionHandler обрабатывает запросы на получение активных сессий
func GetSessionHandler(c *gin.Context) {
	// 1. Декодируем входящий запрос с помощью Gin
	var req GetSessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("Ошибка декодирования JSON: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	var sessions []SessionData
	var err error

	// 2. Обрабатываем запрос в зависимости от request_type
	switch req.RequestType {
	case "ALL":
		sessions, err = getAllActiveSessions(req.Type)
	case "SINGLE":
		sessions, err = getSingleSession(req.Type, req.SessionID)
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request_type. Must be 'ALL' or 'SINGLE'"})
		return
	}

	if err != nil {
		log.Printf("Не удалось получить сессии: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get sessions: " + err.Error()})
		return
	}

	// 3. Отправляем ответ
	response := GetSessionResponse{Sessions: sessions}
	c.JSON(http.StatusOK, response)
}

// getAllActiveSessions делает GET-запрос к произвольной ручке для получения всех активных сессий с query параметром
func getAllActiveSessions(integrationType string) ([]SessionData, error) {
	log.Printf("Получение всех активных сессий для типа: %s", integrationType)

	url := "http://integrations-operator.integrations-operator.svc.cluster.local/integrations-operator/base/telegram-userbot?integration_status=ACTIVE"

	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("ошибка отправки запроса к сервису интеграций: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("сервис интеграций вернул ошибку, статус: %d, тело: %s", resp.StatusCode, string(respBody))
	}

	var sessions []SessionData
	if err := json.NewDecoder(resp.Body).Decode(&sessions); err != nil {
		return nil, fmt.Errorf("ошибка декодирования ответа: %w", err)
	}
	return sessions, nil
}

// getSingleSession делает GET-запрос к произвольной ручке для получения одной сессии
func getSingleSession(integrationType, sessionID string) ([]SessionData, error) {
	log.Printf("Получение одной сессии для типа %s и ID: %s", integrationType, sessionID)

	url := fmt.Sprintf("http://integrations-operator.integrations-operator.svc.cluster.local/integrations-operator/base/telegram-userbot?session_id=%s", sessionID)

	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("ошибка отправки запроса к сервису интеграций: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("сервис интеграций вернул ошибку, статус: %d, тело: %s", resp.StatusCode, string(respBody))
	}

	var sessions []SessionData
	if err := json.NewDecoder(resp.Body).Decode(&sessions); err != nil {
		return nil, fmt.Errorf("ошибка декодирования ответа: %w", err)
	}
	// Как сказал Андрей (@Spynder), если передается session_id, в ответном массиве будет 0/1 элемент
	// Возвращаем массив тогда
	return sessions, nil
}
