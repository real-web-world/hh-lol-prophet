package bootstrap

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/real-web-world/hh-lol-prophet/internal/config"
)

func TestLoadConfigDefaultsWhenNoFiles(t *testing.T) {
	dir := t.TempDir()
	orig, _ := os.Getwd()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(orig) }()

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.App.HttpServer.Addr != "127.0.0.1:4396" || !cfg.IsProd() {
		t.Fatalf("默认配置异常: %+v", cfg.App)
	}
}

func TestLoadConfigMerge(t *testing.T) {
	dir := t.TempDir()
	orig, _ := os.Getwd()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(orig) }()

	if err := os.MkdirAll(config.DefaultConfDir, 0o755); err != nil {
		t.Fatal(err)
	}
	err := os.WriteFile(filepath.Join(config.DefaultConfDir, config.DefaultConfFile),
		[]byte(`{"mode":"debug","httpServer":{"addr":":4397"}}`), 0o644)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.IsDebug() || cfg.App.HttpServer.Addr != ":4397" {
		t.Fatalf("配置合并失败: %+v", cfg.App)
	}
	// 未指定的字段应保持默认值
	if cfg.App.CalcScore.GameMinDuration != 900 {
		t.Fatal("未指定的计分配置未保留默认值")
	}
}

func TestLoadConfigInvalidJSON(t *testing.T) {
	dir := t.TempDir()
	orig, _ := os.Getwd()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(orig) }()
	if err := os.MkdirAll(config.DefaultConfDir, 0o755); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(config.DefaultConfDir, config.DefaultConfFile), []byte(`{bad`), 0o644)
	if _, err := LoadConfig(); err == nil {
		t.Fatal("非法 JSON 应返回错误")
	}
}
