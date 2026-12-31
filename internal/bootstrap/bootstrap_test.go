package bootstrap

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
)

// TestWriteFileAtomic 验证令牌文件原子写入：可覆盖旧内容且不残留临时文件。
func TestWriteFileAtomic(t *testing.T) {
	path := filepath.Join(t.TempDir(), "api_token")
	if err := writeFileAtomic(path, []byte("token1")); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(path); err != nil || string(b) != "token1" {
		t.Fatalf("首次写入内容不正确: %q %v", b, err)
	}
	if err := writeFileAtomic(path, []byte("token2")); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(path); err != nil || string(b) != "token2" {
		t.Fatalf("覆盖写入内容不正确: %q %v", b, err)
	}
	if _, err := os.Stat(path + ".tmp"); !os.IsNotExist(err) {
		t.Fatalf("不应残留临时文件: %v", err)
	}
}

// TestWriteAPITokenSkipsEnvOverride 使用环境变量固定令牌时不写文件。
func TestWriteAPITokenSkipsEnvOverride(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	t.Setenv("PROPHET_API_TOKEN", "fixed-token")
	writeAPIToken("random-token", slog.New(slog.NewTextHandler(io.Discard, nil)))
	if _, err := os.Stat("api_token"); !os.IsNotExist(err) {
		t.Fatalf("固定令牌模式下不应写 api_token: %v", err)
	}
}
