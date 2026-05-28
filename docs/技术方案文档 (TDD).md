# 「店主（DianZhu）」去中心化城市品味共识网络：技术方案文档 (TDD)

|**项目名称**|**「店主（DianZhu）」**|
|---|---|
|技术架构版本|V1.0.0 (架构基线)|
|核心目标|高可用、反作弊、轻量化、去中心化演进|
|基础技术栈|前端：PWA + Svelte/Vue3 + Mapbox GL|

## 1. 总体架构设计 (System Architecture)

系统采用前后端分离的轻量级微服务架构。为保证去中心化演进能力和抵抗中心化应用商店审查（Risk Controls），前端采用 **PWA（渐进式Web应用）** 形态，直接部署于独立服务器/CDN，绕过 App Store 审核。

### 1.1 系统拓扑图

```
                       +---------------------------+
                       |   客户端浏览器 (PWA / H5)  |
                       +-------------+-------------+
                                     |
                                     | HTTPS (TLS 1.3)
                                     ▼
                       +---------------------------+
                       |    Nginx 反向代理 / CDN    |
                       +-------------+-------------+
                                     |
                                     ▼
                       +---------------------------+
                       |    Go API 网关层 (Gin)     |
                       +---+-------------------+---+
                           |                   |
            Redis 缓存层   |                   |  PostgreSQL 核心数据库
         +-----------------+                 +-----------------+
         | - 实时地理围栏                     | - 空间索引 (PostGIS)
         | - 用户设备指纹校验缓存              | - 用户/店铺/标签关系
         | - 瞬时地主权重计算缓存              | - 动态权重历史审计日志
         +-----------------+                 +-----------------+
```

## 2. 前端架构与 PWA 实现 (Frontend & PWA)

### 2.1 核心技术栈

- **框架**：Svelte 或 Vue3（轻量、运行时开销小，保证 H5 完美动画渲染）。
    
- **地图引擎**：Mapbox GL JS / Maplibre GL（支持高定制矢量地图底图，彻底隐去商业广告和多余POI）。
    
- **本地存储**：IndexedDB（配合 Service Worker 实现离线地图路书缓存）。
    

### 2.2 PWA 清单与离线核心配置 (`manifest.json`)

通过配置 Service Worker，实现一次加载、永久留存、无感更新，用户可将其作为独立 App 添加至手机主屏幕。

JSON

```
{
  "short_name": "店主",
  "name": "店主DianZhu - 去中心化城市品味共识网络",
  "icons": [
    {
      "src": "/icons/icon-192.png",
      "type": "image/png",
      "sizes": "192x192"
    },
    {
      "src": "/icons/icon-512.png",
      "type": "image/png",
      "sizes": "512x512"
    }
  ],
  "start_url": "/?utm_source=pwa",
  "background_color": "#121212",
  "theme_color": "#000000",
  "display": "standalone",
  "orientation": "portrait"
}
```

## 3. 后端核心模块实现方案 (Backend Core Services)

后端采用 **Go (Golang)** 编写，利用其高并发、轻量级、低内存占用的特性，保证在廉价服务器上也能跑出高吞吐率。

### 3.1 数据库设计 (Schema - PostgreSQL & PostGIS)

平台依赖地理空间检索，引入 `PostGIS` 扩展进行高精度的物理距离计算。

SQL

```
-- 激活地理空间扩展
CREATE EXTENSION IF NOT EXISTS postgis;

-- 1. 用户表
CREATE TABLE users (
    user_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    nickname VARCHAR(50) NOT NULL,
    device_fingerprint VARCHAR(64) UNIQUE NOT NULL, -- 硬件防刷指纹
    taste_score NUMERIC(10, 2) DEFAULT 0.00,        -- 动态品味总权重
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 2. 店铺表
CREATE TABLE shops (
    shop_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    shop_name VARCHAR(100) NOT NULL,
    geom GEOMETRY(Point, 4326) NOT NULL,            -- PostGIS 经纬度点
    current_lord_id UUID REFERENCES users(user_id), -- 当前总地主
    lord_guide TEXT,                                -- 地主避坑指南
    status VARCHAR(20) DEFAULT 'ACTIVE',            -- ACTIVE(黑金), SUSPECT(迷雾/熔断)
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX shops_geom_idx ON shops USING GIST (geom); -- 地理空间索引

-- 3. 结构化标签共识表
CREATE TABLE shop_tags (
    tag_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    shop_id UUID REFERENCES shops(shop_id) ON DELETE CASCADE,
    creator_id UUID REFERENCES users(user_id),
    dimension VARCHAR(10) CHECK (dimension IN ('場', '物', '人')), -- 核心三大维度
    tag_name VARCHAR(50) NOT NULL,
    vote_weight_sum NUMERIC(12, 2) DEFAULT 0.00,  -- 聚合加权后的总分
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);
CREATE UNIQUE INDEX shop_tag_dimension_name_idx ON shop_tags(shop_id, dimension, tag_name);
```

## 4. 关键核心算法与反作弊技术实现

### 4.1 物理到店（Geo-fencing）防虚拟定位算法

为实现“无感、不为难真实用户”的校验，系统采用 **后端网格校验流**：

Go

```
package main

import (
	"math"
)

// Coordinate 经纬度结构体
type Coordinate struct {
	Lat float64
	Lng float64
}

// HaversineDistance 使用半正矢公式计算物理距离（米）
func HaversineDistance(c1, c2 Coordinate) float64 {
	const EarthRadius = 6371000.0 // 地球半径，单位：米
	radLat1 := c1.Lat * math.Pi / 180
	radLat2 := c2.Lat * math.Pi / 180
	deltaLat := (c2.Lat - c1.Lat) * math.Pi / 180
	deltaLng := (c2.Lng - c1.Lng) * math.Pi / 180

	a := math.Sin(deltaLat/2)*math.Sin(deltaLat/2) +
		math.Cos(radLat1)*math.Cos(radLat2)*
			math.Sin(deltaLng/2)*math.Sin(deltaLng/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return EarthRadius * c
}

// VerifyPresence 物理到店核心验证
func VerifyPresence(userLoc, shopLoc Coordinate, timestamp int64, lastTimestamp int64, lastLoc Coordinate) (bool, string) {
	// 1. 基础物理距离校验
	distance := HaversineDistance(userLoc, shopLoc)
	if distance > 50.0 {
		return false, "NOT_IN_RANGE"
	}

	// 2. 行为时序网格审计：反“时空穿梭（Fake GPS）”
	if lastTimestamp > 0 {
		timeDiff := timestamp - lastTimestamp // 秒
		if timeDiff > 0 {
			spaceDiff := HaversineDistance(userLoc, lastLoc)
			velocity := spaceDiff / float64(timeDiff) // 米/秒
			if velocity > 45.0 { // 时速超过162km/h，判定为虚拟定位作弊
				return false, "VELOCITY_ANOMALY"
			}
		}
	}
	return true, "SUCCESS"
}
```

### 4.2 “时间衰减 + 到店加权”地主争夺算法

用户的附和（Vote）权重由其自身的品味权重（Taste Score）决定。同时，每一票的分值随时间对数衰减。

**衰减逻辑代码实现：**

Go

```
package main

import (
	"math"
	"time"
)

// CalculateVoteWeight 计算某一单次附和投票流流失后的当期残值
func CalculateVoteWeight(userTasteScore float64, createdAt time.Time) float64 {
	now := time.Now()
	// 计算时间差（月份，以30天为基准）
	monthsDiff := now.Sub(createdAt).Hours() / 24.0 / 30.0
	
	// 衰减常数设置
	const Lambda = 0.08 
	
	// 衰减公式：W = Score / (1 + Lambda * Months)
	decayFactor := 1.0 / (1.0 + Lambda * monthsDiff)
	
	return userTasteScore * decayFactor
}
```

- **篡位（地主交替）触发器**：每当有用户到店对某一标签投出【附和】或【异议】时，触发基于该店所有 `shop_tags` 权重分值的重新聚合。当后来者的累计有效 `vote_weight_sum` 超过原店主，PostgreSQL 事务锁触发原子操作，更新 `shops.current_lord_id`。
    

## 5. 商业变现 SaaS API 安全沙箱设计

为保证收费的 B 端（Pro商家）无法干预 UGC 评价体系，在接口（API）层实施严格的**隔离权限网格（Sandbox RBAC）**。

Go

```
// 权限控制中间件逻辑
func RoleSandboxMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		method := c.Request.Method
		path := c.FullPath()

		// 凡是涉及修改标签(Tag)、干预地主(Lord)的接口，商家B端Token一律拦截
		if isBEndToken(c.GetHeader("Authorization")) {
			if path == "/api/v1/shop/tag/delete" || path == "/api/v1/shop/lord/demote" {
				c.JSON(http.StatusForbidden, gin.H{
					"error": "「店主宪法原则」：B端付费用户无权干预共识网络数据层",
				})
				c.Abort()
				return
			}
		}
		c.Next()
	}
}
```

## 6. MVP 安全、部署与冷启动数据备份

- **环境防刷**：使用 Web 数据流特征，审计客户端请求头、Canvas 指纹。对于恶意刷接口行为，直接在 **Nginx + Redis (Rate Limiter)** 计数器层实施分布式 IP 封禁。
    
- **物理灾备**：PostgreSQL 每 24 小时进行一次地理空间数据冷备份。由于全系统无繁重的视频、图片加工逻辑（前端上传图片时在本地 Canvas 直接进行压缩、去滤镜化并直传私有对象存储），后端维持极度轻量，单台 2核4G 服务器即可轻松承载 cold-start 阶段十万级用户的并发检索。