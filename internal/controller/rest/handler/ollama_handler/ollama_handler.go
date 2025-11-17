package ollamahandler

import (
	"bufio"
	"context"
	"io"

	"github.com/EgorYolkin/middLLMware/internal/ollama"
	"github.com/EgorYolkin/middLLMware/pkg/logger"
	"github.com/EgorYolkin/middLLMware/pkg/transport/http/response"
	"github.com/gofiber/fiber/v2"
)

type OllamaHandler struct {
	proxy ollama.OllamaProxy
}

func NewOllamaHandler(proxy ollama.OllamaProxy) *OllamaHandler {
	return &OllamaHandler{
		proxy: proxy,
	}
}

// HandleChat processes /api/chat requests through proxy with plugin support
func (h *OllamaHandler) HandleChat(c *fiber.Ctx) error {
	var req ollama.ChatProxyRequest

	if err := c.BodyParser(&req); err != nil {
		logger.Log.WithError(err).Error("Failed to parse chat request")
		return response.JSON(c, fiber.StatusBadRequest, false, nil, "Invalid request body")
	}

	if req.Stream {
		return h.HandleStreamingProxy(c)
	}

	ctx := context.Background()
	resp, err := h.proxy.ProcessChatRequest(ctx, &req)
	if err != nil {
		logger.Log.WithError(err).Error("Chat request processing failed")
		return response.JSON(c, fiber.StatusInternalServerError, false, nil, err.Error())
	}

	return c.JSON(resp)
}

// HandleProxy routes requests to appropriate handlers
func (h *OllamaHandler) HandleProxy(c *fiber.Ctx) error {
	path := c.Path()

	if path == "/api/chat" {
		return h.HandleChat(c)
	}

	if c.Get("Accept") == "application/x-ndjson" || isStreamingRequest(c.Body()) {
		return h.HandleStreamingProxy(c)
	}

	return h.HandleGenericProxy(c)
}

// HandleGenericProxy proxies generic HTTP requests to Ollama
func (h *OllamaHandler) HandleGenericProxy(c *fiber.Ctx) error {
	headers := make(map[string][]string)
	c.Request().Header.VisitAll(func(key, value []byte) {
		keyStr := string(key)
		headers[keyStr] = append(headers[keyStr], string(value))
	})

	resp, err := h.proxy.ProxyHTTP(c.Method(), c.Path(), headers, c.Body())
	if err != nil {
		logger.Log.WithError(err).Error("Proxy request failed")
		return response.JSON(c, fiber.StatusBadGateway, false, nil, "Failed to reach Ollama server")
	}
	defer resp.Body.Close()

	for key, values := range resp.Header {
		for _, value := range values {
			c.Set(key, value)
		}
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		logger.Log.WithError(err).Error("Failed to read proxy response")
		return response.JSON(c, fiber.StatusInternalServerError, false, nil, "Failed to read Ollama response")
	}

	c.Status(resp.StatusCode)
	return c.Send(body)
}

// HandleStreamingProxy proxies streaming requests to Ollama
func (h *OllamaHandler) HandleStreamingProxy(c *fiber.Ctx) error {
	headers := make(map[string][]string)
	c.Request().Header.VisitAll(func(key, value []byte) {
		keyStr := string(key)
		headers[keyStr] = append(headers[keyStr], string(value))
	})

	resp, err := h.proxy.ProxyStreamingHTTP(c.Method(), c.Path(), headers, c.Body())
	if err != nil {
		logger.Log.WithError(err).Error("Streaming proxy request failed")
		return response.JSON(c, fiber.StatusBadGateway, false, nil, "Failed to reach Ollama server")
	}
	defer resp.Body.Close()

	c.Set("Content-Type", "application/x-ndjson")
	c.Set("Transfer-Encoding", "chunked")
	c.Status(resp.StatusCode)

	c.Context().SetBodyStreamWriter(func(w *bufio.Writer) {
		streamWriter := ollama.NewStreamWriter(w)
		if err := ollama.StreamResponse(resp, streamWriter); err != nil {
			logger.Log.WithError(err).Error("Failed to stream response")
		}
	})

	return nil
}

// GetHealth checks Ollama server health
func (h *OllamaHandler) GetHealth(c *fiber.Ctx) error {
	ctx := context.Background()

	if err := h.proxy.HealthCheck(ctx); err != nil {
		logger.Log.WithError(err).Warn("Ollama health check failed")
		return response.JSON(c, fiber.StatusServiceUnavailable, false, nil, "Ollama server is unavailable")
	}

	return response.JSON(c, fiber.StatusOK, true, fiber.Map{
		"ollama_status": "healthy",
	}, "")
}

// GetModels returns list of available models
func (h *OllamaHandler) GetModels(c *fiber.Ctx) error {
	ctx := context.Background()

	models, err := h.proxy.ListModels(ctx)
	if err != nil {
		logger.Log.WithError(err).Error("Failed to list models")
		return response.JSON(c, fiber.StatusInternalServerError, false, nil, "Failed to fetch models")
	}

	return response.JSON(c, fiber.StatusOK, true, fiber.Map{
		"models": models,
	}, "")
}

// GetStatus returns service status
func (h *OllamaHandler) GetStatus(c *fiber.Ctx) error {
	return response.JSON(c, fiber.StatusOK, true, fiber.Map{
		"service": "middllmware",
		"status":  "running",
	}, "")
}

func isStreamingRequest(body []byte) bool {
	return len(body) > 0 && (containsSubstring(body, `"stream":true`) ||
		containsSubstring(body, `"stream": true`))
}

func containsSubstring(data []byte, substr string) bool {
	dataStr := string(data)
	return len(dataStr) > 0 && len(substr) > 0 &&
		len(dataStr) >= len(substr) &&
		findInString(dataStr, substr)
}

func findInString(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
