package config

import (
	"fmt"

	"github.com/fsnotify/fsnotify"
	"github.com/kirsle/configdir"
	"github.com/spf13/viper"
)

type ConfigLoader struct {
	viper *viper.Viper
}

func (l *ConfigLoader) Watch(callback func(*Config)) error {
	l.viper.OnConfigChange(func(e fsnotify.Event) {
		var cfg Config
		if err := l.viper.Unmarshal(&cfg); err != nil {
			// Log error but don't crash
			return
		}
		callback(&cfg)
	})

	l.viper.WatchConfig()
	return nil
}

func getSystemConfigPath() string {
	configPath := configdir.LocalConfig("middllmware")
	configdir.MakePath(configPath)
	fmt.Println(configPath)
	return configPath
}

func setDefaults(v *viper.Viper) {
	v.SetDefault("server.port", 8000)
	v.SetDefault("ollama.url", "http://localhost:11434")
	v.SetDefault("logger.level", "info")
	v.SetDefault("logger.directory", "logs")
	v.SetDefault("logger.timestamp_format", "2006-01-02 15:04:05")
	v.SetDefault("logger.format", "json")
	v.SetDefault("logger.enable_console", false)
	v.SetDefault("logger.enable_file", true)
	v.SetDefault("plugins", []PluginConfig{
		{Name: "system-prompt", Enabled: true, Config: SystemPromptConfig{Prompt: "You are a helpful assistant."}},
	})
}
