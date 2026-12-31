package bootstrap

import (
	"io"
	"log/slog"
	"os"

	"github.com/real-web-world/hh-lol-prophet/internal/config"
)

func initLogger(cfg config.Config) *slog.Logger {
	level := slog.LevelDebug
	if cfg.IsProd() {
		level = slog.LevelInfo
	}
	opts := &slog.HandlerOptions{
		Level: level,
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
