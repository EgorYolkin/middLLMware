package systempromptplugin

import (
	"github.com/EgorYolkin/middLLMware/internal/plugin"
	"github.com/EgorYolkin/middLLMware/pkg/logger"
)

type SystemPromptPlugin struct {
	name     string
	version  string
	priority int
	enabled  bool
	config   Config
}

type Config struct {
	DefaultPrompt string `json:"default_prompt"`
	OverrideMode  string `json:"override_mode"` // "append", "prepend", "replace"
}

func New() *SystemPromptPlugin {
	return &SystemPromptPlugin{
		name:     "system_prompt",
		version:  "1.0.0",
		priority: 10, // High priority = runs early
		enabled:  true,
		config: Config{
			DefaultPrompt: "You are a helpful AI assistant.",
			OverrideMode:  "prepend",
		},
	}
}

func (p *SystemPromptPlugin) Name() string {
	return p.name
}

func (p *SystemPromptPlugin) Version() string {
	return p.version
}

func (p *SystemPromptPlugin) Priority() int {
	return p.priority
}

func (p *SystemPromptPlugin) Enabled() bool {
	return p.enabled
}

func (p *SystemPromptPlugin) Init(config map[string]interface{}) error {
	if prompt, ok := config["default_prompt"].(string); ok && prompt != "" {
		p.config.DefaultPrompt = prompt
	}
	if mode, ok := config["override_mode"].(string); ok && mode != "" {
		p.config.OverrideMode = mode
	}

	logger.Log.WithFields(map[string]interface{}{
		"plugin": p.Name(),
		"prompt": p.config.DefaultPrompt,
		"mode":   p.config.OverrideMode,
	}).Info("System prompt plugin initialized")

	return nil
}

func (p *SystemPromptPlugin) Shutdown() error {
	logger.Log.WithField("plugin", p.Name()).Info("System prompt plugin shutdown")
	return nil
}

func (p *SystemPromptPlugin) ProcessRequest(ctx *plugin.PluginContext, req *plugin.ChatRequest) (*plugin.ChatRequest, error) {
	// Apply system prompt based on override mode
	switch p.config.OverrideMode {
	case "replace":
		req.SystemMsg = p.config.DefaultPrompt

	case "prepend":
		if req.SystemMsg != "" {
			req.SystemMsg = p.config.DefaultPrompt + "\n\n" + req.SystemMsg
		} else {
			req.SystemMsg = p.config.DefaultPrompt
		}

	case "append":
		if req.SystemMsg != "" {
			req.SystemMsg = req.SystemMsg + "\n\n" + p.config.DefaultPrompt
		} else {
			req.SystemMsg = p.config.DefaultPrompt
		}
	}

	logger.Log.WithFields(map[string]interface{}{
		"plugin":     p.Name(),
		"request_id": ctx.RequestID,
		"mode":       p.config.OverrideMode,
	}).Debug("System prompt applied")

	return req, nil
}

func (p *SystemPromptPlugin) ProcessResponse(ctx *plugin.PluginContext, resp *plugin.ChatResponse) (*plugin.ChatResponse, error) {
	// No response processing needed
	return resp, nil
}

func (p *SystemPromptPlugin) ProcessStream(ctx *plugin.PluginContext, chunk []byte) ([]byte, error) {
	// No streaming processing needed
	return chunk, nil
}

// Ensure SystemPromptPlugin implements Plugin interface
var _ plugin.Plugin = (*SystemPromptPlugin)(nil)
