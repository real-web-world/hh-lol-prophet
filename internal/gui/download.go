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
// 采用流式写入临时文件 + 原子重命名，避免把整包读入内存或留下半截可执行文件。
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

	part := dst + ".part"
	f, err := os.OpenFile(part, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return fmt.Errorf("创建引导程序临时文件失败: %w", err)
	}
	cleanup := func() {
		_ = f.Close()
		_ = os.Remove(part)
	}

	// 先校验 PE 魔数，避免把非法内容落盘
	head := make([]byte, 2)
	if _, err := io.ReadFull(resp.Body, head); err != nil {
		cleanup()
		return fmt.Errorf("读取 WebView2 引导程序失败: %w", err)
	}
	if head[0] != 'M' || head[1] != 'Z' {
		cleanup()
		return errors.New("下载内容不是有效的 Windows 可执行文件")
	}
	if maxSize < int64(len(head)) {
		cleanup()
		return fmt.Errorf("WebView2 引导程序超过大小上限 %d 字节", maxSize)
	}
	if _, err := f.Write(head); err != nil {
		cleanup()
		return fmt.Errorf("写入引导程序失败: %w", err)
	}
	// 多留 1 字节余量，用于判断是否超过大小上限
	limit := maxSize - int64(len(head)) + 1
	n, err := io.Copy(f, io.LimitReader(resp.Body, limit))
	if err != nil {
		cleanup()
		return fmt.Errorf("下载 WebView2 引导程序失败: %w", err)
	}
	if int64(len(head))+n > maxSize {
		cleanup()
		return fmt.Errorf("WebView2 引导程序超过大小上限 %d 字节", maxSize)
	}
	if err := f.Sync(); err != nil {
		cleanup()
		return fmt.Errorf("写入引导程序失败: %w", err)
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(part)
		return fmt.Errorf("写入引导程序失败: %w", err)
	}
	if err := os.Rename(part, dst); err != nil {
		_ = os.Remove(part)
		return fmt.Errorf("保存引导程序失败: %w", err)
	}
	return nil
}
