//go:build !windows

package platform

import (
	"fmt"
	"os"
)

// NotifyError 非 Windows 平台没有 GUI 子系统弹窗，回退到 stderr 输出。
func NotifyError(title, msg string) {
	_, _ = fmt.Fprintf(os.Stderr, "%s: %s\n", title, msg)
}

// NotifyInfo 非 Windows 平台没有 GUI 子系统弹窗，回退到 stderr 输出。
func NotifyInfo(title, msg string) {
	_, _ = fmt.Fprintf(os.Stderr, "%s: %s\n", title, msg)
}
