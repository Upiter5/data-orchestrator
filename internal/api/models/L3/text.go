package models

type TextMessage struct {
	Role    string `json:"role"`
	Context string `json:"context"`
}

// =============================================================================
// Requests
// =============================================================================

// ScriptPartsGenerationRequest - запрос для генерации частей скрипта
type ScriptPartsGenerationRequest struct {
	// Данные для воронки
	Company string `json:"company"`
	Sales   string `json:"sales"`
	Products string `json:"products"`

	// Данные для стадии воронки
	CommunicationChannel string `json:"communication_channel"`
	ClientBefore         string `json:"client_before"`
	ClientAfter          string `json:"client_after"`
	ClientCurrent        string `json:"client_current"`
}

// ScriptRequest - запрос для сборки финального скрипта
type ScriptRequest struct {
	ServiceContext string `json:"service_context"`
	DialogContext  string `json:"dialog_context"`
	SaleScript     string `json:"sale_script"`
}

type TextGenerateRequest struct {
	Dialog []TextMessage `json:"dialog"`
}

type CreateSummaryRequest struct {
	Dialog []TextMessage `json:"dialog"`
	Aim    string        `json:"aim"`
}

// =============================================================================
// Responses
// =============================================================================

// ScriptPartsResponse - ответ с частями скрипта
type ScriptPartsResponse struct {
	ServiceContext string `json:"service_context"`
	DialogContext  string `json:"dialog_context"`
	SaleScript     string `json:"sale_script"`
}

// ScriptResponse - ответ с финальным скриптом
type ScriptResponse struct {
	TextScript string `json:"text_script"`
}

type TextGenerateResponse struct {
	Message string `json:"message"`
}

type CreateSummaryResponse struct {
	Lead   bool   `json:"lead"`
	Reason string `json:"reason"`
}
