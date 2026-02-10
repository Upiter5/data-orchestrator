package routes

import (
	integrationsHandlers "data-orchestrator/internal/api/handlers/integrations"
	l1Handlers "data-orchestrator/internal/api/handlers/l1"
	handlers "data-orchestrator/internal/api/handlers/l3"
	operatorsHandlers "data-orchestrator/internal/api/handlers/operators"
	taskHandlers "data-orchestrator/internal/api/handlers/tasks"
	"data-orchestrator/internal/config"

	docs "data-orchestrator/cmd/docs"

	"github.com/gin-gonic/gin"
	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func SetupRoutes(config *config.Config) *gin.Engine {
	router := gin.Default()
	docs.SwaggerInfo.BasePath = "/api/v1"
	v1 := router.Group("/api/v1")

	{
		// chat := v1.Group("/chat")
		// {
		// 	chat.POST("/input", inputHandlers.NewChatHandler(config).ChatInputHandler)
		// }

		// telephone := v1.Group("/telephone")
		// {
		// 	telephone.POST("/input", inputHandlers.NewTelephoneHandler(config).TelephoneInputHandler)
		// }

		integrations := v1.Group("/integrations")
		ih := integrationsHandlers.NewIntegrationsHandler(config)
		{
			base := integrations.Group("/base")
			{
				base.GET("/whatsapp", ih.CreateBaseIntegrationWhatsappHandler)
				base.GET("/telegram-userbot", ih.CreateBaseIntegrationTelegramHandler)

			}
			notifier := integrations.Group("/notifier")
			{
				notifier.GET("/telegram", ih.CreateNotifierIntegrationTelegramHandler)
			}

		}

		operator := v1.Group("/operator")
		integrationsOp := operator.Group("/integrations")
		ihOp := operatorsHandlers.NewIntegrationsOperatorHandler(config)
		{

			integrationsOp.POST("/bitrix/lead", ihOp.CreateBitrixLeadHandler())

		}

		tasks := v1.Group("/tasks")
		th := taskHandlers.NewTasksHandler(config)
		{
			tasks.POST("/:task_id/accept", th.AcceptTaskHandler)
			tasks.POST("/:task_id/finish", th.FinishTaskHandler)
		}
		funnels := v1.Group("/funnels")
		{
			funnels.POST("/:funnel_id/activate", th.ActivateFunnelHandler)
			funnels.POST("/:funnel_id/deactivate", th.DeactivateFunnelHandler)
		}

		l3 := v1.Group("")
		tch := handlers.NewTextCoreHandler(config)
		{
			textCore := l3.Group("/text-core")
			{
				textCore.POST("/generate-script", tch.GenerateScriptPartsHandler())
				textCore.POST("/generate-script/compose", tch.ComposeScriptHandler())
				textCore.POST("/text/generate", tch.GenerateTextMessageHandler())
				textCore.POST("/summary", tch.CreateSummaryHandler())
			}
		}

		operators := v1.Group("")
		{
			userOperator := operators.Group("/user-operator")
			uoh := operatorsHandlers.NewUserOperatorHandler(config)
			{
				userOperator.POST("/login", uoh.LoginHandler())

				users := userOperator.Group("/users")
				{
					users.GET("", uoh.GetUsersHandler())
					users.GET("/:user_id", uoh.GetUserByIDHandler())
					users.POST("", uoh.CreateUserHandler())
					users.PUT("/:user_id", uoh.EditUserByIDHandler())

					users.GET("/:user_id/plan", uoh.GetUserActivePlanHandler())
					users.PUT("/:user_id/plan", uoh.ApplyPlanToUserHandler())

					users.POST("/:user_id/plan/consume", uoh.ConsumePlanHandler())
				}

				plans := userOperator.Group("/plans")
				{
					plans.GET("", uoh.GetPlansHandler())
					plans.GET("/:plan_id", uoh.GetPlanByIDHandler())
				}
			}

			funnelOperator := operators.Group("/funnel-operator")
			{
				funnels := funnelOperator.Group("/funnels")
				foh := operatorsHandlers.NewFunnelOperatorHandler(config)
				{
					funnels.GET("", foh.GetFunnelsHandler())
					funnels.POST("", foh.CreateFunnelHandler())
					funnels.GET("/:funnel_id", foh.GetFunnelByIDHandler())
					funnels.PUT("/:funnel_id", foh.EditFunnelHandler())
					funnels.DELETE("/:funnel_id", foh.DeleteFunnelHandler())

					funnels.POST("/:funnel_id/activate", foh.ActivateFunnelHandler())
					funnels.POST("/:funnel_id/deactivate", foh.DeactivateFunnelHandler())

					funnels.GET("/:funnel_id/free-connections", foh.GetFunnelFreeConnectionsHandler())

				}

				stages := funnelOperator.Group("/stages")
				{
					stages.GET("", foh.GetStagesHandler())
					stages.POST("", foh.CreateStageHandler())
					stages.GET("/:stage_id", foh.GetStageByIDHandler())
					stages.PUT("/:stage_id", foh.EditStageHandler())
					stages.DELETE("/:stage_id", foh.DeleteStageHandler())

					connections := stages.Group("/:stage_id/next")
					{
						connections.DELETE("", foh.DisconnectStageHandler())
						connections.PATCH("", foh.ConnectStageHandler())
					}

					integrations := stages.Group("/:stage_id/notifiers")
					{
						integrations.GET("", foh.GetStageNotifierIntegrationConnectionsHandler())
						integrations.POST("", foh.ConnectNotifierIntegrationToStageHandler())
						integrations.DELETE("", foh.DisconnectNotifierIntegrationFromStageHandler())
					}

					scripts := stages.Group("/:stage_id/script")
					{
						scripts.GET("", foh.GetStageScriptHandler())
						scripts.PUT("", foh.UpdateStageScriptHandler())
						scripts.POST("/regenerate", foh.RegenerateStageScriptHandler)
					}
				}
			}

			schedulerOperator := operators.Group("/scheduler-operator")
			{
				tasks := schedulerOperator.Group("/tasks")
				{
					tasks.GET("", operatorsHandlers.NewSchedulerOperatorHandler(config).GetTasksHandler())
					tasks.POST("", operatorsHandlers.NewSchedulerOperatorHandler(config).CreateTaskHandler())
					tasks.GET("/:task_id", operatorsHandlers.NewSchedulerOperatorHandler(config).GetTaskByIDHandler())
					tasks.PUT("/:task_id", operatorsHandlers.NewSchedulerOperatorHandler(config).EditTaskHandler())
					tasks.DELETE("/:task_id", operatorsHandlers.NewSchedulerOperatorHandler(config).DeleteTaskHandler())
				}

				clients := schedulerOperator.Group("/clients")
				{
					clients.GET("", operatorsHandlers.NewSchedulerOperatorHandler(config).GetClientsByUserIDHandler())
					clients.POST("", operatorsHandlers.NewSchedulerOperatorHandler(config).CreateClientHandler())
					clients.GET("/:client_id", operatorsHandlers.NewSchedulerOperatorHandler(config).GetClientByIDHandler())
					clients.PUT("/:client_id", operatorsHandlers.NewSchedulerOperatorHandler(config).EditClientHandler())
					clients.DELETE("/:client_id", operatorsHandlers.NewSchedulerOperatorHandler(config).DeleteClientHandler())
				}

				contacts := schedulerOperator.Group("/contacts")
				{
					contacts.GET("", operatorsHandlers.NewSchedulerOperatorHandler(config).GetContactsByClientIDHandler())
					contacts.POST("", operatorsHandlers.NewSchedulerOperatorHandler(config).CreateContactHandler())
					contacts.GET("/:contact_id", operatorsHandlers.NewSchedulerOperatorHandler(config).GetContactByIDHandler())
					contacts.PUT("/:contact_id", operatorsHandlers.NewSchedulerOperatorHandler(config).EditContactHandler())
					contacts.DELETE("/:contact_id", operatorsHandlers.NewSchedulerOperatorHandler(config).DeleteContactHandler())
				}

				queue := schedulerOperator.Group("/queue")
				{
					queue.GET("", operatorsHandlers.NewSchedulerOperatorHandler(config).GetScheduledTaskHandler())
					queue.POST("/:task_id/accept", operatorsHandlers.NewSchedulerOperatorHandler(config).AcceptTaskByIDHandler())
					queue.POST("/:task_id/complete", operatorsHandlers.NewSchedulerOperatorHandler(config).CompleteTaskByIDHandler())
					queue.POST("/:task_id/reschedule", operatorsHandlers.NewSchedulerOperatorHandler(config).RescheduleTaskByIDHandler())
					queue.POST("/:task_id/start", operatorsHandlers.NewSchedulerOperatorHandler(config).StartTaskByIDHandler())
					queue.POST("/:task_id/fail", operatorsHandlers.NewSchedulerOperatorHandler(config).FailTaskByIDHandler())
				}
			}

			integrationsOperator := operators.Group("/integrations-operator")
			ioh := operatorsHandlers.NewIntegrationsOperatorHandler(config)
			{
				baseIntegrations := integrationsOperator.Group("/base")
				{
					baseIntegrations.GET("", ioh.GetBaseIntegrationsByUserIDHandler())
					baseIntegrations.DELETE("/:base_integration_id", ioh.DeleteBaseIntegrationHandler())
					baseIntegrations.GET("/:base_integration_id", ioh.GetBaseIntegrationByIDHandler())

					baseIntegrations.GET("/telegram-userbot", ioh.GetBaseIntegrationTelegramUserbotHandler())
					baseIntegrations.POST("/telegram-userbot", ioh.CreateBaseIntegrationTelegramUserbotHandler())
					baseIntegrations.PUT("/telegram-userbot", ioh.EditBaseIntegrationTelegramUserbotHandler())
					baseIntegrations.DELETE("/telegram-userbot", ioh.DeleteBaseIntegrationTelegramUserbotHandler()) // Deprecated

					baseIntegrations.GET("/whatsapp", ioh.GetBaseIntegrationWhatsAppHandler())
					baseIntegrations.POST("/whatsapp", ioh.CreateBaseIntegrationWhatsAppHandler())
					baseIntegrations.PUT("/whatsapp", ioh.EditBaseIntegrationWhatsAppHandler())
					baseIntegrations.DELETE("/whatsapp", ioh.DeleteBaseIntegrationWhatsAppHandler()) // Deprecated

					baseIntegrations.GET("/waba", ioh.GetBaseIntegrationWABAHandler())
					baseIntegrations.POST("/waba", ioh.CreateBaseIntegrationWABAHandler())
					baseIntegrations.PUT("/waba", ioh.EditBaseIntegrationWABAHandler())
					baseIntegrations.DELETE("/waba", ioh.DeleteBaseIntegrationWABAHandler()) // Deprecated

					baseIntegrations.GET("/telephone", ioh.GetBaseIntegrationsTelephoneHandler())
					baseIntegrations.POST("/telephone", ioh.CreateBaseIntegrationTelephoneHandler())
					baseIntegrations.PUT("/:base_integration_id/telephone", ioh.EditBaseIntegrationTelephoneHandler())

					baseIntegrations.GET("/:base_integration_id/telegram-bot", ioh.GetBaseIntegrationTelegramBotHandler())
					baseIntegrations.POST("/:base_integration_id/telegram-bot", ioh.CreateBaseIntegrationTelegramBotHandler())

					baseIntegrations.POST("/emailsender", ioh.CreateBaseIntegrationEmailSenderHandler())
					baseIntegrations.GET("/emailsender", ioh.GetBaseIntegrationsEmailSenderHandler())
					baseIntegrations.GET("/emailsender/:base_integration_id", ioh.GetBaseIntegrationEmailSenderByIDHandler())
					baseIntegrations.PUT("/emailsender/:base_integration_id", ioh.EditBaseIntegrationEmailSenderHandler())
				}

				notifierIntegrations := integrationsOperator.Group("/notifier")
				{
					notifierIntegrations.GET("", ioh.GetNotifierIntegrationsHandler())
					notifierIntegrations.DELETE("/:notifier_integration_id", ioh.DeleteNotifierIntegrationHandler())
					notifierIntegrations.GET("/:notifier_integration_id", ioh.GetNotifierIntegrationByIDHandler())

					notifierIntegrations.GET("/telegram", ioh.GetNotifierIntegrationsTelegramHandler())
					notifierIntegrations.POST("/telegram", ioh.CreateNotifierIntegrationTelegramHandler())
				}
			}

			textOperator := operators.Group("/text-operator")
			{
				detalization := textOperator.Group("/detalization")
				{
					detalization.GET("", operatorsHandlers.NewTextOperatorHandler(config).GetDetalizationByClientAndStageHandler())
					detalization.GET("/:detalization_id", operatorsHandlers.NewTextOperatorHandler(config).GetDetalizationByIDHandler())
					detalization.POST("", operatorsHandlers.NewTextOperatorHandler(config).AddMessageHandler())
				}

				dialogs := textOperator.Group("/dialogs/:task_id")
				{
					dialogs.GET("", operatorsHandlers.NewTextOperatorHandler(config).GetDialogByIDHandler())
					dialogs.POST("", operatorsHandlers.NewTextOperatorHandler(config).AddMessagesHandler())
				}
			}

			whatsappMaster := operators.Group("/whatsapp-master")
			{
				whatsappMaster.POST("/new_integration", l1Handlers.NewWhatsAppHandler(config).NewIntegrationHandler())
				whatsappMaster.DELETE("/remove_integration/:phone_number", l1Handlers.NewWhatsAppHandler(config).RemoveIntegrationHandler())

				whatsappMaster.POST("/start_integration/:phone_number", l1Handlers.NewWhatsAppHandler(config).StartIntegrationHandler())
				whatsappMaster.POST("/stop_integration/:phone_number", l1Handlers.NewWhatsAppHandler(config).StopIntegrationHandler())

				whatsappMaster.GET("/login_integration/:phone_number", l1Handlers.NewWhatsAppHandler(config).LoginIntegrationHandler())

				whatsappMaster.GET("/worker/integration_count", l1Handlers.NewWhatsAppHandler(config).GetIntegrationCountHandler())

				whatsappMaster.POST("/receive", l1Handlers.NewWhatsAppHandler(config).ReceiveMessageHandler())
			}

			// WABA (Business WhatsApp Cloud API) bridge
			telephony := operators.Group("/integration")
			{
				telephony.POST("/incoming-call_start", l1Handlers.NewTelephonyHandler(config).IncomingCallStartHandler())
				telephony.POST("/incoming-call_finish", l1Handlers.NewTelephonyHandler(config).IncomingCallFinishHandler())
				telephony.POST("/give-me-trunks", l1Handlers.NewTelephonyHandler(config).GiveMeTrunksHandler())
			}
			waba := v1.Group("/waba")
			{

				h := l1Handlers.NewWabaHandler(config)
				integration := waba.Group("/integration")
				{
					check := integration.Group("/check")
					{
						check.POST("/waba-api-key", h.CheckWabaApiKeyHandler())
						check.POST("/whatsapp-business-account-id", h.CheckWhatsappBusinessAccountIdHandler())
					}
					integration.POST("/value/templates", h.GetAllTemplatesHandler())
					integration.POST("/value/phones", h.GetAllPhonesHandler())
					integration.POST("/cert/register", h.RegisterCertHandler())
					integration.POST("/webhook/generate-metadata", h.GenerateWebhookMetadataHandler())
				}

				chat := waba.Group("/chat")
				{
					chat.POST("/send-first-template-message", h.SendFirstTemplateMessageHandler())
					chat.POST("/send-text-message", h.SendTextMessageHandler())
				}

				wh := waba.Group("/whatsapp")
				{
					wh.POST("/webhook-registration-success", h.WebhookRegistrationSuccessHandler())
					wh.POST("/receive", h.ReceiveMessageHandler())
				}

				wh = waba.Group("/ui")
				{
					wh.POST("/get-contacts", h.GetContactsHandler())
					wh.POST("/get-dialogs", h.GetDialogsHandler())
				}

				telephony := operators.Group("/telephony")
				{
					telephony.POST("/incoming_call_start", l1Handlers.NewTelephonyHandler(config).IncomingCallStartHandler())
					telephony.POST("/incoming_call_finish", l1Handlers.NewTelephonyHandler(config).IncomingCallFinishHandler())
					telephony.POST("/give_me_trunks", l1Handlers.NewTelephonyHandler(config).GiveMeTrunksHandler())
					telephony.POST("/complete", l1Handlers.NewTelephonyHandler(config).CompleteCallHandler())
					telephony.POST("/receive", l1Handlers.NewTelephonyHandler(config).ReceiveCallHandler())
				}
			}
			emailsender := operators.Group("/emailsender")
			{
				emailsender.POST("/send-email", l1Handlers.NewEmailSenderHandler(config).SendEmailHandler())
				emailsender.POST("/check-incoming", l1Handlers.NewEmailSenderHandler(config).CheckEmailsHandler())
			}
		}
	}

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerfiles.Handler))
	return router
}
