package isw

import (
	"testing"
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
