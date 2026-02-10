package chat

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// URL базовых сервисов
const (
	contactsServiceURL  = "scheduler-operator.scheduler-operator.svc.cluster.local:8080/contacts"
	clientsServiceURL   = "scheduler-operator.scheduler-operator.svc.cluster.local:8080/clients"
	stagesServiceURL    = "funnel-operator.funnel-operator.svc.cluster.local:8080/stages"
	textOperatorService = "http://text-operator.text-operator.svc.cluster.local:8080"
)

// ReceiveMessageRequest представляет структуру входящего сообщения
type ReceiveMessageRequest struct {
	SenderID   string `json:"sender_id"`
	ReceiverID string `json:"receiver_id"`
	Message    string `json:"message"`
	ChatType   string `json:"chat_type"`
}

// ReceiveMessageResponse представляет структуру исходящего ответа
type ReceiveMessageResponse struct {
	Message string `json:"message"`
}

// ContactResponse представляет структуру ответа от сервиса контактов
type ContactResponse struct {
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	ID        string    `json:"id"`

	ClientID    string `json:"client_id"`
	Contact     string `json:"contact"`
	ContactType string `json:"contact_type"`
}

// ClientResponse представляет структуру ответа от сервиса клиентов
type ClientResponse struct {
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	ID        string    `json:"id"`

	StageID  string    `json:"stage_id"`
	ClientID string    `json:"client_id"`
	NotifyAt time.Time `json:"notify_at"`
}

// StageResponse представляет структуру ответа от сервиса стадий
type StageResponse struct {
	ID                  string    `json:"id"`
	Name                string    `json:"name"`
	FunnelID            string    `json:"funnel_id"`
	NextStageID         string    `json:"next_stage_id"`
	BaseIntegrationID   string    `json:"base_integration_id"`
	TextScript          string    `json:"text_script"`
	VoiceScript         string    `json:"voice_script"`
	WorkHoursStart      time.Time `json:"work_hours_start"`
	WorkHoursEnd        time.Time `json:"work_hours_end"`
	ReminderDelayDays   int       `json:"reminder_delay_days"`
	MaxReminderAttempts int       `json:"max_reminder_attempts"`
	DelayBetweenActions int       `json:"delay_between_actions"`
	BotName             string    `json:"bot_name"`
	BotGender           string    `json:"bot_gender"`
	DialogAim           string    `json:"dialog_aim"`
	SuccessCondition    string    `json:"success_condition"`
	WorkExpectations    string    `json:"work_expectations"`
	KnowledgeBase       string    `json:"knowledge_base"`
	FileLink            string    `json:"file_link"`
	Email               string    `json:"email"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

// TextOperatorHistoryRequest представляет структуру запроса для получения истории
type TextOperatorHistoryRequest struct {
	ContactID     string `json:"contact_id"`
	IntegrationID string `json:"integration_id"`
}

// TextOperatorHistoryMessage представляет структуру сообщения в истории
type TextOperatorHistoryMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// TextOperatorHistoryResponse представляет структуру ответа от text-operator
type TextOperatorHistoryResponse struct {
	Messages []TextOperatorHistoryMessage `json:"messages"`
}

// TextOperatorMessageRequest представляет структуру запроса для добавления сообщения
type TextOperatorMessageRequest struct {
	Message       string `json:"message"`
	ContactID     string `json:"contact_id"`
	IntegrationID string `json:"integration_id"`
	Sender        string `json:"sender"`
}

// TextCoreRequest представляет структуру запроса к текстовому ядру
type TextCoreRequest struct {
	Messages   []TextOperatorHistoryMessage `json:"messages"`
	TextScript string                       `json:"text_script"`
	Model      string                       `json:"model"`
}

// TextCoreResponse представляет структуру ответа от текстового ядра
type TextCoreResponse struct {
	Message      string `json:"message"`
	IsFarewell   bool   `json:"is_farewell"`
	IsSuccessful bool   `json:"is_successful"`
}

// ReceiveMessageHandler обрабатывает входящие сообщения, собирает контекст и генерирует ответ
func ReceiveMessageHandler(c *gin.Context) {
	// 1. Декодируем входящее сообщение
	var req ReceiveMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	// 2. Получаем контакт по sender_id
	contact, err := getContact(req.SenderID)
	if err != nil {
		log.Printf("Не удалось получить контакт для ID %s: %v", req.SenderID, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 3. Получаем клиента по client_id
	client, err := getClient(contact.ClientID)
	if err != nil {
		log.Printf("Не удалось получить клиента для ID %s: %v", contact.ClientID, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 4. Получаем стадию по stage_id
	stage, err := getStage(client.StageID)
	if err != nil {
		log.Printf("Не удалось получить стадию для ID %s: %v", client.StageID, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 5. Получаем историю сообщений, используя base_integration_id из стадии
	history, err := getMessageHistory(req.SenderID, stage.BaseIntegrationID)
	if err != nil {
		log.Printf("Не удалось получить историю сообщений: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 6. Добавляем сообщение пользователя в диалог (в историю)
	if err := addMessageToHistory(req.Message, req.SenderID, stage.BaseIntegrationID, "user"); err != nil {
		log.Printf("Не удалось добавить сообщение пользователя в историю: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 7. Отправляем данные в текстовое ядро
	coreResponse, err := getResponseFromTextCore(history.Messages, req.Message, stage.TextScript)
	if err != nil {
		log.Printf("Не удалось получить ответ от текстового ядра: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 8. Добавляем ответ ассистента в диалог
	if err := addMessageToHistory(coreResponse.Message, req.SenderID, stage.BaseIntegrationID, "assistant"); err != nil {
		log.Printf("Не удалось добавить сообщение ассистента в историю: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 9. Отправляем ответ клиенту
	response := ReceiveMessageResponse{Message: coreResponse.Message}
	c.JSON(http.StatusOK, response)
}

// getContact делает GET-запрос к сервису контактов
func getContact(contactID string) (*ContactResponse, error) {
	url := fmt.Sprintf("%s/%s", contactsServiceURL, contactID)
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("ошибка при запросе к сервису контактов: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("сервис контактов вернул ошибку, статус %d, тело: %s", resp.StatusCode, string(respBody))
	}

	var contact ContactResponse
	if err := json.NewDecoder(resp.Body).Decode(&contact); err != nil {
		return nil, fmt.Errorf("ошибка декодирования ответа от сервиса контактов: %w", err)
	}
	return &contact, nil
}

// getClient делает GET-запрос к сервису клиентов
func getClient(clientID string) (*ClientResponse, error) {
	url := fmt.Sprintf("%s/%s", clientsServiceURL, clientID)
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("ошибка при запросе к сервису клиентов: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("сервис клиентов вернул ошибку, статус %d, тело: %s", resp.StatusCode, string(respBody))
	}

	var client ClientResponse
	if err := json.NewDecoder(resp.Body).Decode(&client); err != nil {
		return nil, fmt.Errorf("ошибка декодирования ответа от сервиса клиентов: %w", err)
	}
	return &client, nil
}

// getStage делает GET-запрос к сервису стадий
func getStage(stageID string) (*StageResponse, error) {
	url := fmt.Sprintf("%s/%s", stagesServiceURL, stageID)
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("ошибка при запросе к сервису стадий: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("сервис стадий вернул ошибку, статус %d, тело: %s", resp.StatusCode, string(respBody))
	}

	var stage StageResponse
	if err := json.NewDecoder(resp.Body).Decode(&stage); err != nil {
		return nil, fmt.Errorf("ошибка декодирования ответа от сервиса стадий: %w", err)
	}
	return &stage, nil
}

// getMessageHistory делает POST-запрос к text-operator для получения истории
func getMessageHistory(contactID, integrationID string) (*TextOperatorHistoryResponse, error) {
	url := fmt.Sprintf("%s/chat/history", textOperatorService)

	reqBody := TextOperatorHistoryRequest{
		ContactID:     contactID,
		IntegrationID: integrationID,
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("ошибка кодирования JSON для истории сообщений: %w", err)
	}

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("ошибка отправки запроса к text-operator для истории: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("text-operator вернул ошибку, статус %d, тело: %s", resp.StatusCode, string(respBody))
	}

	var historyResp TextOperatorHistoryResponse
	if err := json.NewDecoder(resp.Body).Decode(&historyResp); err != nil {
		return nil, fmt.Errorf("ошибка декодирования ответа от text-operator для истории: %w", err)
	}
	return &historyResp, nil
}

// addMessageToHistory делает POST-запрос к text-operator для добавления сообщения
func addMessageToHistory(message, contactID, integrationID, sender string) error {
	url := fmt.Sprintf("%s/chat/message", textOperatorService)

	reqBody := TextOperatorMessageRequest{
		Message:       message,
		ContactID:     contactID,
		IntegrationID: integrationID,
		Sender:        sender,
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("ошибка кодирования JSON для добавления сообщения: %w", err)
	}

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonBody))
	if err != nil {
		return fmt.Errorf("ошибка отправки запроса к text-operator для добавления сообщения: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("text-operator вернул ошибку, статус %d, тело: %s", resp.StatusCode, string(respBody))
	}

	return nil
}

// getResponseFromTextCore делает POST-запрос к текстовому ядру для генерации ответа
func getResponseFromTextCore(history []TextOperatorHistoryMessage, userMessage, textScript string) (*TextCoreResponse, error) {
	url := "http://text-operator.text-operator.svc.cluster.local/api/text"

	messages := []TextOperatorHistoryMessage{
		{
			Role:    "system",
			Content: textScript,
		},
	}
	messages = append(messages, history...)
	messages = append(messages, TextOperatorHistoryMessage{Role: "user", Content: userMessage})

	reqBody := TextCoreRequest{
		Messages:   messages,
		TextScript: textScript,
		Model:      "gpt-3.5-turbo",
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("ошибка кодирования JSON для текстового ядра: %w", err)
	}

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("ошибка отправки запроса к текстовому ядру: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("текстовое ядро вернуло ошибку, статус %d, тело: %s", resp.StatusCode, string(respBody))
	}

	var coreResp TextCoreResponse
	if err := json.NewDecoder(resp.Body).Decode(&coreResp); err != nil {
		return nil, fmt.Errorf("ошибка декодирования ответа от текстового ядра: %w", err)
	}
	return &coreResp, nil
}
