package plugin

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
)

type Manager struct {
	plugins []Plugin
}

type PluginManager interface {
	AddPlugin(plugin Plugin)
	GetPlugins() []Plugin
	GetPlugin(name string) Plugin
	RemovePlugin(name string)
}

type Plugin interface {
	// Plugin metadata
	Name() string
	Version() string
	Priority() int // Execution order (less = earlier)

	// Lifecycle
	Init(config map[string]interface{}) error
	Shutdown() error

	// Request processing
	ProcessRequest(ctx *PluginContext, req *OllamaRequest) (*OllamaRequest, error)
	ProcessResponse(ctx *PluginContext, resp *OllamaResponse) (*OllamaResponse, error)

	// Optional: streaming processing
	ProcessStream(ctx *PluginContext, chunk []byte) ([]byte, error)
}

type PluginContext struct {
	RequestID string                 // Unique request ID
	StartTime time.Time              // Start time
	UserID    string                 // User ID (if auth is enabled)
	Metadata  map[string]interface{} // Shared data between plugins
	Logger    *logrus.Entry          // Context logger
	FiberCtx  *fiber.Ctx             // Original Fiber context
}

type OllamaRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
}

type OllamaResponse struct {
	Response string `json:"response"`
}
