package ollama

import (
	"context"
	"os"

	"github.com/EgorYolkin/middLLMware/internal/config"
	ollama "github.com/swdunlop/ollama-client"
	"github.com/swdunlop/ollama-client/chat"
)

func NewOllamaClient(ollamaCfg *config.OllamaConfig) OllamaClient {
	if ollamaCfg.URL != "" {
		os.Setenv("OLLAMA_HOST", ollamaCfg.URL)
	}

	return &Client{
		url: ollamaCfg.URL,
	}
}

// Chat just request
func (c *Client) Chat(ctx context.Context, model, prompt string) (string, error) {
	resp, err := ollama.Chat(ctx,
		chat.Model(model),
		chat.User(prompt),
	)
	if err != nil {
		return "", err
	}

	return resp.Message.Content, nil
}

// ChatWithHistory with chat history context
func (c *Client) ChatWithHistory(ctx context.Context, model string, messages []Message) (string, error) {
	opts := []chat.Option{chat.Model(model)}

	for _, msg := range messages {
		opts = append(opts, chat.Message(chat.Role(msg.Role), msg.Content))
	}

	resp, err := ollama.Chat(ctx, opts...)
	if err != nil {
		return "", err
	}

	return resp.Message.Content, nil
}

// ChatWithOptions full control with temp and system prompt
func (c *Client) ChatWithOptions(ctx context.Context, req ChatRequest) (*ChatResponse, error) {
	opts := []chat.Option{chat.Model(req.Model)}

	// System message первым, если есть
	if req.SystemMsg != "" {
		opts = append(opts, chat.System(req.SystemMsg))
	}

	// История сообщений
	for _, msg := range req.Messages {
		opts = append(opts, chat.Message(chat.Role(msg.Role), msg.Content))
	}

	// Temperature
	if req.Temperature != nil {
		opts = append(opts, chat.Temperature(*req.Temperature))
	}

	resp, err := ollama.Chat(ctx, opts...)
	if err != nil {
		return nil, err
	}

	return &ChatResponse{
		Content: resp.Message.Content,
		Model:   resp.Model,
	}, nil
}
