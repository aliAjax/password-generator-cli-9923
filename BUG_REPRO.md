# Bug 复现说明

## Bug 是什么

命令行位置参数错误没有被包进统一的参数错误链，调用方使用 `errors.Is` 无法识别错误类型。

## 如何触发

运行 `go test ./...`，参数解析测试会检查错误包装关系。

## 错误信息

```text
expected errors.Is(err, ErrInvalidArguments) to be true
```
