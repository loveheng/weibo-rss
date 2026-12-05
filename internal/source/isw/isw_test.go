package isw

import (
	"strings"
	"testing"

	"github.com/loveheng/weibo-rss/internal/cache"
	"github.com/loveheng/weibo-rss/internal/config"
)

// sampleHTML 依据 ISW Map Room 列表页真实条目结构合成（WordPress 列表项：
// /map/<slug>/ 链接 + 标题 + 日期），覆盖：标题含实体、日期在链接后、
// 重复链接去重、非列表链接（rss.xml 等）忽略。
const sampleHTML = `<!DOCTYPE html><html><body>
<div class="view-map-room">
  <div class="views-row">
    <h3><a href="https://understandingwar.org/map/assessed-control-of-terrain-in-the-russo-ukrainian-war-december-3-2026-at-130-pm-et/">Assessed Control of Terrain in the Russo-Ukrainian War, December 3, 2026 at 1:30 PM ET</a></h3>
    <span>Dec 3, 2026</span>
  </div>
  <div class="views-row">
    <h3><a href="/map/assessed-control-of-terrain-in-eastern-dnipropetrovsk-oblast-november-29-2026/">Assessed Control of Terrain in Eastern Dnipropetrovsk Oblast, November 29, 2026</a></h3>
    <span>Nov 29, 2026</span>
  </div>
  <div class="views-row">
    <h3><a href="https://understandingwar.org/research/russia-ukraine/russian-offensive-campaign-assessment-december-2-2026/">Russian Offensive Campaign Assessment, December 2, 2026</a></h3>
    <span>Dec 2, 2026</span>
  </div>
  <div class="views-row">
    <h3><a href="/map/houthi-strikes-on-saudi-arabia-between-august-4-2026-and-november-29/">Houthi &amp; Saudi Arabia Strikes, Between August 4, 2026</a></h3>
    <span>Nov 28, 2026</span>
  </div>
  <a href="/rss.xml">RSS</a>
  <a href="/analysis/map-room/">Map Room</a>
  <div class="views-row"><h3><a href="/map/assessed-control-of-terrain-in-the-russo-ukrainian-war-december-3-2026-at-130-pm-et/">重复条目应被去重</a></h3></div>
</div>
</body></html>`

func TestParseMapItems(t *testing.T) {
	items := parseMapItems(sampleHTML)
	if len(items) != 4 {
		t.Fatalf("条目数 = %d, 期望 4；items = %+v", len(items), items)
	}

	want := map[string]string{
		"/map/assessed-control-of-terrain-in-the-russo-ukrainian-war-december-3-2026-at-130-pm-et/": "Assessed Control of Terrain in the Russo-Ukrainian War, December 3, 2026 at 1:30 PM ET",
		"/map/assessed-control-of-terrain-in-eastern-dnipropetrovsk-oblast-november-29-2026/":       "Assessed Control of Terrain in Eastern Dnipropetrovsk Oblast, November 29, 2026",
		"/research/russia-ukraine/russian-offensive-campaign-assessment-december-2-2026/":           "Russian Offensive Campaign Assessment, December 2, 2026",
		"/map/houthi-strikes-on-saudi-arabia-between-august-4-2026-and-november-29/":                "Houthi & Saudi Arabia Strikes, Between August 4, 2026",
	}
	for _, it := range items {
		w, ok := want[it.Slug]
		if !ok {
			t.Errorf("意外的条目 slug: %s", it.Slug)
			continue
		}
		if it.Title != w {
			t.Errorf("标题不匹配: got %q, want %q", it.Title, w)
		}
	}

	if items[0].Date.IsZero() {
		t.Errorf("首条日期应解析成功，got 零值")
	}
	// 相对路径链接（无日期前缀差异）也应解析出日期
	if items[1].Date.IsZero() {
		t.Errorf("第二条日期不应为零值: %v", items[1].Date)
	}
	if got, want := items[1].Date.Format("2006-01-02"), "2026-11-29"; got != want {
		t.Errorf("第二条日期 = %s, 期望 %s", got, want)
	}
}

func TestParseISWDate(t *testing.T) {
	cases := map[string]string{
		"Dec 3, 2026":  "2026-12-03",
		"Jan 1, 2025":  "2025-01-01",
		"Sep 30, 2024": "2024-09-30",
	}
	for in, want := range cases {
		got := parseISWDate(in)
		if got.Format("2006-01-02") != want {
			t.Errorf("parseISWDate(%q) = %s, 期望 %s", in, got.Format("2006-01-02"), want)
		}
	}
	if got := parseISWDate("nonsense"); !got.IsZero() {
		t.Errorf("parseISWDate(nonsense) 应为零值，got %v", got)
	}
}

func TestValidate(t *testing.T) {
	s := &Service{}
	valid := []string{"russia-ukraine", "middle-east", "china-taiwan", "ab"}
	for _, v := range valid {
		if err := s.Validate(v); err != nil {
			t.Errorf("Validate(%q) 应通过，got %v", v, err)
		}
	}
	invalid := []string{"", "-x", "Russia", "a b", "ru_foo"}
	for _, v := range invalid {
		if err := s.Validate(v); err == nil {
			t.Errorf("Validate(%q) 应拒绝", v)
		}
	}
}

func TestHTMLUnescape(t *testing.T) {
	got := htmlUnescape("Houthi &amp; Saudi &nbsp;Arabia &#39;x&#39;")
	if want := "Houthi & Saudi Arabia 'x'"; got != want {
		t.Errorf("htmlUnescape = %q, want %q", got, want)
	}
}

func TestResolveURL(t *testing.T) {
	raw := iswOrigin + "/map/some-article/"
	cases := []struct {
		name string
		base string
		want string
	}{
		{"未配置中转原样返回", "", raw},
		{"Worker 中转 host 内嵌改写", "https://isw-proxy.example.workers.dev", "https://isw-proxy.example.workers.dev/understandingwar.org/map/some-article/"},
		{"base 带尾部斜杠", "https://isw-proxy.example.workers.dev/", "https://isw-proxy.example.workers.dev/understandingwar.org/map/some-article/"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := &Service{cfg: config.Config{ISWBaseURL: c.base}}
			if got := s.resolveURL(raw); got != c.want {
				t.Errorf("resolveURL = %q, want %q", got, c.want)
			}
		})
	}
}

// articleHTML 依据 WordPress 详情页结构合成：非正文块（script/nav/footer）+
// entry-content 容器（含嵌套 div、段落、绝对/相对/懒加载图片、HTML 实体）。
const articleHTML = `<!DOCTYPE html><html><body>
<header><nav>导航噪声文字</nav></header>
<script>var noise = "脚本噪声文字";</script>
<style>.x{color:red}</style>
<main>
  <h1>文章标题</h1>
  <div class="entry-content">
    <p>第一段文字 &amp; 实体归一。</p>
    <div class="wp-block-image"><img src="https://understandingwar.org/wp-content/uploads/map.webp" alt="map"></div>
    <div class="nested"><p>嵌套容器内的第二段。</p></div>
    <p><img data-src="/wp-content/uploads/lazy.webp" alt="lazy">懒加载图段</p>
  </div>
  <footer>页脚噪声文字</footer>
</main>
</body></html>`

func TestParseArticleHTML(t *testing.T) {
	s := &Service{cfg: config.Config{ImageCache: "https://img.example/?u="}}
	got := s.parseArticleHTML(articleHTML)

	// 噪声必须被剔除
	for _, noise := range []string{"导航噪声文字", "脚本噪声文字", "页脚噪声文字", "color:red"} {
		if strings.Contains(got, noise) {
			t.Errorf("正文应剔除 %q，got:\n%s", noise, got)
		}
	}
	// 正文段落保留（含嵌套容器内），实体归一后转义输出
	for _, want := range []string{"第一段文字 &amp; 实体归一。", "嵌套容器内的第二段。", "懒加载图段"} {
		if !strings.Contains(got, want) {
			t.Errorf("正文应包含 %q，got:\n%s", want, got)
		}
	}
	// 图片走反代且补全相对地址，置于正文末尾
	if !strings.Contains(got, `https://img.example/?u=`) {
		t.Errorf("图片应走反代前缀，got:\n%s", got)
	}
	if !strings.Contains(got, "lazy.webp") || !strings.Contains(got, "map.webp") {
		t.Errorf("绝对/懒加载图片都应保留，got:\n%s", got)
	}
	if strings.Index(got, "<p>第一段") > strings.Index(got, "<img") {
		t.Errorf("图片应排在正文段落之后，got:\n%s", got)
	}
	// 输出必须是合法 HTML 片段：不含未剥除的标签
	if strings.Contains(got, "<div") || strings.Contains(got, "<script") || strings.Contains(got, "<nav") {
		t.Errorf("输出不应含结构标签，got:\n%s", got)
	}
}

func TestParseArticleHTMLNoContainer(t *testing.T) {
	// 无 entry-content/article/main 时回退整页提取
	s := &Service{cfg: config.Config{}}
	body := `<html><body><p>裸正文段落。</p></body></html>`
	got := s.parseArticleHTML(body)
	if !strings.Contains(got, "裸正文段落。") {
		t.Errorf("回退整页应保留正文，got:\n%s", got)
	}
}

func TestSeenSetIncremental(t *testing.T) {
	s := &Service{cache: cache.New(100, nil)}

	// 初始为空集合
	if m := s.loadSeen("russia-ukraine"); len(m) != 0 {
		t.Errorf("初始 seen 集合应为空，got %v", m)
	}
	// 标记两个 slug 后可读回
	s.saveSeen("russia-ukraine", []string{"/map/a/", "/map/b/"})
	if m := s.loadSeen("russia-ukraine"); !m["/map/a/"] || !m["/map/b/"] {
		t.Errorf("seen 集合应包含已标记 slug，got %v", m)
	}
	// 追加不覆盖旧标记；不同 team 互相隔离
	s.saveSeen("russia-ukraine", []string{"/map/c/"})
	if m := s.loadSeen("russia-ukraine"); len(m) != 3 {
		t.Errorf("追加后 seen 集合应有 3 个 slug，got %v", m)
	}
	if m := s.loadSeen("middle-east"); len(m) != 0 {
		t.Errorf("不同 team 的 seen 集合应隔离，got %v", m)
	}
}
