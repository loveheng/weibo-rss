package upstream

import (
	"net/url"
	"strings"
)

// ResolveRelay 将 rawURL 改写为经通用 Cloudflare Worker 中转的地址。
//
// 中转路径格式(Worker 侧脚本见 epic 目录 worker-relay.js):
//
//	<base>/<目标域名>/<路径>?<查询>
//
// 例:base=https://relay.xxx.workers.dev 时,
//
//	https://understandingwar.org/analysis/map-room/?_teams=x
//	→ https://relay.xxx.workers.dev/understandingwar.org/analysis/map-room/?_teams=x
//
// 中转 Worker 侧以 ALLOWED_HOSTS 白名单校验目标域名(防被滥用为开放代理),
// Go 侧约定:每个源需要中转时配置 <NAME>_BASE_URL 指向同一 Worker。
// base 为空(未配置中转)时原样返回 rawURL。
func ResolveRelay(base, rawURL string) string {
	b := strings.TrimRight(base, "/")
	if b == "" {
		return rawURL
	}
	u, err := url.Parse(rawURL)
	if err != nil || u.Host == "" {
		return rawURL
	}
	return b + "/" + u.Host + u.RequestURI()
}
