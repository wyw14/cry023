# Bug 复现

## Bug 是什么

私有工时记录通过检索、活动流和统计泄露，导致无权用户看到或推断不可见数据。

## 如何触发

在 Bug 环境执行：

```bash
go test ./internal/application -run '^TestProjectViewsRespectTimesheetVisibility$' -count=20
```

## 错误信息

20 次均失败，典型错误为 `search leaked or hid timesheets: got 3, want 2`；私有工时同时污染活动流和统计。
