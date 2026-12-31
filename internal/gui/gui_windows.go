//go:build windows && amd64

package gui

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	webview2 "github.com/jchv/go-webview2"
	"github.com/jchv/go-webview2/webviewloader"
	"golang.org/x/sys/windows/registry"
)

// edgeUpdateClsID 是 WebView2 Evergreen Runtime 在 EdgeUpdate 下的产品 CLSID。
const edgeUpdateClsID = `{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}`

// registryKeys 覆盖 per-machine 与 per-user、32/64 位视图下的安装位置。
var registryKeys = []struct {
	root registry.Key
	path string
}{
	{registry.LOCAL_MACHINE, `SOFTWARE\WOW6432Node\Microsoft\EdgeUpdate\Clients\` + edgeUpdateClsID},
	{registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\EdgeUpdate\Clients\` + edgeUpdateClsID},
	{registry.CURRENT_USER, `Software\Microsoft\EdgeUpdate\Clients\` + edgeUpdateClsID},
}

// installedWebView2Version 返回已安装的 WebView2 运行时版本；未安装时返回空字符串。
func installedWebView2Version() string {
	for _, k := range registryKeys {
		key, err := registry.OpenKey(k.root, k.path, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		pv, _, err := key.GetStringValue("pv")
		_ = key.Close()
		if err == nil && IsVersionInstalled(pv) {
			return pv
		}
	}
	// 注册表未命中时，用官方 WebView2Loader API 兜底（可识别 Edge 预览频道）。
	if v, err := webviewloader.GetInstalledVersion(); err == nil && IsVersionInstalled(v) {
		return v
	}
	return ""
}

// ensureWebView2 确保系统已安装 WebView2 运行时，缺失时下载并静默安装。
func ensureWebView2(ctx context.Context, opts Options) error {
	if v := installedWebView2Version(); v != "" {
		slog.Debug("已检测到 WebView2 运行时", slog.String("version", v))
		return nil
	}

	slog.Info("未检测到 WebView2 运行时，开始下载官方引导程序", slog.String("url", opts.BootstrapperURL))
	tmpDir, err := os.MkdirTemp("", "hh-lol-prophet-webview2-*")
	if err != nil {
		return fmt.Errorf("创建临时目录失败: %w", err)
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	setup := filepath.Join(tmpDir, "MicrosoftEdgeWebview2Setup.exe")
	if err := DefaultDownloader().Download(ctx, opts.BootstrapperURL, setup); err != nil {
		return err
	}

	slog.Info("正在静默安装 WebView2 运行时，请稍候...")
	installCtx, cancel := context.WithTimeout(ctx, opts.InstallTimeout)
	defer cancel()
	cmd := exec.CommandContext(installCtx, setup, "/silent", "/install")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("静默安装 WebView2 运行时失败: %w: %s", err, strings.TrimSpace(string(out)))
	}
	if v := installedWebView2Version(); v != "" {
		slog.Info("WebView2 运行时安装完成", slog.String("version", v))
		return nil
	}
	return errors.New("WebView2 安装程序已退出，但未检测到运行时")
}

// Launch 在原生 WebView2 窗口中打开 opts.URL，阻塞直到窗口关闭或 ctx 取消。
func Launch(ctx context.Context, opts Options) error {
	opts = opts.withDefaults()
	if opts.URL == "" {
		return errors.New("GUI 初始化网址为空")
	}
	if err := ensureWebView2(ctx, opts); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	// 必须在创建 WebView2 环境前注入 Chromium 参数，浏览器进程启动时读取环境变量。
	restore, err := applyBrowserArguments(opts.BrowserArguments)
	if err != nil {
		return fmt.Errorf("设置 WebView2 浏览器参数失败: %w", err)
	}
	defer restore()

	w := webview2.NewWithOptions(webview2.WebViewOptions{
		Debug:    opts.Debug,
		DataPath: opts.DataPath,
		WindowOptions: webview2.WindowOptions{
			Title:  opts.Title,
			Width:  opts.Width,
			Height: opts.Height,
			Center: true,
		},
	})
	if w == nil {
		return errors.New("创建 WebView2 窗口失败")
	}
	defer w.Destroy()
	w.Navigate(opts.URL)

	stop := make(chan struct{})
	go func() {
		select {
		case <-ctx.Done():
			w.Terminate()
		case <-stop:
		}
	}()
	w.Run()
	close(stop)
	return nil
}
