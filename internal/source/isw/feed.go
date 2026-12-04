package isw

// 本文件将 ISW 源接入统一订阅源抽象（internal/source.Feed）：
// 路由注册、XML 缓存、请求合并、错误映射均由 web 层通用逻辑处理。

import (
	"context"
	"fmt"
	"regexp"

	"github.com/loveheng/weibo-rss/internal/cache"
	"github.com/loveheng/weibo-rss/internal/config"
	"github.com/loveheng/weibo-rss/internal/feed"
)

// teamRe 校验 team 标识：小写字母/数字/连字符（如 russia-ukraine）。
var teamRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,40}$`)

// 缓存策略：列表与 XML 输出均沿用全局 RSS XML TTL。
var iswXMLPolicy = cache.FeedPolicy{XMLKeyPrefix: "isw-map-xml-", XMLTTL: config.RSSXMLTTL, Collapse: true}
var iswListPolicy = cache.SourcePolicy{KeyPrefix: "isw-map-"}

// Name 实现 source.Feed。
func (s *Service) Name() string { return "isw-map-room" }

// Route 实现 source.Feed：订阅标识为 ISW 团队标识（_teams 参数值）。
func (s *Service) Route() string { return "/rss/isw/{id}" }

// Policy 实现 source.Feed。
func (s *Service) Policy() cache.FeedPolicy { return iswXMLPolicy }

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
	for _, it := range items {
		link := "https://understandingwar.org" + it.Slug
		desc := fmt.Sprintf(`<p>%s</p><p><a href="%s">查看原文</a></p>`, it.Title, link)
		ch.Items = append(ch.Items, feed.Item{
			Title:       it.Title,
			Description: desc,
			Link:        link,
			Time:        it.Date,
		})
	}
	return ch, nil
}
