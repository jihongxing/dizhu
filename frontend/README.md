# frontend — DianZhu H5/PWA

地方特色美食可信发现社区的前端工程。Vue 3 + TypeScript + Pinia + Vue Router。

## 页面

| 路由                     | 页面             |
| ------------------------ | ---------------- |
| `/`                      | 城市当季美食首页 |
| `/regions/:regionId`     | 指定城市         |
| `/search`                | 搜索             |
| `/foods/:foodId`         | 食物详情         |
| `/shops/:shopId`         | 店铺详情         |
| `/evidence`              | 近期证据         |
| `/evidence/new`          | 提交证据         |
| `/profile`               | 个人中心         |
| `/profile/saved`         | 收藏列表         |
| `/profile/subscriptions` | 订阅列表         |
| `/profile/settings`      | 偏好设置         |

## 本地运行

```powershell
npm run dev -- --host 127.0.0.1 --port 5173
```

默认通过 vite 代理转发 `/api` 到后端 `http://127.0.0.1:8080`（与后端 `APP_PORT` 默认值一致）。如后端跑在其他地址，设置 `VITE_API_PROXY_TARGET`。
