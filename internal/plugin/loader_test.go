package plugin

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// prepareTestPluginsDir 创建临时插件目录用于测试，返回目录路径和清理函数。
func prepareTestPluginsDir(t *testing.T) (string, func()) {
	t.Helper()

	tmpDir, err := os.MkdirTemp("", "plugin-loader-test")
	if err != nil {
		t.Fatalf("创建临时目录失败: %v", err)
	}

	cleanup := func() {
		os.RemoveAll(tmpDir)
	}

	return tmpDir, cleanup
}

// writePluginJSON 在指定目录下写入 plugin.json。
func writePluginJSON(t *testing.T, dir string, cfg PluginConfig) {
	t.Helper()

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		t.Fatalf("序列化插件配置失败: %v", err)
	}

	configPath := filepath.Join(dir, "plugin.json")
	if err := os.WriteFile(configPath, data, 0644); err != nil {
		t.Fatalf("写入 plugin.json 失败: %v", err)
	}
}

func TestLoadPluginConfigsSuccess(t *testing.T) {
	// 使用当前项目真实的 ./plugins 目录
	configs, err := LoadPluginConfigs("../../plugins")
	if err != nil {
		t.Fatalf("加载真实插件配置失败: %v", err)
	}
	if len(configs) != 3 {
		t.Fatalf("期望 3 个配置，实际: %d", len(configs))
	}

	// 按 Name 升序排序的验证
	expectedNames := []string{"sensitive_check", "text_length", "word_count"}
	for i, cfg := range configs {
		if cfg.Name != expectedNames[i] {
			t.Errorf("Index %d: 期望 name=%s，实际: %s", i, expectedNames[i], cfg.Name)
		}
	}
}

func TestLoadPluginConfigsNonexistentDir(t *testing.T) {
	_, err := LoadPluginConfigs("/nonexistent/path/12345")
	if err == nil {
		t.Fatal("不存在的目录应返回 error")
	}
}

func TestLoadPluginConfigsMissingPluginJSON(t *testing.T) {
	tmpDir, cleanup := prepareTestPluginsDir(t)
	defer cleanup()

	pluginDir := filepath.Join(tmpDir, "no_config")
	if err := os.Mkdir(pluginDir, 0755); err != nil {
		t.Fatalf("创建插件目录失败: %v", err)
	}
	// 不写入 plugin.json

	_, err := LoadPluginConfigs(tmpDir)
	if err == nil {
		t.Fatal("缺少 plugin.json 应返回 error")
	}
}

func TestLoadPluginConfigsInvalidJSON(t *testing.T) {
	tmpDir, cleanup := prepareTestPluginsDir(t)
	defer cleanup()

	pluginDir := filepath.Join(tmpDir, "bad_json")
	if err := os.Mkdir(pluginDir, 0755); err != nil {
		t.Fatalf("创建插件目录失败: %v", err)
	}

	configPath := filepath.Join(pluginDir, "plugin.json")
	if err := os.WriteFile(configPath, []byte("{invalid json"), 0644); err != nil {
		t.Fatalf("写入非法 JSON 失败: %v", err)
	}

	_, err := LoadPluginConfigs(tmpDir)
	if err == nil {
		t.Fatal("非法 JSON 应返回 error")
	}
}

func TestLoadPluginConfigsInvalidConfig(t *testing.T) {
	tests := []struct {
		name string
		cfg  PluginConfig
	}{
		{
			name: "Name为空",
			cfg:  PluginConfig{Name: "", Version: "1.0.0", Command: "./bin/test", TimeoutMS: 5000},
		},
		{
			name: "Version为空",
			cfg:  PluginConfig{Name: "test", Version: "", Command: "./bin/test", TimeoutMS: 5000},
		},
		{
			name: "Command为空",
			cfg:  PluginConfig{Name: "test", Version: "1.0.0", Command: "", TimeoutMS: 5000},
		},
		{
			name: "TimeoutMS小于等于0",
			cfg:  PluginConfig{Name: "test", Version: "1.0.0", Command: "./bin/test", TimeoutMS: 0},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir, cleanup := prepareTestPluginsDir(t)
			defer cleanup()

			pluginDir := filepath.Join(tmpDir, "test")
			if err := os.Mkdir(pluginDir, 0755); err != nil {
				t.Fatalf("创建插件目录失败: %v", err)
			}
			writePluginJSON(t, pluginDir, tt.cfg)

			configs, err := LoadPluginConfigs(tmpDir)
			if err == nil {
				t.Fatal("期望返回 error，实际成功")
			}
			if len(configs) != 0 {
				t.Fatalf("期望 0 个配置，实际: %d", len(configs))
			}
		})
	}
}

func TestLoadPluginConfigsSkipNonDir(t *testing.T) {
	tmpDir, cleanup := prepareTestPluginsDir(t)
	defer cleanup()

	// 在 plugins 根目录放一个普通文件，不应被误识别
	filePath := filepath.Join(tmpDir, "readme.txt")
	if err := os.WriteFile(filePath, []byte("hello"), 0644); err != nil {
		t.Fatalf("创建文件失败: %v", err)
	}

	configs, err := LoadPluginConfigs(tmpDir)
	if err != nil {
		t.Errorf("普通文件应被跳过，不应报错: %v", err)
	}
	if len(configs) != 0 {
		t.Errorf("应跳过普通文件，期望 0 个配置，实际: %d", len(configs))
	}
}

func TestLoadPluginConfigsSkipHiddenDir(t *testing.T) {
	tmpDir, cleanup := prepareTestPluginsDir(t)
	defer cleanup()

	hiddenDir := filepath.Join(tmpDir, ".hidden_plugin")
	if err := os.Mkdir(hiddenDir, 0755); err != nil {
		t.Fatalf("创建隐藏目录失败: %v", err)
	}
	writePluginJSON(t, hiddenDir, PluginConfig{
		Name: ".hidden_plugin", Version: "1.0.0", Command: "./bin/hidden", TimeoutMS: 5000,
	})

	configs, err := LoadPluginConfigs(tmpDir)
	if err != nil {
		t.Errorf("隐藏目录应被跳过，不应报错: %v", err)
	}
	if len(configs) != 0 {
		t.Errorf("隐藏目录应被跳过，期望 0 个配置，实际: %d", len(configs))
	}
}

func TestValidatePluginConfig(t *testing.T) {
	// 合法配置
	t.Run("合法配置", func(t *testing.T) {
		tmpDir, cleanup := prepareTestPluginsDir(t)
		defer cleanup()

		pluginDir := filepath.Join(tmpDir, "my_plugin")
		if err := os.Mkdir(pluginDir, 0755); err != nil {
			t.Fatalf("创建插件目录失败: %v", err)
		}
		configPath := filepath.Join(pluginDir, "plugin.json")
		writePluginJSON(t, pluginDir, PluginConfig{
			Name: "my_plugin", Version: "1.0.0", Command: "./bin/my_plugin", TimeoutMS: 5000,
		})

		// 重新读取并校验
		cfg := PluginConfig{
			Name: "my_plugin", Version: "1.0.0", Command: "./bin/my_plugin", TimeoutMS: 5000,
		}
		if err := validatePluginConfig(cfg, configPath); err != nil {
			t.Errorf("合法配置应通过校验: %v", err)
		}
	})

	// Name 为空
	t.Run("Name为空", func(t *testing.T) {
		cfg := PluginConfig{Name: "", Version: "1.0.0", Command: "./bin/test", TimeoutMS: 5000}
		err := validatePluginConfig(cfg, "/fake/path/test/plugin.json")
		if err == nil {
			t.Fatal("期望返回 error")
		}
	})

	// Name 与目录名不一致
	t.Run("Name与目录名不一致", func(t *testing.T) {
		cfg := PluginConfig{Name: "wrong_name", Version: "1.0.0", Command: "./bin/test", TimeoutMS: 5000}
		err := validatePluginConfig(cfg, "/tmp/plugins/test/plugin.json")
		if err == nil {
			t.Fatal("期望返回 error")
		}
	})

	// Version 为空
	t.Run("Version为空", func(t *testing.T) {
		cfg := PluginConfig{Name: "test", Version: "", Command: "./bin/test", TimeoutMS: 5000}
		err := validatePluginConfig(cfg, "/tmp/plugins/test/plugin.json")
		if err == nil {
			t.Fatal("期望返回 error")
		}
	})

	// Command 为空
	t.Run("Command为空", func(t *testing.T) {
		cfg := PluginConfig{Name: "test", Version: "1.0.0", Command: "", TimeoutMS: 5000}
		err := validatePluginConfig(cfg, "/tmp/plugins/test/plugin.json")
		if err == nil {
			t.Fatal("期望返回 error")
		}
	})

	// TimeoutMS <= 0
	t.Run("TimeoutMS无效", func(t *testing.T) {
		cfg := PluginConfig{Name: "test", Version: "1.0.0", Command: "./bin/test", TimeoutMS: 0}
		err := validatePluginConfig(cfg, "/tmp/plugins/test/plugin.json")
		if err == nil {
			t.Fatal("期望返回 error")
		}
	})
}
