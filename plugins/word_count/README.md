# word_count — 单词数量统计插件

## 用途

统计输入文本中的单词数量（使用 `strings.Fields` 切分）。

## 输入协议

从 stdin 读取 JSON：

```json
{"task_id":"task-001","data":{"text":"hello world"}}
```

## 输出协议

向 stdout 输出 JSON：

成功：
```json
{"success":true,"data":{"count":2}}
```

失败（text 缺失）：
```json
{"success":false,"error":"data.text is required"}
```

## 当前状态

- ✅ 已实现真实统计逻辑
- ✅ 遵守 JSON stdin/stdout 协议
- ✅ 可独立编译和执行：`echo '{"task_id":"t","data":{"text":"hello world"}}' | ./bin/word_count`
