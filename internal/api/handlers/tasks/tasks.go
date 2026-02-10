package handlers

import (
	handlers "data-orchestrator/internal/api/handlers"
	config "data-orchestrator/internal/config"
	"data-orchestrator/internal/logger"
	"net/http"

	funnelModels "data-orchestrator/internal/api/models/L2/funnel-operator"
	"data-orchestrator/internal/services/L2/scheduler_operator"
	servicesOrchestrator "data-orchestrator/internal/services/orchestrator"

	"github.com/gin-gonic/gin"
	"github.com/gofrs/uuid"
)

type TasksHandler struct {
	*handlers.Handler
	schedulerService *scheduler_operator.SchedulerOperatorService
	taskService      *servicesOrchestrator.TaskService
}

func NewTasksHandler(cfg *config.Config) *TasksHandler {
	return &TasksHandler{
		Handler:          handlers.NewHandler(cfg),
		schedulerService: scheduler_operator.NewSchedulerOperatorService(cfg),
		taskService:      servicesOrchestrator.NewTaskService(cfg),
	}
}

// AcceptTaskHandler godoc
// @Summary Accept task handler
// @Description Will try to accept the task, and will return an error if it fails.
// @Tags tasks
// @Accept json
// @Produce json
// @Param task_id path string true "Task ID"
// @Success 200 {string} string "Task accepted successfully"
// @Failure 400 {string} string "Invalid task ID"
// @Failure 500 {string} string "Internal server error"
// @Router /tasks/{task_id}/accept [post]
func (h *TasksHandler) AcceptTaskHandler(c *gin.Context) {
	taskID, err := uuid.FromString(c.Param("task_id"))
	if err != nil {
		c.String(http.StatusBadRequest, "Invalid task ID")
		return
	}

	err = h.taskService.StartTask(taskID)
	if err != nil {
		c.String(http.StatusInternalServerError, "Internal server error")
		return
	}

	c.String(http.StatusOK, taskID.String())
}

// FinishTaskHandler godoc
// @Summary Finish task handler
// @Description Will try to finish the task, and will return an error if it fails.
// @Tags tasks
// @Accept json
// @Produce json
// @Param task_id path string true "Task ID"
// @Success 200 {string} string "Task finished successfully"
// @Failure 400 {string} string "Invalid task ID"
// @Failure 500 {string} string "Internal server error"
// @Router /tasks/{task_id}/finish [post]
func (h *TasksHandler) FinishTaskHandler(c *gin.Context) {
	taskID, err := uuid.FromString(c.Param("task_id"))
	if err != nil {
		c.String(http.StatusBadRequest, "Invalid task ID")
		return
	}

	err = h.taskService.FinishTask(taskID)
	if err != nil {
		c.String(http.StatusInternalServerError, "Internal server error")
		return
	}

	c.String(http.StatusOK, taskID.String())
}

// FunnelActivateHandler godoc
// @Summary Funnel activate handler
// @Description Will try to activate the funnel, and will return an error if it fails.
// @Tags tasks
// @Accept json
// @Produce json
// @Param funnel_id path string true "Funnel ID"
// @Success 200 {string} string "Funnel activated successfully"
// @Failure 400 {string} string "Invalid funnel ID"
// @Failure 500 {string} string "Internal server error"
// @Router /funnel/{funnel_id}/activate [post]
func (h *TasksHandler) ActivateFunnelHandler(c *gin.Context) {
	funnelID, err := uuid.FromString(c.Param("funnel_id"))
	if err != nil {
		h.Error(c, http.StatusBadRequest, "ERR_BAD_REQUEST", "Invalid funnel ID", nil)
		return
	}

	err = h.taskService.StartupIntegrationsOfFunnel(funnelID)
	if err != nil {
		logger.Logger.Error("Failed to startup integrations of funnel", "error", err)
		h.Error(c, http.StatusInternalServerError, "ERR_INTERNAL", "Internal server error", nil)
		return
	}

	_, resErr, _ := h.taskService.ActivateFunnel(funnelModels.FunnelActivateRequest{FunnelID: funnelID.String()})
	if resErr != nil {
		h.Error(c, http.StatusInternalServerError, "ERR_INTERNAL", "Internal server error", nil)
		return
	}

	c.Status(http.StatusOK)
}

// FunnelDeactivateHandler godoc
// @Summary Funnel deactivate handler
// @Description Will try to deactivate the funnel, and will return an error if it fails.
// @Tags tasks
// @Accept json
// @Produce json
// @Param funnel_id path string true "Funnel ID"
// @Success 200 {string} string "Funnel activated successfully"
// @Failure 400 {string} string "Invalid funnel ID"
// @Failure 500 {string} string "Internal server error"
// @Router /funnel/{funnel_id}/deactivate [post]
func (h *TasksHandler) DeactivateFunnelHandler(c *gin.Context) {
	funnelID, err := uuid.FromString(c.Param("funnel_id"))
	if err != nil {
		h.Error(c, http.StatusBadRequest, "ERR_BAD_REQUEST", "Invalid funnel ID", nil)
		return
	}

	err = h.taskService.ShutdownIntegrationsOfFunnel(funnelID)
	if err != nil {
		logger.Logger.Error("Failed to shutdown integrations of funnel", "error", err)
		h.Error(c, http.StatusInternalServerError, "ERR_INTERNAL", "Internal server error", nil)
		return
	}

	_, resErr, _ := h.taskService.DeactivateFunnel(funnelModels.FunnelDeactivateRequest{FunnelID: funnelID.String()})
	if resErr != nil {
		h.Error(c, http.StatusInternalServerError, "ERR_INTERNAL", "Internal server error", nil)
		return
	}

	c.Status(http.StatusOK)
}
