package plugin

func NewManager() *Manager {
	return &Manager{
		plugins: []Plugin{},
	}
}

func (m *Manager) AddPlugin(plugin Plugin) {
	m.plugins = append(m.plugins, plugin)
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
			break
		}
	}
}
