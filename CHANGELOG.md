# 更新日志

本项目所有重要变更都记录在此文件。

格式参考 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.1.0/)，版本遵循 [语义化版本](https://semver.org/lang/zh-CN/)。

## [未发布]

### 新增
- 上线前安全加固：请求体大小限制中间件（`APP_MAX_BODY_BYTES`，默认 1MB）与 `http.Server.MaxHeaderBytes`。
- 严格环境启动校验强制要求显式设置 `APP_ALLOWED_ORIGINS`，杜绝生产误用 localhost CORS 默认值。
- 前端 404 兜底页与 catch-all 路由，未知路径不再白屏。
- `vite preview` 增加 API 代理，使生产构建可联调真实后端。

### 变更
- `ReadJSON` 不再向客户端回传 Go 内部解析错误，改为通用文案；请求体超限返回 `413 PAYLOAD_TOO_LARGE`。
- 清理仓库历史遗留的 Prettier 格式漂移（纯换行/缩进，无逻辑改动）。

## [0.1.0] - 2026-06-12

首个产品原型版本，方向为「地方特色美食可信发现社区」。

### 新增
- **基于定位的城市选择器**：定位成功后按距离排序覆盖城市并推荐最近城市，超距时提示「附近暂无覆盖城市」仍可手选；区域模型补充中心经纬度。
- **PWA 安装提示**：可安装到主屏幕，已安装则不再提示；iOS 提供引导文案；离线可加载应用壳。
- **在地首页**：接入真实探店照片与距离显示，按供应状态浏览地方特色食物。
- **食物详情多店对比**：同一道菜关联多家店铺，展示评价摘要、真实性提示、复访数、评价数、风险标签与争议信息。
- **发现线索流**：`/api/v1/discover` 按城市和类型读取；发布真实评价自动生成发现线索，店铺官方上新进入「官方待验证」线索流。
- **个人中心**：收藏、订阅、个人资料管理（`/api/v1/profile/me`）。
- **后端领域模型**：Region、FoodItem、Shop、FoodShop、Hunter、Evidence、SupplyStatusLog、DiscoveryLead、ShopCertification、ShopUpdate。
- **双数据路径**：配置 `POSTGRES_DSN` 时使用 PostgreSQL，否则使用内存 seed 数据。
- **安全基线**：严格环境运行时配置校验、常量时间 token 比对、CORS 白名单、统一错误响应契约。

### 修复
- 修复前后端端口不匹配导致新克隆加载失败的问题。

[未发布]: https://github.com/jihongxing/dizhu/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/jihongxing/dizhu/releases/tag/v0.1.0
