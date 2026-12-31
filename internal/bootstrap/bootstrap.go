// Package bootstrap 是依赖注入组装层，负责把各层组件装配成可运行的 App。
package bootstrap

import (
	"github.com/real-web-world/hh-lol-prophet/internal/app"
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

	var updater *update.Update
	if cfg.IsProd() {
		api := buffapi.NewClient(cfg.App.BuffApi.BaseUrl, cfg.App.BuffApi.TimeoutSec)
		updater = update.New(api)
	}
	return app.New(cfg, srv, p, updater, l), nil
}
