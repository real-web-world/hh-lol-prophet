//go:build windows

package platform

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32          = windows.NewLazySystemDLL("user32.dll")
	procMessageBoxW = user32.NewProc("MessageBoxW")
)

const (
	mbOK              = 0x00000000
	mbIconError       = 0x00000010
	mbIconInformation = 0x00000040
)

// NotifyError 弹出 Windows 错误对话框。仅在无控制台的 GUI 模式下调用，
// 避免双击启动时致命错误只写进日志而用户无感知。
func NotifyError(title, msg string) {
	messageBox(title, msg, mbOK|mbIconError)
}

// NotifyInfo 弹出 Windows 信息对话框。
func NotifyInfo(title, msg string) {
	messageBox(title, msg, mbOK|mbIconInformation)
}

func messageBox(title, msg string, flags uintptr) {
	t, err := windows.UTF16PtrFromString(title)
	if err != nil {
		return
	}
	m, err := windows.UTF16PtrFromString(msg)
	if err != nil {
		return
	}
	_, _, _ = procMessageBoxW.Call(
		0,
		uintptr(unsafe.Pointer(m)),
		uintptr(unsafe.Pointer(t)),
		flags,
	)
}
