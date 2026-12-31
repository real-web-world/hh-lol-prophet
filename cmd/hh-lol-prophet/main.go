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
	hasConsole := platform.SetupConsole()
	platform.InitDpiAwareness()
	flag.Parse()
	if *showVersion {
		msg := fmt.Sprintf("当前版本:%s, commitID:%s, 构建时间:%s",
			appProj.APPVersion, appProj.Commit, appProj.BuildTime)
		if hasConsole {
			fmt.Println(msg)
		} else {
			platform.NotifyInfo("lol对局先知", msg)
		}
		return
	}
	if *isUpdate {
		if err := update.ApplyNewBinary(); err != nil {
			reportError(hasConsole, "更新失败", err)
			os.Exit(1)
		}
		return
	}

	if *delUpgradeBin {
		if err := update.RemoveUpgradeBin(); err != nil {
			slog.Debug("清理升级文件失败", slog.Any("err", err))
		}
	}

	releaseInstance, alreadyRunning := acquireInstance(*delUpgradeBin)
	if alreadyRunning {
		reportAlreadyRunning(hasConsole)
		return
	}
	defer releaseInstance()

	application, err := bootstrap.InitApp()
	if err != nil {
		reportError(hasConsole, "初始化失败", err)
		os.Exit(1)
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
		if hasConsole {
			fmt.Println("手动打开请访问:", url)
		} else {
			platform.NotifyInfo("lol对局先知", "手动打开请访问: "+url)
		}
	case cfg.App.WebView.EnableGUI:
		launchGUI(runCtx, cfg.App.WebView, url, cancel, hasConsole)
	default:
		openBrowser(url, hasConsole)
	}

	if err := <-appErr; err != nil {
		reportError(hasConsole, "运行失败", err)
		os.Exit(1)
	}
}

// launchGUI 在 Windows 下启动 WebView2 窗口，失败或非 Windows 平台降级为默认浏览器。
func launchGUI(ctx context.Context, cv config.WebViewConf, url string, cancel context.CancelFunc, hasConsole bool) {
	err := gui.Launch(ctx, gui.Options{
		URL:              url,
		Title:            cv.Title,
		Width:            cv.Width,
		Height:           cv.Height,
		Debug:            cv.Debug,
		BootstrapperURL:  cv.BootstrapperURL,
		InstallTimeout:   time.Duration(cv.InstallTimeoutSec) * time.Second,
		BrowserArguments: cv.BrowserArguments,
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
		openBrowser(url, hasConsole)
	}
}

// reportError 记录错误日志；GUI 无控制台模式下额外弹窗，避免双击启动时静默失败。
func reportError(hasConsole bool, title string, err error) {
	slog.Error(title, slog.Any("err", err))
	if !hasConsole {
		platform.NotifyError(title, err.Error())
	}
}

func openBrowser(url string, hasConsole bool) {
	if err := platform.OpenBrowser(url); err != nil {
		if hasConsole {
			fmt.Println("自动打开浏览器失败，请手动访问:", url)
		} else {
			platform.NotifyError("lol对局先知", "自动打开浏览器失败，请手动访问: "+url)
		}
	}
}

// acquireInstance 获取单实例锁。自更新重启（-delUpgradeBin）时旧进程可能仍在退出，
// 短暂等待其释放锁，避免新进程被误判为重复启动或监听端口被旧进程占用。
func acquireInstance(waitOld bool) (func(), bool) {
	release, running := platform.AcquireSingleInstance()
	if !running || !waitOld {
		return release, running
	}
	const (
		retryInterval = 100 * time.Millisecond
		waitTimeout   = 5 * time.Second
	)
	deadline := time.Now().Add(waitTimeout)
	for running && time.Now().Before(deadline) {
		time.Sleep(retryInterval)
		release, running = platform.AcquireSingleInstance()
	}
	return release, running
}

// reportAlreadyRunning 已有实例运行时：优先把已有窗口置前，否则提示用户而不重复启动或弹错误框。
func reportAlreadyRunning(hasConsole bool) {
	title := "lol对局先知"
	if cfg, err := bootstrap.LoadConfig(); err == nil {
		title = cfg.App.WebView.Title
		if platform.FocusExistingWindow(title) {
			return
		}
	} else if platform.FocusExistingWindow(title) {
		return
	}
	msg := "程序已在运行，请查看已打开的窗口或浏览器页面"
	if hasConsole {
		fmt.Println(msg)
		return
	}
	platform.NotifyInfo(title, msg)
}
