//go:build !(windows && amd64)

package gui

import "context"

// Launch 仅在 Windows x64 (amd64) 上支持 WebView2 GUI，
// 其它平台（含 Windows ARM / 32 位）由调用方降级到默认浏览器。
func Launch(_ context.Context, _ Options) error {
	return ErrUnsupported
}
