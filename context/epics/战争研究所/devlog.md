---
dev-loop: devlog
format: v1
epic: 战争研究所
total-merged: 0
last-merge: none
---

# devlog

## 2026-12-04 ISW 订阅源实现

- 确认数据入口为 WordPress 列表页，无官方 RSS/JSON 接口；`_teams` 为页面过滤参数
- 反爬策略按 eastmoney 模式：标准 upstream.Fetcher + 可选 ISW_PROXY/ISW_COOKIE 兜底
- 实现 internal/source/isw/（路由 `/rss/isw/{id}`，缓存前缀 `isw-map-` / `isw-map-xml-`，独立 Throttler "isw"）
- 解析器为容错正则（标准库无新依赖），日期格式 "Jan 2, 2006"（美东）；上游改版失配时优先核对列表页链接结构（`/map/<slug>/` 或 `/research/<slug>/`）
- 测试 isw_test.go 覆盖绝对/相对链接、实体、去重、日期解析、Validate
- 本 epic dev-init 存量对账时补建骨架文件；原始过程记录见 epic todos.md 与 git 历史
