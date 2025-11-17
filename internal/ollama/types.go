package ollama

import (
	"context"
	"net/http"
)

type OllamaClient interface {
	// Chat sends a simple chat request
	Chat(ctx context.Context, model, prompt string) (string, error)

	// ChatWithHistory sends request with chat history context
	ChatWithHistory(ctx context.Context, model string, messages []Message) (string, error)

	// ChatWithOptions provides full control with temperature and system prompt
	ChatWithOptions(ctx context.Context, req ChatRequest) (*ChatResponse, error)
}

type Message struct {
	Role    string // "user", "assistant", "system"
	Content string
}

type ChatRequest struct {
	Model       string
	Messages    []Message
	Temperature *float64 // nil = default
	SystemMsg   string   // optional
}

type ChatResponse struct {
	Content string
	Model   string
}

type Client struct {
	url string
}

type OllamaProxy interface {
	// ProcessChatRequest processes chat requests through Client with plugins
	ProcessChatRequest(ctx context.Context, req *ChatProxyRequest) (*ChatProxyResponse, error)

	// ProxyHTTP proxies HTTP request to Ollama
	ProxyHTTP(method, path string, headers http.Header, body []byte) (*http.Response, error)

	// ProxyStreamingHTTP proxies streaming HTTP request to Ollama
	ProxyStreamingHTTP(method, path string, headers http.Header, body []byte) (*http.Response, error)

	// HealthCheck checks Ollama availability
	HealthCheck(ctx context.Context) error

	// ListModels returns list of available models
	ListModels(ctx context.Context) ([]string, error)
}

type Proxy struct {
	client        OllamaClient
	ollamaURL     string
	httpClient    *http.Client
	pluginManager PluginManager
}

type PluginManager interface {
	ProcessRequest(ctx *PluginContext, req *PluginChatRequest) (*PluginChatRequest, error)
	ProcessResponse(ctx *PluginContext, resp *PluginChatResponse) (*PluginChatResponse, error)
}

type PluginContext struct {
	RequestID string
	Metadata  map[string]interface{}
}

type PluginChatRequest struct {
	Model       string
	Messages    []Message
	SystemMsg   string
	Temperature *float64
	Options     map[string]interface{}
}

type PluginChatResponse struct {
	Model    string
	Content  string
	Metadata map[string]interface{}
}

type ChatProxyRequest struct {
	Model    string                 `json:"model"`
	Messages []ChatMessage          `json:"messages"`
	Stream   bool                   `json:"stream"`
	Options  map[string]interface{} `json:"options,omitempty"`
}

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatProxyResponse struct {
	Model   string      `json:"model"`
	Message ChatMessage `json:"message"`
	Done    bool        `json:"done"`
}
