package models

import models "data-orchestrator/internal/api/models/L2/text-operator"

type CompleteCallRequest struct {
	TaskId        string                                       `json:"task_id"`
	Duration      float64                                      `json:"duration"`
	RecordingLink string                                       `json:"recording_link"`
	Description   []models.TaskDescriptionCreateMessageRequest `json:"description"`
	CallError     bool                                         `json:"call_error"`
}

// TapiOutgoingCallRequest представляет запрос на исходящий звонок к TAPI
type TapiOutgoingCallRequest struct {
	TaskId       string  `json:"task_id"`
	CallId       string  `json:"call_id"`
	Phone        string  `json:"phone"`
	Gateway      string  `json:"gateway"`
	Scenario     string  `json:"scenario"`
	Instructions string  `json:"instructions"`
	Temperature  float64 `json:"temperature"`
	Voice        string  `json:"voice"`
}

type IncomingCallRequest struct {
	Phone   string `json:"phone"`
	Gateway string `json:"gateway"`
}
