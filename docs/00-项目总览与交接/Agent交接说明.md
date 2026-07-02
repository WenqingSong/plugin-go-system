# Agent 交接文档

> 本文档供 Agent 助手快速接手项目使用。

## 当前项目状态

Plugin Runner 核心模块 **P0~P7 已全部完成**，当前处于 **P8**：最终 README 与交付说明完善。

`make run` 已能执行完整插件链路并输出 ExecutionResponse JSON。`make list` 输出真实插件列表。`make test` 可完成 build + run。

## CodeBuddy 重启后应优先阅读的文档

如果 CodeBuddy 上下文断开后重新启动，应按以下顺序阅读文档以恢复上下文：

1. `docs/00-项目总览与交接/项目上下文.md` — 了解项目全貌和当前阶段
2. `docs/00-项目总览与交接/Agent交接说明.md`（本文档）— 快速接手指引
3. `docs/00-项目总览与交接/开发规则.md` — 了解命名与开发规则
4. `docs/01-架构设计/P7完整执行链路说明.md` — 了解完整执行链路
5. `docs/02-开发记录/变更记录.md` — 了解已完成工作
6. `docs/03-开发规划/路线图.md` — 了解后续规划

## 当前协作模式

本项目当前采用 GPT + CodeBuddy 协作开发模式。GPT 负责项目拆解、Prompt 编排、结果审查和节奏控制；CodeBuddy 负责按照 Prompt 执行具体文件修改。每次 CodeBuddy 执行完成后，必须将结果返回给 GPT 审查，再决定下一步。

## 当前可做什么

- ✅ `make build`：编译主程序和三个示例插件
- ✅ `make list`：输出插件元信息 JSON
- ✅ `make run`：读取 `examples/input.json`，执行完整插件链路，输出 ExecutionResponse JSON
- ✅ `make test`：build 后 run
- ✅ `make clean`：清理编译产物，保留 bin/README.md

## 如果继续开发

1. 先确认 `make build`、`make list`、`make run`、`make test` 能通过
2. 当前项目已完成 P7，P8 在进行中
3. 后续不要误把未实现的超时控制、并发执行、HTTP API 等写成已实现
4. 继续开发时应遵循开发规则中的协作流程和代码实现规则

## 当前注意事项

- ❌ 不要直接实现超时控制、并发执行、热加载、HTTP API、Swagger
- ❌ 不要跨阶段开发
- ❌ 不要把文档重新改回英文命名
- ❌ 不要引入完整框架
- ❌ 不要引入现成插件系统
- ❌ 不要引入第三方库
- ❌ 不要在本次任务中新增功能代码
