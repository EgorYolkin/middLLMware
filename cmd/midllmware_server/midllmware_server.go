package main

import (
	"fmt"
	"log"

	"github.com/EgorYolkin/middLLMware/internal/config"
	requestidmiddleware "github.com/EgorYolkin/middLLMware/internal/controller/rest/middleware/request_id_middleware"
	"github.com/EgorYolkin/middLLMware/internal/di"
	"github.com/EgorYolkin/middLLMware/pkg/logger"
	"github.com/gofiber/fiber/v2"
)

func main() {
	cfg := config.NewConfig()

	fmt.Println(cfg)

	cfgLoader := config.NewConfigLoader()
	cfgLoader.Watch(func(cfg *config.Config) {
		cfg = cfg
	})

	app, err := di.NewApp(cfg)
	if err != nil {
		log.Fatal(err)
	}
	fiberApp := fiber.New()

	loggerConfig := logger.LoggerConfig{
		Level:           cfg.Logger.Level,
		Directory:       cfg.Logger.Directory,
		TimestampFormat: cfg.Logger.TimestampFormat,
		Format:          cfg.Logger.Format,
		EnableConsole:   cfg.Logger.EnableConsole,
		EnableFile:      cfg.Logger.EnableFile,
	}
	logger := logger.NewLogger(loggerConfig)
	logger.Info("Logger initialized")

	logger.Info("Starting server...")

	logger.Info("Registering middlewares")
	registerMiddleware(fiberApp)
	logger.Info("Middleware registered")

	logger.Info("Registering routes")
	registerRoutes(fiberApp, app.Handlers)
	logger.Info("Routes registered")

	addrStr := fmt.Sprintf(":%d", cfg.Server.Port)

	log.Fatal(
		fiberApp.Listen(addrStr),
	)
}

func registerMiddleware(app *fiber.App) {
	app.Use(requestidmiddleware.RequestIDMiddleware())
}

func registerRoutes(app *fiber.App, handlers di.Handlers) {
	app.Get("/status", handlers.StatusHandler.GetStatus)
	app.Get("/ollama/status", handlers.OllamaHandler.GetOllamaStatus)
}
