# 初版数据模型

## 1. 设计目标

数据模型要围绕“地方特色食物”和“真实口碑店”建立，而不是围绕泛内容流建立。

核心对象：

- 城市/区域
- 特色食物
- 店铺
- 店铺认证
- 官方上新动态
- 猎人
- 到店证据
- 发现线索
- 供应状态
- 榜单/集合
- 订阅/提醒

## 2. Region

城市或区域。

字段：

- `id`
- `name`
- `parent_region_id`
- `region_type`: province, city, district, town, scenic_area
- `description`
- `food_culture_summary`

示例：

- 苏州
- 潮汕
- 顺德
- 乐山
- 大理

## 3. FoodItem

特色食物条目。

字段：

- `id`
- `name`
- `region_id`
- `category`: seasonal, local_signature, long_term_classic, festival, ingredient
- `season_start_month`
- `season_end_month`
- `best_months`
- `description`
- `local_reason`
- `common_misunderstandings`
- `status`: pending, verified, disputed, archived
- `created_by`
- `verified_at`

说明：

- 一个食物可以属于多个区域，但 MVP 先按主区域处理。
- 时令食物需要维护季节窗口。
- 非时令地方代表菜也可以进入系统。

## 4. Shop

店铺。

字段：

- `id`
- `name`
- `region_id`
- `address`
- `geo_lat`
- `geo_lng`
- `business_hours`
- `price_range`
- `shop_type`
- `status`: open, closed, temporarily_closed, unknown
- `tourist_risk_level`
- `stability_score`
- `last_verified_at`
- `certification_status`: uncertified, certified, expired, revoked
- `certified_until`
- `can_publish_official_updates`

说明：

- 店铺不是天然获得推荐，必须和具体食物或真实口碑理由关联。
- 商家认领店铺后可以更新官方状态，但不能修改猎人证据。
- 只有已收录并完成平台认证的店铺，才能发布官方上新动态。

## 5. FoodShop

食物与店铺的关联关系。

字段：

- `id`
- `food_item_id`
- `shop_id`
- `signature_level`: must_try, recommended, optional, disputed
- `supply_type`: seasonal, long_term, occasional, unknown
- `current_supply_status`: available, coming_soon, sold_out_today, season_ended, unknown
- `latest_status_source`: hunter, shop_owner, platform_editor
- `latest_status_at`
- `dish_evaluation_summary`
- `locality_fit`
- `authenticity_note`
- `repeat_visit_count`
- `evidence_count`
- `dispute_summary`
- `risk_tags`

说明：

- 用户找的是“这道菜去哪吃”，所以 FoodShop 是关键关系。
- FoodShop 不是普通关联表，而是“这家店做这道菜怎么样”的判断对象。
- 同一家店在不同食物下可以有不同评价、状态、争议和风险。
- 店铺综合口碑不能替代 FoodShop 评价。

## 6. Evidence

真实到店证据。

字段：

- `id`
- `hunter_id`
- `food_item_id`
- `shop_id`
- `visited_at`
- `posted_at`
- `photos`
- `ordered_items`
- `price_paid`
- `recommendation`: recommend, neutral, not_recommend
- `reason`
- `locality_comment`
- `tourist_comment`
- `status_observed`
- `is_repeat_visit`

说明：

- Evidence 是信任系统的核心。
- 一条证据可以更新 FoodShop 的当前状态，但需要保留来源。

## 7. Hunter

本地猎人。

字段：

- `id`
- `name`
- `home_region_id`
- `bio`
- `trust_score`
- `verified_regions`
- `contribution_count`
- `disclosure_status`

信用维度：

- 真实到店率
- 状态更新准确率
- 纠错贡献
- 复访证据
- 争议处理质量
- 商业关系披露

## 8. DiscoveryLead

发现线索。

字段：

- `id`
- `region_id`
- `lead_type`: new_dish, new_shop, status_change, repeat_visit, dispute_update, official_update_pending_verification
- `food_item_id`
- `shop_id`
- `food_shop_id`
- `source_type`: hunter, user, shop_owner, platform_editor
- `source_id`
- `title`
- `body`
- `verification_status`: pending, confirmed, disputed, expired
- `happened_at`
- `created_at`

说明：

- DiscoveryLead 用于发现页，承接猎人新菜新店、状态变化、复访确认和店铺官方上新待验证。
- 发现线索不能成为泛内容流。每条线索必须尽量关联城市/区域、食物、店铺或 FoodShop。
- 店铺官方上新可以生成待验证线索，但不会自动成为平台推荐。

## 9. SupplyStatusLog

供应状态记录。

字段：

- `id`
- `food_shop_id`
- `status`
- `source_type`: hunter, shop_owner, platform_editor
- `source_id`
- `note`
- `created_at`
- `valid_until`

状态：

- available
- coming_soon
- sold_out_today
- season_ended
- temporarily_unavailable
- unknown

## 10. ShopCertification

店铺平台认证记录。

字段：

- `id`
- `shop_id`
- `owner_user_id`
- `status`: active, expired, revoked, pending
- `annual_fee_amount`: 360
- `currency`: CNY
- `starts_at`
- `ends_at`
- `paid_at`
- `verification_method`
- `created_at`

说明：

- 平台认证确认店铺官方身份，并开通官方工具权限。
- 平台认证不代表平台推荐，不影响排序。
- 认证费用暂定为 360 元/年。

## 11. ShopUpdate

店铺官方动态。

字段：

- `id`
- `shop_id`
- `certification_id`
- `update_type`: new_dish, seasonal_menu, supply_notice, closure_notice, sold_out_notice
- `title`
- `body`
- `dish_name`
- `photos`
- `price_range`
- `supply_start_at`
- `supply_end_at`
- `is_limited`
- `related_food_item_ids`
- `related_tags`
- `status`: draft, published, hidden, expired
- `published_at`

说明：

- 只有认证有效的店铺可以发布。
- 动态必须标注为店铺官方内容。
- 新菜动态不会自动生成推荐权重，需要猎人证据和用户反馈后才能进入推荐体系。

## 12. Collection

榜单或集合，但不等于商业榜单。

字段：

- `id`
- `region_id`
- `title`
- `collection_type`: seasonal_guide, local_classics, avoid_tourist_traps, hunter_pick
- `description`
- `ranking_method`
- `items`
- `updated_at`

示例：

- 苏州春季最值得吃的 12 样
- 顺德本地人反复吃的老店
- 潮汕冬春不要错过的海鲜

## 13. Subscription

订阅和提醒。

字段：

- `id`
- `user_id`
- `target_type`: food_item, shop, region, collection, shop_update
- `target_id`
- `subscription_type`: launch_alert, status_change, seasonal_guide, sold_out_alert, new_dish_alert
- `created_at`
