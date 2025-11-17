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

	loggerConfig := logger.LoggerConfig{
		Level:           cfg.Logger.Level,
		Directory:       cfg.Logger.Directory,
		TimestampFormat: cfg.Logger.TimestampFormat,
		Format:          cfg.Logger.Format,
		EnableConsole:   cfg.Logger.EnableConsole,
		EnableFile:      cfg.Logger.EnableFile,
	}
	logger.InitLogger(loggerConfig)
	logger.Log.Info("Logger initialized")

	cfgLoader := config.NewConfigLoader()
	cfgLoader.Watch(func(newCfg *config.Config) {
		// TODO: implement config hot-reload
		_ = newCfg
	})

	app, err := di.NewApp(cfg)
	if err != nil {
		log.Fatal(err)
	}
	fiberApp := fiber.New()

	logger.Log.Info("Starting server...")

	logger.Log.Info("Registering middlewares")
	registerMiddleware(fiberApp)
	logger.Log.Info("Middleware registered")

	logger.Log.Info("Registering routes")
	registerRoutes(fiberApp, app.Handlers)
	logger.Log.Info("Routes registered")

	addrStr := fmt.Sprintf(":%d", cfg.Server.Port)

	log.Fatal(
		fiberApp.Listen(addrStr),
	)
}

func registerMiddleware(app *fiber.App) {
	app.Use(requestidmiddleware.RequestIDMiddleware())
}

func registerRoutes(
	app *fiber.App,
	handlers di.Handlers,
) {
	app.Get("/status", handlers.StatusHandler.GetStatus)

	app.Get("/health", handlers.OllamaHandler.GetHealth)
	app.Get("/models", handlers.OllamaHandler.GetModels)

	// Ollama API compatible endpoints
	app.Post("/api/chat", handlers.OllamaHandler.HandleChat)
	app.All("/api/*", handlers.OllamaHandler.HandleProxy)
}
