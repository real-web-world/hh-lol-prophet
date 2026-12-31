//go:build !windows

package platform

import (
	"errors"
	"os"
	"strconv"
)

// ErrLolProcessNotFound 未找到 LCU 服务。
var ErrLolProcessNotFound = errors.New("未找到lol进程")

// GetLolClientApiInfo 在非 Windows 平台通过环境变量获取 LCU 代理信息。
// 设置 LCU_PORT 与 LCU_TOKEN 可连接远程 lcu-agent / 反向代理，避免源码中硬编码凭证。
func GetLolClientApiInfo() (int, string, error) {
	portStr := os.Getenv("LCU_PORT")
	token := os.Getenv("LCU_TOKEN")
	if portStr == "" || token == "" {
		return 0, "", ErrLolProcessNotFound
	}
	port, err := strconv.Atoi(portStr)
	if err != nil || port <= 0 {
		return 0, "", ErrLolProcessNotFound
	}
	return port, token, nil
}
