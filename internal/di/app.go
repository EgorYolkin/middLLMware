package di

import (
	"errors"

	"github.com/EgorYolkin/middLLMware/internal/config"
	statushandler "github.com/EgorYolkin/middLLMware/internal/controller/rest/handler/status_handler"
	"github.com/EgorYolkin/middLLMware/internal/ollama"
	"github.com/EgorYolkin/middLLMware/internal/plugin"
)

func NewApp(cfg *config.Config) (*App, error) {
	if cfg == nil {
		return nil, errors.New("config is required")
	}

	pluginManager := plugin.NewManager()
	ollamaClient := ollama.NewOllamaClient(cfg.Ollama.URL)

	handlers := Handlers{
		StatusHandler: statushandler.NewStatusHandler(),
	}

	return &App{
		Config:   cfg,
		Handlers: handlers,

		PluginManager: pluginManager,
		OllamaClient:  ollamaClient,
	}, nil
}
