package config

// Config 应用与客户端配置的聚合根，全部为值类型，避免共享可变状态。
type Config struct {
	App    AppConfig
	Client ClientUserConf
}

// IsDebug 是否调试模式。
func (c Config) IsDebug() bool { return c.App.Mode.IsDebug() }

// IsProd 是否生产模式。
func (c Config) IsProd() bool { return c.App.Mode.IsProd() }

// AppConfig 服务端/应用级配置。
type AppConfig struct {
	Mode                  Mode           `json:"mode"`
	Log                   LogConf        `json:"log"`
	HttpServer            HttpServerConf `json:"httpServer"`
	BuffApi               BuffApiConf    `json:"buffApi"`
	CalcScore             CalcScoreConf  `json:"calcScore"`
	AppName               string         `json:"appName"`
	WebsiteTitle          string         `json:"websiteTitle"`
	AdaptChatWebsiteTitle string         `json:"adaptChatWebsiteTitle"`
	ProjectUrl            string         `json:"projectUrl"`
	WebView               WebViewConf    `json:"webView"`
}

// HttpServerConf HTTP 服务监听配置。
type HttpServerConf struct {
	Addr string `json:"addr"`
}

// WebViewConf 前端页面与 Windows 桌面 GUI 配置。
type WebViewConf struct {
	IndexUrl  string `json:"indexUrl"`
	Title     string `json:"title"`
	Width     uint   `json:"width"`
	Height    uint   `json:"height"`
	Debug     bool   `json:"debug"`
	EnableGUI bool   `json:"enableGUI"`
	// BootstrapperURL 留空时使用 gui 内置的官方 WebView2 引导程序地址。
	BootstrapperURL   string `json:"bootstrapperURL"`
	InstallTimeoutSec int    `json:"installTimeoutSec"`
	// BrowserArguments 追加/覆盖 WebView2 Chromium 启动参数，留空使用 gui 内置默认值。
	BrowserArguments string `json:"browserArguments"`
}

// LogConf 日志配置。
type LogConf struct {
	Level string `json:"level"`
}

// BuffApiConf 外部 buff API 配置。
type BuffApiConf struct {
	BaseUrl    string `json:"baseUrl"`
	TimeoutSec int    `json:"timeoutSec"`
}

// DefaultConfig 返回一份全新的默认配置（深拷贝语义）。
func DefaultConfig() Config {
	return Config{
		App:    DefaultAppConfig(),
		Client: DefaultClientUserConf(),
	}
}
