package cache

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"

	"golang.org/x/sync/singleflight"
)

// newTestFeedPolicy 构造一个开启请求合并的最小 FeedPolicy。
func newTestFeedPolicy() FeedPolicy {
	return FeedPolicy{XMLKeyPrefix: "test-xml-", XMLTTL: DefaultXMLTTL, Collapse: true}
}

func TestCachedFeedMemo(t *testing.T) {
	c := New(100, nil)
	p := newTestFeedPolicy()
	g := &singleflight.Group{}

	ctx := context.Background()
	var calls int32
	fetch := func(ctx context.Context) (string, error) {
		atomic.AddInt32(&calls, 1)
		return "<rss>全文</rss>", nil
	}

	// 第一次请求:未命中,真正执行 fetch
	xml, miss, err := CachedFeed(ctx, c, g, p, "team-a", fetch)
	if err != nil || xml != "<rss>全文</rss>" || !miss {
		t.Errorf("首次请求应 miss 且返回 fetch 结果, got xml=%q miss=%v err=%v", xml, miss, err)
	}
	if calls != 1 {
		t.Errorf("fetch 应执行 1 次, got %d", calls)
	}

	// 第二次请求:memo 命中,不再执行 fetch
	xml, miss, err = CachedFeed(ctx, c, g, p, "team-a", fetch)
	if err != nil || xml != "<rss>全文</rss>" || miss {
		t.Errorf("二次请求应命中缓存(miss=false), got xml=%q miss=%v err=%v", xml, miss, err)
	}
	if calls != 1 {
		t.Errorf("缓存命中不应再次 fetch, fetch 执行 %d 次", calls)
	}

	// 不同 ident 互相隔离:team-b 首次请求真正生产数据,miss=true
	if _, miss, _ = CachedFeed(ctx, c, g, p, "team-b", fetch); !miss {
		t.Errorf("team-b 首次请求应 miss=true")
	}
	if calls != 2 {
		t.Errorf("team-b 应触发 fetch, 总执行 %d 次", calls)
	}
}

func TestCachedFeedErrorNotCached(t *testing.T) {
	c := New(100, nil)
	p := newTestFeedPolicy()
	g := &singleflight.Group{}

	ctx := context.Background()
	shouldFail := true
	var calls int32
	fetch := func(ctx context.Context) (string, error) {
		atomic.AddInt32(&calls, 1)
		if shouldFail {
			return "", errors.New("upstream down")
		}
		return "<rss>恢复后的全文</rss>", nil
	}

	// 失败:错误透传且不缓存
	if _, _, err := CachedFeed(ctx, c, g, p, "team-a", fetch); err == nil {
		t.Fatalf("失败请求应返回错误")
	}

	// 恢复后同 key 重试:应重新执行 fetch(失败未缓存)并成功
	shouldFail = false
	xml, miss, err := CachedFeed(ctx, c, g, p, "team-a", fetch)
	if err != nil || xml != "<rss>恢复后的全文</rss>" || !miss {
		t.Errorf("失败不缓存,重试应成功, got xml=%q miss=%v err=%v", xml, miss, err)
	}
	if calls != 2 {
		t.Errorf("fetch 应共执行 2 次, got %d", calls)
	}
}

func TestCachedFeedEmptyResultStillCached(t *testing.T) {
	c := New(100, nil)
	p := newTestFeedPolicy()
	g := &singleflight.Group{}

	ctx := context.Background()
	var calls int32
	fetch := func(ctx context.Context) (string, error) {
		atomic.AddInt32(&calls, 1)
		return "", nil // 空结果也写缓存,避免空结果击穿上游
	}

	if _, miss, _ := CachedFeed(ctx, c, g, p, "team-a", fetch); miss {
		t.Errorf("空结果未生产数据,首次 miss 应为 false")
	}
	if _, miss, _ := CachedFeed(ctx, c, g, p, "team-a", fetch); miss {
		t.Errorf("空结果应已写缓存,二次请求应命中(miss=false)")
	}
	if calls != 1 {
		t.Errorf("空结果缓存命中不应再次 fetch, got %d", calls)
	}
}

func TestCachedFeedTTLFromPolicy(t *testing.T) {
	c := New(100, nil)
	// XMLTTL 未指定时使用 DefaultXMLTTL 兜底
	p := FeedPolicy{XMLKeyPrefix: "ttl-test-xml-", Collapse: true}
	g := &singleflight.Group{}

	ctx := context.Background()
	if _, _, err := CachedFeed(ctx, c, g, p, "x", func(context.Context) (string, error) {
		return "<rss/>", nil
	}); err != nil {
		t.Fatalf("CachedFeed err = %v", err)
	}
	if _, ok := c.Get("ttl-test-xml-x"); !ok {
		t.Errorf("XML 应已写入缓存(XMLTTL 兜底 DefaultXMLTTL)")
	}
}
