package handlers

import (
	"data-orchestrator/internal/api/models"
	"data-orchestrator/internal/config"
	"data-orchestrator/internal/logger"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-resty/resty/v2"
	"github.com/gorilla/websocket"
)

type Handler struct {
	Config *config.Config
}

func NewHandler(config *config.Config) *Handler {
	return &Handler{Config: config}
}

// Methods that allow body parameters
var methodsWithBody = map[string]bool{
	http.MethodPost:   true,
	http.MethodPut:    true,
	http.MethodPatch:  true,
	http.MethodDelete: true,
}

// ProxyHandler is a generic function that speeds up writing endpoints for calls to other operators/services.
// Best used in combination with RestCall function from services package.
//
// Example:
//
//	func (h *UserOperatorHandler) AdjustUserResourcesHandler() gin.HandlerFunc {
//		return handlers.ProxyHandler(func(req userModels.AdjustResourcesRequest) (
//			*userModels.AdjustResourcesResponse, *resty.Response, error,
//		) {
//			service := services_l2.NewUserOperatorService(h.Config)
//			return service.AdjustUserResources(req)
//		})
//	}
func ProxyHandler[Req any, Resp any](
	callFunc func(Req) (*Resp, *resty.Response, error),
) gin.HandlerFunc {
	return func(c *gin.Context) {
		var request Req

		// Bind path parameters (set up with `uri:"name"`)
		if err := c.ShouldBindUri(&request); err != nil {
			// c.String(http.StatusBadRequest, "Path parameters error: "+err.Error())
			// return
		}

		// Bind request body (set up with `json:"name"`) for methods that support body parameters
		if methodsWithBody[c.Request.Method] {
			if err := c.ShouldBindJSON(&request); err != nil {
				// c.String(http.StatusBadRequest, "Body error: "+err.Error())
				// return
			}
		}

		// Bind query parameters (set up with `form:"name"`)
		if err := c.ShouldBindQuery(&request); err != nil {
			// c.String(http.StatusBadRequest, "Query parameters error: "+err.Error())
			// return
		}

		logger.Logger.Info("Making a request", "request body", request)

		res, resp, err := callFunc(request)
		if err != nil {
			status := http.StatusInternalServerError
			if resp != nil {
				status = resp.StatusCode()
			}
			c.String(status, err.Error())
			return
		}

		logger.Logger.Info("Response: ", "status code", resp.StatusCode(), "Content-type", resp.Header().Get("Content-Type"))
		if strings.Contains(resp.Header().Get("Content-Type"), "text/plain") {
			c.String(resp.StatusCode(), resp.String())
		} else {
			c.IndentedJSON(resp.StatusCode(), res)
		}
	}
}

func ProxyHandlerV2[Req any, Resp any](
	callFunc func(Req) (*Resp, *models.Error, *resty.Response),
) gin.HandlerFunc {
	return func(c *gin.Context) {
		var request Req

		// Bind path parameters (set up with `uri:"name"`)
		if err := c.ShouldBindUri(&request); err != nil {
			// c.String(http.StatusBadRequest, "Path parameters error: "+err.Error())
			// return
		}

		// Bind request body (set up with `json:"name"`) for methods that support body parameters
		if methodsWithBody[c.Request.Method] {
			if err := c.ShouldBindJSON(&request); err != nil {
				// c.String(http.StatusBadRequest, "Body error: "+err.Error())
				// return
			}
		}

		// Bind query parameters (set up with `form:"name"`)
		if err := c.ShouldBindQuery(&request); err != nil {
			// c.String(http.StatusBadRequest, "Query parameters error: "+err.Error())
			// return
		}

		logger.Logger.Info("Making a request", "request body", request)

		res, err, resp := callFunc(request)
		if err != nil {
			status := http.StatusInternalServerError
			if resp != nil {
				status = resp.StatusCode()
			}
			switch err.Code {
			case "ERR_BAD_REQUEST":
				status = http.StatusBadRequest
			case "ERR_CONNECTION":
				status = http.StatusBadGateway
			}
			c.JSON(status, err)
			return
		}

		logger.Logger.Info("Response: ", "status code", resp.StatusCode(), "Content-type", resp.Header().Get("Content-Type"))
		if strings.Contains(resp.Header().Get("Content-Type"), "text/plain") {
			c.String(resp.StatusCode(), resp.String())
		} else {
			c.IndentedJSON(resp.StatusCode(), res)
		}
	}
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // Adjust this for production
	},
}

func WebSocketProxyHandler(client *resty.Client, targetPath string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Upgrade client connection to WebSocket
		clientConn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			c.String(http.StatusInternalServerError, "Failed to upgrade to WebSocket")
			return
		}
		defer clientConn.Close()

		// Create WebSocket connection to target server
		targetURL := client.BaseURL + targetPath
		targetURL = strings.Replace(targetURL, "http://", "ws://", 1)
		targetURL = strings.Replace(targetURL, "https://", "wss://", 1)

		// Add query params if needed
		if c.Request.URL.RawQuery != "" {
			targetURL += "?" + c.Request.URL.RawQuery
		}

		targetConn, _, err := websocket.DefaultDialer.Dial(targetURL, nil)
		if err != nil {
			c.String(http.StatusBadGateway, "Failed to connect to target WebSocket")
			return
		}
		defer targetConn.Close()

		// Start proxying messages in both directions
		errChan := make(chan error, 2)

		go func() {
			for {
				msgType, msg, err := clientConn.ReadMessage()
				if err != nil {
					errChan <- err
					return
				}
				if err := targetConn.WriteMessage(msgType, msg); err != nil {
					errChan <- err
					return
				}
			}
		}()

		go func() {
			for {
				msgType, msg, err := targetConn.ReadMessage()
				if err != nil {
					errChan <- err
					return
				}
				if err := clientConn.WriteMessage(msgType, msg); err != nil {
					errChan <- err
					return
				}
			}
		}()

		// Wait for an error from either direction
		<-errChan
	}
}

func (h *Handler) Error(c *gin.Context, status int, code string, message string, fields map[string]string) {
	c.JSON(status, models.Error{
		Code:    code,
		Message: message,
		Fields:  fields,
	})
}
