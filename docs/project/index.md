---
status: active
updated: 2026-12-10
---

# weibo-rss · 功能落点索引（数据）

> 索引数据文件（唯一数据源）；登记规约 = `weibo-rss-index` skill，机制正文 = 全局 `project-index`。增量登记，禁止一次性铺满。

## 代码落点

| 功能 | 代码落点 | 备注 |
|---|---|---|
| 服务入口与路由注册 | cmd/server/main.go + internal/web/server.go | 纯 API；`GET /admin/cache-stats` 缓存统计 |
| 运行配置与缓存 TTL | internal/config/config.go | 环境变量注入；TTL 分级常量在此 |
| 订阅源抽象 | internal/source/source.go | 新增订阅源实现此接口 |
| 微博源 | internal/source/weibo/ | 含访客 Cookie 轮换、domain2uid；有单测 |
| Instagram 源 | internal/source/instagram/ | |
| 东方财富源 | internal/source/eastmoney/ | |
| ISW 源 | internal/source/isw/ | 站点有 Cloudflare；有单测 |
| 静态列表页源骨架 | internal/source/htmllist/ | 政府门户类静态列表页通用骨架（Spec 配置 + 站点特有解析）；新同类源复用，勿再复制样板 |
| 河南省政府门户源（豫政问答） | internal/source/henan/ | 固定单页 `/rss/henan/hdjl`，基于 htmllist 骨架；有单测 |
| 郑州市住房保障局源（通知公告） | internal/source/zhengzhou/ | 固定单页 `/rss/zhengzhou/notice`，基于 htmllist 骨架；有单测 |
| 上游客户端/限流/防风控 | internal/upstream/ | client.go + fetcher.go + throttler.go + anticrawl.go；有单测 |
| RSS 组装 | internal/feed/feed.go | gorilla/feeds |
| 缓存（TTL-LRU + 策略） | internal/cache/ | 有单测 |

## 文档落点

| 主题 | 文档路径 | 状态 |
|---|---|---|
| 部署与环境变量 | README.md（仓库根） | active |
| 写法规范 | docs/project/coding-standards.md | draft |

## 架构债与依赖违例登记

| # | 债 | 落点 | 状态 |
|---|---|---|---|
| _暂无_ | | | |

### 已结项归档

_暂无_
