package config

// Mode 运行模式。
type Mode string

const (
	ModeDebug Mode = "debug"
	ModeProd  Mode = "prod"
)

const (
	ProcName    = "hh-lol-prophet.exe"
	ProcNewName = "hh-lol-prophet_new.exe"

	DefaultConfDir  = "config"
	DefaultConfFile = "config.json"
	ClientDataFile  = "prophet.data"

	// APITokenFile 保存本地敏感接口的访问令牌（工作目录下），供本地脚本读取。
	APITokenFile = "api_token"
	// APITokenEnv 可用固定令牌覆盖随机生成的访问令牌。
	APITokenEnv = "PROPHET_API_TOKEN"

	RemoteConfAPI = "https://lol.buffge.com/api/v1/getAppConf"
)

// IsDebug 是否调试模式。
func (m Mode) IsDebug() bool { return m == ModeDebug }

// IsProd 是否生产模式。
func (m Mode) IsProd() bool { return !m.IsDebug() }
