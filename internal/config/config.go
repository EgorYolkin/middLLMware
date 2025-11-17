package config

import "github.com/spf13/viper"

func NewConfig() *Config {
	return &Config{
		Server: ServerConfig{
			Port: 8000,
		},
		Ollama: OllamaConfig{
			URL: "http://localhost:11434",
		},
		Plugins: []PluginConfig{
			{Name: "system-prompt", Enabled: true, Config: SystemPromptConfig{Prompt: "You are a helpful assistant."}},
		},
		Logger: LoggerConfig{
			Level:           "debug",
			Directory:       "logs",
			TimestampFormat: "2006-01-02 15:04:05",
			Format:          "json",
			EnableConsole:   true,
			EnableFile:      true,
		},
	}
}

func NewConfigLoader() *ConfigLoader {
	v := viper.New()

	v.SetConfigName("config")
	v.SetConfigType("yaml")

	v.AddConfigPath(".")                   // Текущая директория
	v.AddConfigPath(getSystemConfigPath()) // Системная директория

	// Префикс для env переменных
	v.SetEnvPrefix("MIDDLLMWARE")
	v.AutomaticEnv()

	// Дефолтные значения
	setDefaults(v)

	return &ConfigLoader{viper: v}
}
