package platform

import (
	"bytes"
	"fmt"
	"os/exec"
	"runtime"
)

// WriteClipboard 将文本写入系统剪贴板。
func WriteClipboard(text string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("clip")
	case "linux":
		if _, err := exec.LookPath("xclip"); err == nil {
			cmd = exec.Command("xclip", "-selection", "clipboard")
		} else if _, err := exec.LookPath("wl-copy"); err == nil {
			cmd = exec.Command("wl-copy")
		} else {
			return fmt.Errorf("未找到 xclip 或 wl-copy，无法写入剪贴板")
		}
	default:
		return fmt.Errorf("不支持的系统: %s", runtime.GOOS)
	}
	cmd.Stdin = bytes.NewBufferString(text)
	return cmd.Run()
}
