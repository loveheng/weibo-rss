// 本文件提供经 Browserless 云端无头浏览器过 Cloudflare 的通用取数客户端。
//
// 适用场景：上游站点启用 Cloudflare JS 质询（纯代理/指纹伪装过不了盾），
// 且服务自身不便跑浏览器内核（内存受限）时，把过盾环节外包给云端：
//   - 本服务只发一个 HTTPS 请求并解析 JSON，内存开销可忽略；
//   - 云端浏览器执行质询后返回渲染完成的原始 HTML（保留链接，可直接解析）。
//
// 任一订阅源均可复用：构造一次 Client，按需在取数路径分流调用 Fetch。
package upstream

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// UnblockTimeout 为单次 unblock 请求的客户端超时（云端浏览器冷启动可能较慢）。
const UnblockTimeout = 60 * time.Second

// DefaultUnblockURL 为 Browserless 官方 unblock 端点。
const DefaultUnblockURL = "https://production-sfo.browserless.io/unblock"

// unblockReq 为 Browserless /unblock 请求体。
type unblockReq struct {
	URL     string `json:"url"`
	Content bool   `json:"content"`
}

// unblockResp 为 Browserless /unblock 响应体（只取渲染后的 HTML）。
type unblockResp struct {
	Content string `json:"content"`
}

// UnblockClient 为 Browserless 过盾客户端；零值不可用，经 NewUnblockClient 构造。
type UnblockClient struct {
	baseURL string // unblock 端点，如 https://production-sfo.browserless.io/unblock
	token   string // Browserless API token
	http    *http.Client
}

// NewUnblockClient 构造过盾客户端；baseURL 为空时用官方端点。
func NewUnblockClient(baseURL, token string) *UnblockClient {
	if baseURL == "" {
		baseURL = DefaultUnblockURL
	}
	return &UnblockClient{
		baseURL: baseURL,
		token:   token,
		http:    &http.Client{Timeout: UnblockTimeout},
	}
}

// Fetch 经 Browserless /unblock 拉取 pageURL 的渲染后完整 HTML。
// 注意：目标域是 browserless.io 而非上游站点，请求不应经上游代理/风控骨架。
func (c *UnblockClient) Fetch(ctx context.Context, pageURL string) (string, error) {
	body, err := json.Marshal(unblockReq{URL: pageURL, Content: true})
	if err != nil {
		return "", fmt.Errorf("unblock: 构造请求失败: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"?token="+c.token, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("unblock: 构造请求失败: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("unblock: 请求失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unblock: 返回 %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("unblock: 读取响应失败: %w", err)
	}
	var ur unblockResp
	if err := json.Unmarshal(raw, &ur); err != nil {
		return "", fmt.Errorf("unblock: 解析响应失败: %w", err)
	}
	if ur.Content == "" {
		return "", fmt.Errorf("unblock: 返回内容为空")
	}
	return ur.Content, nil
}
