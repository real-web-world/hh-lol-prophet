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

	RemoteConfAPI = "https://lol.buffge.com/api/v1/getAppConf"
)

// IsDebug 是否调试模式。
func (m Mode) IsDebug() bool { return m == ModeDebug }

// IsProd 是否生产模式。
func (m Mode) IsProd() bool { return !m.IsDebug() }
