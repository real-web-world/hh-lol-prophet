//go:build windows

package platform

import (
	"os/exec"
	"syscall"

	"golang.org/x/sys/windows"
)

// OpenBrowser 通过 ShellExecute 交给系统默认浏览器打开 URL：
// 无需额外启动 cmd.exe，响应更快，也避免 URL 中的 & 等字符被命令行解释。
func OpenBrowser(url string) error {
	verb, err := windows.UTF16PtrFromString("open")
	if err != nil {
		return err
	}
	file, err := windows.UTF16PtrFromString(url)
	if err != nil {
		return err
	}
	return windows.ShellExecute(0, verb, file, nil, nil, windows.SW_SHOWNORMAL)
}

// StartDetached 以独立进程启动可执行文件（用于自更新后重启）。
func StartDetached(binPath string, args ...string) error {
	return runHiddenCmd(append([]string{"/C", "start", "", binPath}, args...)...)
}

// runHiddenCmd 在 GUI 子系统下执行 cmd 时禁止分配控制台，避免闪出黑色控制台窗口。
func runHiddenCmd(args ...string) error {
	cmd := exec.Command("cmd", args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NO_WINDOW}
	return cmd.Run()
}
