# 团队工时与周报审批系统

`cry023` 是面向本地演示和 Go 问题排查训练的完整可运行项目。业务服务使用 Go 1.24、Gin、MongoDB Go Driver、validator、Zap 与 Viper；数据适配器为 MongoDB（单节点副本集），界面形态为 Vue 3 + TypeScript + Vite + Pinia + Element Plus。

## 业务闭环

- 组织成员和项目
- 工时填报与边界校验
- 周报版本和审批
- 看板、通知和审计

项目保留用户、角色、项目、工时记录、活动、审计、刷新令牌、幂等写入和事务状态流转等公共能力。演示数据可重复初始化且不会覆盖用户数据。

## 目录

- `cmd/`：服务与 CLI 入口
- `internal/domain`：实体、权限和状态机
- `internal/application`：用例与事务边界
- `internal/repository`：内存及 mongodb 适配器
- `internal/transport/http`：`/api/v1` API
- `api/openapi`、`migrations`、`deploy`：接口、迁移与部署
- `web/`：前端（若项目需要）

## 验证

```bash
go build ./...
go test ./...
go test -race ./...
go vet ./...
```

服务默认使用内存演示仓储：`ALLOW_IN_MEMORY=true go run ./cmd/server`。容器启动使用 `docker compose up --build`。健康检查为 `/healthz` 与 `/readyz`。配置参考 `.env.example`；仓库不包含真实密钥、依赖缓存、构建产物或运行期数据库。
