# sensitive_check — 敏感词检测插件

## 用途

检测输入文本中是否包含内置敏感词（bad、illegal、attack），忽略大小写。

## 输入协议

从 stdin 读取 JSON：

```json
{"task_id":"task-001","data":{"text":"hello bad world"}}
```

## 输出协议

向 stdout 输出 JSON：

命中敏感词：
```json
{"success":true,"data":{"has_sensitive":true,"words":["bad"]}}
```

未命中：
```json
{"success":true,"data":{"has_sensitive":false,"words":[]}}
```

失败（text 缺失）：
```json
{"success":false,"error":"data.text is required"}
```

## 当前状态

- ✅ 已实现真实检测逻辑
- ✅ 遵守 JSON stdin/stdout 协议
- ✅ 不区分大小写匹配
- ✅ 可独立编译和执行：`echo '{"task_id":"t","data":{"text":"hello Bad"}}' | ./bin/sensitive_check`
