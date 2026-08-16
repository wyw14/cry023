# Bug 复现

## Bug 是什么

同一个刷新令牌在并发请求中被重复消费，多个请求同时获得新令牌，破坏了刷新令牌轮换的一次性语义。

## 如何触发

在 Bug 环境执行：

```bash
go test -race ./internal/application -run '^TestRefreshOnlyOneConcurrentRotationSucceeds$' -count=20
```

## 错误信息

并发请求出现多个成功结果，典型错误为 `refresh token rotated 24 times, want exactly 1`。
