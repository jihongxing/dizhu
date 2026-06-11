# DianZhu 店主 — 地方特色美食可信发现社区

> 反竞价排名、以地方特色菜和真实口碑店为核心的美食 UGC 社区。

店主是一个「先选地点、再理解此刻值得吃什么」的本地美食发现产品。它围绕地方特色食物、真实口碑店、到店验证和当前供应状态构建，让用户能够选择一个城市或区域，理解当地此刻有意义的食物，比较同一道菜在不同店铺的表现，并带着信任去收藏、订阅、导航或提交真实评价。

产品定位与设计原则详见 [`PRODUCT.md`](./PRODUCT.md)；完整产品/技术/设计文档见 [`docs/`](./docs/README.md)。

## 核心能力

- **先地点后食物**：城市 / 区域 / 季节是第一筛选维度，因为用户往往还不知道菜名。支持基于定位推荐最近覆盖城市。
- **同一道菜多店对比**：一道菜关联多家店铺，每家店有针对该菜的真实评价、复访数、真实性提示与风险标签。
- **当前状态可见**：供应状态（今日可吃 / 即将上市 / 今日售罄 / 已过季）、季节窗口、最近验证时间紧贴决策点展示。
- **发现线索流**：猎人对新菜、新店、状态变化、复访的发现，始终关联具体食物、店铺、地点和时间。
- **官方与口碑区分**：店铺官方动态与认证在视觉上与猎人真实评价明确区隔。
- **PWA**：支持安装到主屏幕、离线加载应用壳。

## 技术栈

| 层 | 技术 |
|---|---|
| 前端 | Vue 3 (Composition API) · TypeScript · Vite · Pinia · vue-router · vue-i18n · vite-plugin-pwa · maplibre-gl |
| 后端 | Go 1.25 单体（标准库 `net/http` + `ServeMux`） |
| 数据 | PostgreSQL（配置 DSN 时）/ 内存 seed（默认，适合联调） |
| 缓存 | Redis（可选） |

## 仓库结构

```
.
├── frontend/   Vue 3 H5/PWA 前端（local-food 主题，10+ 页面）
├── backend/    Go 单体后端（localfood 领域 + profile/me）
├── docs/       产品 / 技术 / 设计文档
├── PRODUCT.md  产品定位与设计原则
└── preview/    历史原型预览
```

## 本地运行

### 后端

```bash
cd backend
go run ./cmd/api          # 默认内存 seed 数据，监听 :8080
go test ./...             # 运行测试
```

健康检查：`http://127.0.0.1:8080/healthz`
API 清单见 [`backend/README.md`](./backend/README.md)。

### 前端

```bash
cd frontend
npm install
npm run dev               # 开发服务器 http://127.0.0.1:5173/（/api 代理到 :8080）
npm run build             # 生产构建
npm run preview           # 预览生产构建 http://127.0.0.1:4173/
npm run check             # lint + format:check + typecheck + build 全量质量门
```

## 数据持久化

未配置 `POSTGRES_DSN` 时使用内存 seed 数据，开箱即用。配置后自动切换到 PostgreSQL：

```bash
export POSTGRES_DSN="postgres://user:pass@host:5432/dianzhu?sslmode=require"
go run ./cmd/migrate up
go run ./cmd/seed
```

## 环境变量

| 变量 | 说明 | 默认 |
|---|---|---|
| `APP_ENV` | 运行环境（`local`/`dev`/`test` 为非严格模式） | `local` |
| `APP_PORT` | 监听端口 | `8080` |
| `APP_ALLOWED_ORIGINS` | CORS 白名单（逗号分隔）。**严格环境必须显式设置** | localhost 集合 |
| `APP_MAX_BODY_BYTES` | 请求体大小上限 | `1048576`（1MB） |
| `POSTGRES_DSN` | PostgreSQL 连接串；为空则用内存数据 | — |
| `APP_USER_TOKENS` | `token:userID` 映射（逗号分隔） | — |
| `APP_ADMIN_TOKEN` | 管理员 token | — |
| `APP_EXPOSE_SYSTEM_INFO` | 是否暴露系统信息端点 | 非严格环境为 `true` |

> 严格环境（非 `local`/`dev`/`test`）启动时会强制校验 `POSTGRES_DSN`、`APP_USER_TOKENS`、`APP_ADMIN_TOKEN`、`APP_ALLOWED_ORIGINS` 等必填项，缺失则拒绝启动。

## 方向历程

项目已从旧方向「城市地点共识网络」切换到新方向「地方特色美食社区」。旧方向文档保留在 `docs/` 作为历史参考。

## 许可

版权所有 © 2026 jihongxing。保留所有权利。详见 [`LICENSE`](./LICENSE)。
