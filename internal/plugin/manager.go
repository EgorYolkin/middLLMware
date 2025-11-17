package plugin

import (
	"fmt"
	"sort"

	"github.com/EgorYolkin/middLLMware/pkg/logger"
)

func NewManager() *Manager {
	return &Manager{
		plugins: []Plugin{},
	}
}

func (m *Manager) AddPlugin(plugin Plugin) {
	m.plugins = append(m.plugins, plugin)
	m.sortPlugins()

	logger.Log.WithField("plugin", plugin.Name()).Info("Plugin registered")
}

func (m *Manager) GetPlugins() []Plugin {
	return m.plugins
}

func (m *Manager) GetPlugin(name string) Plugin {
	for _, plugin := range m.plugins {
		if plugin.Name() == name {
			return plugin
		}
	}
	return nil
}

func (m *Manager) RemovePlugin(name string) {
	for i, plugin := range m.plugins {
		if plugin.Name() == name {
			m.plugins = append(m.plugins[:i], m.plugins[i+1:]...)
			logger.Log.WithField("plugin", name).Info("Plugin removed")
			break
		}
	}
}

// sortPlugins sorts plugins by priority (lower priority executes first)
func (m *Manager) sortPlugins() {
	sort.Slice(m.plugins, func(i, j int) bool {
		return m.plugins[i].Priority() < m.plugins[j].Priority()
	})
}

// ProcessRequest processes request through all enabled plugins in order
func (m *Manager) ProcessRequest(ctx *PluginContext, req *ChatRequest) (*ChatRequest, error) {
	currentReq := req

	for _, plugin := range m.plugins {
		if !plugin.Enabled() {
			continue
		}

		ctx.Logger.WithField("plugin", plugin.Name()).Debug("Processing request through plugin")

		modifiedReq, err := plugin.ProcessRequest(ctx, currentReq)
		if err != nil {
			ctx.Logger.WithField("plugin", plugin.Name()).WithError(err).Error("Plugin request processing failed")
			return nil, fmt.Errorf("plugin %s failed: %w", plugin.Name(), err)
		}

		currentReq = modifiedReq
	}

	return currentReq, nil
}

// ProcessResponse processes response through all enabled plugins in reverse order
func (m *Manager) ProcessResponse(ctx *PluginContext, resp *ChatResponse) (*ChatResponse, error) {
	currentResp := resp

	// Process in reverse order
	for i := len(m.plugins) - 1; i >= 0; i-- {
		plugin := m.plugins[i]

		if !plugin.Enabled() {
			continue
		}

		ctx.Logger.WithField("plugin", plugin.Name()).Debug("Processing response through plugin")

		modifiedResp, err := plugin.ProcessResponse(ctx, currentResp)
		if err != nil {
			ctx.Logger.WithField("plugin", plugin.Name()).WithError(err).Error("Plugin response processing failed")
			return nil, fmt.Errorf("plugin %s failed: %w", plugin.Name(), err)
		}

		currentResp = modifiedResp
	}

	return currentResp, nil
}

// InitAll initializes all plugins with their configs
func (m *Manager) InitAll(configs map[string]map[string]interface{}) error {
	for _, plugin := range m.plugins {
		config, ok := configs[plugin.Name()]
		if !ok {
			config = make(map[string]interface{})
		}

		if err := plugin.Init(config); err != nil {
			return fmt.Errorf("failed to initialize plugin %s: %w", plugin.Name(), err)
		}

		logger.Log.WithField("plugin", plugin.Name()).Info("Plugin initialized")
	}

	return nil
}

// ShutdownAll gracefully shuts down all plugins
func (m *Manager) ShutdownAll() error {
	var lastErr error

	for _, plugin := range m.plugins {
		if err := plugin.Shutdown(); err != nil {
			logger.Log.WithField("plugin", plugin.Name()).WithError(err).Error("Plugin shutdown failed")
			lastErr = err
		} else {
			logger.Log.WithField("plugin", plugin.Name()).Info("Plugin shut down")
		}
	}

	return lastErr
}
