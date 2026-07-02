# Plugin Runner

## 项目简介

Plugin Runner 是一个使用 Go 实现的插件化执行系统。

当前处于**项目 0 期（P0）：项目骨架与开发规范期**，尚未实现实际的插件加载与执行功能。

## 当前阶段

当前为项目 0 期（P0），已完成以下任务：

- ✅ P0-T01：项目骨架初始化
- ✅ P0-T02：文档体系初始化
- ✅ P0-T03：文档体系规范化与项目 0 期命名统一
- ✅ P0-T04：中文化文档命名与开发流程规范固化

尚未实现：
- ❌ 插件加载
- ❌ 插件执行
- ❌ 进程通信
- ❌ 超时控制
- ❌ 并发执行
- ❌ HTTP 接口

## 技术约束

- Go 1.20+
- 仅使用 Go 标准库
- 不使用 GoFrame、Gin、Echo、Kratos、go-zero 等完整框架
- 不使用 HashiCorp go-plugin、Go 官方 plugin 包等现成插件系统

## 快速开始

```bash
# 编译主程序和示例插件
make build

# 运行主程序
make run

# 列出可用插件（占位提示）
make list

# 编译并运行
make test

# 清理编译产物
make clean
```

## 项目结构

```
plugin-runner/
├── cmd/plugin-runner/       # CLI 主入口
├── internal/plugin/         # 插件系统核心模块（占位）
├── plugins/                 # 示例插件目录
│   ├── text_length/         # 文本长度统计插件
│   ├── word_count/          # 单词数量统计插件
│   └── sensitive_check/     # 敏感词检测插件
├── examples/                # 测试输入样例
├── docs/                    # 项目文档（中文友好多层级结构）
├── bin/                     # 编译产物
├── Makefile
└── go.mod
```

## 文档入口

本项目文档采用**中文优先**规范，docs 目录使用中文友好命名。详细文档见 `docs/` 目录。

Agent 助手接手时建议按以下顺序阅读：

1. `docs/00-项目总览与交接/项目上下文.md`
2. `docs/00-项目总览与交接/Agent交接说明.md`
3. `docs/00-项目总览与交接/开发规则.md`
4. `docs/01-架构设计/P0架构说明.md`
5. `docs/02-开发记录/P0开发日志.md`
6. `docs/03-开发规划/路线图.md`

## 后续方向

进入项目 1 期（P1）后，将逐步实现：

- 插件系统核心数据结构定义
- 插件配置扫描与加载
- 插件启用/禁用管理
- 插件进程执行
- 执行结果汇总
- 异常隔离与超时控制
