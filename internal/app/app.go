// Package app 负责应用生命周期编排与优雅关闭。
package app

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/real-web-world/hh-lol-prophet/internal/config"
	"github.com/real-web-world/hh-lol-prophet/internal/prophet"
	"github.com/real-web-world/hh-lol-prophet/internal/server"
	"github.com/real-web-world/hh-lol-prophet/internal/update"
)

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

// Run 启动服务与后台监控，直到收到退出信号或 ctx 取消。
func (a *App) Run(ctx context.Context) error {
	ctx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	serverErr := make(chan error, 1)
	go func() {
		if err := a.srv.HTTPServer().ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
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
		slog.String("addr", a.cfg.App.HttpServer.Addr),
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
