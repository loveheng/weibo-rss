---
memo: todos
format: v3
epic: 战争研究所
---

# 战争研究所 · 域内待办

## 2026-12-05 CF Worker 反代 + 文章全文

- [x] 新增 `ISW_BASE_URL` 配置：Cloudflare Worker 反代源，服务端 `resolveURL` 做 URL 源重写（Worker 按路径透传，非 HTTP 代理，与 ISW_PROXY 互不冲突）
- [x] Worker 脚本：`worker-isw-proxy.js`（本目录），部署后把 Worker 源填入 ISW_BASE_URL
- [x] 文章全文：逐条抓详情页（/map/<slug>/ 等），`parseArticleHTML` 提取正文（entry-content/article/main 容器定位 + 嵌套计数闭合 + 噪声剔除 + 图片走反代置末尾），`isw-article-` 前缀 LongTextTTL(7天) 缓存，单篇失败回退标题摘要
- [x] 测试：resolveURL 三态、正文提取（噪声剔除/实体归一/嵌套容器/懒加载图/无容器回退）
- [ ] 待用户部署 Worker 后端到端验证全文输出（本机 IP 被盾，无法本地验证真实页面）

## 2026-12-05 架构转向：全文加工移到 CF Worker（用户拍板）

- [x] 用户确认数据流：阅读器 → CF Worker（二次加工）→ Go 基础 RSS；全文抓取/拼装放 Worker，不放 Go
- [x] Go 侧回退：ISW 源恢复「列表+摘要」基础 RSS（移除 fetchArticle/parseArticleHTML 等全文路径与对应用例；保留 ISW_BASE_URL/resolveURL 供列表过盾）
- [x] 新 Worker 脚本：`worker-isw-rss.js` —— 拉 Go 基础 RSS（DOMParser 解析）→ CF 网络内直连 ISW 文章页（Cache API 缓存 7 天）→ 提取全文替换 description → XMLSerializer 重新拼装返回；单篇失败回退摘要；基础 RSS 缓存 30 分钟
- [x] README 增「ISW 全文订阅（CF Worker 前置加工）」小节；两个 Worker 脚本角色区分（worker-isw-proxy.js = Go 列表反代，worker-isw-rss.js = 阅读器侧全文加工）
- [ ] 待用户部署 worker-isw-rss.js（配置 UPSTREAM_RSS）后端到端验证

## 2026-12-05 二次转向：Worker 只做中转反代，全文回 Go 项目内（用户拍板）

- [x] 用户确认数据流：阅读器 → 本服务 `/rss/isw/<team>`（现用链接不变）；Go 经 Worker 中转抓列表页 + 每篇文章详情页，解析拼装全在项目内，CF 不做抓取/解析
- [x] 恢复 Go 全文路径：fetchArticle/parseArticleHTML/extractContainer 等与相关测试用例（isw-article- 缓存 7 天、单篇失败回退摘要）
- [x] 删除 worker-isw-rss.js（阅读器侧 RSS 加工脚本，角色被否决）；仅保留 worker-isw-proxy.js（中转反代，配 ISW_BASE_URL）
- [x] README 路由行与小节改回「含文章全文 / Worker 中转」
- [x] 通用中转代理（用户拍板完整方案）：Worker 改为白名单通配 `worker-relay.js`（路径格式 `<中转>/<目标域名>/<路径>`，ALLOWED_HOSTS 防开放代理滥用，单 Worker 服务多站点），删除 ISW 专用 worker-isw-proxy.js
- [x] Go 下沉：`upstream.ResolveRelay(base, rawURL)` 公共 helper + relay_test.go（host 内嵌路径格式三态 + 非法 URL 回退）；isw.resolveURL 改为薄调用；约定 `<NAME>_BASE_URL` 接入新站点
- [x] 待用户部署 worker-relay.js（配 ISW_BASE_URL）后端到端验证：**已实测——中转代理本身工作正常（白名单内转发/白名单外 403 Host not allowed），但 ISW 的 Cloudflare 对 Worker 出口同样返回质询 403（列表页/文章页/根路径三路均 block 页），中转方案对 ISW 无效**
- [x] 实测结论落档：README 过盾小节改为 BROWSERLESS_TOKEN（已验证可行）推荐、ISW_BASE_URL 标注对 ISW 无效（保留给盾较松站点复用）
- [ ] ISW 过盾待用户配置 BROWSERLESS_TOKEN 或 ISW_PROXY（住宅代理）后端到端验证全文

## 2026-12-05 缓存 1 天 + 全文仅增量抓取

- [x] `ISW_TTL` 默认 15 → 1440 分钟（1 天）：源刷新与云端过盾请求量解耦为每日一次
- [x] 全文仅增量：Fetch 引入 seen 集合（`isw-seen-<team>`，TTL 7 天）守卫，seen 外的 slug 才走 fetchArticle（成功才标记，失败下轮重试），seen 内直接用摘要——过盾成本只花在每日新增文章上
- [x] 测试：TestSeenSetIncremental（空集合/标记读回/追加不覆盖/team 隔离）
- [ ] 云端指纹（cf_clearance）复用经评估不可行：cookie 绑定出口 IP+UA+TLS 指纹，云端浏览器与本项目/中转出口互不相同——已写进 README，采用「仅增量抓详情」控成本

