// Package henan 实现河南省人民政府门户网站「豫政问答」（互动交流）RSS 数据源。
//
// 订阅入口为列表页 https://www.henan.gov.cn/hdjl/hdjl/，站点为普通静态
// HTML（无 Cloudflare）。抓取/缓存/频道组装骨架复用 internal/source/htmllist，
// 本包只保留站点特有声明与解析。
//
// 本源为固定单页订阅，无路由参数；出站代理经 HENAN_PROXY 可选注入。
package henan

import (
	"log/slog"

	"github.com/loveheng/weibo-rss/internal/cache"
	"github.com/loveheng/weibo-rss/internal/config"
	"github.com/loveheng/weibo-rss/internal/source/htmllist"
)

// henanOrigin 为河南省政府门户站点源。
const henanOrigin = "https://www.henan.gov.cn"

// listPath 为豫政问答列表页路径。
const listPath = "/hdjl/hdjl/"

// NewService 创建数据源服务；配置了 HENAN_PROXY 时走出站代理。
func NewService(cfg config.Config, c *cache.Cache, log *slog.Logger) *htmllist.Service {
	return htmllist.NewService(htmllist.Spec{
		Name:               "henan-hdjl",
		Route:              "/rss/henan/hdjl",
		NotFoundMessage:    "找不到豫政问答条目，可能站点暂无内容。",
		Origin:             henanOrigin,
		ListPath:           listPath,
		XMLKeyPrefix:       "henan-hdjl-xml-",
		ListKeyPrefix:      "henan-hdjl-",
		ListKey:            "hdjl",
		ChannelTitle:       "豫政问答丨河南省人民政府",
		ChannelDescription: "河南省人民政府门户网站互动交流·豫政问答最新条目",
		ProxyURL:           cfg.HenanProxy,
		Parse:              parseList,
	}, c, log)
}
