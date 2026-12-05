package isw

// 本文件对应 ISW Map Room 列表页：
//   - /analysis/map-room/?_teams=<team> 为 WordPress 渲染的列表页，
//     无官方 RSS/JSON 接口，直接抓 HTML 提取条目；
//   - 列表项为指向 /map/<slug>/ 或 /research/<slug>/ 的链接 + 标题 + 发布日期。

import (
	"context"
	"fmt"
	"html"
	"io"
	"regexp"
	"strings"
	"time"

	"github.com/loveheng/weibo-rss/internal/cache"
	"github.com/loveheng/weibo-rss/internal/config"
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
	// commentRe 匹配 HTML 注释。
	commentRe = regexp.MustCompile(`(?s)<!--.*?-->`)
	// imgRe 匹配 img 标签（先提取图片再统一剥标签）。
	imgRe = regexp.MustCompile(`(?is)<img\b[^>]*>`)
	// brRe / blockCloseRe 把换行与块级闭合标签统一转为换行符。
	brRe         = regexp.MustCompile(`(?i)<br\s*/?\s*>`)
	blockCloseRe = regexp.MustCompile(`(?i)</(p|div|li|h[1-6]|blockquote|tr|section|article|figcaption|dd|dt)\s*>`)
	// 正文容器候选：entry-content div / article / main（按序尝试）。
	entryContentRe = regexp.MustCompile(`(?is)<div[^>]*class="[^"]*\bentry-content\b[^"]*"`)
	articleOpenRe  = regexp.MustCompile(`(?is)<article\b`)
	mainOpenRe     = regexp.MustCompile(`(?is)<main\b`)
)

// chromeTags 为需整块剔除的非正文标签。
var chromeTags = []string{"script", "style", "noscript", "svg", "header", "footer", "nav", "aside", "form", "iframe"}

// fetchPage 拉取单个页面：配置了 BROWSERLESS_TOKEN 时经云端无头浏览器过
// Cloudflare，否则直连/走代理（ISW_BASE_URL 的 URL 重写由调用方完成）。
func (s *Service) fetchPage(ctx context.Context, u string) (string, error) {
	if s.bl != nil {
		return s.bl.Fetch(ctx, u)
	}
	resp, err := s.fetcher.Do(ctx, s.runner, "GET", u, map[string]string{
		"Accept": "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8",
	})
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("isw: 读取响应失败: %w", err)
	}
	return string(raw), nil
}

// fetchMapRoom 拉取 Map Room 列表页并解析条目；team 无条目时包装 source.ErrNotFound。
func (s *Service) fetchMapRoom(ctx context.Context, team string) ([]mapItem, error) {
	u := s.resolveURL(fmt.Sprintf("%s/analysis/map-room/?_teams=%s", iswOrigin, team))
	body, err := s.fetchPage(ctx, u)
	if err != nil {
		return nil, err
	}
	items := parseMapItems(body)
	if len(items) == 0 {
		return nil, fmt.Errorf("%w: team %s（页面为空或被反爬拦截）", source.ErrNotFound, team)
	}
	return items, nil
}

// fetchArticle 拉取文章详情页并提取正文，返回 RSS 友好的 HTML。
// 文章内容稳定，按 isw-article- 前缀长缓存（失败不缓存）；slug 形如 /map/<slug>/。
func (s *Service) fetchArticle(ctx context.Context, slug string) (string, error) {
	return cache.Memo(ctx, s.cache, "isw-article-"+slug, config.LongTextTTL, func(ctx context.Context) (string, error) {
		body, err := s.fetchPage(ctx, s.resolveURL(iswOrigin+slug))
		if err != nil {
			return "", err
		}
		content := s.parseArticleHTML(body)
		if strings.TrimSpace(content) == "" {
			return "", fmt.Errorf("isw: 文章正文提取为空: %s", slug)
		}
		return content, nil
	})
}

// parseArticleHTML 从详情页 HTML 提取正文并转为 RSS 友好 HTML：
//   - 剔除注释与 script/style/导航等非正文块；
//   - 定位正文容器（entry-content / article / main），未命中时回退整页；
//   - 段落文本做实体归一后按 <p> 输出；图片移到正文末尾并走图片反代
//     （放弃原位信息，换取提取稳健性）；
//   - 其余标签一律剥除。
func (s *Service) parseArticleHTML(body string) string {
	body = commentRe.ReplaceAllString(body, "")
	for _, tag := range chromeTags {
		re := regexp.MustCompile(`(?is)<` + tag + `\b.*?</` + tag + `\s*>`)
		body = re.ReplaceAllString(body, "")
	}
	content := extractContainer(body)

	// 先提取图片（相对地址补站点源）并移除 img 标签，避免混入剥标签阶段。
	var imgs []string
	content = imgRe.ReplaceAllStringFunc(content, func(m string) string {
		src := attrValue(m, "src")
		if src == "" {
			src = attrValue(m, "data-src") // 懒加载图
		}
		if src == "" {
			return ""
		}
		if strings.HasPrefix(src, "/") {
			src = iswOrigin + src
		}
		imgs = append(imgs, s.cfg.WrapImageURL(src))
		return ""
	})

	content = brRe.ReplaceAllString(content, "\n")
	content = blockCloseRe.ReplaceAllString(content, "\n")
	content = tagRe.ReplaceAllString(content, "")

	var b strings.Builder
	for _, line := range strings.Split(html.UnescapeString(content), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fmt.Fprintf(&b, "<p>%s</p>\n", html.EscapeString(line))
	}
	for _, src := range imgs {
		fmt.Fprintf(&b, "<p><img src=\"%s\"></p>\n", html.EscapeString(src))
	}
	return b.String()
}

// extractContainer 从 HTML 中提取正文容器：依次尝试 entry-content div、
// article、main，按标签嵌套计数找匹配闭合标签；均未命中时回退全文。
func extractContainer(body string) string {
	candidates := []struct {
		open *regexp.Regexp
		tag  string
	}{
		{entryContentRe, "div"},
		{articleOpenRe, "article"},
		{mainOpenRe, "main"},
	}
	for _, c := range candidates {
		loc := c.open.FindStringIndex(body)
		if loc == nil {
			continue
		}
		tagEnd := strings.Index(body[loc[1]:], ">")
		if tagEnd < 0 {
			continue
		}
		inner := loc[1] + tagEnd + 1
		if end := findTagEnd(body, inner, c.tag); end > inner {
			return body[inner:end]
		}
	}
	return body
}

// findTagEnd 从 start 起按 <tag ...> / </tag> 嵌套计数，返回匹配的
// </tag> 结束后的下标；未找到返回 -1。
func findTagEnd(body string, start int, tag string) int {
	openRe := regexp.MustCompile(`(?i)<` + tag + `\b[^>]*>`)
	closeRe := regexp.MustCompile(`(?i)</` + tag + `\s*>`)
	depth, pos := 1, start
	for depth > 0 {
		nextOpen := openRe.FindStringIndex(body[pos:])
		nextClose := closeRe.FindStringIndex(body[pos:])
		if nextClose == nil {
			return -1
		}
		if nextOpen != nil && nextOpen[0] < nextClose[0] {
			depth++
			pos += nextOpen[1]
			continue
		}
		depth--
		pos += nextClose[1]
	}
	return pos
}

// attrValue 从标签串中提取属性值（仅支持双引号），未找到返回 ""。
func attrValue(tag, name string) string {
	re := regexp.MustCompile(`(?i)\b` + name + `\s*=\s*"([^"]*)"`)
	if m := re.FindStringSubmatch(tag); m != nil {
		return m[1]
	}
	return ""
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
