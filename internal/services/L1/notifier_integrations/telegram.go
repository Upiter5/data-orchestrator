package services

import (
	"data-orchestrator/internal/api/models"
	l1_models "data-orchestrator/internal/api/models/L1"
	integrationsModels "data-orchestrator/internal/api/models/L2/integrations-operator"
	schedulerModels "data-orchestrator/internal/api/models/L2/scheduler-operator"
	orchestratorModels "data-orchestrator/internal/api/models/orchestrator"
	"data-orchestrator/internal/config"
	"data-orchestrator/internal/logger"
	"data-orchestrator/internal/services"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/go-resty/resty/v2"
	"github.com/gofrs/uuid"
	"github.com/gorilla/websocket"
)

type TelegramNotifierService struct {
	*NotifierIntegrationsService
	*services.Service
}

func NewTelegramNotifierService(cfg *config.Config) *TelegramNotifierService {
	return &TelegramNotifierService{
		NotifierIntegrationsService: NewNotifierIntegrationsService(cfg),

		Service: services.NewService(cfg.BaseURL.L1.TelegramNotifier),
	}
}

func (s *TelegramNotifierService) ReportTask(
	integration *integrationsModels.NotifierIntegrationResponse,
	task *schedulerModels.TaskResponse,
	conclusion *orchestratorModels.TaskFinishConclusion,
) error {
	logger.Logger.Info("TelegramNotifierService ReportTask")

	if !conclusion.IsLead {
		logger.Logger.Info("task is not a lead, skipping")
		return nil
	}

	id := integration.ID.String()
	telegrams, _, err := s.IntegrationsOperatorService.GetNotifierIntegrationsTelegram(integrationsModels.NotifierIntegrationGetRequest{
		NotifierIntegrationID: &id,
	})
	telegram := GetOneOrNil(telegrams)
	if telegram == nil {
		logger.Logger.Error("telegram not found")
		return errors.New("telegram not found")
	}

	contact, err := s.FindContactByClientID(task.ClientID.String(), "WHATSAPP")
	if err != nil {
		logger.Logger.Error("contact not found", "error", err)
		return err
	}

	_, _, err = s.Notify(l1_models.TelegramLeadNotifyRequest{
		ChatID:  telegram.ChatID,
		Message: "Новый лид: " + contact.Contact,
	})

	if err != nil {
		logger.Logger.Error("couldn't send message", "error", err)
		return err
	}

	return nil
}

// =============================================================================
// User interface
// =============================================================================

func (s *TelegramNotifierService) CreateIntegration(
	userID uuid.UUID, name string,
) (<-chan l1_models.TelegramLeadLoginWsResponse, func(string), *models.Error, *websocket.Conn) {
	ch, e, ws := s.CreateIntegrationWs()
	if e != nil {
		return nil, nil, e, nil
	}

	var chatID *int64

	res := make(chan l1_models.TelegramLeadLoginWsResponse)

	send := func(event string) {
		if err := ws.WriteJSON(l1_models.TelegramLeadLoginWsResponse{
			Event: event,
		}); err != nil {
			logger.Logger.Error("write json failed", "error", err)
			return
		}

		switch event {
		case "ACCEPT":
			if chatID == nil {
				logger.Logger.Error("chat ID not recorded")
				return
			}

			_, _, err := s.IntegrationsOperatorService.CreateNotifierIntegrationTelegram(integrationsModels.NotifierIntegrationTelegramCreateRequest{
				UserID: userID,
				Name:   name,

				ChatID: *chatID,
			})
			if err != nil {
				logger.Logger.Error("integration not created", "error", err)
			}
		case "REJECT":
			chatID = nil
		}
	}

	go func() {
		defer close(res)
		defer ws.Close()
		for resp := range ch {
			switch resp.Event {
			case "ACCEPT":

				res <- resp
				return // stop reading once we have a final status
			case "REJECT":
				chatID = nil
			case "RECEIVED_MESSAGE":
				chatID = resp.ChatID
			}
			res <- resp
		}
	}()

	return res, send, e, ws
}

// =============================================================================
// WebSocket
// =============================================================================

func (s *TelegramNotifierService) CreateIntegrationWs() (
	<-chan l1_models.TelegramLeadLoginWsResponse, *models.Error, *websocket.Conn,
) {
	// Create channel for responses
	respChan := make(chan l1_models.TelegramLeadLoginWsResponse)

	// Build WebSocket URL
	url := strings.Replace(s.BaseURL, "http", "ws", 1)
	c, _, err := websocket.DefaultDialer.Dial(url+"/generate", nil)
	if err != nil {
		logger.Logger.Error("dial error:", "error", err)
		close(respChan)
		return nil, &models.Error{Code: "ERR_CONNECTION", Message: err.Error()}, nil
	}

	// Read messages in a goroutine
	go func() {
		defer close(respChan)
		defer c.Close()

		for {
			_, msg, err := c.ReadMessage()
			if err != nil {
				logger.Logger.Error("read error:", "error", err)
				return
			}

			var parsed l1_models.TelegramLeadLoginWsResponse
			if err := json.Unmarshal(msg, &parsed); err != nil {
				logger.Logger.Error("json parse error:", "error", err)
				continue // skip malformed messages
			}

			// Push parsed response into channel
			respChan <- parsed
		}
	}()

	return respChan, nil, c
}

func (s *TelegramNotifierService) Notify(data l1_models.TelegramLeadNotifyRequest) (
	*l1_models.TelegramLeadNotifyRequest, *resty.Response, error,
) {
	return services.RestCall[
		l1_models.TelegramLeadNotifyRequest, l1_models.TelegramLeadNotifyRequest,
	](s.Client, http.MethodPost, "/notify", data)
}
