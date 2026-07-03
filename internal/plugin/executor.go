package plugin

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"time"
)

// ExecutePlugin 执行单个插件进程，返回执行结果。
//
// 执行流程：
//  1. 如果插件被禁用，返回 ExecutionStatusDisabled
//  2. 如果命令为空，返回 ExecutionStatusFailed
//  3. 如果 TimeoutMS <= 0，返回 ExecutionStatusFailed
//  4. 使用 context.WithTimeout 设置超时
//  5. 启动插件进程，通过 stdin 传入 PluginInput JSON
//  6. 读取 stdout 并解析为 PluginOutput
//  7. 根据 PluginOutput.Success 和进程退出码判定最终状态
//  8. 超时时捕获 context.DeadlineExceeded，返回 ExecutionStatusTimeout
//  9. 记录执行耗时
func ExecutePlugin(config PluginConfig, input PluginInput) PluginResult {
	startTime := time.Now()

	// 插件被禁用
	if !config.Enabled {
		return PluginResult{
			PluginName: config.Name,
			Version:    config.Version,
			Status:     ExecutionStatusDisabled,
			Error:      "plugin disabled",
			DurationMS: time.Since(startTime).Milliseconds(),
		}
	}

	// 命令为空
	if config.Command == "" {
		return PluginResult{
			PluginName: config.Name,
			Version:    config.Version,
			Status:     ExecutionStatusFailed,
			Error:      "plugin command is empty",
			DurationMS: time.Since(startTime).Milliseconds(),
		}
	}

	// TimeoutMS 无效
	if config.TimeoutMS <= 0 {
		return PluginResult{
			PluginName: config.Name,
			Version:    config.Version,
			Status:     ExecutionStatusFailed,
			Error:      fmt.Sprintf("timeout_ms must be greater than 0, current: %d", config.TimeoutMS),
			DurationMS: time.Since(startTime).Milliseconds(),
		}
	}

	// 编码输入
	inputJSON, err := json.Marshal(input)
	if err != nil {
		return PluginResult{
			PluginName: config.Name,
			Version:    config.Version,
			Status:     ExecutionStatusFailed,
			Error:      fmt.Sprintf("encode input failed: %v", err),
			DurationMS: time.Since(startTime).Milliseconds(),
		}
	}

	// 创建带超时的 context
	timeout := time.Duration(config.TimeoutMS) * time.Millisecond
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	// 使用 exec.CommandContext 创建子进程
	cmd := exec.CommandContext(ctx, config.Command)
	cmd.Stdin = bytes.NewReader(inputJSON)

	var stdoutBuf, stderrBuf bytes.Buffer
	cmd.Stdout = &stdoutBuf
	cmd.Stderr = &stderrBuf

	// 启动并等待
	runErr := cmd.Run()
	durationMS := time.Since(startTime).Milliseconds()

	// 检查是否超时
	if ctx.Err() == context.DeadlineExceeded {
		errMsg := "plugin execution timeout"
		if stderrBuf.Len() > 0 {
			stderrStr := bytes.TrimRight(stderrBuf.Bytes(), "\n\r")
			errMsg += fmt.Sprintf(", stderr: %s", stderrStr)
		}
		return PluginResult{
			PluginName: config.Name,
			Version:    config.Version,
			Status:     ExecutionStatusTimeout,
			Error:      errMsg,
			DurationMS: durationMS,
		}
	}

	// 进程执行错误（非超时）
	if runErr != nil {
		errMsg := fmt.Sprintf("plugin process error: %v", runErr)
		if stderrBuf.Len() > 0 {
			stderrStr := bytes.TrimRight(stderrBuf.Bytes(), "\n\r")
			errMsg += fmt.Sprintf(", stderr: %s", stderrStr)
		}
		return PluginResult{
			PluginName: config.Name,
			Version:    config.Version,
			Status:     ExecutionStatusFailed,
			Error:      errMsg,
			DurationMS: durationMS,
		}
	}

	// 解析 stdout 为 PluginOutput
	var output PluginOutput
	if err := json.Unmarshal(stdoutBuf.Bytes(), &output); err != nil {
		return PluginResult{
			PluginName: config.Name,
			Version:    config.Version,
			Status:     ExecutionStatusFailed,
			Error:      fmt.Sprintf("parse plugin output failed: %v, stdout: %s", err, bytes.TrimSpace(stdoutBuf.Bytes())),
			DurationMS: durationMS,
		}
	}

	// 业务失败
	if !output.Success {
		return PluginResult{
			PluginName: config.Name,
			Version:    config.Version,
			Status:     ExecutionStatusFailed,
			Error:      output.Error,
			Data:       output.Data,
			DurationMS: durationMS,
		}
	}

	// 执行成功
	return PluginResult{
		PluginName: config.Name,
		Version:    config.Version,
		Status:     ExecutionStatusSuccess,
		Data:       output.Data,
		DurationMS: durationMS,
	}
}
