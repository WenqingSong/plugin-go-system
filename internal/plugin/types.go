package plugin

// PluginStatus 表示插件的状态。
type PluginStatus string

const (
	// PluginStatusEnabled 表示插件已启用。
	PluginStatusEnabled PluginStatus = "enabled"
	// PluginStatusDisabled 表示插件已禁用。
	PluginStatusDisabled PluginStatus = "disabled"
	// PluginStatusError 表示插件配置或运行状态异常。
	PluginStatusError PluginStatus = "error"
)

// ExecutionStatus 表示插件执行结果的状态。
type ExecutionStatus string

const (
	// ExecutionStatusSuccess 表示插件执行成功。
	ExecutionStatusSuccess ExecutionStatus = "success"
	// ExecutionStatusFailed 表示插件执行失败。
	ExecutionStatusFailed ExecutionStatus = "failed"
	// ExecutionStatusDisabled 表示插件被禁用，未执行。
	ExecutionStatusDisabled ExecutionStatus = "disabled"
	// ExecutionStatusTimeout 表示插件执行超时。
	ExecutionStatusTimeout ExecutionStatus = "timeout"
)

// PluginConfig 表示从 plugin.json 加载的插件配置。
type PluginConfig struct {
	// Name 插件名称。
	Name string `json:"name"`
	// Version 插件版本。
	Version string `json:"version"`
	// Description 插件描述。
	Description string `json:"description"`
	// Enabled 是否启用。
	Enabled bool `json:"enabled"`
	// Command 插件可执行文件路径。
	Command string `json:"command"`
	// TimeoutMS 插件执行超时时间，单位毫秒。
	TimeoutMS int `json:"timeout_ms"`
}

// PluginInfo 表示插件元信息，用于主程序展示插件状态。
type PluginInfo struct {
	// Name 插件名称。
	Name string `json:"name"`
	// Version 插件版本。
	Version string `json:"version"`
	// Description 插件描述。
	Description string `json:"description"`
	// Enabled 是否启用。
	Enabled bool `json:"enabled"`
	// Status 当前插件状态。
	Status PluginStatus `json:"status"`
	// Command 插件可执行文件路径。
	Command string `json:"command,omitempty"`
	// Error 插件错误信息。
	Error string `json:"error,omitempty"`
}

// PluginInput 表示主程序接收的输入数据。
type PluginInput struct {
	// TaskID 任务 ID。
	TaskID string `json:"task_id"`
	// Data 输入数据，当前示例中包含 text 字段。
	Data map[string]interface{} `json:"data"`
}

// PluginOutput 表示单个插件通过 stdout 返回给主程序的输出。
type PluginOutput struct {
	// Success 插件自身声明是否执行成功。
	Success bool `json:"success"`
	// Data 插件返回的数据。
	Data map[string]interface{} `json:"data,omitempty"`
	// Error 插件返回的错误信息。
	Error string `json:"error,omitempty"`
}

// PluginResult 表示主程序记录的单个插件执行结果。
type PluginResult struct {
	// PluginName 插件名称。
	PluginName string `json:"plugin"`
	// Version 插件版本。
	Version string `json:"version"`
	// Status 主程序记录的执行状态。
	Status ExecutionStatus `json:"status"`
	// Data 插件执行结果数据。
	Data map[string]interface{} `json:"data,omitempty"`
	// Error 插件执行错误信息。
	Error string `json:"error,omitempty"`
	// DurationMS 插件执行耗时，单位毫秒。
	DurationMS int64 `json:"duration_ms,omitempty"`
}

// ExecutionSummary 表示执行汇总信息。
type ExecutionSummary struct {
	// Total 插件总数。
	Total int `json:"total"`
	// Success 执行成功数量。
	Success int `json:"success"`
	// Failed 执行失败数量。
	Failed int `json:"failed"`
	// Disabled 被禁用数量。
	Disabled int `json:"disabled"`
	// Timeout 执行超时数量。
	Timeout int `json:"timeout"`
}

// ExecutionResponse 表示主程序最终输出结构体。
type ExecutionResponse struct {
	// TaskID 任务 ID。
	TaskID string `json:"task_id"`
	// Summary 执行汇总。
	Summary ExecutionSummary `json:"summary"`
	// Results 每个插件的执行结果列表。
	Results []PluginResult `json:"results"`
}
