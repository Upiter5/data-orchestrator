package main

import (
	"data-orchestrator/internal/api/routes"
	"data-orchestrator/internal/config"
	"data-orchestrator/internal/logger"

	"github.com/joho/godotenv"
)

func main() {
	logger.InitLogger()

	err := godotenv.Load()
	if err != nil {
		logger.Logger.Error("Error loading .env file")
	}

	cfg := config.NewConfig()
	cfg.Init()

	router := routes.SetupRoutes(cfg)
	if cfg.Debug {
		router.Run("localhost:8080")
	} else {
		router.Run(":9000")
	}
}
