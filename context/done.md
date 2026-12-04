---
memo: done
format: v2
---

# 完成列表

- [2026-12-04] dev-init 初始化接入 (域: misc)
- [2026-12-04] context/ 记忆骨架建立 (域: misc)
- [2026-12-04] workflow skill 提取 (域: misc)
- [2026-12-04] project-local 索引建立 (域: misc)
- [2026-12-04] 项目开发规范 skill 建立 (域: misc)
- [2026-12-04] toolbox 项目池初始化 (域: misc)
- [2026-12-04] 调研 ISW 数据入口：确认 WordPress 列表页，无官方 RSS/JSON 接口 (域: 战争研究所)（人工打勾回收）
- [2026-12-04] 确定反爬策略：按 eastmoney 模式实现（upstream.Fetcher + 可选 ISW_PROXY/ISW_COOKIE 兜底）(域: 战争研究所)（人工打勾回收）
- [2026-12-04] 实现 internal/source/isw/（路由 /rss/isw/{id}，id 即 _teams 参数）(域: 战争研究所)（人工打勾回收）
- [2026-12-04] 缓存与限流：isw-map- / isw-map-xml- key 前缀 + FeedPolicy Collapse，独立 Throttler "isw" (域: 战争研究所)（人工打勾回收）
- [2026-12-04] 接线联动：config（ISW_COOKIE/ISW_PROXY）/main/docker-compose/README/docs/sources.md (域: 战争研究所)（人工打勾回收）
- [2026-12-04] 测试 isw_test.go（真实条目结构合成 HTML 样本，覆盖链接/实体/去重/日期解析/Validate）(域: 战争研究所)（人工打勾回收）
- [2026-12-04] ISW 端到端验证：新增 ISW_BROWSERLESS_TOKEN 走 Browserless 云端过盾，/rss/isw/russia-ukraine 返回 200 RSS（首拉 23.5s，缓存命中 2ms）(域: 战争研究所)
