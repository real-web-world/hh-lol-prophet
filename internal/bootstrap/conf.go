package bootstrap

import (
	"fmt"
	"github.com/real-web-world/hh-lol-prophet/internal/jsonx"
	"io"
	"os"
	"path/filepath"

	"github.com/real-web-world/hh-lol-prophet/internal/bdk"
	"github.com/real-web-world/hh-lol-prophet/internal/config"
)

// LoadConfig 从默认配置出发叠加磁盘配置，任何错误都会显式返回。
func LoadConfig() (config.Config, error) {
	cfg := config.DefaultConfig()
	appPath := filepath.Join(config.DefaultConfDir, config.DefaultConfFile)
	if bdk.IsFile(appPath) {
		if err := loadJSON(appPath, &cfg.App); err != nil {
			return cfg, fmt.Errorf("读取应用配置 %s 失败: %w", appPath, err)
		}
	}
	if bdk.IsFile(config.ClientDataFile) {
		if err := loadJSON(config.ClientDataFile, &cfg.Client); err != nil {
			return cfg, fmt.Errorf("读取用户配置 %s 失败: %w", config.ClientDataFile, err)
		}
	}
	if err := cfg.Client.Validate(); err != nil {
		return cfg, fmt.Errorf("用户配置非法: %w", err)
	}
	return cfg, nil
}

// SaveClientConf 持久化用户配置。
func SaveClientConf(cfg config.ClientUserConf) error {
	if err := cfg.Validate(); err != nil {
		return err
	}
	bts, err := jsonx.MarshalIndent(cfg, "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(config.ClientDataFile, bts, 0o644)
}

func loadJSON(path string, dst any) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	bts, err := io.ReadAll(f)
	if err != nil {
		return err
	}
	if len(bts) == 0 {
		return nil
	}
	return jsonx.Unmarshal(bts, dst)
}
