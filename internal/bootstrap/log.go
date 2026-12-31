package bootstrap

import (
	"io"
	"log/slog"
	"os"
	"strings"

	"github.com/real-web-world/hh-lol-prophet/internal/config"
)

func initLogger(cfg config.Config) *slog.Logger {
	opts := &slog.HandlerOptions{
		Level: logLevel(cfg),
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			switch a.Key {
			case slog.TimeKey:
				return slog.String(slog.TimeKey, a.Value.Time().Format("2006-01-02 15:04:05.000"))
			}
			if a.Value.Kind() == slog.KindDuration {
				return slog.String(a.Key, a.Value.Duration().String())
			}
			return a
		},
	}
	var w io.Writer = os.Stdout
	l := slog.New(slog.NewJSONHandler(w, opts))
	slog.SetDefault(l)
	return l
}

// logLevel 解析日志级别：优先使用 config.app.log.level（debug/info/warn/error），
// 留空或非法时按运行模式回退（prod=info，debug=debug）。
func logLevel(cfg config.Config) slog.Level {
	lv := slog.LevelDebug
	if cfg.IsProd() {
		lv = slog.LevelInfo
	}
	if s := strings.TrimSpace(cfg.App.Log.Level); s != "" {
		var parsed slog.Level
		if err := parsed.UnmarshalText([]byte(s)); err == nil {
			return parsed
		}
	}
	return lv
}
