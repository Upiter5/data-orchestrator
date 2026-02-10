package scheduler_operator

import (
	"data-orchestrator/internal/api/models"
	schedulerModels "data-orchestrator/internal/api/models/L2/scheduler-operator"
	"data-orchestrator/internal/config"
	"data-orchestrator/internal/services"
	"net/http"

	"github.com/go-resty/resty/v2"
)

type SchedulerOperatorService struct {
	*services.Service
}

func NewSchedulerOperatorService(cfg *config.Config) *SchedulerOperatorService {
	return &SchedulerOperatorService{
		Service: services.NewService(cfg.BaseURL.L2.Scheduler),
	}
}

// =============================================================================
// Tasks
// =============================================================================

func (s *SchedulerOperatorService) GetTasks(data schedulerModels.TasksGetRequest) (
	*schedulerModels.PaginatedTaskResponse, *resty.Response, error,
) {
	return services.RestCall[
		schedulerModels.TasksGetRequest, schedulerModels.PaginatedTaskResponse,
	](s.Client, http.MethodGet, "/api/v1/tasks", data)
}

func (s *SchedulerOperatorService) CreateTask(data schedulerModels.TaskCreateRequest) (
	*schedulerModels.TaskResponse, *resty.Response, error,
) {
	return services.RestCall[
		schedulerModels.TaskCreateRequest, schedulerModels.TaskResponse,
	](s.Client, http.MethodPost, "/api/v1/tasks", data)
}

func (s *SchedulerOperatorService) GetTaskByID(data schedulerModels.TaskGetByIDRequest) (
	*schedulerModels.TaskResponse, *resty.Response, error,
) {
	return services.RestCall[
		schedulerModels.TaskGetByIDRequest, schedulerModels.TaskResponse,
	](s.Client, http.MethodGet, "/api/v1/tasks/"+data.TaskID, data)
}

func (s *SchedulerOperatorService) EditTask(data schedulerModels.TaskEditRequest) (
	*schedulerModels.TaskResponse, *resty.Response, error,
) {
	return services.RestCall[
		schedulerModels.TaskEditRequest, schedulerModels.TaskResponse,
	](s.Client, http.MethodPut, "/api/v1/tasks/"+data.TaskID, data)
}

func (s *SchedulerOperatorService) DeleteTask(data schedulerModels.TaskDeleteRequest) (
	*string, *resty.Response, error,
) {
	return services.RestCall[
		schedulerModels.TaskDeleteRequest, string,
	](s.Client, http.MethodDelete, "/api/v1/tasks/"+data.TaskID, data)
}

// =============================================================================
// Clients
// =============================================================================

func (s *SchedulerOperatorService) GetClientsByUserID(data schedulerModels.ClientGetByUserIDRequest) (
	*schedulerModels.PaginatedClientResponse, *resty.Response, error,
) {
	return services.RestCall[
		schedulerModels.ClientGetByUserIDRequest, schedulerModels.PaginatedClientResponse,
	](s.Client, http.MethodGet, "/api/v1/clients", data)
}

func (s *SchedulerOperatorService) CreateClient(data schedulerModels.ClientsCreateRequest) (
	*[]schedulerModels.ClientResponse, *resty.Response, error,
) {
	return services.RestCall[
		schedulerModels.ClientsCreateRequest, []schedulerModels.ClientResponse,
	](s.Client, http.MethodPost, "/api/v1/clients", data)
}

func (s *SchedulerOperatorService) GetClientByID(data schedulerModels.ClientGetByIDRequest) (
	*schedulerModels.ClientResponse, *resty.Response, error,
) {
	return services.RestCall[
		schedulerModels.ClientGetByIDRequest, schedulerModels.ClientResponse,
	](s.Client, http.MethodGet, "/api/v1/clients/"+data.ClientID, data)
}

func (s *SchedulerOperatorService) EditClient(data schedulerModels.ClientEditRequest) (
	*schedulerModels.ClientResponse, *resty.Response, error,
) {
	return services.RestCall[
		schedulerModels.ClientEditRequest, schedulerModels.ClientResponse,
	](s.Client, http.MethodPut, "/api/v1/clients/"+data.ClientID, data)
}

func (s *SchedulerOperatorService) DeleteClient(data schedulerModels.ClientDeleteRequest) (
	*string, *resty.Response, error,
) {
	return services.RestCall[
		schedulerModels.ClientDeleteRequest, string,
	](s.Client, http.MethodDelete, "/api/v1/clients/"+data.ClientID, data)
}

// =============================================================================
// Contacts
// =============================================================================

func (s *SchedulerOperatorService) GetContacts(data schedulerModels.ContactGetRequest) (
	*[]schedulerModels.ContactResponse, *resty.Response, error,
) {
	return services.RestCall[
		schedulerModels.ContactGetRequest, []schedulerModels.ContactResponse,
	](s.Client, http.MethodGet, "/api/v1/contacts", data)
}

func (s *SchedulerOperatorService) CreateContact(data schedulerModels.ContactCreateRequest) (
	*schedulerModels.ContactResponse, *resty.Response, error,
) {
	return services.RestCall[
		schedulerModels.ContactCreateRequest, schedulerModels.ContactResponse,
	](s.Client, http.MethodPost, "/api/v1/contacts", data)
}

func (s *SchedulerOperatorService) GetContactByID(data schedulerModels.ContactGetByIDRequest) (
	*schedulerModels.ContactResponse, *resty.Response, error,
) {
	return services.RestCall[
		schedulerModels.ContactGetByIDRequest, schedulerModels.ContactResponse,
	](s.Client, http.MethodGet, "/api/v1/contacts/"+data.ContactID, data)
}

func (s *SchedulerOperatorService) EditContact(data schedulerModels.ContactEditRequest) (
	*schedulerModels.ContactResponse, *resty.Response, error,
) {
	return services.RestCall[
		schedulerModels.ContactEditRequest, schedulerModels.ContactResponse,
	](s.Client, http.MethodPut, "/api/v1/contacts/"+data.ContactID, data)
}

func (s *SchedulerOperatorService) DeleteContact(data schedulerModels.ContactDeleteRequest) (
	*string, *resty.Response, error,
) {
	return services.RestCall[
		schedulerModels.ContactDeleteRequest, string,
	](s.Client, http.MethodDelete, "/api/v1/contacts/"+data.ContactID, data)
}

// =============================================================================
// Queue
// =============================================================================
func (s *SchedulerOperatorService) GetScheduledTask(data schedulerModels.TaskQueueGetRequest) (
	*[]schedulerModels.TaskResponse, *models.Error, *resty.Response,
) {
	return services.RestCallV2[
		schedulerModels.TaskQueueGetRequest, []schedulerModels.TaskResponse,
	](s.Client, http.MethodGet, "/api/v1/queue", data)
}

func (s *SchedulerOperatorService) StartTaskByID(data schedulerModels.TaskGetByIDRequest) (
	*schedulerModels.TaskResponse, *models.Error, *resty.Response,
) {
	return services.RestCallV2[
		struct{}, schedulerModels.TaskResponse,
	](s.Client, http.MethodPost, "/api/v1/queue/"+data.TaskID+"/start", struct{}{})
}

func (s *SchedulerOperatorService) AcceptTaskByID(data schedulerModels.TaskGetByIDRequest) (
	*schedulerModels.TaskResponse, *models.Error, *resty.Response,
) {
	return services.RestCallV2[
		struct{}, schedulerModels.TaskResponse,
	](s.Client, http.MethodPost, "/api/v1/queue/"+data.TaskID+"/accept", struct{}{})
}

func (s *SchedulerOperatorService) CompleteTaskByID(data schedulerModels.TaskCompleteRequest) (
	*schedulerModels.TaskResponse, *models.Error, *resty.Response,
) {
	return services.RestCallV2[
		schedulerModels.TaskCompleteRequest, schedulerModels.TaskResponse,
	](s.Client, http.MethodPost, "/api/v1/queue/"+data.TaskID+"/complete", data)
}

func (s *SchedulerOperatorService) FailTaskByID(data schedulerModels.TaskFailRequest) (
	*schedulerModels.TaskResponse, *models.Error, *resty.Response,
) {
	return services.RestCallV2[
		schedulerModels.TaskFailRequest, schedulerModels.TaskResponse,
	](s.Client, http.MethodPost, "/api/v1/queue/"+data.TaskID+"/fail", data)
}

func (s *SchedulerOperatorService) RescheduleTaskByID(data schedulerModels.TaskRescheduleRequest) (
	*[]schedulerModels.TaskResponse, *models.Error, *resty.Response,
) {
	return services.RestCallV2[
		schedulerModels.TaskRescheduleRequest, []schedulerModels.TaskResponse,
	](s.Client, http.MethodPost, "/api/v1/queue/"+data.TaskID+"/reschedule", data)
}
