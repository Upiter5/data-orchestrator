package orchestrator

import (
	models "data-orchestrator/internal/api/models/L1"
	telephonyModels "data-orchestrator/internal/api/models/orchestrator"
)

// TelephonyServiceInterface определяет интерфейс для работы с телефонией
type TelephonyServiceInterface interface {
	ProcessIncomingCallStart(req telephonyModels.TelephonyIncomingCallStartRequest) (*telephonyModels.TelephonyIncomingCallStartResponse, error)
	ProcessIncomingCallFinish(req telephonyModels.TelephonyIncomingCallFinishRequest) error
	GetActiveTrunks() (*telephonyModels.TelephonyGiveMeTrunksResponse, error)
	CompleteCall(request models.CompleteCallRequest) error
}
