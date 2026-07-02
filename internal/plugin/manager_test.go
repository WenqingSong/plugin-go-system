package plugin

import (
	"testing"
)

// makeConfigs 创建测试用的插件配置列表。
func makeConfigs(names []string, enabled bool) []PluginConfig {
	configs := make([]PluginConfig, len(names))
	for i, name := range names {
		configs[i] = PluginConfig{
			Name:        name,
			Version:     "1.0.0",
			Description: name + " plugin",
			Enabled:     enabled,
			Command:     "./bin/" + name,
			TimeoutMS:   5000,
		}
	}
	return configs
}

func TestNewPluginManager(t *testing.T) {
	t.Run("正常创建manager", func(t *testing.T) {
		configs := makeConfigs([]string{"plugin_a", "plugin_b"}, true)
		m, err := NewPluginManager(configs)
		if err != nil {
			t.Fatalf("创建 Manager 失败: %v", err)
		}
		if m == nil {
			t.Fatal("Manager 为 nil")
		}
	})

	t.Run("enabled配置初始化为enabled状态", func(t *testing.T) {
		configs := makeConfigs([]string{"plugin_a"}, true)
		m, _ := NewPluginManager(configs)
		info, ok := m.GetPluginInfo("plugin_a")
		if !ok {
			t.Fatal("找不到插件")
		}
		if info.Status != PluginStatusEnabled {
			t.Errorf("期望 status=enabled，实际: %s", info.Status)
		}
	})

	t.Run("disabled配置初始化为disabled状态", func(t *testing.T) {
		configs := makeConfigs([]string{"plugin_a"}, false)
		m, _ := NewPluginManager(configs)
		info, ok := m.GetPluginInfo("plugin_a")
		if !ok {
			t.Fatal("找不到插件")
		}
		if info.Status != PluginStatusDisabled {
			t.Errorf("期望 status=disabled，实际: %s", info.Status)
		}
	})

	t.Run("重复插件名称返回error", func(t *testing.T) {
		configs := []PluginConfig{
			{Name: "dup", Version: "1.0.0", Enabled: true, Command: "./bin/dup", TimeoutMS: 5000},
			{Name: "dup", Version: "1.0.0", Enabled: true, Command: "./bin/dup", TimeoutMS: 5000},
		}
		_, err := NewPluginManager(configs)
		if err == nil {
			t.Fatal("重复名称应返回 error")
		}
	})

	t.Run("返回顺序按插件名称升序", func(t *testing.T) {
		configs := makeConfigs([]string{"ccc", "aaa", "bbb"}, true)
		m, _ := NewPluginManager(configs)
		infos := m.ListPluginInfo()
		expected := []string{"aaa", "bbb", "ccc"}
		for i, info := range infos {
			if info.Name != expected[i] {
				t.Errorf("Index %d: 期望 %s，实际 %s", i, expected[i], info.Name)
			}
		}
	})
}

func TestListPluginInfo(t *testing.T) {
	configs := makeConfigs([]string{"plugin_a", "plugin_b"}, true)
	m, _ := NewPluginManager(configs)

	infos := m.ListPluginInfo()
	if len(infos) != 2 {
		t.Fatalf("期望 2 个插件，实际: %d", len(infos))
	}

	info := infos[0]
	if info.Name != "plugin_a" {
		t.Errorf("期望 name=plugin_a，实际: %s", info.Name)
	}
	if info.Version != "1.0.0" {
		t.Errorf("期望 version=1.0.0，实际: %s", info.Version)
	}
	if info.Status != PluginStatusEnabled {
		t.Errorf("期望 status=enabled，实际: %s", info.Status)
	}
	if info.Command != "./bin/plugin_a" {
		t.Errorf("期望 command=./bin/plugin_a，实际: %s", info.Command)
	}
}

func TestGetPluginInfo(t *testing.T) {
	configs := makeConfigs([]string{"plugin_a"}, true)
	m, _ := NewPluginManager(configs)

	// 存在的插件
	info, ok := m.GetPluginInfo("plugin_a")
	if !ok {
		t.Fatal("应找到插件")
	}
	if info.Name != "plugin_a" {
		t.Errorf("期望 name=plugin_a，实际: %s", info.Name)
	}

	// 不存在的插件
	_, ok = m.GetPluginInfo("nonexistent")
	if ok {
		t.Fatal("不应找到不存在的插件")
	}
}

func TestGetEnabledPluginConfigs(t *testing.T) {
	t.Run("只返回enabled状态插件", func(t *testing.T) {
		configs := makeConfigs([]string{"plugin_a", "plugin_b"}, true)
		m, _ := NewPluginManager(configs)

		enabled := m.GetEnabledPluginConfigs()
		if len(enabled) != 2 {
			t.Fatalf("期望 2 个 enabled，实际: %d", len(enabled))
		}
	})

	t.Run("disabled插件不返回", func(t *testing.T) {
		configs := []PluginConfig{
			{Name: "enabled_plugin", Version: "1.0.0", Enabled: true, Command: "./bin/enabled_plugin", TimeoutMS: 5000},
			{Name: "disabled_plugin", Version: "1.0.0", Enabled: false, Command: "./bin/disabled_plugin", TimeoutMS: 5000},
		}
		m, _ := NewPluginManager(configs)
		enabled := m.GetEnabledPluginConfigs()

		if len(enabled) != 1 {
			t.Fatalf("期望 1 个 enabled，实际: %d", len(enabled))
		}
		if enabled[0].Name != "enabled_plugin" {
			t.Errorf("期望 name=enabled_plugin，实际: %s", enabled[0].Name)
		}
	})

	t.Run("error状态插件不返回", func(t *testing.T) {
		configs := makeConfigs([]string{"plugin_a", "plugin_b"}, true)
		m, _ := NewPluginManager(configs)

		_ = m.MarkPluginError("plugin_b", "some error")

		enabled := m.GetEnabledPluginConfigs()
		if len(enabled) != 1 {
			t.Fatalf("期望 1 个 enabled（排除 error），实际: %d", len(enabled))
		}
	})

	t.Run("返回顺序稳定", func(t *testing.T) {
		configs := makeConfigs([]string{"ccc", "aaa", "bbb"}, true)
		m, _ := NewPluginManager(configs)

		enabled := m.GetEnabledPluginConfigs()
		expected := []string{"aaa", "bbb", "ccc"}
		for i, cfg := range enabled {
			if cfg.Name != expected[i] {
				t.Errorf("Index %d: 期望 %s，实际 %s", i, expected[i], cfg.Name)
			}
		}
	})
}

func TestEnablePlugin(t *testing.T) {
	t.Run("禁用插件可以启用", func(t *testing.T) {
		configs := makeConfigs([]string{"plugin_a"}, false)
		m, _ := NewPluginManager(configs)

		err := m.EnablePlugin("plugin_a")
		if err != nil {
			t.Fatalf("启用插件失败: %v", err)
		}

		info, _ := m.GetPluginInfo("plugin_a")
		if info.Status != PluginStatusEnabled {
			t.Errorf("期望 status=enabled，实际: %s", info.Status)
		}
		if !info.Enabled {
			t.Error("期望 Enabled=true")
		}
	})

	t.Run("启用后出现在GetEnabledPluginConfigs中", func(t *testing.T) {
		configs := makeConfigs([]string{"plugin_a"}, false)
		m, _ := NewPluginManager(configs)
		_ = m.EnablePlugin("plugin_a")

		enabled := m.GetEnabledPluginConfigs()
		if len(enabled) != 1 {
			t.Fatalf("期望 1 个 enabled，实际: %d", len(enabled))
		}
	})

	t.Run("不存在插件返回error", func(t *testing.T) {
		configs := makeConfigs([]string{"plugin_a"}, true)
		m, _ := NewPluginManager(configs)

		err := m.EnablePlugin("nonexistent")
		if err == nil {
			t.Fatal("不存在的插件应返回 error")
		}
	})
}

func TestDisablePlugin(t *testing.T) {
	t.Run("启用插件可以禁用", func(t *testing.T) {
		configs := makeConfigs([]string{"plugin_a"}, true)
		m, _ := NewPluginManager(configs)

		err := m.DisablePlugin("plugin_a")
		if err != nil {
			t.Fatalf("禁用插件失败: %v", err)
		}

		info, _ := m.GetPluginInfo("plugin_a")
		if info.Status != PluginStatusDisabled {
			t.Errorf("期望 status=disabled，实际: %s", info.Status)
		}
		if info.Enabled {
			t.Error("期望 Enabled=false")
		}
	})

	t.Run("禁用后不出现在GetEnabledPluginConfigs中", func(t *testing.T) {
		configs := makeConfigs([]string{"plugin_a"}, true)
		m, _ := NewPluginManager(configs)
		_ = m.DisablePlugin("plugin_a")

		enabled := m.GetEnabledPluginConfigs()
		if len(enabled) != 0 {
			t.Fatalf("期望 0 个 enabled，实际: %d", len(enabled))
		}
	})

	t.Run("不存在插件返回error", func(t *testing.T) {
		configs := makeConfigs([]string{"plugin_a"}, true)
		m, _ := NewPluginManager(configs)

		err := m.DisablePlugin("nonexistent")
		if err == nil {
			t.Fatal("不存在的插件应返回 error")
		}
	})
}

func TestMarkPluginError(t *testing.T) {
	t.Run("插件可被标记为error", func(t *testing.T) {
		configs := makeConfigs([]string{"plugin_a"}, true)
		m, _ := NewPluginManager(configs)

		err := m.MarkPluginError("plugin_a", "connection refused")
		if err != nil {
			t.Fatalf("标记错误失败: %v", err)
		}

		info, _ := m.GetPluginInfo("plugin_a")
		if info.Status != PluginStatusError {
			t.Errorf("期望 status=error，实际: %s", info.Status)
		}
		if info.Error != "connection refused" {
			t.Errorf("期望 error='connection refused'，实际: %s", info.Error)
		}
	})

	t.Run("PluginInfo中error字段有值", func(t *testing.T) {
		configs := makeConfigs([]string{"plugin_a"}, true)
		m, _ := NewPluginManager(configs)
		_ = m.MarkPluginError("plugin_a", "timeout")

		infos := m.ListPluginInfo()
		if infos[0].Error != "timeout" {
			t.Errorf("期望 error='timeout'，实际: %s", infos[0].Error)
		}
	})

	t.Run("error状态插件不出现在GetEnabledPluginConfigs中", func(t *testing.T) {
		configs := makeConfigs([]string{"plugin_a"}, true)
		m, _ := NewPluginManager(configs)
		_ = m.MarkPluginError("plugin_a", "some error")

		enabled := m.GetEnabledPluginConfigs()
		if len(enabled) != 0 {
			t.Fatalf("error 插件不应出现在 enabled 中，实际: %d", len(enabled))
		}
	})

	t.Run("空errMsg时使用默认错误信息", func(t *testing.T) {
		configs := makeConfigs([]string{"plugin_a"}, true)
		m, _ := NewPluginManager(configs)

		_ = m.MarkPluginError("plugin_a", "")
		info, _ := m.GetPluginInfo("plugin_a")
		if info.Error != "unknown plugin error" {
			t.Errorf("期望默认错误信息，实际: %s", info.Error)
		}
	})

	t.Run("不存在插件返回error", func(t *testing.T) {
		configs := makeConfigs([]string{"plugin_a"}, true)
		m, _ := NewPluginManager(configs)

		err := m.MarkPluginError("nonexistent", "error")
		if err == nil {
			t.Fatal("不存在的插件应返回 error")
		}
	})
}
