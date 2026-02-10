# Data Orchestrator

Project structure inspired by https://github.com/francisco3ferraz/go-nuts

# Project structure

```
├───cmd: Main application
│   └───docs: Swagger UI docs
└───internal
    ├───api
    │   ├───handlers: All API handlers
    │   │   ├───input: Client input receival handlers (eg. new message in chat)
    │   │   └───integrations: Integration handlers for L2 and L3 communication
    │   ├───middleware
    │   ├───models: JSON models for communication with each layer
    │   │   ├───L1
    │   │   ├───L2
    │   │   ├───L3
    │   │   └───L4
    │   └───routes: Connection of handlers to their REST API names
    ├───config: All constants, like base urls for every service
    ├───logger: Logger with slog lib.
    └───services: Classes for communication with other layer services
        ├───L1: Outer layer services (Chats, Telephony, etc)
        ├───L2: Operator services (DB actions and such)
        └───L3: Core services (AI, generation, etc)
```

# Поведение прокси

Все обработчики в каталоге `internal/api/handlers/operators` являются прокси для соответствующих сервисов в каталоге `internal/services/L2`. Они получают запрос, вызывают соответствующий сервис и возвращают ответ.

Обработчики должны создаваться с помощью функции `handlers.ProxyHandler`. Все входные данные должны быть привязаны к структуре запроса, будь то путь, запрос или данные JSON. Каждый обработчик должен вызывать соответствующий метод сервиса и возвращать ответ.

Все методы для сервисов в каталоге `internal/services/L2` должны создаваться с помощью функции `services.RestCall`.

Пример настройки прокси:

1. Создайте структуры запроса и ответа для конечной точки. Чтобы скрыть параметры URI и запроса из тела JSON-запроса в документации Swagger, используйте тег `json:"-"`.
```go
// models/L2/user-operator/resources.go
type AdjustResourcesRequest struct {
	UserID       string `json:"-" uri:"user_id"`
	ResourceType string `json:"resource_type" enums:"MESSAGE,MINUTE"`
	Amount       string `json:"amount" default:"0.00"`
}

type AdjustResourcesResponse struct {
	UpdatedAmount string `json:"updated_amount" default:"0.00"`
}
```

2. Создайте новый метод обслуживания для конечной точки (мы делаем это для того, чтобы эта конечная точка могла находиться в обработчиках, не являющихся прокси-серверами)
```go
// services/L2/user.go -> AdjustUserResources
func (s *UserOperatorService) AdjustUserResources(data userModels.AdjustResourcesRequest) (
	*userModels.AdjustResourcesResponse, *resty.Response, error,
) {
	return services.RestCall[
		userModels.AdjustResourcesRequest, userModels.AdjustResourcesResponse,
	](s.Client, http.MethodPost, "/api/v1/resources/"+data.UserID, data)
}
```

3. Создайте новый обработчик для конечной точки
```go
// handlers/operators/user.go -> AdjustUserResourcesHandler
func (h *UserOperatorHandler) AdjustUserResourcesHandler() gin.HandlerFunc {
	return handlers.ProxyHandler(func(req userModels.AdjustResourcesRequest) (
		*userModels.AdjustResourcesResponse, *resty.Response, error,
	) {
		service := services_l2.NewUserOperatorService(h.Config)
		return service.AdjustUserResources(req)
	})
}
```

4. Подключить созданный прокси-обработчик к маршрутизатору
```go
// routes/api.go
v1 := router.Group("/api/v1")
userOperator := v1.Group("/user-operator")
userOperator.POST("/resources/:user_id", operatorsHandlers.NewUserOperatorHandler(config).AdjustUserResourcesHandler())
```

## Мотивация

Когда L1 получает входные данные от клиента, он должен отправить их в DataOrchestrator через конечные точки `POST input/chat` или `POST input/telephone`.

Затем DataOrchestrator проходит по всем сервисам и определяет дальнейшее действие. Желательно, чтобы все сервисы L1 имели конечную точку `POST /send`, принимающую `TextOutput`, которая определяет сообщение, отправляемое сервисом клиенту.

### Чат

В качестве примера рассмотрим Telegram:

1. Бот Telegram получает сообщение от клиента с `{id}`
2. TelegramIntermediate (L1) вызывает `POST input/chat` с `TextInput{id, message, etc}`
3. DataOrchestrator получает эти данные
4. DataOrchestrator вызывает UserOperator (L2) для получения ресурсов пользователя `{id}`.
5. Затем он проверяет, достаточно ли у пользователя сообщений (хотя бы 1) для генерации ответа. Если их недостаточно, возвращается ошибка 402 Payment Required.
6. DataOrchestrator вызывает IntegrationsOperator (L2), чтобы найти интеграцию Telegram для пользователя `{id}`.
7. DataOrchestrator вызывает TextOperator (L2) для записи клиентского `message` в базу данных для соответствующего `integration_id`.
8. **DataOrchestrator возвращает код 201 Created в TelegramIntermediate (L1)**.

9. DataOrchestrator вызывает TextCore (L3) для генерации ответа, предоставляя историю диалога, полученную от TextOperator.
10. DataOrchestrator вызывает TelegramOperator (L2) по команде `POST /send` для отправки ответа клиенту.

### Общая структура

- Когда L1 получает какие-либо входные данные от пользователя, они должны быть отформатированы и отправлены в DataOrchestrator через конечные точки `POST input/chat` или `POST input/telephone` с моделью `TextInput`.
- Любая конечная точка, относящаяся к интеграции, должна начинаться с `/integrations/[SERVICE_NAME]`. Например, интеграция с WhatsApp должна получать свои интеграции с помощью `GET /integrations/whatsapp/{uuid}`.
- Любая конечная точка, специфичная для ядра/оператора, обычно должна следовать схожему формату: `/operator/[ИМЯ_ОПЕРАТОРА]` или `/core/[ИМЯ_ЯДРА]`.