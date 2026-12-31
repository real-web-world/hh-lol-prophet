package config

// DefaultAppConfig 返回一份全新的默认应用配置（深拷贝语义）。
func DefaultAppConfig() AppConfig {
	return AppConfig{
		Mode: ModeProd,
		// 留空时按运行模式取默认级别（prod=info，debug=debug）；可显式配置 debug/info/warn/error。
		Log: LogConf{},
		HttpServer: HttpServerConf{
			Addr: "127.0.0.1:4396", // 默认只监听本机，避免 LCU 代理暴露到局域网
		},
		BuffApi: BuffApiConf{
			BaseUrl:    "https://lol.buffge.com/api",
			TimeoutSec: 10,
		},
		CalcScore:             DefaultCalcScoreConf(),
		AppName:               "lol对局先知",
		WebsiteTitle:          "lol.buffge.com",
		AdaptChatWebsiteTitle: "lol.buffge点康姆",
		ProjectUrl:            "github.com/real-web-world/hh-lol-prophet",
		WebView: WebViewConf{
			IndexUrl:          "https://lol.buffge.com/dev/client",
			Title:             "lol对局先知",
			Width:             1100,
			Height:            760,
			EnableGUI:         true,
			InstallTimeoutSec: 300,
		},
	}
}
