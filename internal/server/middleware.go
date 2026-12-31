package server

import (
	"crypto/subtle"
	"log/slog"
	"net/http"
	"regexp"

	"uuid"
)

var (
	allowedOriginRegex   = regexp.MustCompile(`^https?://([a-z0-9-]+\.)*buffge\.com(:\d+)?$`)
	localhostOriginRegex = regexp.MustCompile(`^https?://(localhost|127\.0\.0\.1)(:\d+)?$`)
)

func isAllowedOrigin(origin string) bool {
	return allowedOriginRegex.MatchString(origin) || localhostOriginRegex.MatchString(origin)
}

// globalMiddleware 处理 panic 恢复与 CORS 白名单。
func globalMiddleware(l *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reqID := uuid.NewV7().String()
		w.Header().Set("X-Request-ID", reqID)
		defer func() {
			if err := recover(); err != nil {
				l.Error("HTTP panic", slog.String("requestID", reqID), slog.Any("err", err))
				commonError(w, "服务器错误")
			}
		}()
		if origin := r.Header.Get("Origin"); origin != "" {
			if !isAllowedOrigin(origin) {
				commonError(w, "来源不被允许")
				return
			}
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,PATCH,OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type,Authorization,X-Prophet-Token")
			// 允许白名单页面（如 https://lol.buffge.com）访问 127.0.0.1 的
			// HTTP/WebSocket 长连接，需通过 Chromium 的 Private Network Access 预检。
			if r.Header.Get("Access-Control-Request-Private-Network") == "true" {
				w.Header().Set("Access-Control-Allow-Private-Network", "true")
			}
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// activeOnly 要求 LCU 已连接。
func (s *Server) activeOnly(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.backend.IsActive() {
			commonError(w, "请检查lol客户端是否已启动")
			return
		}
		next(w, r)
	}
}

// sensitive 保护敏感接口（LCU 凭据、反代、写配置）：来自白名单 Origin 的浏览器请求
// 已由同源策略与 globalMiddleware 拦截跨站，予以放行；其余请求（如本地脚本）必须
// 携带访问令牌（X-Prophet-Token 请求头或 token 查询参数）。
func (s *Server) sensitive(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if origin := r.Header.Get("Origin"); origin != "" && isAllowedOrigin(origin) {
			next(w, r)
			return
		}
		token := r.Header.Get("X-Prophet-Token")
		if token == "" {
			token = r.URL.Query().Get("token")
		}
		if s.apiToken == "" || subtle.ConstantTimeCompare([]byte(token), []byte(s.apiToken)) != 1 {
			commonError(w, "缺少或无效的访问令牌")
			return
		}
		next(w, r)
	}
}
