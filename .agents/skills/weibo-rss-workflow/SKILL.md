---
name: weibo-rss-workflow
description: weibo-rss（Go 实现的微博 RSS 订阅源生成器，多源单二进制）工作流事实源：构建/测试/运行命令唯一出处、环境硬约束。构建报错、跑测试、换机器前先读，命令勿凭记忆写；写码规则查 docs/project/coding-standards.md，功能落点查 docs/project/index.md（weibo-rss-index skill），工具链踩坑查 context/lessons.md。
---

# weibo-rss · 工作流事实源

> 项目一句话：**weibo-rss**——Go 1.22 标准库 net/http 单二进制 RSS 服务，把微博/Instagram/东方财富/ISW 的动态转成 RSS Feed；依赖仅 gorilla/feeds + golang-lru + x/sync，纯内存缓存，无前端页面。

## 定位边界（三件套分工，防双源）

| 需要什么 | 查哪里 |
|---|---|
| **写码规则**：代码放哪个域 / 分层依赖方向 / 新功能落点决策 / 质量门禁 | `docs/project/coding-standards.md` |
| **改前定位**：某功能的代码落点 / 文档落点 / 架构债与违例登记 | `docs/project/index.md`（数据；登记规约 = `weibo-rss-index` skill） |
| **命令与环境**：本 skill | 构建/测试/运行/发布命令、环境硬约束（工具链踩坑数据查 `context/lessons.md`，本 skill 不复制） |

<一级目录结构与域清单不在此登记>——见 `docs/project/coding-standards.md`（矩阵与护栏）与 `docs/project/index.md`（域内文件与功能落点）。现行 epic 与过程态查 `context/CURRENT` / `context/epics/`，本 skill 不登记。

## 读码纪律（省 token 与正确性兼得）

文档比代码省 token，但文档**有损且可能失真**——照文档下手可能建在错误前提上。三段式：

| 阶段 | 动作 | 成本量级 |
|---|---|---|
| ① 文档建图 | 先读索引落点 + memory 决策 + devlog 变更，拿「为什么 / 边界 / 落点」 | 几十~几百 token |
| ② 定向读码 | LSP / grep 只读相关符号与区域，**禁整文件通读** | 几百 token/次 |
| ③ 关键断言实证 | 文档「已实现」结论动手前抽查一处代码确认；行号引用须实测（会漂移） | 一次性 |

## 环境硬约束（2026-12-04 现场实测）

- Go 工具链：`go` 已在 PATH（本机 /home/zzh/sdk/go1.23.6/bin/go，go1.23.6）；go.mod 声明 `go 1.22`
- 纯静态编译（CGO_ENABLED=0），无原生模块依赖；模块代理走 `GOPROXY=https://goproxy.cn,direct`（缺省代理不可达时设置）
- 无本地中间件依赖（缓存全内存）；对接上游真实接口需网络，Cookie/代理均经环境变量注入，缺省走访客通道
- 端口：默认 3000（环境变量 `PORT`）
- 缓存 TTL 分级：XML/列表 15 分钟、用户信息 24 小时、长文/详情/域名 7 天、Instagram 1 小时、访客 Cookie 轮换 30 分钟（internal/config/config.go）
- 对上游克制：每接口组串行 + 请求前抖动（internal/upstream/throttler.go、anticrawl.go，2026-12 起并入 upstream 包，不再有独立 throttler/anticrawl 目录）

## 研发闭环命令（唯一出处，禁凭记忆写；以下命令均实测跑通）

### 1. 提交前质检流水线（按耗时从小到大）

任一步失败**禁止提交**；禁止 `--no-verify` 绕过门禁：

```bash
go vet ./...        # ① 静态检查 → 0 issue 为交付线
go test ./...       # ② 单测 → 全绿为交付线（现有测试：internal/cache、internal/upstream、internal/source/weibo、internal/source/isw）
gofmt -l .          # ③ 格式红线 → 输出为空为交付线
```

### 2. 本地运行与联调

```bash
go run ./cmd/server                          # 开发运行，默认 :3000
curl -s localhost:3000/admin/cache-stats     # 缓存统计
```

### 3. 构建与发布

```bash
go build ./...
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o weibo-rss ./cmd/server   # 生产单二进制（静态资源嵌入）
docker build -f docker/Dockerfile -t weibo-rss .                              # 容器镜像
```

## 环境变量速查（运行期注入，详释见 README）

`PORT` / `WEIBO_COOKIE` / `WEIBO_PROXY` / `INSTAGRAM_COOKIE` / `INSTAGRAM_PROXY` / `EASTMONEY_COOKIE` / `EASTMONEY_PROXY` / `ISW_COOKIE` / `ISW_PROXY` / `BROWSERLESS_TOKEN` / `BROWSERLESS_URL` / `IMAGE_CACHE`

## 规范数据维护触发器（发现即维护，不当旁观者）

**判据三问**：① 是架构分流/准入规则？② 变更频率是月/季度或重大架构变更级？③ 缺了它 CI 扫描或 Review 是否失去判定依据？——三问命中才维护 `docs/project/coding-standards.md`；日常需求流水账禁写。维护收尾两件：① 刷新 `updated` 字段；② 检查机械镜像（护栏测试/CI 脚本）是否需同步——规则正文在文档，代码只镜像不立法。
