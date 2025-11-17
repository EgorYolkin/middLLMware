package di

import (
	"errors"

	"github.com/EgorYolkin/middLLMware/internal/config"
	ollamahandler "github.com/EgorYolkin/middLLMware/internal/controller/rest/handler/ollama_handler"
	statushandler "github.com/EgorYolkin/middLLMware/internal/controller/rest/handler/status_handler"
	"github.com/EgorYolkin/middLLMware/internal/ollama"
	"github.com/EgorYolkin/middLLMware/internal/plugin"
	"github.com/EgorYolkin/middLLMware/pkg/logger"
	loggerplugin "github.com/EgorYolkin/middLLMware/pkg/plugins/logger_plugin"
	systempromptplugin "github.com/EgorYolkin/middLLMware/pkg/plugins/system_prompt_plugin"
)

func NewApp(cfg *config.Config) (*App, error) {
	if cfg == nil {
		return nil, errors.New("config is required")
	}

	pluginManager := plugin.NewManager()

	// Register built-in plugins
	systemPromptPlugin := systempromptplugin.New()
	loggerPlugin := loggerplugin.New()

	pluginManager.AddPlugin(systemPromptPlugin)
	pluginManager.AddPlugin(loggerPlugin)

	// Initialize plugins with config
	pluginConfigs := map[string]map[string]interface{}{
		"system_prompt": {
			"default_prompt": "You are a helpful assistant.",
			"override_mode":  "prepend",
		},
		"logger": {
			"log_requests":  true,
			"log_responses": true,
			"log_timing":    true,
		},
	}

	if err := pluginManager.InitAll(pluginConfigs); err != nil {
		logger.Log.WithError(err).Error("Failed to initialize plugins")
		return nil, err
	}

	pluginAdapter := plugin.NewAdapter(pluginManager)

	ollamaClient := ollama.NewOllamaClient(&cfg.Ollama)
	ollamaProxy := ollama.NewProxy(ollamaClient, cfg.Ollama.URL, pluginAdapter)

	handlers := Handlers{
		StatusHandler: statushandler.NewStatusHandler(),
		OllamaHandler: ollamahandler.NewOllamaHandler(ollamaProxy),
	}

	return &App{
		Config:   cfg,
		Handlers: handlers,

		PluginManager: pluginManager,
		OllamaClient:  ollamaClient,
	}, nil
}
