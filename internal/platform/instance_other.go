//go:build !windows

package platform

// AcquireSingleInstance 非 Windows 平台不做单实例限制。
func AcquireSingleInstance() (release func(), alreadyRunning bool) {
	return func() {}, false
}

// FocusExistingWindow 非 Windows 平台没有可聚焦的原生窗口。
func FocusExistingWindow(string) bool { return false }
