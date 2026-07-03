# Plugin Runner

## 1. 项目简介

Plugin Runner 是一个基于 Go 标准库实现的轻量级插件化执行系统。

核心设计：

- 主程序不直接依赖具体业务插件。
- 主程序通过读取 `plugins/` 目录下的 `plugin.json` 加载插件配置。
- 主程序通过进程方式执行已启用插件。
- 主程序通过 JSON stdin/stdout 协议与插件通信。
- 最终将多个插件执行结果汇总输出。
- 当前版本是 CLI 项目，不是 Web 后端项目。

## 2. 项目背景

本项目对应面试前工程能力评估，重点考察：

- 工程设计与系统抽象能力
- 模块解耦与可扩展性
- 插件化架构设计
- 异常隔离意识
- 代码可维护性
- 长期演进能力

## 3. 当前完成度

| 项目期 | 内容 | 状态 |
|--------|------|------|
| P0 | 项目骨架与开发规范 | 已完成 |
| P1 | 核心数据结构定义 | 已完成 |
| P2 | 插件配置加载机制 | 已完成 |
| P3 | 插件管理机制 | 已完成 |
| P4 | 单插件进程执行 | 已完成 |
| P5 | 执行结果汇总 | 已完成 |
| P6 | 示例插件真实逻辑 | 已完成 |
| P7 | 完整执行链路联调 | 已完成 |
| P8 | 最终交付说明完善 | 已完成 |
| P9-T1-01 | 插件执行超时控制 | 已完成 |
| P9-T1-02 | 加分项取舍说明与最终收口 | 已完成 |

## 4. 技术约束

- Go 1.20+
- 仅使用 Go 标准库
- 不使用 GoFrame、Gin、Echo、Kratos、go-zero 等完整框架
- 不使用 HashiCorp go-plugin、Go 官方 plugin 包等现成插件系统
- 不使用数据库
- 不使用 HTTP 框架
- 当前版本不引入第三方库

## 5. 快速开始

```bash
go mod tidy
make build
make list
make run
make test
make clean
```

命令说明：

- `make build`：编译主程序和三个示例插件
- `make list`：查看插件元信息
- `make run`：执行完整插件链路
- `make test`：执行 build + run 验证
- `make clean`：清理编译产物，保留 bin/README.md

## 6. 项目结构

```
plugin-runner/
├── cmd/
│   └── plugin-runner/          # CLI 主程序入口
├── internal/
│   └── plugin/                 # 插件系统核心模块
├── plugins/
│   ├── text_length/            # 文本长度统计插件
│   ├── word_count/             # 单词数量统计插件
│   └── sensitive_check/        # 敏感词检测插件
├── examples/                   # 输入样例文件
├── docs/                       # 中文文档体系
├── bin/                        # 编译产物目录
├── Makefile                    # 工程化命令
├── go.mod
└── README.md
```

目录职责：

| 目录 | 职责 |
|------|------|
| `cmd/plugin-runner/` | CLI 主程序入口，负责参数解析与流程编排 |
| `internal/plugin/` | 插件系统核心模块（types、loader、manager、executor、aggregator）|
| `plugins/` | 示例插件目录，每个子目录包含 plugin.json 和 main.go |
| `examples/` | 输入 JSON 样例文件 |
| `docs/` | 中文开发文档体系 |
| `bin/` | 编译产物输出目录 |

## 7. 核心执行流程

```
examples/input.json
        ↓
main.go 读取输入
        ↓
Loader 加载 plugins/*/plugin.json
        ↓
Manager 管理插件状态
        ↓
Executor 串行执行 enabled 插件
        ↓
插件通过 stdin/stdout 交换 JSON
        ↓
Aggregator 汇总执行结果
        ↓
输出 ExecutionResponse JSON
```

## 8. 核心模块说明

### 8.1 types.go

定义核心数据结构：

- `PluginConfig`：插件配置（name、version、description、enabled、command、timeout_ms）
- `PluginInfo`：插件运行时元信息（含 status、error）
- `PluginInput`：主程序传入插件的输入数据
- `PluginOutput`：插件返回的输出数据
- `PluginResult`：单个插件的执行结果
- `ExecutionSummary`：执行汇总（total、success、failed、disabled、timeout 计数）
- `ExecutionResponse`：最终输出结构（task_id、summary、results）

### 8.2 loader.go

- 扫描 `plugins/` 目录
- 读取每个插件目录下的 `plugin.json`
- 校验必填字段：name、version、command、timeout_ms
- 使用 fail-fast 策略，配置错误时直接终止
- 按插件名称排序返回

### 8.3 manager.go

- 管理插件内存状态
- 支持 enabled、disabled、error 三种状态
- 支持筛选启用插件
- 当前不持久化修改 plugin.json

### 8.4 executor.go

- 使用 `context.WithTimeout` 和 `exec.CommandContext` 实现插件执行超时控制
- 将 PluginInput JSON 写入 stdin
- 从 stdout 读取 PluginOutput JSON
- 插件超时时返回 ExecutionStatusTimeout，不导致主程序崩溃
- 插件异常不会导致主程序崩溃

### 8.5 aggregator.go

- 汇总多个 PluginResult
- 统计 success、failed、disabled、timeout
- 输出 ExecutionResponse

## 9. 插件协议

插件必须遵守 JSON stdin/stdout 协议。

输入示例：

```json
{
  "task_id": "task-001",
  "data": {
    "text": "hello world"
  }
}
```

成功输出示例：

```json
{
  "success": true,
  "data": {
    "length": 11
  }
}
```

失败输出示例：

```json
{
  "success": false,
  "error": "data.text is required"
}
```

协议约束：

- 插件 stdout 只能输出 JSON。
- 插件业务失败使用 `success: false`。
- 插件不需要被主程序 import。
- 主程序只依赖统一协议，不依赖插件内部实现。

## 10. 示例插件

| 插件 | 功能 | 输出字段 |
|------|------|----------|
| text_length | 统计文本 Unicode 字符数 | length |
| word_count | 使用 strings.Fields 统计单词数 | count |
| sensitive_check | 检测 bad、illegal、attack 三个敏感词 | has_sensitive、words |

## 11. make list 示例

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
    }
  ]
}
```

实际输出包含三个插件：text_length、word_count、sensitive_check。

## 12. make run 示例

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
        "has_sensitive": false,
        "words": []
      }
    },
    {
      "plugin": "text_length",
      "version": "1.0.0",
      "status": "success",
      "data": {
        "length": 41
      }
    },
    {
      "plugin": "word_count",
      "version": "1.0.0",
      "status": "success",
      "data": {
        "count": 8
      }
    }
  ]
}
```

> duration_ms 会根据机器环境变化，示例中省略。实际输出可能包含该字段。

## 13. 如何新增插件

新增插件步骤：

1. 在 `plugins/` 下创建插件目录。
2. 编写 `plugin.json`。
3. 编写插件 `main.go`。
4. 从 stdin 读取 PluginInput JSON。
5. 向 stdout 输出 PluginOutput JSON。
6. 在 Makefile 中添加插件编译命令。
7. 执行 `make build`。
8. 执行 `make list` 验证插件加载。
9. 执行 `make run` 验证执行链路。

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

## 14. 设计取舍

### 14.1 为什么不用完整框架

题目要求不使用完整框架，且当前重点是插件系统本身——加载、管理、执行、汇总的完整闭环，不是 Web 服务。

### 14.2 为什么不用现成插件系统

题目要求不使用现成插件系统，因此没有使用 HashiCorp go-plugin、Go 官方 plugin 包等。本项目通过标准库自行实现 Loader、Manager、Executor、Aggregator 四个模块，完整展示插件系统的核心设计思路。

### 14.3 为什么采用进程式插件

- 主程序和插件解耦。
- 插件可以独立编译和维护。
- 插件失败不会直接拖垮主程序。
- 未来更容易扩展多语言插件。

### 14.4 为什么当前使用串行执行

- 当前优先保证基础链路清晰可靠。
- 并发执行属于后续增强项。
- 串行执行更便于调试和展示。

## 15. 已实现能力

- 插件配置加载
- 插件配置校验
- 插件列表展示
- 插件状态管理
- 插件启用/禁用状态识别
- 进程式插件隔离
- 单插件进程执行
- 插件执行超时控制
- 基于 timeout_ms 的执行时长限制
- 插件超时失败隔离
- 插件失败隔离
- JSON stdin/stdout 通信
- 多插件串行执行
- 执行结果汇总
- 三个示例插件
- Makefile 一键构建和运行
- 中文 docs 交接文档体系

## 16. 未实现能力

- 多语言插件示例
- 热加载 / 热卸载
- 插件依赖关系与版本约束
- 并发执行
- HTTP API / Swagger
- 数据库存储
- 插件启用/禁用状态持久化

## 17. 文档入口

`docs/` 目录为中文开发文档体系。推荐阅读顺序：

1. `docs/00-项目总览与交接/项目上下文.md`
2. `docs/00-项目总览与交接/Agent交接说明.md`
3. `docs/00-项目总览与交接/开发规则.md`
4. `docs/01-架构设计/P7完整执行链路说明.md`
5. `docs/01-架构设计/P9加分项取舍说明.md`
6. `docs/02-开发记录/变更记录.md`
7. `docs/03-开发规划/路线图.md`

## 18. 加分项实现与取舍说明

### 18.1 已实现的加分能力

**1. 插件执行超时控制**

- 通过 `plugin.json` 中的 `timeout_ms` 字段配置插件最大执行时间。
- executor.go 使用 `context.WithTimeout` 和 `exec.CommandContext` 实现超时控制。
- 插件超时时主程序终止插件进程，返回 `ExecutionStatusTimeout`。
- 超时插件不会导致主程序崩溃，后续插件仍可继续执行，Aggregator 会统计 timeout 数量。

**2. 进程式插件隔离**

- 主程序通过 `os/exec` 以独立进程方式调用插件可执行文件。
- 主程序与插件运行在不同进程空间，不共享内存。
- 插件 panic、退出码异常、stdout 输出非法 JSON 不会直接拖垮主程序。
- 主程序将这些异常情况统一转换为 `PluginResult` 中的 `failed` 或 `timeout` 状态。

**3. 插件失败隔离**

- 单个插件执行失败（含业务失败、进程异常、超时）不会导致整个主程序崩溃。
- Aggregator 统一汇总 success、failed、disabled、timeout 四类状态。
- 主程序继续执行后续插件，最终输出完整结果。

### 18.2 当前明确不实现的加分项

| 加分项 | 状态 | 说明 |
|--------|------|------|
| 多语言插件示例 | 暂不实现 | 会引入额外运行环境差异，当前 JSON stdin/stdout 协议已为多语言保留扩展空间 |
| 热加载 / 热卸载 | 暂不实现 | 涉及插件生命周期管理、运行中状态一致性和配置变更协调 |
| 插件依赖关系与版本约束 | 暂不实现 | 需要依赖图、版本约束校验和执行顺序编排，显著增加复杂度 |
| 并发执行 | 暂不实现 | 涉及结果顺序、并发安全、超时取消和资源控制，当前串行执行已满足演示需求 |
| HTTP API / Swagger | 暂不实现 | 当前题目核心是插件执行系统，CLI 方式已满足演示和评审要求 |
| 数据库存储 | 暂不实现 | 当前状态管理以内存和配置文件为主，避免引入额外基础设施依赖 |

### 18.3 取舍原因

当前版本优先保证插件化执行系统的核心闭环完整可靠。对于多语言插件、热加载、插件依赖关系、并发执行等能力，虽然具备进一步扩展空间，但会显著增加生命周期管理、状态一致性、并发安全和测试复杂度。因此当前版本基于交付稳定性和实现边界考虑，选择明确收口，不在短时间内继续堆叠高风险功能。

如果后续有更多时间，可以继续围绕以下方向深入实现：

- 多语言插件可继续复用当前 JSON stdin/stdout 协议，无需修改核心模块。
- 热加载可基于重新扫描 `plugins/` 目录并重建 PluginManager 实现。
- 插件依赖关系可通过 `plugin.json` 扩展 `depends_on` 字段实现。
- 并发执行可在 Executor 外层增加调度器，控制并发度和结果顺序。
- HTTP API 可作为新的 Adapter 层接入现有核心模块。
