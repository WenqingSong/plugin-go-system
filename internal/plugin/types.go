package plugin

// PluginConfig holds the plugin configuration from plugin.json.
type PluginConfig struct {
	Name        string `json:"name"`
	Version     string `json:"version"`
	Description string `json:"description"`
	Enabled     bool   `json:"enabled"`
	Command     string `json:"command"`
	TimeoutMs   int    `json:"timeout_ms"`
}

// PluginInfo represents runtime information about a loaded plugin.
type PluginInfo struct {
	Config PluginConfig
}

// PluginInput is the input data passed to a plugin for execution.
type PluginInput struct {
	// TODO: define input fields in later stages
}

// PluginResult is the output returned by a plugin after execution.
type PluginResult struct {
	// TODO: define result fields in later stages
}
