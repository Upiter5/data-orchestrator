package handlers

import (
	handlers "data-orchestrator/internal/api/handlers"
	"data-orchestrator/internal/api/models"
	userModels "data-orchestrator/internal/api/models/L2/user-operator"
	config "data-orchestrator/internal/config"
	"data-orchestrator/internal/services/L2/user_operator"

	"github.com/gin-gonic/gin"
	"github.com/go-resty/resty/v2"
)

type UserOperatorHandler struct {
	*handlers.Handler
	UserOperatorService *user_operator.UserOperatorService
}

func NewUserOperatorHandler(cfg *config.Config) *UserOperatorHandler {
	return &UserOperatorHandler{
		Handler:             handlers.NewHandler(cfg),
		UserOperatorService: user_operator.NewUserOperatorService(cfg),
	}
}

// =============================================================================
// Auth
// =============================================================================

// LoginHandler godoc
// @Summary User operator login handler
// @Description Please consult user-operator documentation.
// @Tags user-operator
// @Accept json
// @Produce json
// @Param request body models.LoginRequest true "User operator login request"
// @Success 200 {object} models.UserResponse "User"
// @Router /user-operator/login [post]
func (h *UserOperatorHandler) LoginHandler() gin.HandlerFunc {
	return handlers.ProxyHandlerV2(func(req userModels.LoginRequest) (
		*userModels.UserResponse, *models.Error, *resty.Response,
	) {
		return h.UserOperatorService.Login(req)
	})
}

// =============================================================================
// User
// =============================================================================

// GetUsersHandler godoc
// @Summary User operator get users handler
// @Description Please consult user-operator documentation.
// @Tags user-operator
// @Accept json
// @Produce json
// @Success 200 {object} []models.UserResponse "Users"
// @Router /user-operator/users [get]
func (h *UserOperatorHandler) GetUsersHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(struct{}) (
		*[]userModels.UserResponse, *resty.Response, error,
	) {
		return h.UserOperatorService.GetUsers()
	})
}

// CreateUserHandler godoc
// @Summary User operator create user handler
// @Description Please consult user-operator documentation.
// @Tags user-operator
// @Accept json
// @Produce json
// @Param request body models.CreateUserRequest true "User operator create user request"
// @Success 200 {object} models.UserResponse "User"
// @Router /user-operator/users [post]
func (h *UserOperatorHandler) CreateUserHandler() gin.HandlerFunc {
	return handlers.ProxyHandlerV2(func(req userModels.CreateUserRequest) (
		*userModels.UserResponse, *models.Error, *resty.Response,
	) {
		return h.UserOperatorService.CreateUser(req)
	})
}

// GetUserByIDHandler godoc
// @Summary User operator get user by id handler
// @Description Please consult user-operator documentation.
// @Tags user-operator
// @Accept json
// @Produce json
// @Param user_id path string true "User ID"
// @Success 200 {object} models.UserResponse "User"
// @Router /user-operator/users/{user_id} [get]
func (h *UserOperatorHandler) GetUserByIDHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req userModels.GetUserByIDRequest) (
		*userModels.UserResponse, *resty.Response, error,
	) {
		return h.UserOperatorService.GetUserByID(req)
	})
}

// EditUserByIDHandler godoc
// @Summary User operator edit user by id handler
// @Description Please consult user-operator documentation.
// @Tags user-operator
// @Accept json
// @Produce json
// @Param user_id path string true "User ID"
// @Param request body models.EditUserByIDRequest true "User operator edit user by id request"
// @Success 200 {object} models.UserResponse "User"
// @Router /user-operator/users/{user_id} [put]
func (h *UserOperatorHandler) EditUserByIDHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req userModels.EditUserByIDRequest) (
		*userModels.UserResponse, *resty.Response, error,
	) {
		return h.UserOperatorService.EditUserByID(req)
	})
}

// =============================================================================
// Plans
// =============================================================================

// GetPlansHandler godoc
// @Summary User operator get plans handler
// @Description Please consult user-operator documentation.
// @Tags user-operator
// @Accept json
// @Produce json
// @Success 200 {object} []models.PlanResponse "Plans"
// @Router /user-operator/plans [get]
func (h *UserOperatorHandler) GetPlansHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(struct{}) (
		*[]userModels.PlanResponse, *resty.Response, error,
	) {
		return h.UserOperatorService.GetPlans()
	})
}

// GetPlanByIDHandler godoc
// @Summary User operator get plan by id handler
// @Description Please consult user-operator documentation.
// @Tags user-operator
// @Accept json
// @Produce json
// @Param plan_id path string true "Plan ID"
// @Success 200 {object} models.PlanResponse "Plan"
// @Router /user-operator/plans/{plan_id} [get]
func (h *UserOperatorHandler) GetPlanByIDHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req userModels.GetPlanByIDRequest) (
		*userModels.PlanResponse, *resty.Response, error,
	) {
		return h.UserOperatorService.GetPlanByID(req)
	})
}

// GetUserActivePlanHandler godoc
// @Summary User operator get user active plan handler
// @Description Please consult user-operator documentation.
// @Tags user-operator
// @Accept json
// @Produce json
// @Param user_id path string true "User ID"
// @Success 200 {object} models.ActivePlanResponse "Active plan"
// @Router /user-operator/users/{user_id}/plan [get]
func (h *UserOperatorHandler) GetUserActivePlanHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req userModels.GetUserActivePlanRequest) (
		*userModels.ActivePlanResponse, *resty.Response, error,
	) {
		return h.UserOperatorService.GetUserActivePlan(req)
	})
}

// ApplyPlanToUserHandler godoc
// @Summary User operator apply plan to user handler
// @Description Please consult user-operator documentation.
// @Tags user-operator
// @Accept json
// @Produce json
// @Param user_id path string true "User ID"
// @Param request body models.ApplyPlanToUserRequest true "User operator apply plan to user request"
// @Success 200 {object} models.ActivePlanResponse "Active plan"
// @Router /user-operator/users/{user_id}/plan [put]
func (h *UserOperatorHandler) ApplyPlanToUserHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req userModels.ApplyPlanToUserRequest) (
		*userModels.ActivePlanResponse, *resty.Response, error,
	) {
		return h.UserOperatorService.ApplyPlanToUser(req)
	})
}

// ConsumePlanHandler godoc
// @Summary User operator consume plan handler
// @Description Please consult user-operator documentation.
// @Tags user-operator
// @Accept json
// @Produce json
// @Param user_id path string true "User ID"
// @Param request body models.ConsumePlanRequest true "User operator consume plan request"
// @Success 200
// @Router /user-operator/users/{user_id}/plan/consume [post]
func (h *UserOperatorHandler) ConsumePlanHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req userModels.ConsumePlanRequest) (
		*struct{}, *resty.Response, error,
	) {
		return h.UserOperatorService.ConsumePlan(req)
	})
}
