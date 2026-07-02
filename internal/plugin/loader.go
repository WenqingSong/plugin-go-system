package plugin

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

// LoadPluginConfigs 扫描指定目录下的所有插件子目录，读取每个插件的 plugin.json 并返回插件配置列表。
//
// 行为说明：
//   - 不会递归扫描，只处理 pluginsDir 的直接子目录
//   - 跳过非目录文件
//   - 跳过隐藏目录（以 '.' 开头）
//   - 每个非隐藏插件子目录必须存在 plugin.json
//   - 采用 fail-fast 策略：任何插件配置错误均立即返回 error，不会静默跳过
//   - 返回结果按 PluginConfig.Name 升序排序
func LoadPluginConfigs(pluginsDir string) ([]PluginConfig, error) {
	info, err := os.Stat(pluginsDir)
	if err != nil {
		return nil, fmt.Errorf("读取插件目录失败 %s: %w", pluginsDir, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%s 不是目录", pluginsDir)
	}

	dirEntries, err := os.ReadDir(pluginsDir)
	if err != nil {
		return nil, fmt.Errorf("读取插件目录失败 %s: %w", pluginsDir, err)
	}

	var configs []PluginConfig

	for _, entry := range dirEntries {
		// 跳过非目录
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		// 跳过隐藏目录
		if len(name) > 0 && name[0] == '.' {
			continue
		}

		configPath := filepath.Join(pluginsDir, name, "plugin.json")
		cfg, err := loadPluginConfigFile(configPath)
		if err != nil {
			return nil, fmt.Errorf("插件 %s: %w", name, err)
		}

		if err := validatePluginConfig(cfg, configPath); err != nil {
			return nil, fmt.Errorf("插件 %s: %w", name, err)
		}

		configs = append(configs, cfg)
	}

	// 按 Name 升序排序
	sort.Slice(configs, func(i, j int) bool {
		return configs[i].Name < configs[j].Name
	})

	return configs, nil
}

// loadPluginConfigFile 读取指定路径的 plugin.json 并反序列化为 PluginConfig。
// 返回 PluginConfig 值类型，错误信息中会包含 configPath。
func loadPluginConfigFile(configPath string) (PluginConfig, error) {
	var cfg PluginConfig

	data, err := os.ReadFile(configPath)
	if err != nil {
		return cfg, fmt.Errorf("无法读取配置文件 %s: %w", configPath, err)
	}

	if err := json.Unmarshal(data, &cfg); err != nil {
		return cfg, fmt.Errorf("配置文件 %s JSON 解析失败: %w", configPath, err)
	}

	return cfg, nil
}

// validatePluginConfig 校验插件配置的必填字段和合法性。
//
// 校验规则：
//   - Name 不能为空
//   - Version 不能为空
//   - Command 不能为空
//   - TimeoutMS 必须大于 0
//   - plugin.json 中的 name 必须与插件目录名一致
//
// name 与目录名一致性检查是项目额外约束，用于避免插件名称和目录名称不一致导致定位困难。
func validatePluginConfig(config PluginConfig, configPath string) error {
	// 从 configPath 推导插件目录名
	dirName := filepath.Base(filepath.Dir(configPath))

	if config.Name == "" {
		return fmt.Errorf("配置文件 %s 中 name 字段不能为空", configPath)
	}
	if config.Name != dirName {
		return fmt.Errorf("配置文件 %s 中 name 字段 %q 与目录名 %q 不一致", configPath, config.Name, dirName)
	}
	if config.Version == "" {
		return fmt.Errorf("配置文件 %s 中 version 字段不能为空", configPath)
	}
	if config.Command == "" {
		return fmt.Errorf("配置文件 %s 中 command 字段不能为空", configPath)
	}
	if config.TimeoutMS <= 0 {
		return fmt.Errorf("配置文件 %s 中 timeout_ms 必须大于 0，当前值: %d", configPath, config.TimeoutMS)
	}

	return nil
}
