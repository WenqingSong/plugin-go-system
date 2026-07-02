package main

import (
	"encoding/json"
	"os"

	"plugin-runner/internal/plugin"
)

func main() {
	// 从 stdin 读取输入
	var input plugin.PluginInput
	if err := json.NewDecoder(os.Stdin).Decode(&input); err != nil {
		output := plugin.PluginOutput{
			Success: false,
			Error:   "failed to decode input: " + err.Error(),
		}
		json.NewEncoder(os.Stdout).Encode(output)
		return
	}

	// 获取 text 字段
	textVal, ok := input.Data["text"]
	if !ok {
		output := plugin.PluginOutput{
			Success: false,
			Error:   "data.text is required",
		}
		json.NewEncoder(os.Stdout).Encode(output)
		return
	}

	text, ok := textVal.(string)
	if !ok {
		output := plugin.PluginOutput{
			Success: false,
			Error:   "data.text is required",
		}
		json.NewEncoder(os.Stdout).Encode(output)
		return
	}

	// 按 Unicode 字符数统计
	length := len([]rune(text))

	// 输出成功结果
	output := plugin.PluginOutput{
		Success: true,
		Data: map[string]interface{}{
			"length": length,
		},
	}
	json.NewEncoder(os.Stdout).Encode(output)
}
