// Package app 负责应用生命周期编排与优雅关闭。
package app

import (
	"context"
	"log/slog"
	"time"

	"github.com/real-web-world/hh-lol-prophet/internal/config"
	"github.com/real-web-world/hh-lol-prophet/internal/prophet"
	"github.com/real-web-world/hh-lol-prophet/internal/server"
	"github.com/real-web-world/hh-lol-prophet/internal/update"
)

// updateCheckDelay 启动后延迟检查更新：避免与首屏页面加载争抢带宽，
// 也避免程序刚打开就因自动更新重启窗口。
const updateCheckDelay = 5 * time.Second

// App 应用实例。
type App struct {
	cfg     config.Config
	srv     *server.Server
	prophet *prophet.Prophet
	updater *update.Update
	l       *slog.Logger
}

// New 创建应用实例。
func New(cfg config.Config, srv *server.Server, p *prophet.Prophet, updater *update.Update, l *slog.Logger) *App {
	return &App{cfg: cfg, srv: srv, prophet: p, updater: updater, l: l}
}

// Config 返回应用配置。
func (a *App) Config() config.Config { return a.cfg }

// Run 启动服务与后台监控，直到 ctx 取消（退出信号由入口统一监听并取消 ctx）。
func (a *App) Run(ctx context.Context) error {
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	serverErr := make(chan error, 1)
	go func() {
		if err := a.srv.Serve(); err != nil {
			serverErr <- err
			cancel()
			return
		}
		serverErr <- nil
	}()

	prophetErr := make(chan error, 1)
	go func() {
		prophetErr <- a.prophet.Run(runCtx)
	}()

	if a.updater != nil {
		go func() {
			select {
			case <-runCtx.Done():
				return
			case <-time.After(updateCheckDelay):
			}
			applied, err := a.updater.CheckAndApply(runCtx)
			if err != nil {
				a.l.Debug("检查更新失败", slog.Any("err", err))
				return
			}
			if applied {
				a.l.Info("已启动更新进程，当前进程退出")
				cancel()
			}
		}()
	}

	a.l.Info("应用已启动",
		slog.String("addr", a.srv.Addr()),
		slog.String("mode", string(a.cfg.App.Mode)))

	select {
	case <-runCtx.Done():
	case err := <-serverErr:
		if err != nil {
			cancel()
			return err
		}
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()
	if err := a.srv.HTTPServer().Shutdown(shutdownCtx); err != nil {
		a.l.Debug("HTTP 服务关闭异常", slog.Any("err", err))
	}
	cancel()
	<-prophetErr
	<-serverErr
	a.l.Info("应用已关闭")
	return nil
}
