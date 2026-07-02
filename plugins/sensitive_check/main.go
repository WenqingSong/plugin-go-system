package main

import (
	"encoding/json"
	"os"
	"strings"

	"plugin-runner/internal/plugin"
)

// sensitiveWords 内置敏感词列表。
var sensitiveWords = []string{"bad", "illegal", "attack"}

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

	// 转为小写进行不区分大小写的匹配
	lowerText := strings.ToLower(text)

	var hitWords []string
	for _, word := range sensitiveWords {
		if strings.Contains(lowerText, word) {
			hitWords = append(hitWords, word)
		}
	}

	if hitWords == nil {
		hitWords = []string{}
	}

	output := plugin.PluginOutput{
		Success: true,
		Data: map[string]interface{}{
			"has_sensitive": len(hitWords) > 0,
			"words":         hitWords,
		},
	}
	json.NewEncoder(os.Stdout).Encode(output)
}
