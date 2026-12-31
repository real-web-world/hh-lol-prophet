package server

import (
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
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type,Authorization")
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
