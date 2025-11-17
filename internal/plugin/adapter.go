package plugin

import (
	"github.com/EgorYolkin/middLLMware/internal/ollama"
	"github.com/EgorYolkin/middLLMware/pkg/logger"
)

// PluginManagerAdapter adapts plugin.Manager to ollama.PluginManager interface
type PluginManagerAdapter struct {
	manager *Manager
}

func NewAdapter(manager *Manager) *PluginManagerAdapter {
	return &PluginManagerAdapter{manager: manager}
}

func (a *PluginManagerAdapter) ProcessRequest(ctx *ollama.PluginContext, req *ollama.PluginChatRequest) (*ollama.PluginChatRequest, error) {
	// Convert ollama types to plugin types
	pluginCtx := &PluginContext{
		RequestID: ctx.RequestID,
		Metadata:  ctx.Metadata,
		Logger:    logger.Log.WithField("request_id", ctx.RequestID),
	}

	messages := make([]ChatMessage, len(req.Messages))
	for i, msg := range req.Messages {
		messages[i] = ChatMessage{
			Role:    msg.Role,
			Content: msg.Content,
		}
	}

	pluginReq := &ChatRequest{
		Model:       req.Model,
		Messages:    messages,
		SystemMsg:   req.SystemMsg,
		Temperature: req.Temperature,
		Options:     req.Options,
	}

	// Process through plugins
	processedReq, err := a.manager.ProcessRequest(pluginCtx, pluginReq)
	if err != nil {
		return nil, err
	}

	// Convert back to ollama types
	ollamaMessages := make([]ollama.Message, len(processedReq.Messages))
	for i, msg := range processedReq.Messages {
		ollamaMessages[i] = ollama.Message{
			Role:    msg.Role,
			Content: msg.Content,
		}
	}

	return &ollama.PluginChatRequest{
		Model:       processedReq.Model,
		Messages:    ollamaMessages,
		SystemMsg:   processedReq.SystemMsg,
		Temperature: processedReq.Temperature,
		Options:     processedReq.Options,
	}, nil
}

func (a *PluginManagerAdapter) ProcessResponse(ctx *ollama.PluginContext, resp *ollama.PluginChatResponse) (*ollama.PluginChatResponse, error) {
	// Convert ollama types to plugin types
	pluginCtx := &PluginContext{
		RequestID: ctx.RequestID,
		Metadata:  ctx.Metadata,
		Logger:    logger.Log.WithField("request_id", ctx.RequestID),
	}

	pluginResp := &ChatResponse{
		Model:    resp.Model,
		Content:  resp.Content,
		Metadata: resp.Metadata,
	}

	// Process through plugins
	processedResp, err := a.manager.ProcessResponse(pluginCtx, pluginResp)
	if err != nil {
		return nil, err
	}

	// Convert back to ollama types
	return &ollama.PluginChatResponse{
		Model:    processedResp.Model,
		Content:  processedResp.Content,
		Metadata: processedResp.Metadata,
	}, nil
}
