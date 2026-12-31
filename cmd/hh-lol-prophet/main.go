package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	appProj "github.com/real-web-world/hh-lol-prophet"
	"github.com/real-web-world/hh-lol-prophet/internal/bootstrap"
	"github.com/real-web-world/hh-lol-prophet/internal/config"
	"github.com/real-web-world/hh-lol-prophet/internal/gui"
	"github.com/real-web-world/hh-lol-prophet/internal/platform"
	"github.com/real-web-world/hh-lol-prophet/internal/update"
)

var (
	showVersion   = flag.Bool("v", false, "展示版本信息")
	isUpdate      = flag.Bool("u", false, "更新模式：替换主程序")
	delUpgradeBin = flag.Bool("delUpgradeBin", false, "清理升级临时文件")
)

func main() {
	flag.Parse()
	if *showVersion {
		fmt.Printf("当前版本:%s, commitID:%s, 构建时间:%s\n",
			appProj.APPVersion, appProj.Commit, appProj.BuildTime)
		return
	}
	if *isUpdate {
		if err := update.ApplyNewBinary(); err != nil {
			slog.Error("更新失败", slog.Any("err", err))
			os.Exit(1)
		}
		return
	}

	application, err := bootstrap.InitApp()
	if err != nil {
		slog.Error("初始化失败", slog.Any("err", err))
		os.Exit(1)
	}
	if *delUpgradeBin {
		if err := update.RemoveUpgradeBin(); err != nil {
			slog.Debug("清理升级文件失败", slog.Any("err", err))
		}
	}

	cfg := application.Config()
	url := cfg.App.WebView.IndexUrl + "?version=" + appProj.APPVersion

	runCtx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	appErr := make(chan error, 1)
	go func() {
		appErr <- application.Run(runCtx)
		cancel() // 服务因自动更新或异常退出时，同步关闭 GUI
	}()

	autoOpen := cfg.Client.ShouldAutoOpenBrowser == nil || *cfg.Client.ShouldAutoOpenBrowser
	switch {
	case !autoOpen:
		fmt.Println("手动打开请访问:", url)
	case cfg.App.WebView.EnableGUI:
		launchGUI(runCtx, cfg.App.WebView, url, cancel)
	default:
		openBrowser(url)
	}

	if err := <-appErr; err != nil {
		slog.Error("运行失败", slog.Any("err", err))
		os.Exit(1)
	}
}

// launchGUI 在 Windows 下启动 WebView2 窗口，失败或非 Windows 平台降级为默认浏览器。
func launchGUI(ctx context.Context, cv config.WebViewConf, url string, cancel context.CancelFunc) {
	err := gui.Launch(ctx, gui.Options{
		URL:             url,
		Title:           cv.Title,
		Width:           cv.Width,
		Height:          cv.Height,
		Debug:           cv.Debug,
		BootstrapperURL: cv.BootstrapperURL,
		InstallTimeout:  time.Duration(cv.InstallTimeoutSec) * time.Second,
	})
	switch {
	case err == nil:
		cancel() // 窗口关闭即退出程序
	case errors.Is(err, context.Canceled):
		// 收到退出信号，无需降级
	default:
		if !errors.Is(err, gui.ErrUnsupported) {
			slog.Warn("GUI 启动失败，降级打开默认浏览器", slog.Any("err", err))
		}
		openBrowser(url)
	}
}

func openBrowser(url string) {
	if err := platform.OpenBrowser(url); err != nil {
		fmt.Println("自动打开浏览器失败，请手动访问:", url)
	}
}
