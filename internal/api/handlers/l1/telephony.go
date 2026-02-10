package handlers

import (
	"data-orchestrator/internal/api/handlers"
	models "data-orchestrator/internal/api/models/L1"
	telephonyModels "data-orchestrator/internal/api/models/orchestrator"
	"data-orchestrator/internal/config"
	base_services "data-orchestrator/internal/services/L1/base_integrations"
	orchestratorService "data-orchestrator/internal/services/orchestrator"
	"net/http"

	"github.com/gin-gonic/gin"
)

// TelephonyHandler обрабатывает HTTP-запросы для телефонии
type TelephonyHandler struct {
	*handlers.Handler

	// TODO: Сервис телефонии не является частью оркестратора, а потому не должен быть сервисом оркестратора
	// Вся логика связанная с телефонии находится внутри интеграции телефонии!
	// services/L1/base_integrations/telephony.go
	telephonyService *orchestratorService.TelephonyService
}

// NewTelephonyHandler создает новый экземпляр TelephonyHandler
func NewTelephonyHandler(cfg *config.Config) *TelephonyHandler {
	return &TelephonyHandler{
		Handler:          handlers.NewHandler(cfg),
		telephonyService: orchestratorService.NewTelephonyService(cfg),
	}
}

// IncomingCallStartHandler обрабатывает начало входящего звонка
// @Summary [DEPRECATED] Обработка начала входящего звонка
// @Description Получает параметры входящего звонка и возвращает call_id, scenario и instructions
// @Tags telephony
// @Accept json
// @Produce json
// @Param request body models.TelephonyIncomingCallStartRequest true "Параметры входящего звонка"
// @Success 200 {object} models.TelephonyIncomingCallStartResponse "Данные для обработки звонка"
// @Failure 400 {object} models.Error "Ошибка валидации"
// @Failure 404 {object} models.Error "Интеграция, стадия или клиент не найдены"
// @Failure 500 {object} models.Error "Внутренняя ошибка сервера"
// @Router /telephony/incoming_call_start [post]
func (h *TelephonyHandler) IncomingCallStartHandler() gin.HandlerFunc { // DEPRECATED
	return func(c *gin.Context) {
		var req telephonyModels.TelephonyIncomingCallStartRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			h.Error(c, http.StatusBadRequest, "ERR_BAD_REQUEST", err.Error(), nil)
			return
		}

		response, err := h.telephonyService.ProcessIncomingCallStart(req)
		if err != nil {
			h.Error(c, http.StatusNotFound, "ERR_NOT_FOUND", err.Error(), nil)
			return
		}

		c.JSON(http.StatusOK, response)
	}
}

// IncomingCallFinishHandler обрабатывает завершение входящего звонка
// @Summary [DEPRECATED] Обработка завершения входящего звонка
// @Description Сохраняет диалог звонка в задачу
// @Tags telephony
// @Accept json
// @Produce json
// @Param request body models.TelephonyIncomingCallFinishRequest true "Данные завершения звонка"
// @Success 200 {object} object "Успешное завершение"
// @Failure 400 {object} models.Error "Ошибка валидации"
// @Router /telephony/incoming_call_finish [post]
func (h *TelephonyHandler) IncomingCallFinishHandler() gin.HandlerFunc { // DEPRECATED
	return func(c *gin.Context) {
		var req telephonyModels.TelephonyIncomingCallFinishRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			h.Error(c, http.StatusBadRequest, "ERR_BAD_REQUEST", err.Error(), nil)
			return
		}

		err := h.telephonyService.ProcessIncomingCallFinish(req)
		if err != nil {
			h.Error(c, http.StatusInternalServerError, "ERR_INTERNAL", err.Error(), nil)
			return
		}

		c.JSON(http.StatusOK, gin.H{})
	}
}

// GiveMeTrunksHandler возвращает активные транки для телефонии
// @Summary Получение активных транков
// @Description Возвращает список активных SIP-транков для использования в телефонии
// @Tags telephony
// @Accept json
// @Produce json
// @Success 200 {object} models.TelephonyGiveMeTrunksResponse "Список активных транков"
// @Failure 500 {object} models.Error "Внутренняя ошибка сервера"
// @Router /telephony/give_me_trunks [post]
func (h *TelephonyHandler) GiveMeTrunksHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		response, err := h.telephonyService.GetActiveTrunks()
		if err != nil {
			h.Error(c, http.StatusInternalServerError, "ERR_INTERNAL", err.Error(), nil)
			return
		}

		c.JSON(http.StatusOK, response)
	}
}

// CompleteCallHandler godoc
// @Summary Complete call handler
// @Description Used by TApi to signal a completed call and give all details about its completion
// @Tags telephony
// @Accept json
// @Produce json
// @Param request body models.CompleteCallRequest true "Complete call request"
// @Success 200 {string} string ""
// @Failure 400 {string} string ""
// @Failure 500 {string} string ""
// @Router /telephony/complete [post]
func (h *TelephonyHandler) CompleteCallHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var request models.CompleteCallRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			c.String(http.StatusBadRequest, "Request body error: "+err.Error())
			return
		}

		telephony := base_services.NewTelephonyService(h.Config)
		err := telephony.CompleteCall(request)
		if err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}
		c.Status(http.StatusOK)
	}
}

// ReceiveCallHandler godoc
// @Summary Outgoing call handler
// @Description Used by TApi to signal an outgoing call and give all details about it
// @Tags telephony
// @Accept json
// @Produce json
// @Param request body models.IncomingCallRequest true "Incoming call request"
// @Success 200 {object} models.TapiOutgoingCallRequest ""
// @Failure 400 {string} string ""
// @Failure 500 {string} string ""
// @Router /telephony/receive [post]
func (h *TelephonyHandler) ReceiveCallHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var request models.IncomingCallRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			c.String(http.StatusBadRequest, "Request body error: "+err.Error())
			return
		}

		telephony := base_services.NewTelephonyService(h.Config)
		trunk, err := telephony.HandleIncomingCall(&request)
		if err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}
		c.JSON(http.StatusOK, trunk)
	}
}
