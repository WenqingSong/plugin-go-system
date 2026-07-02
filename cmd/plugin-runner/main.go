package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"plugin-runner/internal/plugin"
)

var (
	inputPath  string
	listMode   bool
	pluginsDir string
)

func init() {
	flag.StringVar(&inputPath, "input", "./examples/input.json", "输入文件路径")
	flag.BoolVar(&listMode, "list", false, "列出可用插件")
	flag.StringVar(&pluginsDir, "plugins", "./plugins", "插件目录路径")
}

// pluginListResponse 插件列表响应结构体。
type pluginListResponse struct {
	Plugins []plugin.PluginInfo `json:"plugins"`
}

func main() {
	flag.Parse()

	if listMode {
		handleList(pluginsDir)
		return
	}

	handleRun(inputPath, pluginsDir)
}

// handleList 加载插件配置并输出插件列表 JSON。
func handleList(pluginsDir string) {
	configs, err := plugin.LoadPluginConfigs(pluginsDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "加载插件配置失败: %v\n", err)
		os.Exit(1)
	}

	mgr, err := plugin.NewPluginManager(configs)
	if err != nil {
		fmt.Fprintf(os.Stderr, "创建插件管理器失败: %v\n", err)
		os.Exit(1)
	}

	resp := pluginListResponse{Plugins: mgr.ListPluginInfo()}
	writeJSON(resp)
}

// handleRun 执行完整插件链路：读取输入 → 加载配置 → 创建管理器 → 执行插件 → 汇总输出。
func handleRun(inputPath, pluginsDir string) {
	// 1. 读取输入
	pInput, err := readPluginInput(inputPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "读取输入文件失败: %v\n", err)
		os.Exit(1)
	}

	// 2. 加载插件配置
	configs, err := plugin.LoadPluginConfigs(pluginsDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "加载插件配置失败: %v\n", err)
		os.Exit(1)
	}

	// 3. 创建插件管理器
	mgr, err := plugin.NewPluginManager(configs)
	if err != nil {
		fmt.Fprintf(os.Stderr, "创建插件管理器失败: %v\n", err)
		os.Exit(1)
	}

	// 4. 逐个执行插件（串行）
	var results []plugin.PluginResult
	for _, info := range mgr.ListPluginInfo() {
		switch info.Status {
		case plugin.PluginStatusEnabled:
			result := plugin.ExecutePlugin(findConfig(configs, info.Name), *pInput)
			results = append(results, result)

		case plugin.PluginStatusDisabled:
			results = append(results, plugin.PluginResult{
				PluginName: info.Name,
				Version:    info.Version,
				Status:     plugin.ExecutionStatusDisabled,
				Error:      "plugin disabled",
			})

		case plugin.PluginStatusError:
			errMsg := info.Error
			if errMsg == "" {
				errMsg = "plugin status error"
			}
			results = append(results, plugin.PluginResult{
				PluginName: info.Name,
				Version:    info.Version,
				Status:     plugin.ExecutionStatusFailed,
				Error:      errMsg,
			})
		}
	}

	// 5. 汇总结果并输出
	resp := plugin.AggregateResults(pInput.TaskID, results)
	writeJSON(resp)
}

// findConfig 从原始配置列表中按名称查找 PluginConfig。
func findConfig(configs []plugin.PluginConfig, name string) plugin.PluginConfig {
	for _, cfg := range configs {
		if cfg.Name == name {
			return cfg
		}
	}
	return plugin.PluginConfig{Name: name}
}

// readPluginInput 读取并解析输入 JSON 文件。
func readPluginInput(path string) (*plugin.PluginInput, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("无法读取文件 %s: %w", path, err)
	}

	var input plugin.PluginInput
	if err := json.Unmarshal(data, &input); err != nil {
		return nil, fmt.Errorf("JSON 解析失败 %s: %w", path, err)
	}

	return &input, nil
}

// writeJSON 将 v 序列化为格式化 JSON 并输出到 stdout。
func writeJSON(v interface{}) {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "JSON 序列化失败: %v\n", err)
		os.Exit(1)
	}
	fmt.Println(string(data))
}
