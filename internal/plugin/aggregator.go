package plugin

// AggregateResults 汇总多个插件的执行结果，生成 ExecutionResponse。
//
// 将 []PluginResult 中的各状态分别计数，构造 ExecutionSummary 和最终返回结构体。
func AggregateResults(taskID string, results []PluginResult) ExecutionResponse {
	summary := ExecutionSummary{
		Total: len(results),
	}

	for _, r := range results {
		switch r.Status {
		case ExecutionStatusSuccess:
			summary.Success++
		case ExecutionStatusFailed:
			summary.Failed++
		case ExecutionStatusDisabled:
			summary.Disabled++
		case ExecutionStatusTimeout:
			summary.Timeout++
		}
	}

	// 确保 Results 非 nil
	if results == nil {
		results = []PluginResult{}
	}

	return ExecutionResponse{
		TaskID:  taskID,
		Summary: summary,
		Results: results,
	}
}
