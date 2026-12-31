package server

import (
	"crypto/rand"
	"encoding/hex"
	"os"
	"strings"

	"github.com/real-web-world/hh-lol-prophet/internal/config"
)

// generateAPIToken 生成 256 位随机访问令牌。
func generateAPIToken() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		// 随机源失败时返回空令牌，敏感接口将拒绝所有无白名单 Origin 的请求。
		return ""
	}
	return hex.EncodeToString(b)
}

// resolveAPIToken 优先使用环境变量指定的固定令牌，否则每次启动随机生成。
func resolveAPIToken() string {
	if t := strings.TrimSpace(os.Getenv(config.APITokenEnv)); t != "" {
		return t
	}
	return generateAPIToken()
}
