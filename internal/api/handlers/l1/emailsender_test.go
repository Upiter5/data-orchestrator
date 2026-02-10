package handlers

import (
	"bytes"
	"data-orchestrator/internal/api/handlers"
	emailsenderModels "data-orchestrator/internal/api/models/orchestrator"
	orchestratorService "data-orchestrator/internal/services/orchestrator/integrations"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// mockEmailSenderService - мок интерфейса EmailSenderServiceInterface
type mockEmailSenderService struct {
	mock.Mock
}

// ProcessSendEmail - для реализации интерфейса
func (m *mockEmailSenderService) ProcessSendEmail(req emailsenderModels.EmailSenderSendRequest) error {
	args := m.Called(req)
	return args.Error(0)
}

// ProcessCheckEmails - для реализации интерфейса
func (m *mockEmailSenderService) ProcessCheckEmails(req emailsenderModels.EmailSenderCheckRequest) (*emailsenderModels.EmailSenderCheckResponse, error) {
	args := m.Called(req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*emailsenderModels.EmailSenderCheckResponse), args.Error(1)
}

// setupTestRouter создает тестовый роутер и внедряет в него наш хендлер с мок-сервисом
func setupTestRouter(mockService orchestratorService.EmailSenderServiceInterface) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.Default()

	handler := &EmailSenderHandler{
		Handler:            handlers.NewHandler(nil),
		emailSenderService: mockService,
	}

	router.POST("/emailsender/send-email", handler.SendEmailHandler())
	router.POST("/emailsender/check-incoming", handler.CheckEmailsHandler())

	return router
}

func TestSendEmailHandler_Success(t *testing.T) {
	// 1. Настройка
	mockService := new(mockEmailSenderService)
	router := setupTestRouter(mockService)

	// Ожидаем вызов ProcessSendEmail, который должен вернуть nil (нет ошибки)
	mockService.On("ProcessSendEmail", mock.Anything).Return(nil)

	// 2. Тестовый запрос
	reqBody := emailsenderModels.EmailSenderSendRequest{
		IntegrationID: "integ-456",
		Recipients:    []string{"test@example.com"},
		Body:          "Hello World",
	}
	bodyBytes, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest(http.MethodPost, "/emailsender/send-email", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")

	// 3. Выполнение и проверка
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Ожидаем статус 200 OK и ПУСТОЕ тело ответа
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Empty(t, w.Body.String())

	mockService.AssertExpectations(t)
}

func TestSendEmailHandler_ServiceError(t *testing.T) {
	// 1. Настройка
	mockService := new(mockEmailSenderService)
	router := setupTestRouter(mockService)

	// Ожидаем вызов, который вернет ошибку
	mockService.On("ProcessSendEmail", mock.Anything).Return(errors.New("service unavailable"))

	// 2. Тестовый запрос
	reqBody := emailsenderModels.EmailSenderSendRequest{
		IntegrationID: "integ-456",
		Recipients:    []string{"test@example.com"},
		Body:          "Hello",
	}
	bodyBytes, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest(http.MethodPost, "/emailsender/send-email", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")

	// 3. Выполнение и проверка
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Contains(t, w.Body.String(), "service unavailable")

	mockService.AssertExpectations(t)
}

func TestCheckEmailsHandler_Success(t *testing.T) {
	// 1. Настройка
	mockService := new(mockEmailSenderService)
	router := setupTestRouter(mockService)

	expectedResponse := &emailsenderModels.EmailSenderCheckResponse{Status: "ok", NewMessagesCount: 5}
	mockService.On("ProcessCheckEmails", mock.Anything).Return(expectedResponse, nil)

	// 2. Тестовый запрос
	reqBody := emailsenderModels.EmailSenderCheckRequest{
		IntegrationID: "integ-012",
	}
	bodyBytes, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest(http.MethodPost, "/emailsender/check-incoming", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")

	// 3. Выполнение и проверка
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var actualResponse emailsenderModels.EmailSenderCheckResponse
	err := json.Unmarshal(w.Body.Bytes(), &actualResponse)
	assert.NoError(t, err)
	assert.Equal(t, expectedResponse.NewMessagesCount, actualResponse.NewMessagesCount)

	mockService.AssertExpectations(t)
}
