//go:build windows

package platform

import "os/exec"

// OpenBrowser 在系统默认浏览器中打开 URL。
func OpenBrowser(url string) error {
	return exec.Command("cmd", "/c", "start", "", url).Run()
}

// StartDetached 以独立进程启动可执行文件（用于自更新后重启）。
func StartDetached(binPath string, args ...string) error {
	cmd := append([]string{"/C", "start", "", binPath}, args...)
	return exec.Command("cmd", cmd...).Run()
}
