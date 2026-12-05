---
dev-loop: devlog
format: v1
epic: 战争研究所
total-merged: 0
last-merge: none
---

# devlog

## 2026-12-05 缓存 1 天 + 全文仅增量抓取

- `ISW_TTL` 默认 15 分钟 → 1440 分钟（1 天）：源刷新降为每日一次
- 全文改增量：`isw-seen-<team>` 集合守卫（TTL 7 天），seen 外才走 fetchArticle 且成功才标记，失败下轮重试；seen 内直接摘要——云端过盾请求量 ≈ 每日新增文章数
- 指纹复用结论：cf_clearance 绑定出口 IP+UA+TLS 指纹，云端浏览器与本项目/Worker 中转出口互不相同，跨出口复用基本无效；不再做「过盾后导指纹直连」的方向

## 2026-12-05 中转方案实测：ISW 对 Worker 出口也质询

- 用户部署 worker-relay.js（https://proxy.oklhj.eu.org/）后实测：中转代理逻辑正常（白名单内转发、白名单外 403 "Host not allowed"），但 ISW 列表页/文章页/根路径三路均返回 Cloudflare "Attention Required" 403 block 页
- 结论：**"CF 网络内互访不触发质询"的假设不成立**，ISW 的盾对 Worker 出口同样生效；中转方案对 ISW 无效，ISW 过盾走 BROWSERLESS_TOKEN（已验证可行）或 ISW_PROXY（住宅代理）
- worker-relay.js 保留：作为通用中转设施给盾较松的站点复用（白名单 + ResolveRelay 契约不变）；README 已标注实测结论

## 2026-12-05 通用中转代理（完整方案）

- 用户拍板：中转反代做成通用能力供后续网站复用。两侧契约集中在 `upstream.ResolveRelay`（host 内嵌路径格式 `<base>/<目标域名>/<路径>?<查询>`）与 Worker 的 `ALLOWED_HOSTS` 白名单——白名单是防 Worker 被滥用为开放代理的关键
- worker-isw-proxy.js（ISW 专用反代）删除，替换为 worker-relay.js（白名单通配，单 Worker 多站点）；接入新站点 = 白名单加一行 + 该源配 `<NAME>_BASE_URL` + 取数调 ResolveRelay
- 现有三个源（weibo/instagram/eastmoney）未接中转：无实际需求，等出现再泛化，避免过度设计

## 2026-12-05 二次转向：Worker 中转 + Go 全文（现行方案）

- 用户拍板：Worker 只做中转反代（帮 Go 过 IP 封锁），列表与文章详情的解析、全文提取、RSS 拼装全在项目内；阅读器直接订阅本服务链接，CF 不参与抓取解析
- 恢复 Go 全文路径（fetchArticle/parseArticleHTML/extractContainer + isw-article- 缓存 7 天 + 单篇失败回退摘要），与被回退的版本一致；删除 worker-isw-rss.js，仅留 worker-isw-proxy.js 中转脚本
- 注意：每轮刷新经中转串行抓取约 20 篇文章（throttler 并发 1），首刷较慢，之后文章缓存 7 天；Worker 免费额度 10 万请求/天，个人使用充足

## 2026-12-05 架构转向：全文加工移到 CF Worker（已再次回退）

- 用户拍板数据流：阅读器 → CF Worker（二次加工）→ Go 基础 RSS；上一条记录的「Go 侧全文提取」已回退（fetchArticle/parseArticleHTML 及相关用例移除，ISW 源恢复列表+摘要），Go 只保留列表过盾能力（BROWSERLESS_TOKEN / ISW_PROXY / ISW_BASE_URL）
- 新脚本 `worker-isw-rss.js`：DOMParser 解析基础 RSS → 逐条 CF 网络内直连 ISW 文章页（Cache API 文章缓存 7 天、基础 RSS 30 分钟）→ .entry-content/article/main 定位提正文（图片置末尾）→ 替换 description → XMLSerializer 重拼装；单篇失败回退摘要
- 转义约定与 Go 侧一致：buildDescription 做 HTML 级转义，textContent 赋值后 XMLSerializer 再做 XML 转义，阅读器解码后得合法 HTML
- 与 worker-isw-proxy.js 区分：proxy 是 Go 侧 ISW_BASE_URL 列表反代，isw-rss 是阅读器侧全文加工，独立部署

## 2026-12-05 CF Worker 反代 + 文章全文（Go 侧，已回退）

- 取数过盾新增第三形态：`ISW_BASE_URL`（Cloudflare Worker 反代，URL 源重写）；与 ISW_PROXY（HTTP 代理）、BROWSERLESS_TOKEN（云端浏览器）三者独立，Worker 脚本在 epic 目录 `worker-isw-proxy.js`
- 全文：`fetchArticle` 逐条拉详情页，`isw-article-` 前缀 + LongTextTTL(7 天) 缓存；提取器为纯正则+嵌套计数（x/net/html 因校验源不可达无法引入，维持标准库零依赖约定）
- 图片提取后置到正文末尾（放弃原位信息换稳健性），相对路径补源、统一走 WrapImageURL 反代；单篇失败回退标题摘要不拖垮整个源
- gorilla/feeds 的 Description 走 encoding/xml 标准转义，阅读器解码后渲染 HTML，与 eastmoney 内嵌 HTML 的既有做法一致

## 2026-12-04 ISW 订阅源实现

- 确认数据入口为 WordPress 列表页，无官方 RSS/JSON 接口；`_teams` 为页面过滤参数
- 反爬策略按 eastmoney 模式：标准 upstream.Fetcher + 可选 ISW_PROXY/ISW_COOKIE 兜底
- 实现 internal/source/isw/（路由 `/rss/isw/{id}`，缓存前缀 `isw-map-` / `isw-map-xml-`，独立 Throttler "isw"）
- 解析器为容错正则（标准库无新依赖），日期格式 "Jan 2, 2006"（美东）；上游改版失配时优先核对列表页链接结构（`/map/<slug>/` 或 `/research/<slug>/`）
- 测试 isw_test.go 覆盖绝对/相对链接、实体、去重、日期解析、Validate
- 本 epic dev-init 存量对账时补建骨架文件；原始过程记录见 epic todos.md 与 git 历史
