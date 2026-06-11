# DianZhu 文档入口

当前项目主方向已经切换为：

**一个不卖排名、以地方特色菜和真实口碑店为核心的美食发现社区。**

后续产品、设计、工程、运营和商业化判断，优先以 [`local-food-ugc/`](./local-food-ugc/README.md) 下的文档为准。

## 主文档入口

建议按以下顺序阅读新方向文档：

1. [local-food-ugc/README.md](./local-food-ugc/README.md)
2. [local-food-ugc/01-product-vision.md](./local-food-ugc/01-product-vision.md)
3. [local-food-ugc/02-mvp-prd.md](./local-food-ugc/02-mvp-prd.md)
4. [local-food-ugc/03-trust-content-ranking.md](./local-food-ugc/03-trust-content-ranking.md)
5. [local-food-ugc/05-data-model.md](./local-food-ugc/05-data-model.md)
6. [local-food-ugc/06-roadmap-and-open-questions.md](./local-food-ugc/06-roadmap-and-open-questions.md)
7. [local-food-ugc/07-transition-plan.md](./local-food-ugc/07-transition-plan.md)

## 新方向范围

第一阶段不做全国泛内容流，也不做“大众点评/小红书的另一个版本”。

第一阶段聚焦：

- 1 个城市或 1 个高特色区域
- 20-50 个地方特色食物条目
- 50-100 家关联店铺
- 100-300 条真实到店证据
- 今日可吃、即将上市、快过季、已过季、长期供应、待验证等供应状态
- 被收录并完成平台认证的店铺发布“好店上新”官方动态

## 旧文档如何看

`docs/` 根目录下原有文档记录的是旧方向“店主 2.0 / 城市地点共识网络”。这些文档不再作为主定位，但仍保留三类价值：

- **历史背景**：解释项目为什么从“找店/地点共识”走到现在。
- **可复用机制**：真实到场验证、标签附和/异议、共识权重、反竞价排名、PWA 工程骨架。
- **工程资产**：前后端脚手架、搜索、收藏、个人中心、后端单体结构、数据库迁移习惯。

旧方向中需要逐步收敛或替换的概念：

- `地点/Place` 作为唯一主对象 -> `特色食物 + 店铺 + 食物店铺关系`
- `吃/玩/拍/躺` 泛地点分类 -> 地方特色美食与真实口碑店
- `精神店主/领地` 叙事 -> 本地猎人、到店证据、店铺认证
- 地点共识地图 -> 城市特色美食索引

## 迁移原则

迁移采用平稳过渡，不做破坏式重写：

- 先统一文档入口和术语。
- 再补新方向领域模型和接口。
- 复用旧的到场验证、共识权重、搜索和收藏能力。
- 前端先从信息架构切换，再逐步替换页面和文案。
- 旧 API 可保留兼容层，等新 API 稳定后再下线。

具体执行请看 [local-food-ugc/07-transition-plan.md](./local-food-ugc/07-transition-plan.md)。
