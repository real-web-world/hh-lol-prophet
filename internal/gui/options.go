// Package gui 提供 Windows 桌面 GUI 能力：自动检测 WebView2 运行时，
// 缺失时下载并安装官方 Evergreen Bootstrapper，随后在原生窗口中打开初始化网址。
//
// 依赖方向：config / bdk → gui → platform；GUI 后端通过构建标签隔离平台差异。
package gui

import (
	"errors"
	"strings"
	"time"
)

const (
	// DefaultBootstrapperURL 是 Microsoft 官方 WebView2 Evergreen Bootstrapper 直链，
	// 会自动匹配设备架构并在线安装最新常青运行时。
	DefaultBootstrapperURL = "https://go.microsoft.com/fwlink/p/?LinkId=2124703"

	// DefaultInstallTimeout 静默安装的最大等待时间。
	DefaultInstallTimeout = 5 * time.Minute
	// DefaultDownloadTimeout 下载引导程序的最大等待时间。
	DefaultDownloadTimeout = 2 * time.Minute

	// maxBootstrapperSize 引导程序大小上限（官方约 2MB），防止异常响应写满磁盘。
	maxBootstrapperSize = 32 << 20
)

// ErrUnsupported 表示当前平台不支持 WebView2 GUI。
var ErrUnsupported = errors.New("当前平台不支持 WebView2 GUI")

// Options GUI 启动参数。
type Options struct {
	URL              string
	Title            string
	Width            uint
	Height           uint
	Debug            bool
	DataPath         string
	BootstrapperURL  string
	InstallTimeout   time.Duration
	BrowserArguments string // 自定义 Chromium 附加参数，留空使用 DefaultBrowserArguments
}

// withDefaults 为缺省字段填充默认值。
func (o Options) withDefaults() Options {
	if o.Title == "" {
		o.Title = "lol对局先知"
	}
	if o.Width == 0 {
		o.Width = 1100
	}
	if o.Height == 0 {
		o.Height = 760
	}
	if o.BootstrapperURL == "" {
		o.BootstrapperURL = DefaultBootstrapperURL
	}
	if o.InstallTimeout <= 0 {
		o.InstallTimeout = DefaultInstallTimeout
	}
	if strings.TrimSpace(o.BrowserArguments) == "" {
		o.BrowserArguments = DefaultBrowserArguments()
	}
	return o
}
