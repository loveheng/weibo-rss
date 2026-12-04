---
dev-loop: memory
format: v1
epic: misc
total-merged: 0
last-merge: none
---

# memory

## 断点

- [断点] 下一步：dev-init 存量重接入收尾，ctx-audit 复跑验收

## 项目概况
- 项目：weibo-rss
- 类型：Go 1.22 单二进制 HTTP 服务（标准库 net/http）
- 依赖：gorilla/feeds + golang-lru/v2 + golang.org/x/sync，纯内存缓存
- 构建：go build ./...；测试：go test ./...
- 订阅源：微博 / Instagram / 东方财富 / ISW（internal/source/*）
- 端口：3000
- 特性：RSS 生成、图片反代前缀、每源限流、缓存 TTL 分级

## 初始化记录
- 首次接入：2026-09-20
- 初始化执行人：zed agent
