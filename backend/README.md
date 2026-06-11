# backend — DianZhu Go 单体后端

地方特色美食可信发现社区的后端工程。

## 领域模型

```
Region ──hasMany──> FoodItem ──manyToMany──> Shop (via FoodShop)
Region ──hasMany──> Shop
Region ──hasMany──> Hunter
Hunter ──hasMany──> Evidence
FoodShop ──hasMany──> SupplyStatusLog
Region ──hasMany──> DiscoveryLead
Shop ──hasMany──> ShopCertification
Shop ──hasMany──> ShopUpdate
User ──hasMany──> SavedItem, Subscription
```

## API

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `/api/v1/regions` | 城市/区域列表 |
| GET | `/api/v1/regions/{id}` | 区域详情 |
| GET | `/api/v1/regions/{id}/foods` | 区域特色食物 |
| GET | `/api/v1/foods/{id}` | 食物详情（含供应摘要、候选店铺、近期真实评价） |
| GET | `/api/v1/foods/{id}/shops` | 卖这道菜的店铺 |
| GET | `/api/v1/shops/{id}` | 店铺详情（含代表菜、真实评价） |
| GET | `/api/v1/shops/{id}/evidence` | 店铺到店真实评价 |
| GET/POST | `/api/v1/shops/{id}/certifications` | 店铺认证 |
| GET/POST | `/api/v1/shops/{id}/updates` | 店铺官方动态 |
| GET | `/api/v1/discover?region_id=...&type=...` | 发现线索流 |
| GET/POST | `/api/v1/evidence` | 真实评价列表/创建 |
| POST | `/api/v1/food-shops/{id}/status-logs` | 记录供应状态变化 |
| GET | `/api/v1/search?scope=local-food&q=...` | 搜索 |
| GET/PATCH | `/api/v1/profile/me` | 个人资料 |
| GET/POST | `/api/v1/profile/me/saved-items` | 收藏管理 |
| GET/POST/DELETE | `/api/v1/profile/me/subscriptions` | 订阅管理 |

## 本地运行

```powershell
.\scripts\run-api.ps1
```

## 数据持久化

配置 `POSTGRES_DSN` 后自动使用 PostgreSQL 仓库；未配置时使用内存 seed 数据，适合前端联调。

```powershell
$env:POSTGRES_DSN="postgres://user:pass@host:5432/dianzhu?sslmode=require"
go run ./cmd/migrate up
go run ./cmd/seed
```

## 认证

- `APP_USER_TOKENS` — bearer token → userID 映射
- `APP_ENV=production` 时写接口需要 bearer token
