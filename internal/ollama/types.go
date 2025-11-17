package ollama

import "context"

type OllamaClient interface {
	// Chat send just request
	Chat(ctx context.Context, model, prompt string) (string, error)

	// ChatWithHistory send request with history context
	ChatWithHistory(ctx context.Context, model string, messages []Message) (string, error)

	// ChatWithOptions for full control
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
