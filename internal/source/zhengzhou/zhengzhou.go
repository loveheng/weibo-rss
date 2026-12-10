// Package zhengzhou 实现郑州市住房保障和房地产管理局「通知公告」RSS 数据源。
//
// 订阅入口为列表页 https://zfbzj.zhengzhou.gov.cn/notice/index.jhtml，
// 站点为普通静态 HTML（无 Cloudflare）。抓取/缓存/频道组装骨架复用
// internal/source/htmllist，本包只保留站点特有声明与解析。
//
// 本源为固定单页订阅，无路由参数；出站代理经 ZHENGZHOU_PROXY 可选注入。
package zhengzhou

import (
	"log/slog"

	"github.com/loveheng/weibo-rss/internal/cache"
	"github.com/loveheng/weibo-rss/internal/config"
	"github.com/loveheng/weibo-rss/internal/source/htmllist"
)

// zzOrigin 为郑州市住房保障局站点源。
const zzOrigin = "https://zfbzj.zhengzhou.gov.cn"

// listPath 为通知公告列表页路径。
const listPath = "/notice/index.jhtml"

// NewService 创建数据源服务；配置了 ZHENGZHOU_PROXY 时走出站代理。
func NewService(cfg config.Config, c *cache.Cache, log *slog.Logger) *htmllist.Service {
	return htmllist.NewService(htmllist.Spec{
		Name:               "zhengzhou-notice",
		Route:              "/rss/zhengzhou/notice",
		NotFoundMessage:    "找不到郑州市住房保障局通知公告条目，可能站点暂无内容。",
		Origin:             zzOrigin,
		ListPath:           listPath,
		XMLKeyPrefix:       "zz-notice-xml-",
		ListKeyPrefix:      "zz-notice-",
		ListKey:            "notice",
		ChannelTitle:       "通知公告丨郑州市住房保障和房地产管理局",
		ChannelDescription: "郑州市住房保障和房地产管理局通知公告最新条目",
		ProxyURL:           cfg.ZhengzhouProxy,
		Parse:              parseList,
	}, c, log)
}
