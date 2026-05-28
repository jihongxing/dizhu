# 店主项目第一期 API 清单与状态流转

| 项目 | 内容 |
| --- | --- |
| 文档定位 | API 与流程设计文档 |
| 适用范围 | 第一阶段接口清单、请求响应、主链路状态流转 |
| 关联文档 | [09-真实评价标签与共识权重机制设计.md](./09-%E7%9C%9F%E5%AE%9E%E8%AF%84%E4%BB%B7%E6%A0%87%E7%AD%BE%E4%B8%8E%E5%85%B1%E8%AF%86%E6%9D%83%E9%87%8D%E6%9C%BA%E5%88%B6%E8%AE%BE%E8%AE%A1.md)、[15-店主项目第一期技术落地方案（单体架构版）.md](./15-%E5%BA%97%E4%B8%BB%E9%A1%B9%E7%9B%AE%E7%AC%AC%E4%B8%80%E6%9C%9F%E6%8A%80%E6%9C%AF%E8%90%BD%E5%9C%B0%E6%96%B9%E6%A1%88%EF%BC%88%E5%8D%95%E4%BD%93%E6%9E%B6%E6%9E%84%E7%89%88%EF%BC%89.md)、[16-数据库表结构初稿.md](./16-%E6%95%B0%E6%8D%AE%E5%BA%93%E8%A1%A8%E7%BB%93%E6%9E%84%E5%88%9D%E7%A8%BF.md) |

## 1. 文档目的

本文件用于把第一期真正需要实现的 API 清单和关键状态流转整理出来，方便前端、后端和测试在同一套口径下协作。

第一期强调：

- 接口少而稳
- 主链路闭环完整
- 返回结果可直接驱动前端状态更新

## 2. 第一阶段 API 分组

第一期接口建议分为 5 组：

1. 地图与搜索
2. 地点详情与内容
3. 到场校验
4. 共识动作
5. 个人中心

## 3. 地图与搜索接口

### 3.1 获取地图视窗结果

#### `GET /api/v1/map/viewport`

用途：

- 获取当前地图范围内的地点点位与简要状态

请求参数：

- `minLat`
- `minLng`
- `maxLat`
- `maxLng`
- `zoom`
- `category` 可选

响应示例：

```json
{
  "items": [
    {
      "place_id": 1001,
      "place_name": "阿明深夜食堂",
      "category": "FOOD",
      "lat": 31.22431,
      "lng": 121.46921,
      "status": "ACTIVE",
      "current_lord_nickname": "东城一哥",
      "top_tags": ["#夜里更对", "#分量极大"]
    }
  ]
}
```

### 3.2 搜索地点

#### `GET /api/v1/search`

用途：

- 按关键词、分类、城市、地点决策画像筛选进行地点检索
- 返回搜索建议、纠错建议、最近搜索、热门搜索和空结果推荐

请求参数：

- `q`
- `cityCode`
- `category`
- `audience`
- `access`
- `intent`
- `scene`
- `budget`
- `sort`
- `page`
- `pageSize`

响应示例：

```json
{
  "total": 1,
  "page": 1,
  "page_size": 20,
  "items": [
    {
      "place_id": 1001,
      "place_name": "桥下咖啡",
      "category": "EAT",
      "city_code": "shanghai",
      "district": "静安",
      "status": "ACTIVE",
      "verified": true,
      "match_reason": "地点名匹配",
      "highlight_tags": ["foreign-friendly", "stay", "quiet"],
      "budget_level": "low",
      "audience_tags": ["foreign-friendly"],
      "language_support": ["zh-CN", "en-US"]
    }
  ],
  "suggestions": [
    {
      "label": "coffee",
      "value": "coffee",
      "kind": "correction",
      "reason": "拼写纠错"
    }
  ],
  "did_you_mean": "coffee",
  "empty_hints": [],
  "recent_terms": [],
  "hot_terms": [],
  "parsed_terms": ["coffe", "coffee", "咖啡"],
  "search_scope": "place",
  "fallback_items": []
}
```

约束：

- `items` 只表示精确搜索命中结果。
- 当没有精确命中时，`items` 必须保持为空。
- `fallback_items` 只能表示真实地点推荐，不能伪装成搜索命中。
- `match_reason` 和 `highlight_tags` 应用于前端解释结果为什么出现。

## 4. 地点详情接口

### 4.1 获取地点详情

#### `GET /api/v1/places/{placeId}`

用途：

- 获取地点基础信息、图册、当前精神店主、主指南和标签摘要

响应示例：

```json
{
  "place_id": 1001,
  "place_name": "阿明深夜食堂",
  "category": "FOOD",
  "status": "ACTIVE",
  "current_lord": {
    "user_id": 12,
    "nickname": "东城一哥"
  },
  "current_guide": {
    "guide_id": 501,
    "guide_text": "四点以后再来，整家店才醒。"
  },
  "images": [
    {
      "image_id": 9001,
      "url": "https://cdn.example.com/9001.jpg"
    }
  ],
  "tags": [
    {
      "tag_id": 7001,
      "dimension": "scene",
      "tag_name": "#窗边久坐",
      "status": "REINFORCED",
      "net_score": 14.38
    }
  ]
}
```

### 4.2 获取地点共识摘要

#### `GET /api/v1/places/{placeId}/consensus-summary`

用途：

- 获取可被前端局部刷新使用的共识摘要

返回内容建议包括：

- 当前精神店主
- 当前主指南
- 标签净值摘要
- 用户当前是否具备挑战资格

## 5. 到场校验接口

### 5.1 到场校验

#### `POST /api/v1/places/{placeId}/arrival-check`

用途：

- 判断当前用户是否真实到场
- 返回一次短时有效的 `arrival_token`

请求示例：

```json
{
  "lat": 31.22431,
  "lng": 121.46921,
  "accuracy": 18.5,
  "device_fingerprint": "fp_xxx",
  "timestamp": "2026-05-28T07:20:00+08:00"
}
```

响应示例：

```json
{
  "place_id": 1001,
  "arrival_type": "ONSITE",
  "distance_meters": 23.6,
  "risk_score": 0.03,
  "arrival_token": "arr_abc123",
  "expires_in_seconds": 900
}
```

## 6. 共识动作接口

### 6.1 创建新标签

#### `POST /api/v1/places/{placeId}/tags`

请求示例：

```json
{
  "dimension": "scene",
  "tag_name": "#窗边久坐",
  "arrival_token": "arr_abc123"
}
```

响应示例：

```json
{
  "tag_id": 90001,
  "status": "ACTIVE",
  "support_weight_sum": 1.200000,
  "objection_weight_sum": 0
}
```

### 6.2 标签附和

#### `POST /api/v1/places/{placeId}/tags/{tagId}/support`

请求示例：

```json
{
  "arrival_token": "arr_abc123",
  "source": "detail_page"
}
```

响应示例：

```json
{
  "tag_id": 90001,
  "action_type": "SUPPORT_TAG",
  "weight_value": 1.000000,
  "tag_net_score": 14.380000,
  "tag_status": "REINFORCED"
}
```

### 6.3 标签异议

#### `POST /api/v1/places/{placeId}/tags/{tagId}/object`

请求示例：

```json
{
  "arrival_token": "arr_abc123",
  "reason_code": "OUTDATED",
  "note": "现在晚高峰明显更吵"
}
```

响应示例：

```json
{
  "tag_id": 90001,
  "action_type": "OBJECT_TAG",
  "weight_value": 1.000000,
  "tag_net_score": 10.120000,
  "tag_status": "CONTESTED"
}
```

### 6.4 创建一句话指南

#### `POST /api/v1/places/{placeId}/guides`

请求示例：

```json
{
  "guide_text": "四点以后再来，整家店才醒。",
  "arrival_token": "arr_abc123"
}
```

### 6.5 申请店主挑战

#### `POST /api/v1/places/{placeId}/lord/challenge`

用途：

- 触发当前地点候选精神店主重算
- 返回挑战结果

请求示例：

```json
{
  "arrival_token": "arr_abc123"
}
```

响应示例：

```json
{
  "place_id": 1001,
  "current_lord_id": 12,
  "challenger_id": 34,
  "current_lord_score": 92.14,
  "challenger_score": 97.03,
  "replace_threshold": 96.75,
  "replaced": true
}
```

## 7. 个人中心接口

### 7.1 获取我的主页摘要

#### `GET /api/v1/profile/me`

用途：

- 获取个人中心首页所需基础数据

响应建议包括：

- 用户基础资料
- 到场地点数
- 当前领地数
- 我的标签数
- 收藏地点数

### 7.2 获取我的到场记录

#### `GET /api/v1/profile/me/arrivals`

### 7.3 获取我的领地

#### `GET /api/v1/profile/me/lords`

### 7.4 获取我的收藏

#### `GET /api/v1/profile/me/saved-places`

## 8. 核心状态流转

### 8.1 到场状态流转

```mermaid
stateDiagram-v2
    [*] --> Requested
    Requested --> Onsite: "距离通过 + 风险通过"
    Requested --> Remote: "距离不通过但允许远程"
    Requested --> Rejected: "风险失败或严重异常"
```

### 8.2 标签状态流转

```mermaid
stateDiagram-v2
    [*] --> Active
    Active --> Reinforced: "附和增长"
    Active --> Contested: "异议增加"
    Reinforced --> Fading: "长期无人验证"
    Contested --> Fading: "净值持续下降"
    Fading --> Archived: "低权重 + 长期失效"
```

### 8.3 精神店主状态流转

```mermaid
stateDiagram-v2
    [*] --> SeedLord
    SeedLord --> StableLord: "持续领先"
    StableLord --> Challenged: "挑战者逼近"
    Challenged --> StableLord: "原店主重新领先"
    Challenged --> Replaced: "挑战者超过阈值"
    Replaced --> StableLord: "新店主稳定"
```

## 9. 主链路执行顺序

第一期最重要的同步执行顺序如下：

1. 前端发起 `arrival-check`
2. 后端判断 `ONSITE / REMOTE / REJECTED`
3. 用户发起标签或指南动作
4. 后端校验 `arrival_token`
5. 写入动作明细表
6. 写入 `consensus_logs`
7. 更新标签或指南聚合值
8. 更新用户权重快照
9. 更新地点精神店主得分
10. 返回最新摘要

## 10. 错误码建议

第一期建议统一以下错误码：

- `UNAUTHORIZED`
- `PLACE_NOT_FOUND`
- `ARRIVAL_TOKEN_EXPIRED`
- `ARRIVAL_REQUIRED`
- `VELOCITY_ANOMALY`
- `RISK_REJECTED`
- `TAG_DUPLICATED`
- `FORBIDDEN_ACTION`
- `INVALID_ARGUMENT`

## 11. 正式结论

第一期 API 设计的重点不是覆盖所有未来功能，而是保证：

- 地图能读
- 到场能判
- 标签能动
- 日志能记
- 权重能算
- 精神店主能更替

只要这条主链路成立，后续无论继续加个人中心、订阅还是 Pro，都有稳定的工程基础可接。
