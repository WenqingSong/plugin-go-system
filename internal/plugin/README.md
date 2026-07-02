# plugin 核心模块

该目录为插件系统的核心模块，当前为项目 0 期（P0），尚未实现实际逻辑。

后续将分层实现：

- `types.go`：数据结构定义
- `loader.go`：插件加载器（Loader），负责扫描与加载
- `manager.go`：插件管理器（Manager），负责生命周期管理（启用/禁用）
- `executor.go`：插件执行器（Executor），负责进程执行与通信
- `aggregator.go`：结果汇总器（Aggregator），负责执行结果汇总
