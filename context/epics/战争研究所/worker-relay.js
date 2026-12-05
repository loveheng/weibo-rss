/**
 * Cloudflare Worker:通用站点中转反代(白名单制),供 weibo-rss 及后续项目复用。
 *
 * 路径格式:<Worker源>/<目标域名>/<路径>?<查询>
 *   例:https://relay.<子域>.workers.dev/understandingwar.org/analysis/map-room/?_teams=russia-ukraine
 *
 * Go 侧经 internal/upstream.ResolveRelay 按同一约定改写 URL,两侧契约:
 *   - Go:<NAME>_BASE_URL 配 Worker 源(不带尾斜杠);
 *   - Worker:目标站取自路径首段,必须命中 ALLOWED_HOSTS 白名单,否则 403
 *     (白名单防止 Worker 被第三方滥用为开放代理)。
 *
 * 部署:Workers & Pages → Create Worker → 粘贴本脚本 → Deploy;
 * 接入新站点:ALLOWED_HOSTS 加一行域名 + Go 侧配对应 <NAME>_BASE_URL。
 * Worker 出口在 Cloudflare 网络内,对同为 CF 后面的目标站通常不触发
 * IP 信誉质询;若目标站另有策略,该站点需回退 Browserless/代理方案。
 */

const ALLOWED_HOSTS = [
  "understandingwar.org",
  "www.understandingwar.org",
  // 接入新站点:在下面加一行域名
];

export default {
  async fetch(request) {
    const url = new URL(request.url);

    // 路径首段为目标域名,其余为转发路径
    const seg = url.pathname.slice(1); // 去掉开头 "/"
    const slash = seg.indexOf("/");
    const host = slash === -1 ? seg : seg.slice(0, slash);
    if (!ALLOWED_HOSTS.includes(host)) {
      return new Response("Host not allowed", { status: 403 });
    }
    const path = slash === -1 ? "/" : seg.slice(slash);
    const target = "https://" + host + path + url.search;

    const resp = await fetch(target, {
      headers: {
        "User-Agent":
          "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36",
        Accept: "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8",
        "Accept-Language": "en-US,en;q=0.9",
      },
    });

    // Worker 的 fetch 已自动解开 gzip/brotli,重建响应头避免
    // content-encoding / content-length 与实际内容不一致。
    const headers = new Headers();
    headers.set(
      "Content-Type",
      resp.headers.get("Content-Type") || "text/html; charset=UTF-8"
    );
    headers.set("Cache-Control", "public, max-age=300");
    return new Response(resp.body, { status: resp.status, headers });
  },
};
