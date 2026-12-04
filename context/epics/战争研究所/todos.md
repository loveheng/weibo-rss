# epic: 战争研究所(ISW)

> 临时 epic:为 understandingwar.org(ISW)map-room 页面新增 RSS 订阅源。
> URL 形如 `https://understandingwar.org/analysis/map-room/?_teams=russia-ukraine`,
> `_teams` 为参数(russia-ukraine 等),需透传到路由。

## 背景事实(2026-12-04 探查)

- 目标页面:`/analysis/map-room/?_teams=<team>`,ISW 的地图/战况报告室。
- 直接抓取返回 403,页面为 **Cloudflare challenge**(`Attention Required! | Cloudflare`),
  浏览器 UA 也不能绕过 → 普通 `upstream.Fetcher` 直连大概率不可用。
- 可能的路径(待验证):
  - ISW 站内可能存在未被盾的 JSON 接口或旧版 RSS(`understandingwar.org` 历史上有 `/rss.xml` 类路径);
  - `_teams` 参数疑似对接 Drupal 视图的 AJAX 端点,可尝试直接命中数据接口;
  - 兜底:Cloudflare 减免方案(代理/FLARESOLVERR 类方案)或允许配置 ISW_PROXY + Cookie 兜底(参考 eastmoney 的 EASTMONEY_PROXY/EASTMONEY_COOKIE 模式)。

## 待办

- [x] 调研 ISW 数据入口：确认为 WordPress 列表页，无官方 RSS/JSON 接口；`_teams` 为页面过滤参数
- [x] 确定反爬策略：用户拍板按 eastmoney 模式实现（标准 upstream.Fetcher + 可选 ISW_PROXY/ISW_COOKIE 兜底）
- [x] 实现 `internal/source/isw/`（Name/Route/Policy/Validate/Fetch/NotFoundMessage），路由 `/rss/isw/{id}`，id 即 `_teams` 参数（web 层固定取 `PathValue("id")`）
- [x] 缓存与限流：`isw-map-` / `isw-map-xml-` key 前缀 + FeedPolicy Collapse，独立 Throttler "isw"
- [x] 接线联动：config（ISW_COOKIE/ISW_PROXY）/main/docker-compose/README/docs/sources.md
- [x] 测试：`isw_test.go`（基于真实条目结构合成的 HTML 样本，覆盖绝对/相对链接、实体、去重、日期解析、Validate）
- [~] 验收：路由与错误映射已验证（非法 team → 404 文案；合法 team → 上游被 Cloudflare 盾 → 503 风控映射）；本机出口 IP 被封，端到端合法 RSS 需配 `ISW_PROXY` 后验证

## 备注

- epic 为临时性质：全部待办完成后归并到 done.md 并考虑退役本 epic。
- 参考实现：`internal/source/eastmoney/`（最接近的结构：单一页面型站点 + 可选代理兜底）。
- 2026-12-04 实现记录：解析器为容错正则（std lib，无新依赖），日期格式 "Jan 2, 2006"（美东）；
  若上游改版导致解析失配，优先核对列表页链接结构（`/map/<slug>/` 或 `/research/<slug>/`）。
