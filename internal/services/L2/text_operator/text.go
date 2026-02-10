package text_operator

import (
	textModels "data-orchestrator/internal/api/models/L2/text-operator"
	"data-orchestrator/internal/config"
	"data-orchestrator/internal/services"
	"net/http"

	"github.com/go-resty/resty/v2"
)

type TextOperatorService struct {
	*services.Service
}

func NewTextOperatorService(cfg *config.Config) *TextOperatorService {
	return &TextOperatorService{
		Service: services.NewService(cfg.BaseURL.L2.Text),
	}
}

// =============================================================================
// Proxy
// =============================================================================

func (s *TextOperatorService) GetDetalizationByClientAndStage(data textModels.DetalizationGetByClientAndStageRequest) (
	*[]textModels.DetalizationResponse, *resty.Response, error,
) {
	return services.RestCall[
		textModels.DetalizationGetByClientAndStageRequest, []textModels.DetalizationResponse,
	](s.Client, http.MethodGet, "/api/v1/detalization", data)
}

func (s *TextOperatorService) GetDetalizationByID(data textModels.DetalizationGetByIDRequest) (
	*textModels.DetalizationResponse, *resty.Response, error,
) {
	return services.RestCall[
		textModels.DetalizationGetByIDRequest, textModels.DetalizationResponse,
	](s.Client, http.MethodGet, "/api/v1/detalization/"+data.DetalizationID, data)
}

func (s *TextOperatorService) AddMessage(data textModels.DetalizationDescriptionCreateRequest) (
	*textModels.DetalizationResponse, *resty.Response, error,
) {
	return services.RestCall[
		textModels.DetalizationDescriptionCreateRequest, textModels.DetalizationResponse,
	](s.Client, http.MethodPost, "/api/v1/detalization", data)
}

// =============================================================================
// Dialog
// =============================================================================

func (s *TextOperatorService) GetDialogByTaskID(data textModels.TaskDescriptionGetByIDRequest) (
	*[]textModels.TaskDescriptionResponse, *resty.Response, error,
) {
	return services.RestCall[
		textModels.TaskDescriptionGetByIDRequest, []textModels.TaskDescriptionResponse,
	](s.Client, http.MethodGet, "/api/v1/dialogs/"+data.TaskID, data)
}

func (s *TextOperatorService) AddMessages(data textModels.TaskDescriptionAddMessagesRequest) (
	*[]textModels.TaskDescriptionResponse, *resty.Response, error,
) {
	return services.RestCall[
		textModels.TaskDescriptionAddMessagesRequest, []textModels.TaskDescriptionResponse,
	](s.Client, http.MethodPost, "/api/v1/dialogs/"+data.TaskID, data)
}
