package handlers

import (
	handlers "data-orchestrator/internal/api/handlers"
	"data-orchestrator/internal/api/models"
	schedulerModels "data-orchestrator/internal/api/models/L2/scheduler-operator"
	config "data-orchestrator/internal/config"
	"data-orchestrator/internal/services/L2/scheduler_operator"

	"github.com/gin-gonic/gin"
	"github.com/go-resty/resty/v2"
)

type SchedulerOperatorHandler struct {
	*handlers.Handler
	SchedulerOperatorService *scheduler_operator.SchedulerOperatorService
}

func NewSchedulerOperatorHandler(cfg *config.Config) *SchedulerOperatorHandler {
	return &SchedulerOperatorHandler{
		Handler:                  handlers.NewHandler(cfg),
		SchedulerOperatorService: scheduler_operator.NewSchedulerOperatorService(cfg),
	}
}

// =============================================================================
// Tasks
// =============================================================================

// GetTasksHandler godoc
// @Summary User operator get tasks handler
// @Description Please consult scheduler-operator documentation.
// @Tags scheduler-operator
// @Accept json
// @Produce json
// @Param request query models.TasksGetRequest true "Scheduler operator get tasks request"
// @Success 200 {object} models.PaginatedTaskResponse "Task"
// @Router /scheduler-operator/tasks [get]
func (h *SchedulerOperatorHandler) GetTasksHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req schedulerModels.TasksGetRequest) (
		*schedulerModels.PaginatedTaskResponse, *resty.Response, error,
	) {
		return h.SchedulerOperatorService.GetTasks(req)
	})
}

// CreateTaskHandler godoc
// @Summary User operator create task handler
// @Description Please consult scheduler-operator documentation.
// @Tags scheduler-operator
// @Accept json
// @Produce json
// @Param request body models.TaskCreateRequest true "Scheduler operator create task request"
// @Success 200 {object} models.TaskResponse "Task"
// @Router /scheduler-operator/tasks [post]
func (h *SchedulerOperatorHandler) CreateTaskHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req schedulerModels.TaskCreateRequest) (
		*schedulerModels.TaskResponse, *resty.Response, error,
	) {
		return h.SchedulerOperatorService.CreateTask(req)
	})
}

// GetTaskByIDHandler godoc
// @Summary Scheduler operator get task by id handler
// @Description Please consult scheduler-operator documentation.
// @Tags scheduler-operator
// @Accept json
// @Produce json
// @Param task_id path string true "Task ID"
// @Success 200 {object} models.TaskResponse "Task"
// @Router /scheduler-operator/tasks/{task_id} [get]
func (h *SchedulerOperatorHandler) GetTaskByIDHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req schedulerModels.TaskGetByIDRequest) (
		*schedulerModels.TaskResponse, *resty.Response, error,
	) {
		return h.SchedulerOperatorService.GetTaskByID(req)
	})
}

// EditTaskHandler godoc
// @Summary Scheduler operator edit task handler
// @Description Please consult scheduler-operator documentation.
// @Tags scheduler-operator
// @Accept json
// @Produce json
// @Param task_id path string true "Task ID"
// @Param request body models.TaskEditRequest true "Scheduler operator edit task request"
// @Success 200 {object} models.TaskResponse "Task"
// @Router /scheduler-operator/tasks/{task_id} [put]
func (h *SchedulerOperatorHandler) EditTaskHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req schedulerModels.TaskEditRequest) (
		*schedulerModels.TaskResponse, *resty.Response, error,
	) {
		return h.SchedulerOperatorService.EditTask(req)
	})
}

// DeleteTaskHandler godoc
// @Summary Scheduler operator delete task handler
// @Description Please consult scheduler-operator documentation.
// @Tags scheduler-operator
// @Accept json
// @Produce json
// @Param task_id path string true "Task ID"
// @Success 200 {string} string "Task deleted successfully"
// @Router /scheduler-operator/tasks/{task_id} [delete]
func (h *SchedulerOperatorHandler) DeleteTaskHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req schedulerModels.TaskDeleteRequest) (
		*string, *resty.Response, error,
	) {
		return h.SchedulerOperatorService.DeleteTask(req)
	})
}

// =============================================================================
// Clients
// =============================================================================

// GetClientsByUserIDHandler godoc
// @Summary User operator get clients by user id handler
// @Description Please consult scheduler-operator documentation.
// @Tags scheduler-operator
// @Accept json
// @Produce json
// @Param request query models.ClientGetByUserIDRequest true "Scheduler operator get clients by user id request"
// @Success 200 {object} models.PaginatedClientResponse "Client"
// @Router /scheduler-operator/clients [get]
func (h *SchedulerOperatorHandler) GetClientsByUserIDHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req schedulerModels.ClientGetByUserIDRequest) (
		*schedulerModels.PaginatedClientResponse, *resty.Response, error,
	) {
		return h.SchedulerOperatorService.GetClientsByUserID(req)
	})
}

// CreateClientHandler godoc
// @Summary User operator create client handler
// @Description Please consult scheduler-operator documentation.
// @Tags scheduler-operator
// @Accept json
// @Produce json
// @Param request body models.ClientsCreateRequest true "Scheduler operator create client request"
// @Success 200 {object} models.ClientResponse "Client"
// @Router /scheduler-operator/clients [post]
func (h *SchedulerOperatorHandler) CreateClientHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req schedulerModels.ClientsCreateRequest) (
		*[]schedulerModels.ClientResponse, *resty.Response, error,
	) {
		return h.SchedulerOperatorService.CreateClient(req)
	})
}

// GetClientByIDHandler godoc
// @Summary Scheduler operator get client by id handler
// @Description Please consult scheduler-operator documentation.
// @Tags scheduler-operator
// @Accept json
// @Produce json
// @Param client_id path string true "Client ID"
// @Success 200 {object} models.ClientResponse "Client"
// @Router /scheduler-operator/clients/{client_id} [get]
func (h *SchedulerOperatorHandler) GetClientByIDHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req schedulerModels.ClientGetByIDRequest) (
		*schedulerModels.ClientResponse, *resty.Response, error,
	) {
		return h.SchedulerOperatorService.GetClientByID(req)
	})
}

// EditClientHandler godoc
// @Summary Scheduler operator edit client handler
// @Description Please consult scheduler-operator documentation.
// @Tags scheduler-operator
// @Accept json
// @Produce json
// @Param client_id path string true "Client ID"
// @Param request body models.ClientEditRequest true "Scheduler operator edit client request"
// @Success 200 {object} models.ClientResponse "Client"
// @Router /scheduler-operator/clients/{client_id} [put]
func (h *SchedulerOperatorHandler) EditClientHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req schedulerModels.ClientEditRequest) (
		*schedulerModels.ClientResponse, *resty.Response, error,
	) {
		return h.SchedulerOperatorService.EditClient(req)
	})
}

// DeleteClientHandler godoc
// @Summary Scheduler operator delete client handler
// @Description Please consult scheduler-operator documentation.
// @Tags scheduler-operator
// @Accept json
// @Produce json
// @Param client_id path string true "Client ID"
// @Success 200 {string} string "Client deleted successfully"
// @Router /scheduler-operator/clients/{client_id} [delete]
func (h *SchedulerOperatorHandler) DeleteClientHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req schedulerModels.ClientDeleteRequest) (
		*string, *resty.Response, error,
	) {
		return h.SchedulerOperatorService.DeleteClient(req)
	})
}

// =============================================================================
// Contacts
// =============================================================================

// GetContactsByClientIDHandler godoc
// @Summary Scheduler operator get contacts by client id handler
// @Description Please consult scheduler-operator documentation.
// @Tags scheduler-operator
// @Accept json
// @Produce json
// @Param request query models.ContactGetRequest true "Scheduler operator get contacts by client id request"
// @Success 200 {object} []models.ContactResponse "Contact"
// @Router /scheduler-operator/contacts [get]
func (h *SchedulerOperatorHandler) GetContactsByClientIDHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req schedulerModels.ContactGetRequest) (
		*[]schedulerModels.ContactResponse, *resty.Response, error,
	) {
		return h.SchedulerOperatorService.GetContacts(req)
	})
}

// CreateContactHandler godoc
// @Summary Scheduler operator create contact handler
// @Description Please consult scheduler-operator documentation.
// @Tags scheduler-operator
// @Accept json
// @Produce json
// @Param request body models.ContactCreateRequest true "Scheduler operator create contact request"
// @Success 200 {object} models.ContactResponse "Contact"
// @Router /scheduler-operator/contacts [post]
func (h *SchedulerOperatorHandler) CreateContactHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req schedulerModels.ContactCreateRequest) (
		*schedulerModels.ContactResponse, *resty.Response, error,
	) {
		return h.SchedulerOperatorService.CreateContact(req)
	})
}

// GetContactByIDHandler godoc
// @Summary Scheduler operator get contact by id handler
// @Description Please consult scheduler-operator documentation.
// @Tags scheduler-operator
// @Accept json
// @Produce json
// @Param contact_id path string true "Contact ID"
// @Success 200 {object} models.ContactResponse "Contact"
// @Router /scheduler-operator/contacts/{contact_id} [get]
func (h *SchedulerOperatorHandler) GetContactByIDHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req schedulerModels.ContactGetByIDRequest) (
		*schedulerModels.ContactResponse, *resty.Response, error,
	) {
		return h.SchedulerOperatorService.GetContactByID(req)
	})
}

// EditContactHandler godoc
// @Summary Scheduler operator edit contact handler
// @Description Please consult scheduler-operator documentation.
// @Tags scheduler-operator
// @Accept json
// @Produce json
// @Param contact_id path string true "Contact ID"
// @Param request body models.ContactEditRequest true "Scheduler operator edit contact request"
// @Success 200 {object} models.ContactResponse "Contact"
// @Router /scheduler-operator/contacts/{contact_id} [put]
func (h *SchedulerOperatorHandler) EditContactHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req schedulerModels.ContactEditRequest) (
		*schedulerModels.ContactResponse, *resty.Response, error,
	) {
		return h.SchedulerOperatorService.EditContact(req)
	})
}

// DeleteContactHandler godoc
// @Summary Scheduler operator delete contact handler
// @Description Please consult scheduler-operator documentation.
// @Tags scheduler-operator
// @Accept json
// @Produce json
// @Param contact_id path string true "Contact ID"
// @Success 200 {string} string "Contact deleted successfully"
// @Router /scheduler-operator/contacts/{contact_id} [delete]
func (h *SchedulerOperatorHandler) DeleteContactHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req schedulerModels.ContactDeleteRequest) (
		*string, *resty.Response, error,
	) {
		return h.SchedulerOperatorService.DeleteContact(req)
	})
}

// =============================================================================
// Queue
// =============================================================================

// GetScheduledTaskHandler godoc
// @Summary Scheduler operator get scheduled task handler
// @Description Please consult scheduler-operator documentation.
// @Tags scheduler-operator
// @Accept json
// @Produce json
// @Param request query models.TaskQueueGetRequest true "Scheduler operator get scheduled task request"
// @Success 200 {object} models.TaskResponse "Scheduled task"
// @Router /scheduler-operator/queue [get]
func (h *SchedulerOperatorHandler) GetScheduledTaskHandler() gin.HandlerFunc {
	return handlers.ProxyHandlerV2(func(req schedulerModels.TaskQueueGetRequest) (
		*[]schedulerModels.TaskResponse, *models.Error, *resty.Response,
	) {
		return h.SchedulerOperatorService.GetScheduledTask(req)
	})
}

// AcceptTaskByIDHandler godoc
// @Summary Scheduler operator accept task by id handler
// @Description Please consult scheduler-operator documentation.
// @Tags scheduler-operator
// @Accept json
// @Produce json
// @Param task_id path string true "Task ID"
// @Success 200 {object} models.TaskResponse "Task"
// @Router /scheduler-operator/queue/{task_id}/accept [post]
func (h *SchedulerOperatorHandler) AcceptTaskByIDHandler() gin.HandlerFunc {
	return handlers.ProxyHandlerV2(func(req schedulerModels.TaskGetByIDRequest) (
		*schedulerModels.TaskResponse, *models.Error, *resty.Response,
	) {
		return h.SchedulerOperatorService.AcceptTaskByID(req)
	})
}

// CompleteTaskByIDHandler godoc
// @Summary Scheduler operator complete task by id handler
// @Description Please consult scheduler-operator documentation.
// @Tags scheduler-operator
// @Accept json
// @Produce json
// @Param task_id path string true "Task ID"
// @Param request body models.TaskCompleteRequest true "Scheduler operator complete task by id request"
// @Success 200 {object} models.TaskResponse "Task"
// @Router /scheduler-operator/queue/{task_id}/complete [post]
func (h *SchedulerOperatorHandler) CompleteTaskByIDHandler() gin.HandlerFunc {
	return handlers.ProxyHandlerV2(func(req schedulerModels.TaskCompleteRequest) (
		*schedulerModels.TaskResponse, *models.Error, *resty.Response,
	) {
		return h.SchedulerOperatorService.CompleteTaskByID(req)
	})
}

// RescheduleTaskByIDHandler godoc
// @Summary Scheduler operator reschedule task by id handler
// @Description Please consult scheduler-operator documentation.
// @Tags scheduler-operator
// @Accept json
// @Produce json
// @Param task_id path string true "Task ID"
// @Param request body models.TaskRescheduleRequest true "Scheduler operator reschedule task request"
// @Success 200 {object} models.TaskResponse "Task"
// @Router /scheduler-operator/queue/{task_id}/reschedule [post]
func (h *SchedulerOperatorHandler) RescheduleTaskByIDHandler() gin.HandlerFunc {
	return handlers.ProxyHandlerV2(func(req schedulerModels.TaskRescheduleRequest) (
		*[]schedulerModels.TaskResponse, *models.Error, *resty.Response,
	) {
		return h.SchedulerOperatorService.RescheduleTaskByID(req)
	})
}

// StartTaskByIDHandler godoc
// @Summary Scheduler operator start task by id handler
// @Description Please consult scheduler-operator documentation.
// @Tags scheduler-operator
// @Accept json
// @Produce json
// @Param task_id path string true "Task ID"
// @Success 200 {object} models.TaskResponse "Task"
// @Router /scheduler-operator/queue/{task_id}/start [post]
func (h *SchedulerOperatorHandler) StartTaskByIDHandler() gin.HandlerFunc {
	return handlers.ProxyHandlerV2(func(req schedulerModels.TaskGetByIDRequest) (
		*schedulerModels.TaskResponse, *models.Error, *resty.Response,
	) {
		return h.SchedulerOperatorService.StartTaskByID(req)
	})
}

// FailTaskByIDHandler godoc
// @Summary Scheduler operator fail task by id handler
// @Description Please consult scheduler-operator documentation.
// @Tags scheduler-operator
// @Accept json
// @Produce json
// @Param task_id path string true "Task ID"
// @Param request body models.TaskFailRequest true "Scheduler operator fail task request"
// @Success 200 {object} models.TaskResponse "Task"
// @Router /scheduler-operator/queue/{task_id}/fail [post]
func (h *SchedulerOperatorHandler) FailTaskByIDHandler() gin.HandlerFunc {
	return handlers.ProxyHandlerV2(func(req schedulerModels.TaskFailRequest) (
		*schedulerModels.TaskResponse, *models.Error, *resty.Response,
	) {
		return h.SchedulerOperatorService.FailTaskByID(req)
	})
}
