# deployments

这里放置 DianZhu API 的部署清单、运行模板和发布验收说明。

## 当前生产化进度

已完成：

- 本地食物核心表已落到 `migrations/0008_init_local_food.sql`。
- `cmd/api` 在 `POSTGRES_DSN` 存在时使用 PostgreSQL repository。
- `APP_ENV=staging`、`APP_ENV=production` 等严格环境会执行启动前配置自检。
- 严格环境必须配置 `POSTGRES_DSN`、`APP_USER_TOKENS`、`APP_ADMIN_TOKEN`，并关闭 `APP_EXPOSE_SYSTEM_INFO`。
- 用户接口、`ops-admin` 和 `/api/v1/system/info` 已有发布前的 bearer token 边界。
- 已提供发布检查、生产边界 smoke、PostgreSQL 备份和恢复脚本。

仍未完全生产就绪：

- bearer token 只是发布前护栏，不是正式账号体系。
- 还需要在真实 staging 数据库完成迁移、seed、重启后持久化回归。
- 还需要真实服务器上的日志采集、告警、备份保留策略和回滚演练。

## 环境变量

staging 和 production 都属于严格环境。服务启动时会 fail-fast 检查关键配置。

必填：

```powershell
$env:APP_ENV="production"
$env:APP_ALLOWED_ORIGINS="https://your-web-domain.example"
$env:APP_USER_TOKENS="replace-with-random-user-token:101"
$env:APP_ADMIN_TOKEN="replace-with-random-admin-token"
$env:APP_EXPOSE_SYSTEM_INFO="false"
$env:POSTGRES_DSN="postgres://user:password@prod-db:5432/dianzhu?sslmode=require"
```

可选：

```powershell
$env:REDIS_ADDR="prod-redis:6379"
$env:REDIS_PASSWORD=""
$env:REDIS_DB="0"
```

模板：

- `../.env.staging.example`
- `../.env.production.example`

## 发布前检查

在 `backend/` 目录执行：

```powershell
.\scripts\verify-release.ps1 -SkipFrontend
```

完整前后端检查：

```powershell
.\scripts\verify-release.ps1
```

如果已启动 staging/prod API，可同时检查生产边界：

```powershell
$env:APP_RELEASE_USER_TOKEN="replace-with-random-user-token"
$env:APP_RELEASE_ADMIN_TOKEN="replace-with-random-admin-token"
.\scripts\verify-release.ps1 -ApiBaseUrl "https://api.example.com"
```

## 数据库迁移

严格环境必须先确认 `POSTGRES_DSN` 指向目标数据库。

```powershell
go run ./cmd/migrate up
```

staging 或演示环境可以导入样例数据：

```powershell
go run ./cmd/seed
```

生产环境默认只跑迁移，不导入样例数据，除非明确需要初始化演示城市。

## 启动服务

本地验证：

```powershell
go run ./cmd/api
```

Linux 服务器建议使用 systemd，参考：

- `dianzhu-api.service.example`

最小安装流程示例：

```bash
sudo useradd --system --home /opt/dianzhu --shell /usr/sbin/nologin dianzhu
sudo mkdir -p /opt/dianzhu/backend/logs /etc/dianzhu
sudo cp dianzhu-api /opt/dianzhu/backend/dianzhu-api
sudo cp .env.production /etc/dianzhu/dianzhu-api.env
sudo cp deployments/dianzhu-api.service.example /etc/systemd/system/dianzhu-api.service
sudo systemctl daemon-reload
sudo systemctl enable --now dianzhu-api
sudo systemctl status dianzhu-api
```

## 反向代理

Nginx 示例见：

- `nginx.conf.example`

上线要求：

- 外网只暴露 HTTPS。
- `/healthz` 和 `/readyz` 可用于负载均衡健康检查。
- `/api/v1/system/info` 在严格环境返回 404。
- `APP_ALLOWED_ORIGINS` 只允许真实前端域名，不使用 `*`。

## Smoke 检查

```powershell
.\scripts\smoke-production-boundaries.ps1 `
  -ApiBaseUrl "https://api.example.com" `
  -UserToken "replace-with-random-user-token" `
  -AdminToken "replace-with-random-admin-token"
```

预期：

- `/healthz` 返回 2xx。
- `/readyz` 返回 2xx。
- 无 token 的 `/api/v1/profile/me` 返回 401。
- 用户 token 的 `/api/v1/profile/me` 返回 2xx。
- 无 admin token 的 `/api/v1/ops-admin/overview` 返回 403。
- admin token 的 `/api/v1/ops-admin/overview` 返回 2xx。
- `/api/v1/system/info` 返回 404。

## 备份与恢复

备份：

```powershell
.\scripts\backup-postgres.ps1 -OutputDir .\backups
```

恢复：

```powershell
.\scripts\restore-postgres.ps1 -BackupFile .\backups\dianzhu-YYYYMMDD-HHMMSS.dump
```

生产要求：

- 每次迁移前做一次手动备份。
- 至少保留最近 7 天备份。
- 备份文件不能提交到 Git。
- 恢复流程必须先在 staging 演练。

## 回滚

当前迁移工具只支持向前迁移，暂未实现 `down`。因此发布回滚策略是：

- 应用层回滚：保留上一版 `dianzhu-api` 二进制，systemd 切回旧二进制后重启。
- 数据层回滚：使用发布前备份恢复数据库。
- 前端回滚：保留上一版静态资源或回滚部署平台版本。

发布前必须确认：

- 上一版 API 二进制可用。
- 发布前数据库备份已完成。
- staging 至少完成一次备份恢复演练。

## 发布判定

达到以下条件，才可进入小范围生产试运行：

- `go test ./...` 通过。
- `npm run build` 通过。
- `go run ./cmd/migrate up` 在 staging 成功。
- staging 重启后证据、供应状态、收藏、订阅数据仍存在。
- `smoke-production-boundaries.ps1` 通过。
- 备份和恢复流程在 staging 通过。
- 线上日志和错误告警有明确接收人。
