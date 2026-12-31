package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"

	appProj "github.com/real-web-world/hh-lol-prophet"
	"github.com/real-web-world/hh-lol-prophet/internal/bootstrap"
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
	if cfg.Client.ShouldAutoOpenBrowser == nil || *cfg.Client.ShouldAutoOpenBrowser {
		if err := platform.OpenBrowser(url); err != nil {
			fmt.Println("自动打开浏览器失败，请手动访问:", url)
		}
	} else {
		fmt.Println("手动打开请访问:", url)
	}

	if err := application.Run(context.Background()); err != nil {
		slog.Error("运行失败", slog.Any("err", err))
		os.Exit(1)
	}
}
