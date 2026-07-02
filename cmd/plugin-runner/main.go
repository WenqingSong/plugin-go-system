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

	// --list 模式：输出插件列表
	if listMode {
		configs, err := plugin.LoadPluginConfigs(pluginsDir)
		if err != nil {
			fmt.Fprintf(os.Stderr, "加载插件列表失败: %v\n", err)
			os.Exit(1)
		}

		var infos []plugin.PluginInfo
		for _, cfg := range configs {
			status := plugin.PluginStatusEnabled
			if !cfg.Enabled {
				status = plugin.PluginStatusDisabled
			}
			infos = append(infos, plugin.PluginInfo{
				Name:        cfg.Name,
				Version:     cfg.Version,
				Description: cfg.Description,
				Enabled:     cfg.Enabled,
				Status:      status,
				Command:     cfg.Command,
			})
		}

		resp := pluginListResponse{Plugins: infos}
		data, err := json.MarshalIndent(resp, "", "  ")
		if err != nil {
			fmt.Fprintf(os.Stderr, "序列化插件列表失败: %v\n", err)
			os.Exit(1)
		}

		fmt.Println(string(data))
		os.Exit(0)
	}

	// 默认模式：输出骨架提示
	fmt.Println("Plugin Runner - Project Skeleton Stage")
	fmt.Printf("Input file: %s\n", inputPath)
	fmt.Println("This is the skeleton stage. Plugin loading and execution are not implemented yet.")
}
