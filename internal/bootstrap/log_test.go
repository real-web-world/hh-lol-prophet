package bootstrap

import (
	"log/slog"
	"testing"

	"github.com/real-web-world/hh-lol-prophet/internal/config"
)

func TestLogLevel(t *testing.T) {
	cases := []struct {
		name  string
		mode  config.Mode
		level string
		want  slog.Level
	}{
		{"prod 默认", config.ModeProd, "", slog.LevelInfo},
		{"debug 模式默认", config.ModeDebug, "", slog.LevelDebug},
		{"prod 显式 debug", config.ModeProd, "debug", slog.LevelDebug},
		{"prod 显式 warn", config.ModeProd, "warn", slog.LevelWarn},
		{"debug 显式 error", config.ModeDebug, "ERROR", slog.LevelError},
		{"prod 非法值回退", config.ModeProd, "verbose", slog.LevelInfo},
		{"debug 非法值回退", config.ModeDebug, "verbose", slog.LevelDebug},
	}
	for _, c := range cases {
		cfg := config.DefaultConfig()
		cfg.App.Mode = c.mode
		cfg.App.Log.Level = c.level
		if got := logLevel(cfg); got != c.want {
			t.Errorf("%s: logLevel() = %v, want %v", c.name, got, c.want)
		}
	}
}
