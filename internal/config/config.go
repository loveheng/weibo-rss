// Package config 管理运行配置（环境变量）与各层缓存 TTL。
package config

import (
	"net/url"
	"os"
	"strconv"
	"time"
)

// 各层缓存 TTL，与 TS 版 config.ts 中的 cacheTTL 保持一致。
const (
	RSSXMLTTL     = 15 * time.Minute   // RSS XML 输出缓存
	StatusListTTL = 15 * time.Minute   // 微博内容列表
	IndexInfoTTL  = 24 * time.Hour     // 用户信息（昵称/容器 id）
	LongTextTTL   = 7 * 24 * time.Hour // 长文全文
	DetailTTL     = 7 * 24 * time.Hour // 详情兜底
	DomainTTL     = 7 * 24 * time.Hour // domain -> uid
	InstagramTTL  = 1 * time.Hour      // Instagram 数据（优先保护出口 IP）
	CookieTTL     = 30 * time.Minute   // 访客 Cookie 轮换周期
)

// RSSFeedTTL 为 RSS feed 的 <ttl> 字段值（分钟）。
const RSSFeedTTL = 15

// Config 为服务运行配置，全部支持环境变量覆盖。
type Config struct {
	Port            string        // PORT，默认 3000
	ImageCache      string        // 图片反代前缀
	WeiboCookie     string        // WEIBO_COOKIE，个人账号 Cookie 兜底
	WeiboProxy      string        // WEIBO_PROXY，上游代理 URL
	InstagramCookie string        // INSTAGRAM_COOKIE
	InstagramProxy  string        // INSTAGRAM_PROXY
	EastmoneyCookie string        // EASTMONEY_COOKIE，可选兜底
	EastmoneyProxy  string        // EASTMONEY_PROXY，上游代理 URL
	HenanProxy      string        // HENAN_PROXY，上游代理 URL
	ZhengzhouProxy  string        // ZHENGZHOU_PROXY，上游代理 URL
	ISWCookie       string        // ISW_COOKIE，可选兜底（Cloudflare 场景）
	ISWProxy        string        // ISW_PROXY，上游代理 URL
	ISWBaseURL      string        // ISW_BASE_URL，通用 Worker 中转源（upstream.ResolveRelay 路径约定，脚本 worker-relay.js）
	ISWTTL          time.Duration // ISW_TTL，ISW 源缓存分钟数（配 Browserless 时调大以控云端请求量）
	BLToken         string        // BROWSERLESS_TOKEN，Browserless 过盾 token（配置后对应源走云端无头浏览器过盾）
	BLURL           string        // BROWSERLESS_URL，Browserless unblock 端点，默认官方 SFO
}

// Load 从环境变量读取配置。
func Load() Config {
	cfg := Config{
		Port:       envOr("PORT", "3000"),
		ImageCache: envOr("IMAGE_CACHE", "https://image.baidu.com/search/down?url="),
	}
	if v := os.Getenv("WEIBO_COOKIE"); v != "" {
		cfg.WeiboCookie = v
	}
	if v := os.Getenv("WEIBO_PROXY"); v != "" {
		cfg.WeiboProxy = v
	}
	if v := os.Getenv("INSTAGRAM_COOKIE"); v != "" {
		cfg.InstagramCookie = v
	}
	if v := os.Getenv("INSTAGRAM_PROXY"); v != "" {
		cfg.InstagramProxy = v
	}
	if v := os.Getenv("EASTMONEY_COOKIE"); v != "" {
		cfg.EastmoneyCookie = v
	}
	if v := os.Getenv("EASTMONEY_PROXY"); v != "" {
		cfg.EastmoneyProxy = v
	}
	if v := os.Getenv("HENAN_PROXY"); v != "" {
		cfg.HenanProxy = v
	}
	if v := os.Getenv("ZHENGZHOU_PROXY"); v != "" {
		cfg.ZhengzhouProxy = v
	}
	if v := os.Getenv("ISW_COOKIE"); v != "" {
		cfg.ISWCookie = v
	}
	if v := os.Getenv("ISW_PROXY"); v != "" {
		cfg.ISWProxy = v
	}
	if v := os.Getenv("ISW_BASE_URL"); v != "" {
		cfg.ISWBaseURL = v
	}
	if v := os.Getenv("BROWSERLESS_TOKEN"); v != "" {
		cfg.BLToken = v
	}
	cfg.BLURL = envOr("BROWSERLESS_URL", "https://production-sfo.browserless.io/unblock")
	cfg.ISWTTL = RSSXMLTTL
	if m, err := strconv.Atoi(envOr("ISW_TTL", "1440")); err == nil && m > 0 {
		cfg.ISWTTL = time.Duration(m) * time.Minute
	}
	return cfg
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// WrapImageURL 包装图片反代前缀；未配置 ImageCache 时返回原始 URL。
func (c Config) WrapImageURL(rawURL string) string {
	if c.ImageCache == "" {
		return rawURL
	}
	return c.ImageCache + url.QueryEscape(rawURL)
}
