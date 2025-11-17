package ollamausecase

import (
	"context"
	"fmt"

	"github.com/EgorYolkin/middLLMware/internal/ollama"
	"github.com/EgorYolkin/middLLMware/pkg/logger"
)

func NewOllamaUseCaseImpl(ollamaClient ollama.OllamaClient) OllamaUseCase {
	return &OllamaUseCaseImpl{
		ollamaClient: ollamaClient,
	}
}

// Chat sends a simple chat request to Ollama
func (uc *OllamaUseCaseImpl) Chat(ctx context.Context, model, prompt string) (string, error) {
	if model == "" {
		logger.Log.Error("Model name is required")
		return "", fmt.Errorf("model name cannot be empty")
	}

	if prompt == "" {
		logger.Log.Error("Prompt is required")
		return "", fmt.Errorf("prompt cannot be empty")
	}

	logger.Log.WithField("model", model).Debug("Processing simple chat request")

	response, err := uc.ollamaClient.Chat(ctx, model, prompt)
	if err != nil {
		logger.Log.WithError(err).WithField("model", model).Error("Failed to process chat request")
		return "", fmt.Errorf("chat request failed: %w", err)
	}

	return response, nil
}

// ChatWithHistory sends a chat request with message history
func (uc *OllamaUseCaseImpl) ChatWithHistory(ctx context.Context, model string, messages []ollama.Message) (string, error) {
	if model == "" {
		logger.Log.Error("Model name is required")
		return "", fmt.Errorf("model name cannot be empty")
	}

	if len(messages) == 0 {
		logger.Log.Error("Messages are required")
		return "", fmt.Errorf("messages cannot be empty")
	}

	logger.Log.WithField("model", model).WithField("message_count", len(messages)).Debug("Processing chat request with history")

	response, err := uc.ollamaClient.ChatWithHistory(ctx, model, messages)
	if err != nil {
		logger.Log.WithError(err).WithField("model", model).Error("Failed to process chat request with history")
		return "", fmt.Errorf("chat with history failed: %w", err)
	}

	return response, nil
}

// ChatWithOptions sends a chat request with full control over options
func (uc *OllamaUseCaseImpl) ChatWithOptions(ctx context.Context, req ollama.ChatRequest) (*ollama.ChatResponse, error) {
	if req.Model == "" {
		logger.Log.Error("Model name is required")
		return nil, fmt.Errorf("model name cannot be empty")
	}

	if len(req.Messages) == 0 {
		logger.Log.Error("Messages are required")
		return nil, fmt.Errorf("messages cannot be empty")
	}

	logger.Log.WithField("model", req.Model).WithField("message_count", len(req.Messages)).Debug("Processing chat request with options")

	response, err := uc.ollamaClient.ChatWithOptions(ctx, req)
	if err != nil {
		logger.Log.WithError(err).WithField("model", req.Model).Error("Failed to process chat request with options")
		return nil, fmt.Errorf("chat with options failed: %w", err)
	}

	return response, nil
}
