package zhengzhou

// 本文件对应通知公告列表页（/notice/index.jhtml）的站点特有解析：
// 服务端渲染的静态 HTML，条目形如
//   <a href="https://zfbzj.zhengzhou.gov.cn/notice/10292037.jhtml" target="_blank">
//     <span>标题</span>
//     <em>2026-10-12</em>
//   </a>

import (
	"regexp"
	"strings"
	"time"

	"github.com/loveheng/weibo-rss/internal/source/htmllist"
)

var (
	// itemRe 匹配列表项：m[1]=链接（绝对或相对），m[2]=标题内文本，m[3]=日期。
	itemRe = regexp.MustCompile(`(?s)<a[^>]*href="((?:https?://zfbzj\.zhengzhou\.gov\.cn)?/notice/\d+\.jhtml)"[^>]*>\s*<span>(.*?)</span>\s*<em>(\d{4}-\d{2}-\d{2})</em>`)
	// tagRe 用于剥离标题内文本中的 HTML 标签。
	tagRe = regexp.MustCompile(`<[^>]*>`)
)

// parseList 从列表页 HTML 中提取条目。
func parseList(body string) []htmllist.Item {
	var items []htmllist.Item
	seen := make(map[string]bool)
	for _, m := range itemRe.FindAllStringSubmatch(body, -1) {
		link := strings.TrimSpace(m[1])
		if seen[link] || link == "" {
			continue
		}
		seen[link] = true
		title := strings.TrimSpace(tagRe.ReplaceAllString(m[2], " "))
		if title == "" {
			continue
		}
		items = append(items, htmllist.Item{
			Title: title,
			Link:  htmllist.AbsLink(zzOrigin, link),
			Date:  parseDate(m[3]),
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
