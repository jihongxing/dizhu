# backend

这里是店主项目的正式后端工程边界。

目标形态：

- 完整 Go 单体项目
- 可本地启动
- 可执行迁移
- 可接入 PostgreSQL / PostGIS / Redis
- 可独立测试与部署

建议重点从以下目录开始推进：

- `cmd/api/`：主程序入口
- `internal/`：领域模块
- `api/http/`：路由与 HTTP 装配
- `migrations/`：数据库迁移
- `configs/`：配置模板
- `scripts/`：初始化与辅助脚本

## 本地运行

- 默认端口：`8082`
- 启动命令：`powershell -ExecutionPolicy Bypass -File .\scripts\run-api.ps1`
- 健康检查：`http://127.0.0.1:8082/healthz`
- 系统信息：`http://127.0.0.1:8082/api/v1/system/info`

## 当前已接通的 MVP 链路

- `GET /api/v1/map/viewport`
- `GET /api/v1/search`
- `GET /api/v1/places/{placeId}`
- `POST /api/v1/places/{placeId}/arrival-check`
- `POST /api/v1/places/{placeId}/tags`
- `POST /api/v1/places/{placeId}/tags/{tagId}/support`
- `POST /api/v1/places/{placeId}/tags/{tagId}/object`
- `POST /api/v1/places/{placeId}/guides`
- `GET /api/v1/places/{placeId}/consensus-summary`
- `POST /api/v1/places/{placeId}/lord/challenge`
- `GET /api/v1/profile/me`
- `PATCH /api/v1/profile/me`
- `GET /api/v1/profile/me/arrivals`
- `GET /api/v1/profile/me/lords`
- `GET /api/v1/profile/me/saved-places`
- `GET /api/v1/ops-admin/overview`
- `GET /api/v1/ops-admin/risk-records`
- `GET /api/v1/ops-admin/activities`
