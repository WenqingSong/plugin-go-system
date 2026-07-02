package plugin

import (
	"bytes"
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
//  3. 启动插件进程，通过 stdin 传入 PluginInput JSON
//  4. 读取 stdout 并解析为 PluginOutput
//  5. 根据 PluginOutput.Success 和进程退出码判定最终状态
//  6. 记录执行耗时
//
// 当前阶段不做超时控制，config.TimeoutMS 暂不使用。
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

	// 创建子进程
	cmd := exec.Command(config.Command)
	cmd.Stdin = bytes.NewReader(inputJSON)

	var stdoutBuf, stderrBuf bytes.Buffer
	cmd.Stdout = &stdoutBuf
	cmd.Stderr = &stderrBuf

	// 启动并等待
	if err := cmd.Run(); err != nil {
		errMsg := fmt.Sprintf("plugin process error: %v", err)
		if stderrBuf.Len() > 0 {
			// 去掉末尾可能的换行
			stderrStr := bytes.TrimRight(stderrBuf.Bytes(), "\n\r")
			errMsg += fmt.Sprintf(", stderr: %s", stderrStr)
		}
		return PluginResult{
			PluginName: config.Name,
			Version:    config.Version,
			Status:     ExecutionStatusFailed,
			Error:      errMsg,
			DurationMS: time.Since(startTime).Milliseconds(),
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
			DurationMS: time.Since(startTime).Milliseconds(),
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
			DurationMS: time.Since(startTime).Milliseconds(),
		}
	}

	// 执行成功
	return PluginResult{
		PluginName: config.Name,
		Version:    config.Version,
		Status:     ExecutionStatusSuccess,
		Data:       output.Data,
		DurationMS: time.Since(startTime).Milliseconds(),
	}
}
