//go:build !windows

package platform

// SetupConsole 仅 Windows GUI 子系统需要，其它平台始终拥有终端输出。
func SetupConsole() bool { return true }
