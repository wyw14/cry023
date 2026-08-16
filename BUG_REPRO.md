# Bug 复现

## Bug 是什么

使用同一个 `Idempotency-Key` 并发创建工时记录时，幂等键检查与结果保存不是原子操作，因而生成多个不同记录。

## 如何触发

在 Bug 环境执行：

```bash
go test -race ./internal/application -run '^TestRepeatedCreateReturnsSingleTimesheet$' -count=20
```

## 错误信息

20 次验证均能复现，典型错误为 `idempotent requests returned different IDs`；存储中的工时数量也会大于 1。
