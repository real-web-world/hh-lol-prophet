package gui

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
)

// Downloader 负责下载 WebView2 引导程序。Client 与 MaxSize 可注入以方便测试。
type Downloader struct {
	Client  *http.Client
	MaxSize int64
}

// DefaultDownloader 返回带超时与大小限制的下载器。
func DefaultDownloader() Downloader {
	return Downloader{
		Client:  &http.Client{Timeout: DefaultDownloadTimeout},
		MaxSize: maxBootstrapperSize,
	}
}

// Download 下载引导程序到 dst，仅允许 HTTPS，并校验 PE 头与体积上限。
// 采用临时文件 + 原子重命名，避免留下半截可执行文件。
func (d Downloader) Download(ctx context.Context, rawURL, dst string) error {
	u, err := url.Parse(rawURL)
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return fmt.Errorf("非法的下载地址（仅允许 HTTPS）: %q", rawURL)
	}
	client := d.Client
	if client == nil {
		client = &http.Client{Timeout: DefaultDownloadTimeout}
	}
	maxSize := d.MaxSize
	if maxSize <= 0 {
		maxSize = maxBootstrapperSize
	}

	ctx, cancel := context.WithTimeout(ctx, DefaultDownloadTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("下载 WebView2 引导程序失败: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("下载 WebView2 引导程序失败: HTTP %d", resp.StatusCode)
	}

	data, err := io.ReadAll(io.LimitReader(resp.Body, maxSize+1))
	if err != nil {
		return fmt.Errorf("读取 WebView2 引导程序失败: %w", err)
	}
	if int64(len(data)) > maxSize {
		return fmt.Errorf("WebView2 引导程序超过大小上限 %d 字节", maxSize)
	}
	if len(data) < 2 || data[0] != 'M' || data[1] != 'Z' {
		return errors.New("下载内容不是有效的 Windows 可执行文件")
	}

	part := dst + ".part"
	if err := os.WriteFile(part, data, 0o755); err != nil {
		return fmt.Errorf("写入引导程序失败: %w", err)
	}
	if err := os.Rename(part, dst); err != nil {
		_ = os.Remove(part)
		return fmt.Errorf("保存引导程序失败: %w", err)
	}
	return nil
}
