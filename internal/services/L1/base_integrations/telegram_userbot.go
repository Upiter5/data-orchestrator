package services

import (
	"bufio"
	"context"
	"data-orchestrator/internal/api/models"
	l1m "data-orchestrator/internal/api/models/L1"
	integrationsModels "data-orchestrator/internal/api/models/L2/integrations-operator"
	schedulerModels "data-orchestrator/internal/api/models/L2/scheduler-operator"
	orchestratorModels "data-orchestrator/internal/api/models/orchestrator"
	"data-orchestrator/internal/config"
	"data-orchestrator/internal/logger"
	"data-orchestrator/internal/services"
	"encoding/json"
	"errors"
	"github.com/go-resty/resty/v2"
	"github.com/gofrs/uuid"
	"io"
	"net/http"
	"strings"
	"time"
)

type TelegramUserBotService struct {
	BaseURL    string
	httpClient *http.Client
	resty      *resty.Client
	*services.Service
	*BaseIntegrationsService
}

func NewTelegramUserBotService(cfg *config.Config) *TelegramUserBotService {
	rc := resty.New().
		SetBaseURL(cfg.BaseURL.L1.TelegramBot).
		SetTimeout(30 * time.Second)

	hc := &http.Client{
		Timeout: 0,
	}

	return &TelegramUserBotService{
		BaseURL:                 cfg.BaseURL.L1.TelegramBot,
		httpClient:              hc,
		resty:                   rc,
		BaseIntegrationsService: NewBaseIntegrationsService(cfg),
		Service:                 services.NewService(cfg.BaseURL.L1.TelegramBot),
	}
}

func (s *TelegramUserBotService) StartTask(
	task *schedulerModels.TaskResponse,
) error {
	logger.Logger.Info("TelegramUserBotService StartTask")
	// Logic here

	if err := s.SendMessage(); err != nil {
		return err
	}
	return nil
}

func (s *TelegramUserBotService) FinishTask(
	task *schedulerModels.TaskResponse,
) (*orchestratorModels.TaskFinishConclusion, error) {
	logger.Logger.Info("TelegramUserBotService FinishTask")
	// Logic here

	if err := s.SendMessage(); err != nil {
		return nil, err
	}
	return &orchestratorModels.TaskFinishConclusion{
		IsLead:           false,
		ShouldReschedule: false,
	}, nil
}

func (s *TelegramUserBotService) ReceiveMessage() error {
	logger.Logger.Info("TelegramUserBotService ReceiveMessage")

	// Logic here

	// Send message to L1
	if err := s.SendMessage(); err != nil {
		return err
	}
	return nil
}

func (s *TelegramUserBotService) SendMessage() error {
	logger.Logger.Info("TelegramUserBotService SendMessage")
	return nil
}

func (s *TelegramUserBotService) StartupIntegration(integration *integrationsModels.BaseIntegrationResponse) error {
	logger.Logger.Info("TelegramUserBotService StartupIntegration")
	return nil
}

func (s *TelegramUserBotService) ShutdownIntegration(integration *integrationsModels.BaseIntegrationResponse) error {
	logger.Logger.Info("TelegraTelegramUserBotServicemBotService ShutdownIntegration")
	return nil
}
func (s *TelegramUserBotService) CreateIntegration(
	userID uuid.UUID, name string,
) (<-chan l1m.TelegramLoginIntegrationWsResponse, *models.Error, io.Closer) {
	ch, e, closer := s.createIntegrationSSE()
	if e != nil {
		return nil, e, nil
	}

	res := make(chan l1m.TelegramLoginIntegrationWsResponse)
	go func() {
		defer close(res)
		if closer != nil {
			defer closer.Close()
		}

		for resp := range ch {
			if resp.Event == "SUCCESS" {
				// после успешной авторизации создаём базовую интеграцию в integrations-operator
				_, _, err := s.IntegrationsOperatorService.CreateBaseIntegrationTelegramUserbot(
					integrationsModels.BaseIntegrationTelegramUserbotCreateRequest{
						UserID:            userID,
						Name:              name,
						SessionID:         resp.SessionID,
						SessionData:       resp.SessionData,
						IntegrationStatus: resp.Event,
					},
				)
				if err != nil {
					logger.Logger.Error("telegram integration not created", "error", err)
					msg := "integration not created: " + err.Error()
					res <- l1m.TelegramLoginIntegrationWsResponse{Event: "ERROR", Message: &msg}
					return
				}
				res <- resp
				return // выходим по финальному статусу
			} else {
				// QR/ERROR пробрасываем как есть
				res <- resp
				// если это ERROR — завершаем
				if resp.Event == "ERROR" {
					return
				}
			}
		}
	}()

	return res, nil, closer
}

type loginResp struct {
	RequestID string `json:"request_id"`
}

func (s *TelegramUserBotService) startLogin() (string, error) {
	resp, err := s.resty.R().Post("/login")
	if err != nil {
		return "", err
	}
	if resp.IsError() {
		return "", errors.New("telegram-master /login error: " + resp.Status())
	}
	var lr loginResp
	if err := json.Unmarshal(resp.Body(), &lr); err != nil {
		return "", err
	}
	if lr.RequestID == "" {
		return "", errors.New("empty request_id from telegram-master")
	}
	return lr.RequestID, nil
}

func (s *TelegramUserBotService) openLoginStream(ctx context.Context, requestID string) (io.ReadCloser, *http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.BaseURL+"/login/stream?request_id="+requestID, nil)
	if err != nil {
		return nil, nil, err
	}
	req.Header.Set("Accept", "text/event-stream")
	req.Header.Set("Cache-Control", "no-cache")
	req.Header.Set("Connection", "keep-alive")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		defer resp.Body.Close()
		return nil, resp, errors.New("telegram-master /login/stream bad status: " + resp.Status)
	}
	return resp.Body, resp, nil
}

// читает первую "data: ..." — это QR URL
func readFirstSSEData(r *bufio.Reader) (string, error) {
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return "", err
		}
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "data:") {
			return strings.TrimSpace(strings.TrimPrefix(line, "data:")), nil
		}
	}
}

// ждём закрытия стрима: io.EOF считаем успехом (скан/подтверждение завершены)
func waitStreamClosed(r *bufio.Reader) error {
	for {
		if _, err := r.ReadString('\n'); err != nil {
			return err // io.EOF — ок, остальное — ошибка
		}
	}
}

func (s *TelegramUserBotService) createIntegrationSSE() (<-chan l1m.TelegramLoginIntegrationWsResponse, *models.Error, io.Closer) {
	respChan := make(chan l1m.TelegramLoginIntegrationWsResponse)

	// 1) POST /login
	requestID, err := s.startLogin()
	if err != nil {
		close(respChan)
		return nil, &models.Error{Code: "ERR_CONNECTION", Message: err.Error()}, nil
	}

	// 2) GET /login/stream?request_id=...
	ctx, cancel := context.WithCancel(context.Background())
	body, httpResp, err := s.openLoginStream(ctx, requestID)
	if err != nil {
		cancel()
		close(respChan)
		return nil, &models.Error{Code: "ERR_CONNECTION", Message: err.Error()}, nil
	}

	closer := ioCloserFunc(func() error {
		cancel()
		if httpResp != nil && httpResp.Body != nil {
			return httpResp.Body.Close()
		}
		return nil
	})

	go func() {
		defer close(respChan)
		defer closer.Close()

		reader := bufio.NewReader(body)

		// 2.1) шлём QR
		for {
			line, err := reader.ReadString('\n')
			if err != nil {
				if errors.Is(err, io.EOF) {
					return
				}
				msg := "login stream error: " + err.Error()
				respChan <- l1m.TelegramLoginIntegrationWsResponse{Event: "ERROR", Message: &msg}
				return
			}

			line = strings.TrimSpace(line)
			if line == "" || !strings.HasPrefix(line, "data:") {
				continue
			}

			data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))

			if strings.HasPrefix(data, "{") {
				var resp l1m.TelegramLoginIntegrationWsResponse
				if err := json.Unmarshal([]byte(data), &resp); err != nil {
					msg := "failed to parse session json: " + err.Error()
					respChan <- l1m.TelegramLoginIntegrationWsResponse{Event: "ERROR", Message: &msg}
					return
				}
				respChan <- resp
				if resp.Event == "SUCCESS" || resp.Event == "ERROR" {
					return
				}
			} else {
				// QR ссылка
				respChan <- l1m.TelegramLoginIntegrationWsResponse{Event: "QR", URL: &data}
			}
		}
	}()

	return respChan, nil, closer
}

type ioCloserFunc func() error

func (f ioCloserFunc) Close() error { return f() }
