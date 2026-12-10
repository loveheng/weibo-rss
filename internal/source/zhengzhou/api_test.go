package zhengzhou

import (
	"testing"
	"time"
)

const fixtureHTML = `<!DOCTYPE html>
<html><body>
<a href="https://zfbzj.zhengzhou.gov.cn/notice/10292037.jhtml" target="_blank">
  <span>郑州市物业管理事务中心关于选聘律师事务所的公告</span>
  <em>2026-10-12</em>
</a>
<a href="/notice/10254863.jhtml" target="_blank">
  <span>郑州市住房保障和房地产管理局关于固定资产报废处置项目废标（终止）公告</span>
  <em>2026-09-16</em>
</a>
</body></html>`

func TestParseList(t *testing.T) {
	items := parseList(fixtureHTML)
	if len(items) != 2 {
		t.Fatalf("期望 2 条，实际 %d 条", len(items))
	}
	first := items[0]
	if first.Title != "郑州市物业管理事务中心关于选聘律师事务所的公告" {
		t.Errorf("标题不符: %q", first.Title)
	}
	if first.Link != "https://zfbzj.zhengzhou.gov.cn/notice/10292037.jhtml" {
		t.Errorf("链接不符: %q", first.Link)
	}
	if want := time.Date(2026, 10, 12, 0, 0, 0, 0, time.UTC); !first.Date.Equal(want) {
		t.Errorf("日期不符: got %v want %v", first.Date, want)
	}
	// 相对链接应补全为绝对地址
	if items[1].Link != "https://zfbzj.zhengzhou.gov.cn/notice/10254863.jhtml" {
		t.Errorf("相对链接补全不符: %q", items[1].Link)
	}
}

func TestParseListEmpty(t *testing.T) {
	if items := parseList("<html><body></body></html>"); len(items) != 0 {
		t.Fatalf("空页应解析出 0 条，实际 %d 条", len(items))
	}
}
