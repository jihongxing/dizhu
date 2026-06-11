# DianZhu — 地方特色美食可信发现社区

反竞价排名、以地方特色菜和真实口碑店为核心的美食 UGC 社区。

产品文档：[`docs/local-food-ugc/`](./docs/local-food-ugc/README.md)

## 仓库结构

- `frontend/` — Vue 3 H5/PWA 前端（10 页面，local-food 主题）
- `backend/` — Go 单体后端（localfood 领域 + profile/me）
- `docs/` — 产品/技术/设计文档
- `preview/` — 历史原型预览

## 后端

```powershell
cd backend
go test ./...
```

## 前端

```powershell
cd frontend
npm run build
```

## 方向历程

项目已从旧方向"城市地点共识网络"切换到新方向"地方特色美食社区"。旧方向文档保留在 `docs/` 作为历史参考。
