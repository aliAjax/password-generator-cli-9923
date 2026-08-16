# Bug 复现说明

## Bug 是什么

批量生成多个密码时，并发任务跳过了部分槽位，导致返回结果中出现空密码，且长度不符合请求值。

## 如何触发

运行 `go test ./...`，其中批量生成测试会检查每一个密码槽位。

## 错误信息

```text
password 4 is empty
expected length 12, want 12
```
