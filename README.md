# weibo-rss

简单的微博 RSS 订阅源生成器，可将某人最近发布的微博转换为符合 RSS Feed 标准的格式，供阅读器订阅。

让你不再错过喜欢的博主的动态更新，即使身处纷繁复杂中。

## 特点
1. 克制：严格限制程序对微博的并发请求，不产生额外压力
2. 省资源：基于 Go 实现，单二进制 + 纯内存缓存，常驻内存 ~15MB，镜像 ~7MB
3. 高可用：支持个人账号 Cookie 兜底与访客 Cookie 自动轮换，提升抗封禁能力
4. 多源：内置微博、Instagram 与东方财富股吧订阅支持
5. 纯 API：无前端页面，仅提供 RSS 订阅与辅助接口

## 手动部署

依赖：`Go 1.22+`

安装并运行：
```
git clone https://github.com/loveheng/weibo-rss.git
cd weibo-rss
go run ./cmd/server
```

或编译为单二进制部署（静态资源已嵌入，无运行时依赖）：
```
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o weibo-rss ./cmd/server
./weibo-rss
```

程序将启动一个 HTTP Server，默认监听 `3000` 端口，还需另外配置域名、HTTP 反向代理等。

### 环境变量
- `PORT`：服务端口，默认 `3000`
- `WEIBO_COOKIE`：个人账号 Cookie，可显著提升抗封禁与抓取稳定性
- `WEIBO_PROXY`：微博上游代理，如 `http://user:pass@host:port`
- `INSTAGRAM_COOKIE`：Instagram 账号 Cookie
- `INSTAGRAM_PROXY`：Instagram 上游代理
- `EASTMONEY_COOKIE`：东方财富 Cookie，可选兜底（公开接口默认无需 Cookie）
- `EASTMONEY_PROXY`：东方财富上游代理
- `ISW_COOKIE`：ISW Cookie，可选兜底（站点有 Cloudflare，被封锁时需配合代理）
- `ISW_PROXY`：ISW 上游代理
- `ISW_BASE_URL`：通用 Cloudflare Worker 中转源（如 `https://relay.<子域>.workers.dev`），按 `upstream.ResolveRelay` 约定改写为 `<中转>/<目标域名>/<路径>`，用于本机出口 IP 被 Cloudflare 封锁时过盾；通用脚本见 `context/epics/战争研究所/worker-relay.js`（目标域名白名单制，接入新站点加一行域名即可）
- `BROWSERLESS_TOKEN`：Browserless token（配置后 ISW 经云端无头浏览器过 Cloudflare 取数，本机零内存开销，无需再配 ISW_PROXY/ISW_COOKIE；其他订阅源可复用同一通用接口）
- `BROWSERLESS_URL`：Browserless unblock 端点，默认 `https://production-sfo.browserless.io/unblock`
- `ISW_TTL`：ISW 源缓存分钟数，默认 `1440`（1 天）；走 Browserless 时全文仅对增量条目抓取，云端请求量约 = 每日新增文章数
- `IMAGE_CACHE`：图片反代前缀，默认百度图片反代

## Docker 部署

```
docker build -f docker/Dockerfile -t weibo-rss .
docker run --rm -p 3000:3000 weibo-rss
```

或使用 docker-compose：
```
docker compose up -d
```

## 接口

| 路径 | 说明 |
| --- | --- |
| `GET /rss/user/:uid` | 微博用户 RSS（uid 为 10 位数字） |
| `GET /rss/instagram/:username` | Instagram 用户 RSS |
| `GET /rss/eastmoney/post/:uid` | 东方财富股吧博主发帖 RSS |
| `GET /rss/eastmoney/reply/:uid` | 东方财富股吧博主回复 RSS |
| `GET /rss/isw/:team` | 战争研究所（ISW）Map Room RSS，含文章全文（如 `russia-ukraine`） |
| `GET /api/domain2uid?domain=xxx` | 微博自定义域名转 uid |
| `GET /admin/cache-stats` | 缓存统计 |

各订阅源的详细说明（标识格式、缓存策略、常见错误）见 [docs/sources.md](docs/sources.md)。

### ISW 全文订阅（过盾方案）

ISW 站点有 Cloudflare，本服务出口 IP 可能被整站封锁。文章全文：**仅对增量条目**
（seen 集合外）逐条抓详情页提取正文，按 `isw-article-` 前缀缓存 7 天；单篇失败
回退摘要，下轮自动重试。过盾可选项（互不冲突）：

- `BROWSERLESS_TOKEN`（**推荐，已实测可行**）：云端无头浏览器执行质询后返回
  渲染 HTML，本机零内存开销
- `ISW_PROXY` + `ISW_COOKIE`：出站代理兜底（住宅代理）
- `ISW_BASE_URL`（通用 Worker 中转 `worker-relay.js`）：⚠ **实测对 ISW 无效**——
  ISW 的 Cloudflare 对 Worker 出口同样返回质询 403（2026-12-05 三路径实测）。
  该中转保留给盾较松的站点复用，接入方式：`ALLOWED_HOSTS` 加域名 +
  该源配 `<NAME>_BASE_URL` + 取数调 `upstream.ResolveRelay`
- 关于复用过盾后的 CF 指纹（cf_clearance cookie 等）：cookie 绑定出口 IP + UA
  （新版 CF 还结合 TLS 指纹），云端浏览器与本项目/中转的出口互不相同，
  跨出口复用基本无效，故采用「仅增量抓详情」控制过盾成本

## 项目结构

```
├── cmd/server/          # 程序入口
├── internal/
│   ├── cache/           # LRU + TTL 缓存与缓存策略层
│   ├── config/          # 配置与缓存 TTL
│   ├── feed/            # RSS Channel/XML 组装
│   ├── source/          # 订阅源抽象（source.Feed 接口）
│   │   ├── weibo/       # 微博源
│   │   ├── instagram/   # Instagram 源
│   │   └── eastmoney/   # 东方财富股吧源（发帖 + 回复）
│   │   └── isw/         # 战争研究所（ISW）Map Room 源
│   ├── upstream/        # 抓取基础设施：客户端(代理/UA/Cookie)、限流熔断、防风控重试
│   └── web/             # HTTP 路由与中间件（与具体源解耦）
└── docker/Dockerfile    # 多阶段构建，scratch 极简镜像
```

## 新增订阅源

路由层与具体源完全解耦，新增一个源只需三步：

1. 在 `internal/source/<name>/` 实现满足 `internal/source.Feed` 接口的服务：
   - `Name` / `Route`（路由模板，如 `/rss/<name>/{id}`）/ `Policy`（XML 缓存策略）
   - `Validate`（标识格式校验）/ `Fetch`（拉取并拼装 `feed.Channel`）/ `NotFoundMessage`
   - 复用现成基础设施：`cache.SourcePolicy`（数据缓存）、`upstream.Throttler`（串行限流熔断）、`upstream.Hooks`（风控重试钩子）
2. 如需 RSS 之外的接口（如微博的 domain2uid），实现可选的 `source.ExtraRoutes`。
3. 在 `cmd/server/main.go` 的 `Deps.Sources` 中注册即可，路由/缓存/请求合并/错误映射自动生效。

## 相关项目

* [RSSHub](https://github.com/DIYgod/RSSHub)

## License

MIT
