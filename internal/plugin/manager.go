package plugin

import (
	"fmt"
	"sort"
)

// PluginManager 插件管理器，负责插件的生命周期状态管理。
// 不负责加载 plugin.json，也不负责执行插件。
type PluginManager struct {
	plugins map[string]*managedPlugin
	order   []string // 插件名称顺序，升序排列，用于稳定输出
}

// managedPlugin 插件内部运行时状态，不导出。
type managedPlugin struct {
	config PluginConfig
	status PluginStatus
	errMsg string
}

// NewPluginManager 根据 []PluginConfig 创建 PluginManager。
// 如果 configs 中出现重复 Name，返回 error。
// 根据 PluginConfig.Enabled 初始化状态：true → enabled，false → disabled。
// order 按插件名称升序排序，保证输出稳定。
// 不修改传入的 configs 原始切片。
func NewPluginManager(configs []PluginConfig) (*PluginManager, error) {
	m := &PluginManager{
		plugins: make(map[string]*managedPlugin, len(configs)),
		order:   make([]string, 0, len(configs)),
	}

	for i := range configs {
		cfg := configs[i]
		if _, exists := m.plugins[cfg.Name]; exists {
			return nil, fmt.Errorf("插件名称 %q 重复", cfg.Name)
		}

		status := PluginStatusEnabled
		if !cfg.Enabled {
			status = PluginStatusDisabled
		}

		copiedConfig := cfg // 拷贝一份，不持有外部切片元素指针
		m.plugins[cfg.Name] = &managedPlugin{
			config: copiedConfig,
			status: status,
		}
		m.order = append(m.order, cfg.Name)
	}

	// 按插件名称升序排序
	sort.Strings(m.order)

	return m, nil
}

// ListPluginInfo 返回所有插件元信息，顺序按插件名称升序。
// 返回的是新切片，不暴露内部指针。
func (m *PluginManager) ListPluginInfo() []PluginInfo {
	result := make([]PluginInfo, 0, len(m.order))
	for _, name := range m.order {
		mp := m.plugins[name]
		result = append(result, m.toPluginInfo(name, mp))
	}
	return result
}

// GetPluginInfo 根据插件名称获取单个插件元信息。
// 找到返回 PluginInfo, true；未找到返回零值, false。
func (m *PluginManager) GetPluginInfo(name string) (PluginInfo, bool) {
	mp, ok := m.plugins[name]
	if !ok {
		return PluginInfo{}, false
	}
	return m.toPluginInfo(name, mp), true
}

// GetEnabledPluginConfigs 返回当前状态为 enabled 的插件配置。
// 不返回 disabled 或 error 状态插件。返回顺序按插件名称升序。
// 返回的是新切片，不暴露内部指针。
func (m *PluginManager) GetEnabledPluginConfigs() []PluginConfig {
	var result []PluginConfig
	for _, name := range m.order {
		mp := m.plugins[name]
		if mp.status == PluginStatusEnabled {
			result = append(result, mp.config)
		}
	}
	return result
}

// EnablePlugin 将指定插件状态改为 enabled，同步设置 config.Enabled 为 true，清空 errMsg。
// 如果插件不存在，返回 error。
func (m *PluginManager) EnablePlugin(name string) error {
	mp, ok := m.plugins[name]
	if !ok {
		return fmt.Errorf("插件 %q 不存在", name)
	}
	mp.status = PluginStatusEnabled
	mp.config.Enabled = true
	mp.errMsg = ""
	return nil
}

// DisablePlugin 将指定插件状态改为 disabled，同步设置 config.Enabled 为 false，清空 errMsg。
// 如果插件不存在，返回 error。
func (m *PluginManager) DisablePlugin(name string) error {
	mp, ok := m.plugins[name]
	if !ok {
		return fmt.Errorf("插件 %q 不存在", name)
	}
	mp.status = PluginStatusDisabled
	mp.config.Enabled = false
	mp.errMsg = ""
	return nil
}

// MarkPluginError 将指定插件状态改为 error 并记录 errMsg。
// 如果 errMsg 为空，使用默认错误信息。
// 如果插件不存在，返回 error。
func (m *PluginManager) MarkPluginError(name string, errMsg string) error {
	mp, ok := m.plugins[name]
	if !ok {
		return fmt.Errorf("插件 %q 不存在", name)
	}
	mp.status = PluginStatusError
	if errMsg == "" {
		errMsg = "unknown plugin error"
	}
	mp.errMsg = errMsg
	return nil
}

// toPluginInfo 将内部 managedPlugin 转换为 PluginInfo。
func (m *PluginManager) toPluginInfo(name string, mp *managedPlugin) PluginInfo {
	return PluginInfo{
		Name:        name,
		Version:     mp.config.Version,
		Description: mp.config.Description,
		Enabled:     mp.config.Enabled,
		Status:      mp.status,
		Command:     mp.config.Command,
		Error:       mp.errMsg,
	}
}
