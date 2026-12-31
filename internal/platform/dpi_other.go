//go:build !windows

package platform

// InitDpiAwareness 非 Windows 平台无需设置 DPI 感知。
func InitDpiAwareness() {}
