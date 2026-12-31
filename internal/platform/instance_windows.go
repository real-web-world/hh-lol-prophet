//go:build windows

package platform

import (
	"errors"
	"unsafe"

	"golang.org/x/sys/windows"
)

// singleInstanceMutexName 是单实例互斥量名称，Local\ 命名空间保证每个登录会话独立。
const singleInstanceMutexName = `Local\hh-lol-prophet-single-instance`

const swRestore = 9

var (
	procFindWindowW         = user32.NewProc("FindWindowW")
	procShowWindow          = user32.NewProc("ShowWindow")
	procSetForegroundWindow = user32.NewProc("SetForegroundWindow")
)

// AcquireSingleInstance 尝试获取单实例锁（命名互斥量）。
// 已有实例运行时返回 alreadyRunning=true 与空释放函数；否则返回的 release
// 用于主动释放（进程退出时系统也会自动释放）。
func AcquireSingleInstance() (release func(), alreadyRunning bool) {
	name, err := windows.UTF16PtrFromString(singleInstanceMutexName)
	if err != nil {
		return func() {}, false
	}
	h, err := windows.CreateMutex(nil, false, name)
	if err != nil {
		if h != 0 {
			_ = windows.CloseHandle(h)
		}
		return func() {}, errors.Is(err, windows.ERROR_ALREADY_EXISTS)
	}
	return func() { _ = windows.CloseHandle(h) }, false
}

// FocusExistingWindow 按窗口标题查找已存在的应用窗口，恢复最小化并置前，
// 用于二次启动时直接切回已有窗口而不是报错或再开一个。
func FocusExistingWindow(title string) bool {
	if title == "" {
		return false
	}
	t, err := windows.UTF16PtrFromString(title)
	if err != nil {
		return false
	}
	hwnd, _, _ := procFindWindowW.Call(0, uintptr(unsafe.Pointer(t)))
	if hwnd == 0 {
		return false
	}
	_, _, _ = procShowWindow.Call(hwnd, swRestore)
	_, _, _ = procSetForegroundWindow.Call(hwnd)
	return true
}
