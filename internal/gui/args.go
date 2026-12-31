package gui

import (
	"os"
	"strings"
)

// BrowserArgumentsEnv 是 WebView2 官方支持的浏览器进程附加参数环境变量。
// go-webview2 创建环境时传入的 environmentOptions 固定为 0，因此通过进程级环境变量
// 注入 Chromium 开关；浏览器进程在 CreateCoreWebView2EnvironmentWithOptions 时读取并继承。
const BrowserArgumentsEnv = "WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS"

// DefaultBrowserArguments 返回面向后台长连接与本地服务访问的默认 Chromium 参数：
//   - 后台持续运行：禁用定时器节流、密集唤醒节流、渲染进程后台化、遮挡窗口后台化与
//     原生窗口遮挡计算，避免最小化/失焦后 WebSocket 心跳与重连停滞；
//   - 本地地址访问：允许 HTTPS 页面访问 http://127.0.0.1 与 ws://127.0.0.1（混合内容与
//     私有网络访问），并放行 localhost 自签名 TLS；
//   - 长连接稳定：禁用 IPC 洪水保护，避免高频 WebSocket 消息被限流。
//
// 注意：以管理员权限运行的宿主进程会忽略通过环境变量设置的浏览器标志（微软安全限制），
// 因此本程序应避免以管理员身份运行，或在安装时配置系统级策略。
func DefaultBrowserArguments() string {
	return strings.Join([]string{
		"--disable-background-timer-throttling",
		"--disable-backgrounding-occluded-windows",
		"--disable-renderer-backgrounding",
		"--disable-ipc-flooding-protection",
		"--disable-features=CalculateNativeWinOcclusion,IntensiveWakeUpThrottling,BlockInsecurePrivateNetworkRequests,PrivateNetworkAccessSendPreflights,LocalNetworkAccessChecks",
		"--allow-running-insecure-content",
		"--allow-insecure-localhost",
	}, " ")
}

// applyBrowserArguments 将 Chromium 附加参数写入 WebView2 读取的环境变量，
// 并返回用于恢复原环境的函数。
func applyBrowserArguments(args string) (func(), error) {
	args = strings.TrimSpace(args)
	if args == "" {
		args = DefaultBrowserArguments()
	}
	prev, had := os.LookupEnv(BrowserArgumentsEnv)
	if err := os.Setenv(BrowserArgumentsEnv, args); err != nil {
		return nil, err
	}
	return func() {
		if had {
			_ = os.Setenv(BrowserArgumentsEnv, prev)
		} else {
			_ = os.Unsetenv(BrowserArgumentsEnv)
		}
	}, nil
}
