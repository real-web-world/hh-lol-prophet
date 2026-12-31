// Package lcu 封装与英雄联盟客户端（LCU）的交互。
package lcu

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/real-web-world/hh-lol-prophet/internal/jsonx"
	"github.com/real-web-world/hh-lol-prophet/internal/lcu/model"
)

const (
	AuthUserName = "riot"
	Host         = "127.0.0.1"
)

// ErrLolProcessNotFound 未找到 LOL 客户端进程。
var ErrLolProcessNotFound = fmt.Errorf("未找到lol进程")

// Client LCU HTTP 客户端；持有端口与 token，不持有可变全局状态。
type Client struct {
	port       int
	token      string
	baseUrl    string
	authHeader string
	httpCli    *http.Client
}

// NewClient 创建 LCU 客户端。
func NewClient(port int, token string) *Client {
	auth := base64.StdEncoding.EncodeToString([]byte(AuthUserName + ":" + token))
	return &Client{
		port:       port,
		token:      token,
		baseUrl:    fmt.Sprintf("https://%s:%d", Host, port),
		authHeader: "Basic " + auth,
		httpCli: &http.Client{
			Timeout: 30 * time.Second,
			Transport: &http.Transport{
				ForceAttemptHTTP2:   true,
				MaxIdleConnsPerHost: 4,
				IdleConnTimeout:     90 * time.Second,
				// LCU 使用自签名证书
				TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
			},
		},
	}
}

// Port 返回 LCU 端口。
func (c *Client) Port() int { return c.port }

// Token 返回 LCU token。
func (c *Client) Token() string { return c.token }

// BaseURL 返回 LCU API 基础地址。
func (c *Client) BaseURL() string { return c.baseUrl }

// HTTPClient 返回底层 HTTP 客户端（供反向代理复用）。
func (c *Client) HTTPClient() *http.Client { return c.httpCli }

func (c *Client) req(ctx context.Context, method, path string, data any) ([]byte, error) {
	var body io.Reader
	if data != nil {
		bts, err := jsonx.Marshal(data)
		if err != nil {
			return nil, err
		}
		body = bytes.NewReader(bts)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseUrl+path, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", c.authHeader)
	if data != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.httpCli.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	bts, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("LCU %s %s 失败: HTTP %d: %s", method, path, resp.StatusCode, string(bts))
	}
	return bts, nil
}

func checkCommonResp(bts []byte) error {
	resp := &model.CommonResp{}
	if err := jsonx.Unmarshal(bts, resp); err != nil {
		return err
	}
	if resp.ErrorCode != "" {
		return fmt.Errorf("LCU 错误(%s): %s", resp.ErrorCode, resp.Message)
	}
	return nil
}
