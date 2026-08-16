# Bug 复现说明

## Bug 是什么

生成上下文没有检查取消或超时，已经取消的 context 仍会继续生成并返回成功。

## 如何触发

运行 `go test ./...`，context 测试会先取消再调用生成方法。

## 错误信息

```text
expected context.Canceled, got <nil>
```
