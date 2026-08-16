# 问题排查复现

## 现象

项目所有权移交在中间写入失败后返回错误，但项目 owner 和成员角色已经发生部分变化。

## 复现命令

在 Bug 环境执行：

```bash
go test ./internal/application -run '^TestOwnershipTransferFailureKeepsOriginalOwner$' -count=1
```

## 观察结果

测试失败并报告 `failed transfer changed state`，错误返回后项目 owner 已变为目标成员，而成员角色仍处于旧状态。

## 根因范围

重点排查项目所有权、原所有者角色和目标成员角色更新是否处于同一事务边界，以及失败注入后的回滚行为。
