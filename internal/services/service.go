package services

// TODO: убрать отсюда ресткол, он должен быть в другом месте
import (
	"data-orchestrator/internal/api/models"
	"errors"
	"fmt"
	"reflect"

	"net/http"
	"net/url"

	"github.com/go-resty/resty/v2"
)

const (
	ErrCodeInternal   = "ERR_INTERNAL"
	ErrCodeConnection = "ERR_CONNECTION"
	ErrCodeBadRequest = "ERR_BAD_REQUEST"
)

type Service struct {
	Client  *resty.Client
	BaseURL string
}

func NewService(baseURL string) *Service {
	return &Service{
		Client:  resty.New().SetBaseURL(baseURL),
		BaseURL: baseURL,
	}
}

// Methods that allow body parameters
var methodsWithBody = map[string]bool{
	http.MethodPost:   true,
	http.MethodPut:    true,
	http.MethodPatch:  true,
	http.MethodDelete: true,
}

// RestCall is a generic function that makes a REST call to the specified endpoint.
// It is designed to be used to create fast endpoints for proxying to other operators/services.
//
// Example:
//
//	func (s *UserOperatorService) AdjustUserResources(data userModels.AdjustResourcesRequest) (
//		*userModels.AdjustResourcesResponse, *resty.Response, error,
//		) {
//			return services.RestCall[
//				userModels.AdjustResourcesRequest, userModels.AdjustResourcesResponse,
//			](s.Client, http.MethodPost, "/api/v1/resources/"+data.UserID, data)
//	}
func RestCall[Req any, Resp any](client *resty.Client, method string, path string, data Req) (*Resp, *resty.Response, error) {
	var result Resp
	req := client.R().SetResult(&result)
	if methodsWithBody[method] {
		req.SetBody(data)
	}

	if err := addQueryParams(req, data); err != nil {
		return nil, nil, fmt.Errorf("failed to process query params: %w", err)
	}

	resp, err := req.Execute(method, path)

	if err != nil {
		return nil, resp, err
	}
	if resp.IsError() {
		return nil, resp, errors.New(resp.String())
	}
	return &result, resp, nil
}

func RestCallV2[Req any, Resp any](client *resty.Client, method string, path string, data Req) (*Resp, *models.Error, *resty.Response) {
	var result Resp
	var resErr models.Error
	req := client.R().SetResult(&result).SetError(&resErr)
	if methodsWithBody[method] {
		req.SetBody(data)
	}

	if err := addQueryParams(req, data); err != nil {
		return nil, &models.Error{
			Code:    ErrCodeBadRequest,
			Message: "failed to process query params",
			Fields:  map[string]string{"error": err.Error()},
		}, nil
	}

	resp, err := req.Execute(method, path)

	if err != nil {
		return nil, &models.Error{
			Code:    ErrCodeConnection,
			Message: "error while executing request to the API",
			Fields:  map[string]string{"error": err.Error()},
		}, nil
	}
	if resp.IsError() {
		return nil, &resErr, resp
	}
	return &result, nil, resp
}

// Completely GPT-generated function. May need to be tweaked to fit needs later, but for now it seems to work.
func addQueryParams(req *resty.Request, data any) error {
	val := reflect.ValueOf(data)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}

	if val.Kind() != reflect.Struct {
		return nil
	}

	typ := val.Type()
	queryParams := url.Values{}

	for i := 0; i < val.NumField(); i++ {
		field := typ.Field(i)
		formTag := field.Tag.Get("form")
		if formTag == "" {
			continue
		}

		fieldValue := val.Field(i)
		if !fieldValue.IsValid() || (fieldValue.Kind() == reflect.Ptr && fieldValue.IsNil()) {
			continue
		}

		// Handle pointers
		if fieldValue.Kind() == reflect.Ptr {
			fieldValue = fieldValue.Elem()
		}

		// Skip zero values unless they have a default tag
		if fieldValue.IsZero() {
			defaultTag := field.Tag.Get("default")
			if defaultTag == "" {
				continue
			}
			queryParams.Add(formTag, defaultTag)
			continue
		}

		// Convert value to string
		var strValue string
		switch v := fieldValue.Interface().(type) {
		case string:
			strValue = v
		case fmt.Stringer:
			strValue = v.String()
		default:
			strValue = fmt.Sprintf("%v", v)
		}

		queryParams.Add(formTag, strValue)
	}

	if len(queryParams) > 0 {
		req.SetQueryParamsFromValues(queryParams)
	}

	return nil
}
