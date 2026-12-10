---
dev-loop: decisions
format: v1
epic: global
total-merged: 0
last-merge: none
---

# decisions

## misc

## [2026-12-10] 政府站点静态列表页源抽通用骨架（henan/zhengzhou 重构）

- **判定**：S2 结构性引入（solution-admission）。命中否决信号 #2——同一抓取/缓存/组装流程已在 henan、zhengzhou 两处重复，且用户确认后续还有同类政府网站源。
- **方案**：新建 `internal/source/htmllist` 通用骨架（Spec 配置 + 站点特有 Parse 函数），henan/zhengzhou 退化为「spec + 解析」，各自仅保留正则与测试。路由与缓存 key 不变，订阅方无感。
- **权衡**：暂不引入 HTML 解析库（golang.org/x/net），沿用正则——现有各源均为正则口径，保持一致；若未来出现复杂 DOM 结构源再引入。
- **收敛条件**：出现第 3 类异构源（如需分页、需 JSON 接口、需详情页全文）时，评估 htmllist 是否扩展 Spec 或另立骨架，禁止在 Spec 上堆 boolean 开关。
