# Bug 复现说明

## Bug 是什么

批量生成后去重逻辑丢弃了最后一个唯一结果，导致指定生成 5 条时只返回 4 条。

## 如何触发

运行 `go test ./...`，去重与批量生成测试会检查返回数量。

## 错误信息

```text
expected 5 passwords, got 4
expected 4 entries, got 3
```
