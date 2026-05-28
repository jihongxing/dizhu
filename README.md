# DianZhu

当前仓库按系统边界分为四个核心区域：

- `docs/`：正式文档体系
- `preview/`：高保真原型与交互预览
- `frontend/`：正式 HTML5 + PWA 前端工程
- `backend/`：正式 Go 单体后端工程

当前阶段先完成工业化骨架，再逐步补齐业务实现。

## 当前实现进度

- 前端已形成移动端优先的 H5 / PWA 工程。
- 后端已形成 Go 单体工程，并提供健康检查、地图、搜索、地点详情、到场验证、标签、指南、个人中心等接口骨架与内存态实现。
- 搜索已从基础关键词过滤升级为地点事实、地点决策画像、多语言词库、搜索建议、纠错、热词和空结果真实推荐。

## 本地验证

后端：

```powershell
cd backend
go test ./...
```

前端：

```powershell
cd frontend
npm run lint
npm run format:check
npm run build
```
