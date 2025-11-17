package loggerplugin

import (
	"time"

	"github.com/EgorYolkin/middLLMware/internal/plugin"
	"github.com/EgorYolkin/middLLMware/pkg/logger"
)

type LoggerPlugin struct {
	name     string
	version  string
	priority int
	enabled  bool
	config   Config
}

type Config struct {
	LogRequests  bool `json:"log_requests"`
	LogResponses bool `json:"log_responses"`
	LogTiming    bool `json:"log_timing"`
}

func New() *LoggerPlugin {
	return &LoggerPlugin{
		name:     "logger",
		version:  "1.0.0",
		priority: 100, // Low priority = runs last
		enabled:  true,
		config: Config{
			LogRequests:  true,
			LogResponses: true,
			LogTiming:    true,
		},
	}
}

func (p *LoggerPlugin) Name() string {
	return p.name
}

func (p *LoggerPlugin) Version() string {
	return p.version
}

func (p *LoggerPlugin) Priority() int {
	return p.priority
}

func (p *LoggerPlugin) Enabled() bool {
	return p.enabled
}

func (p *LoggerPlugin) Init(config map[string]interface{}) error {
	if logReq, ok := config["log_requests"].(bool); ok {
		p.config.LogRequests = logReq
	}
	if logResp, ok := config["log_responses"].(bool); ok {
		p.config.LogResponses = logResp
	}
	if logTiming, ok := config["log_timing"].(bool); ok {
		p.config.LogTiming = logTiming
	}

	logger.Log.WithField("plugin", p.Name()).Info("Logger plugin initialized")
	return nil
}

func (p *LoggerPlugin) Shutdown() error {
	logger.Log.WithField("plugin", p.Name()).Info("Logger plugin shutdown")
	return nil
}

func (p *LoggerPlugin) ProcessRequest(ctx *plugin.PluginContext, req *plugin.ChatRequest) (*plugin.ChatRequest, error) {
	if !p.config.LogRequests {
		return req, nil
	}

	logger.Log.WithFields(map[string]interface{}{
		"plugin":     p.Name(),
		"request_id": ctx.RequestID,
		"model":      req.Model,
		"messages":   len(req.Messages),
		"has_system": req.SystemMsg != "",
	}).Info("Chat request")

	// Store start time in context metadata for timing
	if p.config.LogTiming {
		ctx.Metadata["start_time"] = time.Now()
	}

	return req, nil
}

func (p *LoggerPlugin) ProcessResponse(ctx *plugin.PluginContext, resp *plugin.ChatResponse) (*plugin.ChatResponse, error) {
	if !p.config.LogResponses {
		return resp, nil
	}

	logFields := map[string]interface{}{
		"plugin":         p.Name(),
		"request_id":     ctx.RequestID,
		"model":          resp.Model,
		"response_chars": len(resp.Content),
	}

	// Add timing if available
	if p.config.LogTiming {
		if startTime, ok := ctx.Metadata["start_time"].(time.Time); ok {
			duration := time.Since(startTime)
			logFields["duration_ms"] = duration.Milliseconds()
		}
	}

	logger.Log.WithFields(logFields).Info("Chat response")

	return resp, nil
}

func (p *LoggerPlugin) ProcessStream(ctx *plugin.PluginContext, chunk []byte) ([]byte, error) {
	// For streaming, just log the chunk size
	logger.Log.WithFields(map[string]interface{}{
		"plugin":     p.Name(),
		"request_id": ctx.RequestID,
		"chunk_size": len(chunk),
	}).Debug("Stream chunk")

	return chunk, nil
}

// Ensure LoggerPlugin implements Plugin interface
var _ plugin.Plugin = (*LoggerPlugin)(nil)
