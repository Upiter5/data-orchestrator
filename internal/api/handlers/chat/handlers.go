package chat

import "github.com/gin-gonic/gin"

// RegisterHandlers настраивает маршруты с использованием Gin
func RegisterHandlers(router *gin.Engine) {
	// Регистрация обработчиков из session.go
	router.POST("/chat/uploadSession", UploadSessionHandler)
	router.POST("/chat/getSession", GetSessionHandler)

	// Регистрация обработчика из chat.go
	router.POST("/chat/receiveMessage", ReceiveMessageHandler)
}
