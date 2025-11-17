package plugin

import (
	"context"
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

	// Process request through all plugins
	ProcessRequest(ctx *PluginContext, req *ChatRequest) (*ChatRequest, error)

	// Process response through all plugins (in reverse order)
	ProcessResponse(ctx *PluginContext, resp *ChatResponse) (*ChatResponse, error)
}

type Plugin interface {
	// Plugin metadata
	Name() string
	Version() string
	Priority() int // Execution order (lower = earlier)
	Enabled() bool

	// Lifecycle
	Init(config map[string]interface{}) error
	Shutdown() error

	// Request/Response processing
	ProcessRequest(ctx *PluginContext, req *ChatRequest) (*ChatRequest, error)
	ProcessResponse(ctx *PluginContext, resp *ChatResponse) (*ChatResponse, error)

	// Optional: streaming processing
	ProcessStream(ctx *PluginContext, chunk []byte) ([]byte, error)
}

type PluginContext struct {
	Context   context.Context        // Go context
	RequestID string                 // Unique request ID
	StartTime time.Time              // Request start time
	UserID    string                 // User ID (if auth enabled)
	Metadata  map[string]interface{} // Shared data between plugins
	Logger    *logrus.Entry          // Context logger
	FiberCtx  *fiber.Ctx             // Original Fiber context (optional)
}

// ChatRequest represents request that plugins can modify
type ChatRequest struct {
	Model       string
	Messages    []ChatMessage
	SystemMsg   string
	Temperature *float64
	Options     map[string]interface{}
}

type ChatMessage struct {
	Role    string
	Content string
}

// ChatResponse represents response that plugins can modify
type ChatResponse struct {
	Model    string
	Content  string
	Metadata map[string]interface{}
}
