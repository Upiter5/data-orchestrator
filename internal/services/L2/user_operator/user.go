package user_operator

import (
	"data-orchestrator/internal/api/models"
	userModels "data-orchestrator/internal/api/models/L2/user-operator"
	"data-orchestrator/internal/config"
	"data-orchestrator/internal/services"
	"net/http"

	"github.com/go-resty/resty/v2"
)

type UserOperatorService struct {
	*services.Service
}

func NewUserOperatorService(cfg *config.Config) *UserOperatorService {
	return &UserOperatorService{
		Service: services.NewService(cfg.BaseURL.L2.User),
	}
}

// =============================================================================
// Auth
// =============================================================================

func (s *UserOperatorService) Login(data userModels.LoginRequest) (
	*userModels.UserResponse, *models.Error, *resty.Response,
) {
	return services.RestCallV2[
		userModels.LoginRequest, userModels.UserResponse,
	](s.Client, http.MethodPost, "/api/v1/login", data)
}

// =============================================================================
// User
// =============================================================================

func (s *UserOperatorService) GetUsers() (
	*[]userModels.UserResponse, *resty.Response, error,
) {
	return services.RestCall[
		struct{}, []userModels.UserResponse,
	](s.Client, http.MethodGet, "/api/v1/users", struct{}{})
}

func (s *UserOperatorService) GetUserByID(data userModels.GetUserByIDRequest) (
	*userModels.UserResponse, *resty.Response, error,
) {
	return services.RestCall[
		userModels.GetUserByIDRequest, userModels.UserResponse,
	](s.Client, http.MethodGet, "/api/v1/users/"+data.UserID, data)
}

func (s *UserOperatorService) CreateUser(data userModels.CreateUserRequest) (
	*userModels.UserResponse, *models.Error, *resty.Response,
) {
	return services.RestCallV2[
		userModels.CreateUserRequest, userModels.UserResponse,
	](s.Client, http.MethodPost, "/api/v1/users", data)
}

func (s *UserOperatorService) EditUserByID(data userModels.EditUserByIDRequest) (
	*userModels.UserResponse, *resty.Response, error,
) {
	return services.RestCall[
		userModels.EditUserByIDRequest, userModels.UserResponse,
	](s.Client, http.MethodPut, "/api/v1/users/"+data.UserID, data)
}

// =============================================================================
// Plans
// =============================================================================

func (s *UserOperatorService) GetPlans() (
	*[]userModels.PlanResponse, *resty.Response, error,
) {
	return services.RestCall[
		struct{}, []userModels.PlanResponse,
	](s.Client, http.MethodGet, "/api/v1/plans", struct{}{})
}

func (s *UserOperatorService) GetPlanByID(data userModels.GetPlanByIDRequest) (
	*userModels.PlanResponse, *resty.Response, error,
) {
	return services.RestCall[
		userModels.GetPlanByIDRequest, userModels.PlanResponse,
	](s.Client, http.MethodGet, "/api/v1/plans/"+data.PlanID, data)
}

func (s *UserOperatorService) ApplyPlanToUser(data userModels.ApplyPlanToUserRequest) (
	*userModels.ActivePlanResponse, *resty.Response, error,
) {
	return services.RestCall[
		userModels.ApplyPlanToUserRequest, userModels.ActivePlanResponse,
	](s.Client, http.MethodPut, "/api/v1/users/"+data.UserID+"/plan", data)
}

func (s *UserOperatorService) GetUserActivePlan(data userModels.GetUserActivePlanRequest) (
	*userModels.ActivePlanResponse, *resty.Response, error,
) {
	return services.RestCall[
		userModels.GetUserActivePlanRequest, userModels.ActivePlanResponse,
	](s.Client, http.MethodGet, "/api/v1/users/"+data.UserID+"/plan", data)
}

func (s *UserOperatorService) ConsumePlan(data userModels.ConsumePlanRequest) (
	*struct{}, *resty.Response, error,
) {
	return services.RestCall[
		userModels.ConsumePlanRequest, struct{},
	](s.Client, http.MethodPost, "/api/v1/users/"+data.UserID+"/plan/consume", data)
}
