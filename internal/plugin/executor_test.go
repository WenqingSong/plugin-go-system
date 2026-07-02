package plugin

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// buildTestPlugin 在临时目录中写入 main.go 并编译为可执行文件，返回可执行文件路径。
func buildTestPlugin(t *testing.T, dir, name, sourceCode string) string {
	t.Helper()

	srcPath := filepath.Join(dir, name+".go")
	if err := os.WriteFile(srcPath, []byte(sourceCode), 0644); err != nil {
		t.Fatalf("写入测试插件源码失败: %v", err)
	}

	binPath := filepath.Join(dir, name)
	buildCmd := exec.Command("go", "build", "-o", binPath, srcPath)
	if out, err := buildCmd.CombinedOutput(); err != nil {
		t.Fatalf("编译测试插件失败: %v, output: %s", err, out)
	}

	return binPath
}

func TestExecutePluginSuccess(t *testing.T) {
	tmpDir := t.TempDir()

	sourceCode := `
package main

import (
	"encoding/json"
	"os"
)

func main() {
	var input struct {
		TaskID string                 ` + "`" + `json:"task_id"` + "`" + `
		Data   map[string]interface{} ` + "`" + `json:"data"` + "`" + `
	}
	if err := json.NewDecoder(os.Stdin).Decode(&input); err != nil {
		os.Exit(1)
	}

	output := struct {
		Success bool                   ` + "`" + `json:"success"` + "`" + `
		Data    map[string]interface{} ` + "`" + `json:"data,omitempty"` + "`" + `
		Error   string                 ` + "`" + `json:"error,omitempty"` + "`" + `
	}{
		Success: true,
		Data: map[string]interface{}{
			"echo_task_id": input.TaskID,
		},
	}
	json.NewEncoder(os.Stdout).Encode(output)
}
`
	binPath := buildTestPlugin(t, tmpDir, "success_plugin", sourceCode)

	config := PluginConfig{
		Name:    "success_plugin",
		Version: "1.0.0",
		Enabled: true,
		Command: binPath,
	}
	input := PluginInput{
		TaskID: "task-001",
		Data:   map[string]interface{}{"text": "hello"},
	}

	result := ExecutePlugin(config, input)

	if result.Status != ExecutionStatusSuccess {
		t.Errorf("期望 status=success，实际: %s", result.Status)
	}
	if result.Error != "" {
		t.Errorf("期望 error 为空，实际: %s", result.Error)
	}
	if result.DurationMS < 0 {
		t.Errorf("期望 DurationMS >= 0，实际: %d", result.DurationMS)
	}

	echoVal, ok := result.Data["echo_task_id"]
	if !ok {
		t.Fatal("Data 中缺少 echo_task_id")
	}
	if echoVal != "task-001" {
		t.Errorf("期望 echo_task_id=task-001，实际: %v", echoVal)
	}
}

func TestExecutePluginDisabled(t *testing.T) {
	config := PluginConfig{
		Name:    "disabled_plugin",
		Version: "1.0.0",
		Enabled: false,
		Command: "./bin/disabled_plugin",
	}
	input := PluginInput{TaskID: "task-001"}

	result := ExecutePlugin(config, input)

	if result.Status != ExecutionStatusDisabled {
		t.Errorf("期望 status=disabled，实际: %s", result.Status)
	}
	if result.Error != "plugin disabled" {
		t.Errorf("期望 error='plugin disabled'，实际: %s", result.Error)
	}
}

func TestExecutePluginCommandEmpty(t *testing.T) {
	config := PluginConfig{
		Name:    "test_plugin",
		Version: "1.0.0",
		Enabled: true,
		Command: "",
	}
	input := PluginInput{TaskID: "task-001"}

	result := ExecutePlugin(config, input)

	if result.Status != ExecutionStatusFailed {
		t.Errorf("期望 status=failed，实际: %s", result.Status)
	}
	if result.Error == "" {
		t.Fatal("空 command 应返回 Error")
	}
}

func TestExecutePluginInvalidJSONOutput(t *testing.T) {
	tmpDir := t.TempDir()

	sourceCode := `
package main

import "fmt"

func main() {
	fmt.Println("not valid json output")
}
`
	binPath := buildTestPlugin(t, tmpDir, "bad_output_plugin", sourceCode)

	config := PluginConfig{
		Name:    "bad_output_plugin",
		Version: "1.0.0",
		Enabled: true,
		Command: binPath,
	}
	input := PluginInput{TaskID: "task-001"}

	result := ExecutePlugin(config, input)

	if result.Status != ExecutionStatusFailed {
		t.Errorf("期望 status=failed，实际: %s", result.Status)
	}
	if result.Error == "" {
		t.Fatal("非法 JSON 输出应返回 Error")
	}
	if !strings.Contains(result.Error, "not valid json output") {
		t.Errorf("Error 应包含原始输出，实际: %s", result.Error)
	}
}

func TestExecutePluginBusinessFailed(t *testing.T) {
	tmpDir := t.TempDir()

	sourceCode := `
package main

import (
	"encoding/json"
	"os"
)

func main() {
	var input struct {
		TaskID string                 ` + "`" + `json:"task_id"` + "`" + `
		Data   map[string]interface{} ` + "`" + `json:"data"` + "`" + `
	}
	if err := json.NewDecoder(os.Stdin).Decode(&input); err != nil {
		os.Exit(1)
	}

	output := struct {
		Success bool                   ` + "`" + `json:"success"` + "`" + `
		Data    map[string]interface{} ` + "`" + `json:"data,omitempty"` + "`" + `
		Error   string                 ` + "`" + `json:"error,omitempty"` + "`" + `
	}{
		Success: false,
		Error:   "business error",
	}
	json.NewEncoder(os.Stdout).Encode(output)
}
`
	binPath := buildTestPlugin(t, tmpDir, "business_fail_plugin", sourceCode)

	config := PluginConfig{
		Name:    "business_fail_plugin",
		Version: "1.0.0",
		Enabled: true,
		Command: binPath,
	}
	input := PluginInput{TaskID: "task-001"}

	result := ExecutePlugin(config, input)

	if result.Status != ExecutionStatusFailed {
		t.Errorf("期望 status=failed，实际: %s", result.Status)
	}
	if !strings.Contains(result.Error, "business error") {
		t.Errorf("Error 应包含 'business error'，实际: %s", result.Error)
	}
}

func TestExecutePluginProcessExitError(t *testing.T) {
	tmpDir := t.TempDir()

	sourceCode := `
package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "fatal runtime error")
	os.Exit(2)
}
`
	binPath := buildTestPlugin(t, tmpDir, "exit_error_plugin", sourceCode)

	config := PluginConfig{
		Name:    "exit_error_plugin",
		Version: "1.0.0",
		Enabled: true,
		Command: binPath,
	}
	input := PluginInput{TaskID: "task-001"}

	result := ExecutePlugin(config, input)

	if result.Status != ExecutionStatusFailed {
		t.Errorf("期望 status=failed，实际: %s", result.Status)
	}
	if result.Error == "" {
		t.Fatal("进程退出错误应返回 Error")
	}
	if !strings.Contains(result.Error, "fatal runtime error") {
		t.Errorf("Error 应包含 stderr 内容，实际: %s", result.Error)
	}
}
