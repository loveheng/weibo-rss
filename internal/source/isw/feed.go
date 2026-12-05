package isw

// 本文件将 ISW 源接入统一订阅源抽象（internal/source.Feed）：
// 路由注册、XML 缓存、请求合并、错误映射均由 web 层通用逻辑处理。

import (
	"context"
	"fmt"
	"html"
	"regexp"

	"github.com/loveheng/weibo-rss/internal/cache"
	"github.com/loveheng/weibo-rss/internal/config"
	"github.com/loveheng/weibo-rss/internal/feed"
)

// teamRe 校验 team 标识：小写字母/数字/连字符（如 russia-ukraine）。
var teamRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,40}$`)

// 缓存策略：列表与 XML 输出沿用全局 RSS XML TTL；配置 ISW_TTL 后 XML 缓存
// 按分钟数覆盖（走 Browserless 过盾时调大，控制云端请求量）。
var iswXMLPolicy = cache.FeedPolicy{XMLKeyPrefix: "isw-map-xml-", XMLTTL: config.RSSXMLTTL, Collapse: true}
var iswListPolicy = cache.SourcePolicy{KeyPrefix: "isw-map-"}

// seenTTL 为增量标记的保留时长：超期后最多导致个别老文章再走一次过盾抓取。
const seenTTL = config.LongTextTTL

// Name 实现 source.Feed。
func (s *Service) Name() string { return "isw-map-room" }

// Route 实现 source.Feed：订阅标识为 ISW 团队标识（_teams 参数值）。
func (s *Service) Route() string { return "/rss/isw/{id}" }

// Policy 实现 source.Feed。
func (s *Service) Policy() cache.FeedPolicy {
	p := iswXMLPolicy
	if s.cfg.ISWTTL > 0 {
		p.XMLTTL = s.cfg.ISWTTL
	}
	return p
}

// Validate 实现 source.Feed。
func (s *Service) Validate(team string) error {
	if !teamRe.MatchString(team) {
		return fmt.Errorf("team 格式有误（应为小写字母/数字/连字符）。team: %s", team)
	}
	return nil
}

// NotFoundMessage 实现 source.Feed。
func (s *Service) NotFoundMessage(team string) string {
	return "找不到该团队的地图条目，可能 team 有误或站点暂无内容。team: " + team
}

// seenKey 返回该 team 增量标记的缓存 key。
func seenKey(team string) string { return "isw-seen-" + team }

// loadSeen 读取该 team 已成功抓取过详情的 slug 集合（无则视为空）。
func (s *Service) loadSeen(team string) map[string]bool {
	if v, ok := s.cache.Get(seenKey(team)); ok {
		if m, ok := v.(map[string]bool); ok {
			return m
		}
	}
	return map[string]bool{}
}

// saveSeen 将 slug 标记为「详情已抓取」，供下轮刷新判增量；
// 抓取失败的 slug 不标记，下轮自动重试。
func (s *Service) saveSeen(team string, slugs []string) {
	m := s.loadSeen(team)
	for _, slug := range slugs {
		m[slug] = true
	}
	s.cache.Set(seenKey(team), m, seenTTL)
}

// Fetch 实现 source.Feed：拉取 Map Room 列表并拼装 RSS 频道。
func (s *Service) Fetch(ctx context.Context, team string) (*feed.Channel, error) {
	items, err := cache.MemoList(ctx, s.cache, iswListPolicy, team, func(ctx context.Context) ([]mapItem, error) {
		return s.fetchMapRoom(ctx, team)
	})
	if err != nil {
		return nil, err
	}

	siteURL := fmt.Sprintf("https://understandingwar.org/analysis/map-room/?_teams=%s", team)
	ch := &feed.Channel{
		SiteURL:     siteURL,
		Title:       "ISW Map Room",
		Description: "战争研究所（ISW）地图室最新条目",
		Items:       make([]feed.Item, 0, len(items)),
	}
	seen := s.loadSeen(team)
	for _, it := range items {
		link := iswOrigin + it.Slug
		// 详情仅对增量条目（seen 集合外的 slug）经项目内过盾方案抓取，
		// 抓取成功才标记；旧条目直接用摘要，过盾成本只花在新内容上。
		desc := "<p>" + html.EscapeString(it.Title) + "</p>" +
			fmt.Sprintf("<p><a href=\"%s\">来源链接</a></p>", html.EscapeString(link))
		if !seen[it.Slug] {
			content, err := s.fetchArticle(ctx, it.Slug)
			if err == nil {
				desc = content + fmt.Sprintf("<p><a href=\"%s\">来源链接</a></p>", html.EscapeString(link))
				s.saveSeen(team, []string{it.Slug})
			} else {
				// 失败不标记，下轮刷新自动重试
				s.log.Warn("isw: 文章全文拉取失败，回退摘要", "slug", it.Slug, "err", err)
			}
		}
		ch.Items = append(ch.Items, feed.Item{
			Title:       it.Title,
			Description: desc,
			Link:        link,
			Time:        it.Date,
		})
	}
	return ch, nil
}
