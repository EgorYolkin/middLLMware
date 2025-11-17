# middLLMware Plugins

Plugins allow you to intercept and modify requests/responses between clients and Ollama.

## Plugin System Architecture

```
User Request
    ↓
Fiber Handler
    ↓
Plugin 1 (ProcessRequest) ← Priority: 10
    ↓
Plugin 2 (ProcessRequest) ← Priority: 20
    ↓
Ollama Client → Ollama API
    ↓
Plugin 2 (ProcessResponse)
    ↓
Plugin 1 (ProcessResponse)
    ↓
User Response
```

## Creating a Plugin

Implement the `plugin.Plugin` interface:

```go
type Plugin interface {
    // Metadata
    Name() string
    Version() string
    Priority() int  // Lower = runs earlier
    Enabled() bool

    // Lifecycle
    Init(config map[string]interface{}) error
    Shutdown() error

    // Processing
    ProcessRequest(ctx *PluginContext, req *ChatRequest) (*ChatRequest, error)
    ProcessResponse(ctx *PluginContext, resp *ChatResponse) (*ChatResponse, error)
    ProcessStream(ctx *PluginContext, chunk []byte) ([]byte, error)
}
```

## Built-in Plugins

### 1. Logger Plugin

Logs all requests and responses.

**Priority:** 100 (runs last)

**Config:**
```yaml
plugins:
  logger:
    log_requests: true
    log_responses: true
    log_timing: true
```

**Usage:**
```go
import loggerplugin "github.com/EgorYolkin/middLLMware/pkg/plugins/logger_plugin"

plugin := loggerplugin.New()
pluginManager.AddPlugin(plugin)
```

### 2. System Prompt Plugin

Adds or modifies system prompts.

**Priority:** 10 (runs early)

**Config:**
```yaml
plugins:
  system_prompt:
    default_prompt: "You are a helpful AI assistant."
    override_mode: "prepend"  # prepend, append, replace
```

**Modes:**
- `prepend` - Add before existing system prompt
- `append` - Add after existing system prompt
- `replace` - Replace existing system prompt

**Usage:**
```go
import systempromptplugin "github.com/EgorYolkin/middLLMware/pkg/plugins/system_prompt_plugin"

plugin := systempromptplugin.New()
pluginManager.AddPlugin(plugin)
```

## Example: Custom Plugin

```go
package myplugin

import "github.com/EgorYolkin/middLLMware/internal/plugin"

type MyPlugin struct {
    name     string
    version  string
    priority int
    enabled  bool
}

func New() *MyPlugin {
    return &MyPlugin{
        name:     "my_plugin",
        version:  "1.0.0",
        priority: 50,
        enabled:  true,
    }
}

func (p *MyPlugin) Name() string { return p.name }
func (p *MyPlugin) Version() string { return p.version }
func (p *MyPlugin) Priority() int { return p.priority }
func (p *MyPlugin) Enabled() bool { return p.enabled }

func (p *MyPlugin) Init(config map[string]interface{}) error {
    // Initialize plugin
    return nil
}

func (p *MyPlugin) Shutdown() error {
    // Cleanup
    return nil
}

func (p *MyPlugin) ProcessRequest(ctx *plugin.PluginContext, req *plugin.ChatRequest) (*plugin.ChatRequest, error) {
    // Modify request
    req.SystemMsg = "Custom system prompt: " + req.SystemMsg
    return req, nil
}

func (p *MyPlugin) ProcessResponse(ctx *plugin.PluginContext, resp *plugin.ChatResponse) (*plugin.ChatResponse, error) {
    // Modify response
    resp.Content = "Modified: " + resp.Content
    return resp, nil
}

func (p *MyPlugin) ProcessStream(ctx *plugin.PluginContext, chunk []byte) ([]byte, error) {
    // Process streaming chunk
    return chunk, nil
}
```

## Registering Plugins

In `internal/di/app.go`:

```go
import (
    loggerplugin "github.com/EgorYolkin/middLLMware/pkg/plugins/logger_plugin"
    systempromptplugin "github.com/EgorYolkin/middLLMware/pkg/plugins/system_prompt_plugin"
)

func NewApp(cfg *config.Config) (*App, error) {
    pluginManager := plugin.NewManager()
    
    // Register built-in plugins
    pluginManager.AddPlugin(systempromptplugin.New())
    pluginManager.AddPlugin(loggerplugin.New())
    
    // Initialize with config
    pluginConfigs := map[string]map[string]interface{}{
        "system_prompt": {
            "default_prompt": "You are a helpful assistant",
            "override_mode": "prepend",
        },
        "logger": {
            "log_requests": true,
            "log_responses": true,
        },
    }
    pluginManager.InitAll(pluginConfigs)
    
    // ... rest of initialization
}
```

## Plugin Context

Plugins receive a context with shared data:

```go
type PluginContext struct {
    RequestID string                 // Unique request ID
    StartTime time.Time              // Request start time
    UserID    string                 // User ID (if auth enabled)
    Metadata  map[string]interface{} // Shared data between plugins
    Logger    *logrus.Entry          // Context logger
}
```

## Best Practices

1. **Priority Management:**
   - 1-10: Critical preprocessing (auth, validation)
   - 10-50: Content modification (system prompts, translation)
   - 50-100: Logging, metrics

2. **Error Handling:**
   - Return errors for critical failures
   - Log warnings for non-critical issues
   - Don't crash the entire pipeline

3. **Performance:**
   - Keep processing fast
   - Use async operations for slow tasks
   - Cache expensive computations

4. **State Management:**
   - Use `ctx.Metadata` for sharing data between plugins
   - Don't rely on plugin order for state
   - Clean up resources in `Shutdown()`

## Testing Plugins

```go
func TestMyPlugin(t *testing.T) {
    plugin := myplugin.New()
    
    // Initialize
    err := plugin.Init(map[string]interface{}{})
    require.NoError(t, err)
    
    // Test request processing
    ctx := &plugin.PluginContext{
        RequestID: "test-123",
        Metadata:  make(map[string]interface{}),
    }
    
    req := &plugin.ChatRequest{
        Model: "llama2",
        Messages: []plugin.ChatMessage{
            {Role: "user", Content: "Hello"},
        },
    }
    
    result, err := plugin.ProcessRequest(ctx, req)
    require.NoError(t, err)
    assert.NotNil(t, result)
}
```

