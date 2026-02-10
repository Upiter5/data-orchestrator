package models

type TaskFinishConclusion struct {
	IsLead           bool   `json:"is_lead"`
	Reason           string `json:"reason"`
	ShouldReschedule bool   `json:"should_reschedule"`
}
