//go:build !windows

package platform

import (
	"fmt"
	"os/exec"
	"runtime"
)

// OpenBrowser 在系统默认浏览器中打开 URL。
func OpenBrowser(url string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "linux":
		cmd = exec.Command("xdg-open", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		return fmt.Errorf("不支持的系统: %s", runtime.GOOS)
	}
	return cmd.Run()
}

// StartDetached 以独立进程启动可执行文件。
func StartDetached(binPath string, args ...string) error {
	cmd := exec.Command(binPath, args...)
	return cmd.Start()
}
