package di

import (
	"github.com/EgorYolkin/middLLMware/internal/config"
	ollamahandler "github.com/EgorYolkin/middLLMware/internal/controller/rest/handler/ollama_handler"
	statushandler "github.com/EgorYolkin/middLLMware/internal/controller/rest/handler/status_handler"
	"github.com/EgorYolkin/middLLMware/internal/ollama"
	"github.com/EgorYolkin/middLLMware/internal/plugin"
)

type App struct {
	Config   *config.Config
	Handlers Handlers

	PluginManager plugin.PluginManager
	OllamaClient  ollama.OllamaClient
}

type Handlers struct {
	StatusHandler *statushandler.StatusHandler
	OllamaHandler *ollamahandler.OllamaHandler
}
