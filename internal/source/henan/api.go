package henan

// 本文件对应豫政问答列表页（/hdjl/hdjl/）的站点特有解析：
// 服务端渲染的静态 HTML，条目形如
//   <li class="list-li"><span class="date">2026-11-14</span><a href="https://www.henan.gov.cn/2026/11-14/3447501.html" target="_blank">标题</a></li>

import (
	"regexp"
	"strings"
	"time"

	"github.com/loveheng/weibo-rss/internal/source/htmllist"
)

var (
	// itemRe 匹配列表项：m[1]=日期（YYYY-MM-DD），m[2]=链接，m[3]=标题内文本。
	itemRe = regexp.MustCompile(`<span class="date">(\d{4}-\d{2}-\d{2})</span>\s*<a[^>]*href="([^"]+)"[^>]*>(.*?)</a>`)
	// tagRe 用于剥离链接内文本中的 HTML 标签。
	tagRe = regexp.MustCompile(`<[^>]*>`)
)

// parseList 从列表页 HTML 中提取条目。
func parseList(body string) []htmllist.Item {
	var items []htmllist.Item
	seen := make(map[string]bool)
	for _, m := range itemRe.FindAllStringSubmatch(body, -1) {
		link := strings.TrimSpace(m[2])
		if seen[link] || link == "" {
			continue
		}
		seen[link] = true
		title := strings.TrimSpace(tagRe.ReplaceAllString(m[3], " "))
		if title == "" {
			continue
		}
		items = append(items, htmllist.Item{
			Title: title,
			Link:  link,
			Date:  parseDate(m[1]),
		})
	}
	return items
}

// parseDate 解析 "2006-01-02" 形式的日期，失败返回零值。
func parseDate(s string) time.Time {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return time.Time{}
	}
	return t
}
