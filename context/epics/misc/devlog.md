---
dev-loop: devlog
format: v1
epic: misc
total-merged: 0
last-merge: none
---

# devlog

## 2026-12-04 dev-init 存量重接入（Go 重写后）
- [变更] 项目概况 Node.js/TS → Go 1.22（重写完成，内存事实过期即修）
- 三个 project-local skill（workflow/index/docs）与 docs/ 全量重建，命令实测（build/vet/test 全过）
- context/ 存量文件迁移至当前契约（YAML 头 / 断点节 / todos v3 / done v2）；战争研究所 epic 已完成待办回收 done.md

## 2026-09-20 初始化接入
- 读取 README/package.json/pnpm-workspace/jest.config/.github/workflows
- 读取 src/app.ts、src/config.ts、src/types.ts、src/utils.ts
- 读取 modules/cache.ts、modules/logger.ts、modules/routes.ts、modules/throttler.ts
- 读取 modules/weibo/weibo.ts 及 api/common.ts、indexAPI.ts、domainAPI.ts、detailAPI.ts、longTextAPI.ts
- 创建 context/ 骨架
- 创建 workflow skill
- 创建 project-local 索引
- 创建项目开发规范 skill
- 创建 toolbox 项目池
- [2026-12-10] [变更]: 新增河南省政府门户豫政问答 RSS 源（internal/source/henan，路由 /rss/henan/hdjl，解析列表页静态 HTML，可选 HENAN_PROXY）
- [2026-12-10] [验证]: go vet ./... 0 issue；go test ./... 全绿（含新增 henan 解析单测）；gofmt 触碰文件已格式化；本地起服务 curl /rss/henan/hdjl 实测输出正常
- [2026-12-10] [变更]: 新增郑州市住房保障局通知公告 RSS 源（internal/source/zhengzhou，路由 /rss/zhengzhou/notice，解析列表页静态 HTML，可选 ZHENGZHOU_PROXY）；修复绝对链接被重复补前缀的解析 bug
- [2026-12-10] [验证]: go vet ./... 0 issue；go test ./... 全绿（含新增 zhengzhou 解析单测）；gofmt 触碰文件已格式化；重启服务 curl /rss/zhengzhou/notice 实测输出正常
- [2026-12-10] [变更]: S2 结构性抽取：新增 internal/source/htmllist 通用静态列表页骨架（Spec+Parse），henan/zhengzhou 退化为 spec+解析（删各自 feed.go），路由与缓存 key 不变；判定落 decisions.md ADR
- [2026-12-10] [验证]: go vet ./... 0 issue；go test ./... 全绿（henan/zhengzhou 单测保留）；gofmt 触碰文件通过；重启服务实测 /rss/henan/hdjl 24 条、/rss/zhengzhou/notice 7 条，均 200
