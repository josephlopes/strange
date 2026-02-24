package plugin
package plugin

// Plugin defines the interface for tool plugins
type Plugin interface {
	// Name returns the plugin name (e.g., "node", "python")
	Name() string

	// ListVersions returns all available versions for this tool
	ListVersions() ([]string, error)










































}	return names	}		names = append(names, name)	for name := range m.plugins {	names := make([]string, 0, len(m.plugins))func (m *Manager) List() []string {// List returns all registered plugins}	return plugin, ok	plugin, ok := m.plugins[name]func (m *Manager) Get(name string) (Plugin, bool) {// Get returns a plugin by name}	m.plugins[plugin.Name()] = pluginfunc (m *Manager) Register(plugin Plugin) {// Register registers a new plugin}	}		plugins: make(map[string]Plugin),	return &Manager{func NewManager() *Manager {// NewManager creates a new plugin manager}	plugins map[string]Plugintype Manager struct {// Manager manages plugins}	Binaries() []string	// Binaries returns the list of binary names this plugin provides	Install(version string, installDir string) error	// Install installs the downloaded version	Download(version string, destDir string) error	// Download downloads the specified version