// Package htmllist 提供通用「静态列表页」订阅源骨架。
//
// 政府门户类站点的通知/问答栏目多为服务端渲染的静态 HTML 列表页
// （无 Cloudflare、无官方 RSS），抓取与组装流程完全同构：
// 节流抓取列表页 → 站点特有正则解析条目 → MemoList 缓存 → 拼 RSS 频道。
// 本包沉淀该骨架，新源只需提供 Spec 配置与站点特有解析函数。
//
// 固定单页订阅，无路由参数；出站代理经各源 *_PROXY 环境变量可选注入。
package htmllist

import (
	"context"
	"fmt"
	"html"
	"io"
	"log/slog"
	"strings"
	"time"

	"github.com/loveheng/weibo-rss/internal/cache"
	"github.com/loveheng/weibo-rss/internal/config"
	"github.com/loveheng/weibo-rss/internal/feed"
	"github.com/loveheng/weibo-rss/internal/source"
	"github.com/loveheng/weibo-rss/internal/upstream"
)

// desktopUA 为请求使用的桌面端 UA（与浏览器保持一致）。
const desktopUA = "Mozilla/5.0 (X11; Linux x86_64; rv:154.0) Gecko/20100101 Firefox/154.0"

// Item 为列表页中的一条条目。
type Item struct {
	Title string
	Link  string // 绝对地址（解析函数负责补全）
	Date  time.Time
}

// Spec 为一个静态列表页源的声明。
type Spec struct {
	Name               string // 源标识，用于日志与缓存统计
	Route              string // RSS 路由（固定单页，无 {id} 参数）
	NotFoundMessage    string // 目标不存在时的用户文案（404 响应体）
	Origin             string // 站点源，如 https://www.henan.gov.cn
	ListPath           string // 列表页路径，如 /hdjl/hdjl/
	XMLKeyPrefix       string // RSS XML 缓存 key 前缀
	ListKeyPrefix      string // 条目列表缓存 key 前缀
	ListKey            string // 条目列表缓存 key
	ChannelTitle       string // RSS 频道标题
	ChannelDescription string // RSS 频道描述
	ProxyURL           string // 可选出站代理 URL
	// Parse 站点特有解析：从列表页 HTML 提取条目（链接需补全为绝对地址）。
	Parse func(body string) []Item
}

// Service 为静态列表页数据源服务，实现 source.Feed。
type Service struct {
	spec    Spec
	cache   *cache.Cache
	log     *slog.Logger
	runner  *upstream.Throttler
	fetcher *upstream.Fetcher
}

// NewService 创建静态列表页数据源服务。
func NewService(spec Spec, c *cache.Cache, log *slog.Logger) *Service {
	if log == nil {
		log = slog.Default()
	}
	client := upstream.NewClient(upstream.Options{
		ProxyURL:  spec.ProxyURL,
		UserAgent: desktopUA,
	}, log)
	return &Service{
		spec:    spec,
		cache:   c,
		log:     log,
		runner:  upstream.New(spec.Name, log, upstream.DefaultCooldown),
		fetcher: upstream.NewFetcher(client, &upstream.Hooks{}),
	}
}

// Name 实现 source.Feed。
func (s *Service) Name() string { return s.spec.Name }

// Route 实现 source.Feed：固定单页订阅，无路由参数。
func (s *Service) Route() string { return s.spec.Route }

// Policy 实现 source.Feed：XML 输出沿用全局 RSS XML TTL。
func (s *Service) Policy() cache.FeedPolicy {
	return cache.FeedPolicy{XMLKeyPrefix: s.spec.XMLKeyPrefix, XMLTTL: config.RSSXMLTTL, Collapse: true}
}

// Validate 实现 source.Feed：无订阅标识，恒通过。
func (s *Service) Validate(id string) error { return nil }

// NotFoundMessage 实现 source.Feed。
func (s *Service) NotFoundMessage(id string) string { return s.spec.NotFoundMessage }

// listPolicy 返回条目列表缓存策略。
func (s *Service) listPolicy() cache.SourcePolicy {
	return cache.SourcePolicy{KeyPrefix: s.spec.ListKeyPrefix}
}

// Fetch 实现 source.Feed：拉取列表页并拼装 RSS 频道。
func (s *Service) Fetch(ctx context.Context, id string) (*feed.Channel, error) {
	items, err := cache.MemoList(ctx, s.cache, s.listPolicy(), s.spec.ListKey, func(ctx context.Context) ([]Item, error) {
		return s.fetchList(ctx)
	})
	if err != nil {
		return nil, err
	}

	ch := &feed.Channel{
		SiteURL:     s.spec.Origin + s.spec.ListPath,
		Title:       s.spec.ChannelTitle,
		Description: s.spec.ChannelDescription,
		Items:       make([]feed.Item, 0, len(items)),
	}
	for _, it := range items {
		desc := "<p>" + html.EscapeString(it.Title) + "</p>" +
			fmt.Sprintf("<p><a href=\"%s\">来源链接</a></p>", html.EscapeString(it.Link))
		ch.Items = append(ch.Items, feed.Item{
			Title:       it.Title,
			Description: desc,
			Link:        it.Link,
			Time:        it.Date,
		})
	}
	return ch, nil
}

// fetchList 拉取列表页 HTML 并调用站点特有解析。
func (s *Service) fetchList(ctx context.Context) ([]Item, error) {
	u := s.spec.Origin + s.spec.ListPath
	resp, err := s.fetcher.Do(ctx, s.runner, "GET", u, map[string]string{
		"Accept": "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8",
	})
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("%s: 读取响应失败: %w", s.spec.Name, err)
	}
	items := s.spec.Parse(string(raw))
	if len(items) == 0 {
		return nil, fmt.Errorf("%w: %s（页面为空或被反爬拦截）", source.ErrNotFound, s.spec.Name)
	}
	return items, nil
}

// AbsLink 将相对链接补全为站点绝对地址；已是绝对地址时原样返回。
func AbsLink(origin, link string) string {
	link = strings.TrimSpace(link)
	if strings.HasPrefix(link, "/") {
		return origin + link
	}
	return link
}
