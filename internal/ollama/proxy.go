package ollama

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/EgorYolkin/middLLMware/pkg/logger"
	"github.com/sirupsen/logrus"
)

func NewProxy(client OllamaClient, ollamaURL string, pluginManager PluginManager) OllamaProxy {
	return &Proxy{
		client:        client,
		ollamaURL:     strings.TrimSuffix(ollamaURL, "/"),
		httpClient:    &http.Client{},
		pluginManager: pluginManager,
	}
}

// ProcessChatRequest processes chat request through Client with plugins
func (p *Proxy) ProcessChatRequest(ctx context.Context, req *ChatProxyRequest) (*ChatProxyResponse, error) {
	messages := make([]Message, len(req.Messages))
	for i, msg := range req.Messages {
		messages[i] = Message{
			Role:    msg.Role,
			Content: msg.Content,
		}
	}

	var systemMsg string
	var temperature *float64

	for i, msg := range messages {
		if msg.Role == "system" {
			systemMsg = msg.Content
			messages = append(messages[:i], messages[i+1:]...)
			break
		}
	}

	if temp, ok := req.Options["temperature"].(float64); ok {
		temperature = &temp
	}

	chatReq := ChatRequest{
		Model:       req.Model,
		Messages:    messages,
		SystemMsg:   systemMsg,
		Temperature: temperature,
	}

	// Process request through plugins if manager is available
	if p.pluginManager != nil {
		requestID := generateRequestID()
		pluginCtx := &PluginContext{
			RequestID: requestID,
			Metadata:  make(map[string]interface{}),
		}

		pluginReq := &PluginChatRequest{
			Model:       chatReq.Model,
			Messages:    chatReq.Messages,
			SystemMsg:   chatReq.SystemMsg,
			Temperature: chatReq.Temperature,
		}

		processedReq, err := p.pluginManager.ProcessRequest(pluginCtx, pluginReq)
		if err != nil {
			logger.Log.WithError(err).Error("Plugin request processing failed")
			return nil, fmt.Errorf("plugin processing failed: %w", err)
		}

		chatReq = ChatRequest{
			Model:       processedReq.Model,
			Messages:    processedReq.Messages,
			SystemMsg:   processedReq.SystemMsg,
			Temperature: processedReq.Temperature,
		}
	}

	resp, err := p.client.ChatWithOptions(ctx, chatReq)
	if err != nil {
		logger.Log.WithError(err).Error("Chat request failed")
		return nil, fmt.Errorf("chat request failed: %w", err)
	}

	// Process response through plugins if manager is available
	if p.pluginManager != nil {
		requestID := generateRequestID()
		pluginCtx := &PluginContext{
			RequestID: requestID,
			Metadata:  make(map[string]interface{}),
		}

		pluginResp := &PluginChatResponse{
			Model:   resp.Model,
			Content: resp.Content,
		}

		processedResp, err := p.pluginManager.ProcessResponse(pluginCtx, pluginResp)
		if err != nil {
			logger.Log.WithError(err).Error("Plugin response processing failed")
			return nil, fmt.Errorf("plugin processing failed: %w", err)
		}

		resp = &ChatResponse{
			Model:   processedResp.Model,
			Content: processedResp.Content,
		}
	}

	return &ChatProxyResponse{
		Model: resp.Model,
		Message: ChatMessage{
			Role:    "assistant",
			Content: resp.Content,
		},
		Done: true,
	}, nil
}

func generateRequestID() string {
	// Simple request ID generation
	return fmt.Sprintf("req_%d", time.Now().UnixNano())
}

// ProxyHTTP proxies HTTP request to Ollama
func (p *Proxy) ProxyHTTP(method, path string, headers http.Header, body []byte) (*http.Response, error) {
	targetURL := fmt.Sprintf("%s%s", p.ollamaURL, path)

	logger.Log.WithFields(logrus.Fields{
		"method": method,
		"path":   path,
		"target": targetURL,
	}).Debug("Proxying request to Ollama")

	req, err := http.NewRequest(method, targetURL, bytes.NewReader(body))
	if err != nil {
		logger.Log.WithError(err).Error("Failed to create proxy request")
		return nil, fmt.Errorf("failed to create proxy request: %w", err)
	}

	for key, values := range headers {
		if key != "Host" && key != "Connection" {
			for _, value := range values {
				req.Header.Add(key, value)
			}
		}
	}

	resp, err := p.httpClient.Do(req)
	if err != nil {
		logger.Log.WithError(err).Error("Proxy request failed")
		return nil, fmt.Errorf("failed to reach Ollama server: %w", err)
	}

	return resp, nil
}

// ProxyStreamingHTTP proxies streaming HTTP request to Ollama
func (p *Proxy) ProxyStreamingHTTP(method, path string, headers http.Header, body []byte) (*http.Response, error) {
	targetURL := fmt.Sprintf("%s%s", p.ollamaURL, path)

	logger.Log.WithFields(logrus.Fields{
		"method": method,
		"path":   path,
		"target": targetURL,
		"stream": true,
	}).Debug("Proxying streaming request to Ollama")

	req, err := http.NewRequest(method, targetURL, bytes.NewReader(body))
	if err != nil {
		logger.Log.WithError(err).Error("Failed to create streaming proxy request")
		return nil, fmt.Errorf("failed to create proxy request: %w", err)
	}

	for key, values := range headers {
		if key != "Host" && key != "Connection" {
			for _, value := range values {
				req.Header.Add(key, value)
			}
		}
	}

	resp, err := p.httpClient.Do(req)
	if err != nil {
		logger.Log.WithError(err).Error("Streaming proxy request failed")
		return nil, fmt.Errorf("failed to reach Ollama server: %w", err)
	}

	return resp, nil
}

// StreamResponse streams response to writer
func StreamResponse(resp *http.Response, writer io.Writer) error {
	defer resp.Body.Close()

	buf := make([]byte, 4096)
	for {
		n, err := resp.Body.Read(buf)
		if n > 0 {
			if _, writeErr := writer.Write(buf[:n]); writeErr != nil {
				logger.Log.WithError(writeErr).Error("Failed to write streaming response")
				return writeErr
			}

			if flusher, ok := writer.(interface{ Flush() }); ok {
				flusher.Flush()
			}
		}
		if err != nil {
			if err != io.EOF {
				logger.Log.WithError(err).Error("Error reading streaming response")
				return err
			}
			return nil
		}
	}
}

// HealthCheck checks Ollama availability
func (p *Proxy) HealthCheck(ctx context.Context) error {
	targetURL := fmt.Sprintf("%s/api/tags", p.ollamaURL)

	req, err := http.NewRequestWithContext(ctx, "GET", targetURL, nil)
	if err != nil {
		return fmt.Errorf("failed to create health check request: %w", err)
	}

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("ollama server unreachable: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("ollama server returned status %d", resp.StatusCode)
	}

	return nil
}

// ListModels returns list of available models from Ollama
func (p *Proxy) ListModels(ctx context.Context) ([]string, error) {
	targetURL := fmt.Sprintf("%s/api/tags", p.ollamaURL)

	req, err := http.NewRequestWithContext(ctx, "GET", targetURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch models: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var result struct {
		Models []struct {
			Name string `json:"name"`
		} `json:"models"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	models := make([]string, len(result.Models))
	for i, model := range result.Models {
		models[i] = model.Name
	}

	return models, nil
}

// ParseURL parses and validates Ollama URL
func ParseURL(rawURL string) (*url.URL, error) {
	if rawURL == "" {
		return nil, fmt.Errorf("ollama URL is empty")
	}

	parsed, err := url.Parse(rawURL)
	if err != nil {
		return nil, fmt.Errorf("invalid ollama URL: %w", err)
	}

	if parsed.Scheme == "" {
		parsed.Scheme = "http"
	}

	if parsed.Host == "" {
		return nil, fmt.Errorf("ollama URL missing host")
	}

	return parsed, nil
}

// CopyResponseHeaders copies headers from HTTP response
func CopyResponseHeaders(from http.Header) map[string]string {
	headers := make(map[string]string)
	for key, values := range from {
		if len(values) > 0 {
			headers[key] = values[0]
		}
	}
	return headers
}

// StreamWriter wraps bufio.Writer with io.Writer interface
type StreamWriter struct {
	writer *bufio.Writer
}

func NewStreamWriter(w *bufio.Writer) *StreamWriter {
	return &StreamWriter{writer: w}
}

func (sw *StreamWriter) Write(p []byte) (n int, err error) {
	n, err = sw.writer.Write(p)
	if err == nil {
		sw.writer.Flush()
	}
	return n, err
}

func (sw *StreamWriter) Flush() {
	sw.writer.Flush()
}
