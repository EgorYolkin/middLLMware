package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewConfig(t *testing.T) {
	config := NewConfig()
	assert.Equal(t, config.Server.Port, 8080)
	assert.Equal(t, config.Ollama.URL, "http://localhost:11434")
	assert.Equal(t, config.Plugins, []PluginConfig{
		{Name: "system-prompt", Enabled: true, Config: SystemPromptConfig{Prompt: "You are a helpful assistant."}},
	})
}

