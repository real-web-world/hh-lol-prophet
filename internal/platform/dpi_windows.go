//go:build windows

package platform

// dpiAwarenessContextPerMonitorAwareV2 是 DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 (-4)。
const dpiAwarenessContextPerMonitorAwareV2 = ^uintptr(3)

var (
	procSetProcessDpiAwarenessContext = user32.NewProc("SetProcessDpiAwarenessContext")
	procSetProcessDPIAware            = user32.NewProc("SetProcessDPIAware")
)

// InitDpiAwareness 在创建任何窗口前启用 Per-Monitor V2 DPI 感知，
// 避免高分屏下 WebView2 窗口与页面被系统按位图拉伸而发虚。
// 旧版 Windows（< 10 1703）自动回退到系统级 DPI 感知。
func InitDpiAwareness() {
	if r, _, _ := procSetProcessDpiAwarenessContext.Call(dpiAwarenessContextPerMonitorAwareV2); r != 0 {
		return
	}
	_, _, _ = procSetProcessDPIAware.Call()
}
