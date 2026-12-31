// Package bootstrap 是依赖注入组装层，负责把各层组件装配成可运行的 App。
package bootstrap

import (
	"log/slog"
	"os"

	"github.com/real-web-world/hh-lol-prophet/internal/app"
	"github.com/real-web-world/hh-lol-prophet/internal/config"
	"github.com/real-web-world/hh-lol-prophet/internal/prophet"
	"github.com/real-web-world/hh-lol-prophet/internal/score"
	"github.com/real-web-world/hh-lol-prophet/internal/server"
	"github.com/real-web-world/hh-lol-prophet/internal/third/buffapi"
	"github.com/real-web-world/hh-lol-prophet/internal/update"
)

// InitApp 加载配置并组装所有依赖。
func InitApp() (*app.App, error) {
	cfg, err := LoadConfig()
	if err != nil {
		return nil, err
	}
	l := initLogger(cfg)

	engine := score.NewEngine(cfg.App.CalcScore)
	p := prophet.New(cfg, engine, l, SaveClientConf)
	backend := newBackendAdapter(p)
	srv := server.New(cfg, backend, l)
	if err := srv.Listen(); err != nil {
		return nil, err
	}
	writeAPIToken(srv.APIToken(), l)

	var updater *update.Update
	if cfg.IsProd() {
		api := buffapi.NewClient(cfg.App.BuffApi.BaseUrl, cfg.App.BuffApi.TimeoutSec)
		updater = update.New(api)
	}
	return app.New(cfg, srv, p, updater, l), nil
}

// writeAPIToken 将随机访问令牌原子写入工作目录供本地脚本读取；使用环境变量固定令牌时不写文件。
func writeAPIToken(token string, l *slog.Logger) {
	if token == "" || os.Getenv(config.APITokenEnv) != "" {
		return
	}
	if err := writeFileAtomic(config.APITokenFile, []byte(token)); err != nil {
		l.Warn("写入访问令牌文件失败", slog.String("file", config.APITokenFile), slog.Any("err", err))
		return
	}
	l.Debug("已生成本地访问令牌", slog.String("file", config.APITokenFile))
}

// writeFileAtomic 先写临时文件再原子重命名，避免本地脚本在重启瞬间读到半截令牌。
func writeFileAtomic(path string, data []byte) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}
