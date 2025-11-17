package config

type Config struct {
	Server  ServerConfig   `mapstructure:"server"`
	Ollama  OllamaConfig   `mapstructure:"ollama"`
	Logger  LoggerConfig   `mapstructure:"logger"`
	Plugins []PluginConfig `mapstructure:"plugins"`
}

type ServerConfig struct {
	Port int `mapstructure:"port"`
}

type OllamaConfig struct {
	URL string `mapstructure:"url"`
}

type PluginConfig struct {
	Name    string `mapstructure:"name"`
	Enabled bool   `mapstructure:"enabled"`
	Config  any    `mapstructure:"config"`
}

type SystemPromptConfig struct {
	Prompt string `mapstructure:"prompt"`
}

type LoggerConfig struct {
	Level           string `mapstructure:"level" default:"info"`
	Directory       string `mapstructure:"directory" default:"logs"`
	TimestampFormat string `mapstructure:"timestamp_format" default:"2006-01-02 15:04:05"`
	Format          string `mapstructure:"format" default:"json"`
	EnableConsole   bool   `mapstructure:"enable_console" default:"false"`
	EnableFile      bool   `mapstructure:"enable_file" default:"true"`
}
