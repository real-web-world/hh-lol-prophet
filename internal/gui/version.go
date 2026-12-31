package gui

import (
	"strconv"
	"strings"
)

// IsVersionInstalled 判断 WebView2 运行时版本号是否有效（> 0.0.0.0）。
// 微软文档要求注册表 pv 值存在且为大于 0.0.0.0 的版本号才算已安装。
func IsVersionInstalled(pv string) bool {
	parts := strings.Split(strings.TrimSpace(pv), ".")
	if len(parts) < 1 || len(parts) > 4 {
		return false
	}
	for _, part := range parts {
		n, err := strconv.Atoi(part)
		if err != nil || n < 0 {
			return false
		}
		if n > 0 {
			return true
		}
	}
	return false
}
