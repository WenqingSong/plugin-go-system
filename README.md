# Plugin Runner

## 1. 项目简介

Plugin Runner 是一个基于 Go 标准库实现的轻量级插件化执行系统。主程序不直接依赖具体业务插件，通过读取 `plugins/` 目录下的插件配置，执行已启用插件，并汇总输出结果。

**项目定位：**

- 本项目用于面试前工程能力评估。
- 项目重点不是 Web CRUD，而是插件化架构、模块解耦、异常隔离和可扩展设计。
- 当前版本以 CLI 方式运行，不提供 HTTP 接口。

## 2. 当前完成度

| 项目期 | 内容 | 状态 |
|--------|------|------|
| P0 | 项目骨架与开发规范 | ✅ 已完成 |
| P1 | 核心数据结构定义 | ✅ 已完成 |
| P2 | 插件配置加载机制 | ✅ 已完成 |
| P3 | 插件管理机制 | ✅ 已完成 |
| P4 | 单插件进程执行 | ✅ 已完成 |
| P5 | 执行结果汇总 | ✅ 已完成 |
| P6 | 示例插件真实逻辑 | ✅ 已完成 |
| P7 | 完整执行链路联调 | ✅ 已完成 |
| P8 | 最终交付说明完善 | ✅ 当前任务 |

## 3. 技术约束

- Go 1.20+
- 仅使用 Go 标准库
- 不使用 GoFrame、Gin、Echo、Kratos、go-zero 等完整框架
- 不使用 HashiCorp go-plugin、Go 官方 plugin 包等现成插件系统
- 不使用数据库
- 不使用 HTTP 框架
- 当前版本不引入第三方库

## 4. 项目结构

```
plugin-runner/
├── cmd/plugin-runner/          # CLI 主程序入口
│   └── main.go
├── internal/plugin/            # 插件系统核心模块
│   ├── types.go                # 核心数据结构定义
│   ├── loader.go               # 插件配置加载器
│   ├── manager.go              # 插件管理器
│   ├── executor.go             # 插件执行器
│   ├── aggregator.go           # 结果汇总器
│   └── *_test.go               # 单元测试
├── plugins/                    # 示例插件目录
│   ├── text_length/            # 文本长度统计
│   ├── word_count/             # 单词数量统计
│   └── sensitive_check/        # 敏感词检测
├── examples/                   # 输入样例
│   └── input.json
├── docs/                       # 中文文档体系
│   ├── 00-项目总览与交接/
│   ├── 01-架构设计/
│   ├── 02-开发记录/
│   ├── 03-开发规划/
│   └── 04-Prompt记录/
├── bin/                        # 编译产物目录
├── Makefile                    # 工程化命令
└── go.mod
```

## 5. 核心模块说明

### types.go

定义插件系统的核心数据结构：

- `PluginConfig`：插件配置（name、version、description、enabled、command、timeout_ms）
- `PluginInfo`：插件运行时元信息（含 status、error）
- `PluginInput`：主程序传入插件的输入数据
- `PluginOutput`：插件返回的输出数据
- `PluginResult`：单个插件的执行结果
- `ExecutionSummary`：执行汇总（total、success、failed、disabled、timeout 计数）
- `ExecutionResponse`：最终输出结构（task_id、summary、results）

### loader.go

从 `plugins/` 目录扫描插件配置：

- 读取每个插件目录下的 `plugin.json`
- 校验 name、version、command、timeout_ms
- 使用 fail-fast 策略处理配置错误
- 按 Name 升序排序返回

### manager.go

管理插件运行时状态：

- 支持 enabled、disabled、error 三种状态
- 支持获取启用插件列表
- 支持查询单个插件信息
- 支持运行时启用/禁用/标记异常

### executor.go

通过 `os/exec` 执行单个插件进程：

- 通过 stdin 传入 PluginInput JSON
- 通过 stdout 读取 PluginOutput JSON
- 插件失败不会导致主程序崩溃
- 记录执行耗时（duration_ms）

### aggregator.go

汇总多个 PluginResult 并生成最终 ExecutionResponse：

- 按 success / failed / disabled / timeout 分类计数
- 空结果安全处理

## 6. 插件协议

插件统一遵守 JSON stdin/stdout 协议。主程序通过统一协议调用插件，不直接 import 插件业务代码。

**输入示例：**

```json
{
  "task_id": "task-001",
  "data": {
    "text": "hello world"
  }
}
```

**成功输出示例：**

```json
{
  "success": true,
  "data": {
    "length": 11
  }
}
```

**失败输出示例：**

```json
{
  "success": false,
  "error": "data.text is required"
}
```

**协议约束：**

- 插件 stdout 只能输出 JSON
- 插件业务失败应输出 `success: false`
- 插件进程异常退出也会被捕获为 failed

## 7. 示例插件

当前包含三个示例插件：

| 插件 | 功能 |
|------|------|
| text_length | 统计文本 Unicode 字符数 |
| word_count | 使用 strings.Fields 统计单词数 |
| sensitive_check | 检测 bad、illegal、attack 三个内置敏感词 |

## 8. 快速开始

```bash
go mod tidy
make build
make list
make run
```

命令说明：

- `make build` — 编译主程序和插件
- `make list` — 查看插件列表
- `make run` — 执行完整插件链路
- `make test` — build 后 run
- `make clean` — 清理编译产物，保留 bin/README.md

## 9. make list 示例

```json
{
  "plugins": [
    {
      "name": "sensitive_check",
      "version": "1.0.0",
      "description": "Checks if the input text contains sensitive words",
      "enabled": true,
      "status": "enabled",
      "command": "./bin/sensitive_check"
    },
    {
      "name": "text_length",
      "version": "1.0.0",
      "description": "Calculates the length of the input text",
      "enabled": true,
      "status": "enabled",
      "command": "./bin/text_length"
    },
    {
      "name": "word_count",
      "version": "1.0.0",
      "description": "Counts the number of words in the input text",
      "enabled": true,
      "status": "enabled",
      "command": "./bin/word_count"
    }
  ]
}
```

## 10. make run 示例

```json
{
  "task_id": "task-001",
  "summary": {
    "total": 3,
    "success": 3,
    "failed": 0,
    "disabled": 0,
    "timeout": 0
  },
  "results": [
    {
      "plugin": "sensitive_check",
      "version": "1.0.0",
      "status": "success",
      "data": {
        "has_sensitive": false
      },
      "duration_ms": 3
    },
    {
      "plugin": "text_length",
      "version": "1.0.0",
      "status": "success",
      "data": {
        "length": 41
      },
      "duration_ms": 2
    },
    {
      "plugin": "word_count",
      "version": "1.0.0",
      "status": "success",
      "data": {
        "count": 8
      },
      "duration_ms": 2
    }
  ]
}
```

> 注：duration_ms 会随机器环境变化，以上数值仅供参考。

## 11. 如何新增插件

新增插件流程：

1. 在 `plugins/` 下新建插件目录
2. 编写 `plugin.json`
3. 编写插件 `main.go`
4. 插件从 stdin 读取 PluginInput JSON
5. 插件向 stdout 输出 PluginOutput JSON
6. 在 Makefile 中添加插件编译命令
7. 执行 `make build` 和 `make run` 验证

`plugin.json` 示例：

```json
{
  "name": "demo_plugin",
  "version": "1.0.0",
  "description": "demo plugin",
  "enabled": true,
  "command": "./bin/demo_plugin",
  "timeout_ms": 3000
}
```

## 12. 设计取舍

**为什么不用完整框架：**

题目要求不使用完整框架。当前项目重点是插件机制本身——加载、管理、执行、汇总的完整闭环，而非 Web 层或 ORM 层。

**为什么不用现成插件系统：**

题目要求不使用现成插件系统。本项目通过标准库自行实现 Loader、Manager、Executor、Aggregator 四个模块，完整展示插件系统的核心设计思路。

**为什么采用进程式插件：**

- 主程序与插件解耦，不共享内存空间
- 插件异常不会直接拖垮主程序
- 未来更容易扩展到其他语言插件

**为什么当前使用串行执行：**

- 当前优先保证基础链路清晰可靠
- 串行执行便于调试和验证
- 并发执行属于后续增强项

## 13. 已实现能力与未实现能力

**已实现：**

- 插件配置加载（loader）
- 插件列表展示（make list）
- 插件状态管理（manager）
- 单插件进程执行（executor）
- JSON stdin/stdout 通信
- 插件失败隔离
- 多插件串行执行
- 执行结果汇总（aggregator）
- 三个示例插件

**未实现：**

- 超时控制
- 并发执行
- 热加载
- HTTP API
- Swagger
- 数据库存储
- 插件依赖关系
- 多语言插件示例

## 14. 文档入口

本项目文档位于 `docs/` 目录，采用中文优先规范。推荐阅读顺序：

1. `docs/00-项目总览与交接/项目上下文.md`
2. `docs/00-项目总览与交接/Agent交接说明.md`
3. `docs/00-项目总览与交接/开发规则.md`
4. `docs/01-架构设计/P7完整执行链路说明.md`
5. `docs/02-开发记录/变更记录.md`
6. `docs/03-开发规划/路线图.md`
