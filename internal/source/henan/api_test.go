package henan

import (
	"testing"
	"time"
)

const fixtureHTML = `<!DOCTYPE html>
<html><body><div class="main">
<div class="mt15 list-box"><ul>
<li class="list-li"><span class="date">2026-11-14</span><a href="https://www.henan.gov.cn/2026/11-14/3447501.html" target="_blank">豫政问答丨孩子13岁，免费HPV疫苗到底打不打？解答来了</a></li>
<li class="list-li"><span class="date">2026-10-23</span><a href="https://www.henan.gov.cn/2026/10-23/3440097.html" target="_blank">豫政问答丨免费上门为失能老年人服务，如何申请？</a></li>
<li class="list-li"><span class="date">2025-12-02</span><a href="/2025/12-02/3269826.html" target="_blank">豫政问答丨你关心的育儿补贴发放问题，权威解答来了→</a></li>
</ul></div>
</div></body></html>`

func TestParseList(t *testing.T) {
	items := parseList(fixtureHTML)
	if len(items) != 3 {
		t.Fatalf("期望 3 条，实际 %d 条", len(items))
	}
	first := items[0]
	if first.Title != "豫政问答丨孩子13岁，免费HPV疫苗到底打不打？解答来了" {
		t.Errorf("标题不符: %q", first.Title)
	}
	if first.Link != "https://www.henan.gov.cn/2026/11-14/3447501.html" {
		t.Errorf("链接不符: %q", first.Link)
	}
	if want := time.Date(2026, 11, 14, 0, 0, 0, 0, time.UTC); !first.Date.Equal(want) {
		t.Errorf("日期不符: got %v want %v", first.Date, want)
	}
}
func TestParseListEmpty(t *testing.T) {
	if items := parseList("<html><body>转到第页</body></html>"); len(items) != 0 {
		t.Fatalf("空页应解析出 0 条，实际 %d 条", len(items))
	}
}
