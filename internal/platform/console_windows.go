//go:build windows

package platform

import (
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"
)

var (
	kernel32             = windows.NewLazySystemDLL("kernel32.dll")
	procAttachConsole    = kernel32.NewProc("AttachConsole")
	procGetConsoleWindow = kernel32.NewProc("GetConsoleWindow")
)

// attachParentProcess 是 AttachConsole 的 ATTACH_PARENT_PROCESS 常量。
const attachParentProcess = ^uint32(0)

// SetupConsole 在 Windows GUI 子系统下恢复输出通道，避免 -H=windowsgui 后
// 所有 fmt/slog 输出静默丢失：
//   - 从命令行启动时附加到父控制台，把 stdout/stderr 指向 CONOUT$，保证 -v、
//     更新失败等输出仍可见，并返回 true；
//   - 双击启动（无父控制台）时把 stdout/stderr 重定向到用户配置目录下的日志文件，
//     返回 false，调用方据此改用弹窗提示关键错误。
//
// 进程本来就拥有控制台（如 console 子系统的 go run 调试）时不做改动并返回 true。
func SetupConsole() (hasConsole bool) {
	if hwnd, _, _ := procGetConsoleWindow.Call(); hwnd != 0 {
		return true
	}
	if r, _, _ := procAttachConsole.Call(uintptr(attachParentProcess)); r != 0 {
		if f, err := os.OpenFile("CONOUT$", os.O_WRONLY, 0); err == nil {
			os.Stdout = f
			os.Stderr = f
			return true
		}
	}
	redirectConsoleToFile()
	return false
}

const (
	logFileName    = "app.log"
	logMaxFileSize = 4 << 20 // 单个日志文件上限 4MiB，超过后轮转，避免长期使用无限增长
)

func redirectConsoleToFile() {
	base, err := os.UserConfigDir()
	if err != nil {
		base = os.TempDir()
	}
	dir := filepath.Join(base, "hh-lol-prophet")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return
	}
	logPath := filepath.Join(dir, logFileName)
	rotateLogIfNeeded(logPath)
	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return
	}
	os.Stdout = f
	os.Stderr = f
}

// rotateLogIfNeeded 在日志超过上限时轮转为 app.log.1（仅保留一份旧日志）。
func rotateLogIfNeeded(path string) {
	info, err := os.Stat(path)
	if err != nil || info.Size() < logMaxFileSize {
		return
	}
	_ = os.Remove(path + ".1")
	_ = os.Rename(path, path+".1")
}
