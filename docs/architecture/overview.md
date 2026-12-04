---
status: active
updated: 2026-12-04
---

# 服务架构概览

weibo-rss 是 Go 实现的多源 RSS 订阅源生成器：单二进制 HTTP 服务，纯内存缓存，无前端页面（纯 API）。依赖仅 `gorilla/feeds`、`golang-lru/v2`、`golang.org/x/sync` 三项。

## 分层结构

```
cmd/server              入口：装配 config → source → web server
internal/config         运行配置（环境变量）与各层缓存 TTL 常量
internal/source         订阅源接口抽象 + 四个实现：
  source/weibo          微博（访客 Cookie 轮换、domain2uid）
  source/instagram      Instagram
  source/eastmoney      东方财富股吧
  source/isw            ISW（站点有 Cloudflare）
internal/upstream       公共上游客户端：Client/Fetcher + 限流（throttler）+ 防风控（anticrawl）
internal/cache          TTL-LRU 缓存 + 策略层
internal/feed           RSS 组装（gorilla/feeds）
internal/web            路由注册与 HTTP 处理（与具体源解耦）
```

## 关键设计约束

- **对上游克制**：每接口组串行（并发 1）+ 请求前抖动，避免给上游额外压力
- **抗封禁分级**：访客 Cookie 自动轮换（30 分钟），可选个人账号 Cookie 兜底，可选每源独立代理（`*_PROXY` 环境变量）
- **缓存分级**：XML/列表 15 分钟、用户信息 24 小时、长文/详情/域名 7 天、Instagram 1 小时
- **熔断冷却**：命中风控/限流对上游返回 503，冷却期内不再打上游
- **静态编译**：CGO_ENABLED=0，静态资源嵌入二进制，scratch 容器可跑

部署方式与环境变量清单见仓库根 README.md；功能级代码落点见 `docs/project/index.md`。
