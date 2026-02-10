package handlers

import (
	handlers "data-orchestrator/internal/api/handlers"
	config "data-orchestrator/internal/config"
	baseServices "data-orchestrator/internal/services/L1/base_integrations"
	notifierServices "data-orchestrator/internal/services/L1/notifier_integrations"
)

type IntegrationsHandler struct {
	*handlers.Handler
	BaseIntegrationsService     *baseServices.BaseIntegrationsService
	NotifierIntegrationsService *notifierServices.NotifierIntegrationsService
}

func NewIntegrationsHandler(cfg *config.Config) *IntegrationsHandler {
	return &IntegrationsHandler{
		Handler:                     handlers.NewHandler(cfg),
		BaseIntegrationsService:     baseServices.NewBaseIntegrationsService(cfg),
		NotifierIntegrationsService: notifierServices.NewNotifierIntegrationsService(cfg),
	}
}
