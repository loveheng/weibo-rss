package upstream

import "testing"

func TestResolveRelay(t *testing.T) {
	raw := "https://understandingwar.org/analysis/map-room/?_teams=russia-ukraine"
	cases := []struct {
		name string
		base string
		want string
	}{
		{"未配置中转原样返回", "", raw},
		{"host 内嵌路径改写", "https://relay.example.workers.dev", "https://relay.example.workers.dev/understandingwar.org/analysis/map-room/?_teams=russia-ukraine"},
		{"base 带尾部斜杠", "https://relay.example.workers.dev/", "https://relay.example.workers.dev/understandingwar.org/analysis/map-room/?_teams=russia-ukraine"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := ResolveRelay(c.base, raw); got != c.want {
				t.Errorf("ResolveRelay = %q, want %q", got, c.want)
			}
		})
	}
}

func TestResolveRelayInvalidURL(t *testing.T) {
	// 无法解析的 URL 原样返回,不做改写
	raw := "not-a-url"
	if got := ResolveRelay("https://relay.example.workers.dev", raw); got != raw {
		t.Errorf("ResolveRelay(非法URL) = %q, want 原样 %q", got, raw)
	}
}
