package isw

// 本文件对应 ISW Map Room 列表页：
//   - /analysis/map-room/?_teams=<team> 为 WordPress 渲染的列表页，
//     无官方 RSS/JSON 接口，直接抓 HTML 提取条目；
//   - 列表项为指向 /map/<slug>/ 或 /research/<slug>/ 的链接 + 标题 + 发布日期。

import (
	"context"
	"fmt"
	"io"
	"regexp"
	"strings"
	"time"

	"github.com/loveheng/weibo-rss/internal/source"
)

// mapItem 为列表页中的一条地图/研究条目。
type mapItem struct {
	Slug string    // 目标页路径，如 map/assessed-control-of-terrain-.../
	Title string
	Date  time.Time // 解析失败为零值
}

var (
	// linkRe 匹配列表项链接：href 为站内 map/ 或 research/ 详情页
	// （绝对地址或相对路径均可），m[1]=完整 href，m[2]=路径部分，m[3]=内文本。
	linkRe = regexp.MustCompile(`href="((?:https?://understandingwar\.org)?/((?:map|research)/[^"#?]+/?))"[^>]*>(.*?)</a>`)
	// tagRe 用于剥离链接内文本中的 HTML 标签。
	tagRe = regexp.MustCompile(`<[^>]*>`)
	// dateRe 匹配 "Dec 1, 2026" 形式的日期文本。
	dateRe = regexp.MustCompile(`(Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Oct|Nov|Dec)[a-z]*\.?\s+\d{1,2},\s+\d{4}`)
	// dateLayouts 为候选日期布局（月名可能被截断为 3 字母）。
	dateLayouts = []string{"Jan 2, 2006", "Jan _2, 2006"}
)

// fetchMapRoom 拉取 Map Room 列表页并解析条目；team 无条目时包装 source.ErrNotFound。
// 配置了 BROWSERLESS_TOKEN 时经云端无头浏览器过 Cloudflare，否则直连/走代理。
func (s *Service) fetchMapRoom(ctx context.Context, team string) ([]mapItem, error) {
	u := fmt.Sprintf("https://understandingwar.org/analysis/map-room/?_teams=%s", team)
	var body string
	if s.bl != nil {
		c, err := s.bl.Fetch(ctx, u)
		if err != nil {
			return nil, err
		}
		body = c
	} else {
		resp, err := s.fetcher.Do(ctx, s.runner, "GET", u, map[string]string{
			"Accept": "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8",
		})
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		raw, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("isw: 读取响应失败: %w", err)
		}
		body = string(raw)
	}
	items := parseMapItems(body)
	if len(items) == 0 {
		return nil, fmt.Errorf("%w: team %s（页面为空或被反爬拦截）", source.ErrNotFound, team)
	}
	return items, nil
}

// parseMapItems 从列表页 HTML 中提取去重后的条目，并就近关联日期。
func parseMapItems(body string) []mapItem {
	seen := make(map[string]bool)
	var items []mapItem
	for _, loc := range linkRe.FindAllStringSubmatchIndex(body, -1) {
		slug := "/" + body[loc[4]:loc[5]]
		if seen[slug] {
			continue
		}
		seen[slug] = true
		title := strings.TrimSpace(tagRe.ReplaceAllString(body[loc[6]:loc[7]], " "))
		if title == "" {
			continue
		}
		it := mapItem{Slug: slug, Title: htmlUnescape(title)}
		// 日期在链接之后的邻近文本中；取匹配结束位置向后一小段窗口。
		end := loc[1]
		if end+400 <= len(body) {
			if dm := dateRe.FindString(body[end : end+400]); dm != "" {
				it.Date = parseISWDate(dm)
			}
		}
		items = append(items, it)
	}
	return items
}

// parseISWDate 解析 "Dec 1, 2026" 形式的美东日期，失败返回零值。
func parseISWDate(s string) time.Time {
	s = strings.TrimSpace(s)
	for _, layout := range dateLayouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t
		}
	}
	return time.Time{}
}

// htmlUnescape 处理标题中的实体（&amp; 等）与多余空白。
func htmlUnescape(s string) string {
	s = strings.ReplaceAll(s, "&amp;", "&")
	s = strings.ReplaceAll(s, "&lt;", "<")
	s = strings.ReplaceAll(s, "&gt;", ">")
	s = strings.ReplaceAll(s, "&quot;", `"`)
	s = strings.ReplaceAll(s, "&#39;", "'")
	s = strings.ReplaceAll(s, "&nbsp;", " ")
	return strings.Join(strings.Fields(s), " ")
}
