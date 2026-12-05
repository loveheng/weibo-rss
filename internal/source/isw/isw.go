// Package isw 实现战争研究所（ISW, understandingwar.org）Map Room RSS 数据源。
//
// 通用 HTTP/重试/风控骨架已下沉到 internal/upstream，本包只保留 ISW 特有逻辑：
//   - 订阅入口为 Map Room 列表页 /analysis/map-room/?_teams=<team>，
//     team 即路由参数（如 russia-ukraine）；
//   - 站点为 WordPress，无官方 RSS，解析列表页 HTML 提取地图条目，
//     并逐条经 Cloudflare Worker 中转抓取详情页、在项目内提取正文全文
//     （文章级缓存 7 天，单篇失败回退摘要）；
//   - 站点启用 Cloudflare，本机/数据中心 IP 可能被整站封锁，过盾三选一：
//     ISW_BASE_URL（Cloudflare Worker 反代，URL 重写）、
//     BROWSERLESS_TOKEN（云端无头浏览器）、ISW_PROXY/ISW_COOKIE（代理兜底）。
package isw

import (
	"log/slog"

	"github.com/loveheng/weibo-rss/internal/cache"
	"github.com/loveheng/weibo-rss/internal/config"
	"github.com/loveheng/weibo-rss/internal/upstream"
)

// iswOrigin 为 ISW 站点源。
const iswOrigin = "https://understandingwar.org"

// desktopUA 为请求使用的桌面端 UA（与浏览器保持一致）。
const desktopUA = "Mozilla/5.0 (X11; Linux x86_64; rv:154.0) Gecko/20100101 Firefox/154.0"

// Service 为 ISW 数据源服务，实现 source.Feed。
type Service struct {
	cfg     config.Config
	cache   *cache.Cache
	log     *slog.Logger
	runner  *upstream.Throttler
	fetcher *upstream.Fetcher
	bl      *upstream.UnblockClient // 配置了 BROWSERLESS_TOKEN 时非空，走云端过盾取数
}

// NewService 创建 ISW 数据源服务；配置了 ISW_PROXY 时走出站代理。
func NewService(cfg config.Config, c *cache.Cache, log *slog.Logger) *Service {
	if log == nil {
		log = slog.Default()
	}
	client := upstream.NewClient(upstream.Options{
		ProxyURL:  cfg.ISWProxy,
		UserAgent: desktopUA,
		Cookie:    func() string { return cfg.ISWCookie },
	}, log)
	s := &Service{
		cfg:     cfg,
		cache:   c,
		log:     log,
		runner:  upstream.New("isw", log, upstream.DefaultCooldown),
		fetcher: upstream.NewFetcher(client, &upstream.Hooks{}),
	}
	if cfg.BLToken != "" {
		s.bl = upstream.NewUnblockClient(cfg.BLURL, cfg.BLToken)
	}
	return s
}

// resolveURL 将目标 URL 改写为经通用 Cloudflare Worker 中转：
// 配置了 ISW_BASE_URL 时按 upstream.ResolveRelay 的路径约定改写
//（<base>/<目标域名>/<路径>），未配置时原样返回。
func (s *Service) resolveURL(rawURL string) string {
	return upstream.ResolveRelay(s.cfg.ISWBaseURL, rawURL)
}
