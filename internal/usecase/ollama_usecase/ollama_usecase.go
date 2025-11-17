package ollamausecase

import (
	"context"

	"github.com/EgorYolkin/middLLMware/internal/ollama"
)

type OllamaUseCase interface {
	// Chat sends a simple chat request
	Chat(ctx context.Context, model, prompt string) (string, error)

	// ChatWithHistory sends a chat request with message history
	ChatWithHistory(ctx context.Context, model string, messages []ollama.Message) (string, error)

	// ChatWithOptions sends a chat request with full control over options
	ChatWithOptions(ctx context.Context, req ollama.ChatRequest) (*ollama.ChatResponse, error)
}

type OllamaUseCaseImpl struct {
	ollamaClient ollama.OllamaClient
}
