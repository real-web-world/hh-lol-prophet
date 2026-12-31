package gui

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestIsVersionInstalled(t *testing.T) {
	cases := []struct {
		pv   string
		want bool
	}{
		{"", false},
		{"0.0.0.0", false},
		{"0.0", false},
		{"0.0.0.1", true},
		{"99.0.1150.52", true},
		{"  ", false},
		{"abc", false},
		{"1.2.3.4.5", false},
		{"-1.0.0.0", false},
	}
	for _, c := range cases {
		if got := IsVersionInstalled(c.pv); got != c.want {
			t.Errorf("IsVersionInstalled(%q) = %v, want %v", c.pv, got, c.want)
		}
	}
}

func TestOptionsWithDefaults(t *testing.T) {
	o := Options{URL: "https://example.com"}.withDefaults()
	if o.Title == "" || o.Width == 0 || o.Height == 0 {
		t.Fatal("未填充窗口默认值")
	}
	if o.BootstrapperURL != DefaultBootstrapperURL || o.InstallTimeout != DefaultInstallTimeout {
		t.Fatal("未填充引导程序默认参数")
	}
	custom := Options{
		URL: "https://example.com", Title: "自定义", Width: 800, Height: 600,
		BootstrapperURL: "https://example.com/setup.exe", InstallTimeout: 1,
	}.withDefaults()
	if custom.Title != "自定义" || custom.Width != 800 || custom.InstallTimeout != 1 {
		t.Fatal("withDefaults 覆盖了自定义值")
	}
}

func TestDownloaderDownload(t *testing.T) {
	pe := []byte{'M', 'Z', 0x90, 0x00}
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ok":
			_, _ = w.Write(pe)
		case "/bad":
			_, _ = w.Write([]byte("not a pe file"))
		case "/fail":
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	d := Downloader{Client: srv.Client()}
	dir := t.TempDir()

	// 正常下载
	dst := filepath.Join(dir, "setup.exe")
	if err := d.Download(t.Context(), srv.URL+"/ok", dst); err != nil {
		t.Fatalf("下载失败: %v", err)
	}
	data, err := os.ReadFile(dst)
	if err != nil || string(data) != string(pe) {
		t.Fatalf("下载内容不符: %q, %v", data, err)
	}
	if _, err := os.Stat(dst + ".part"); !os.IsNotExist(err) {
		t.Fatal("临时分片文件未清理")
	}

	// 非 HTTPS 拒绝
	if err := d.Download(t.Context(), "http://example.com/setup.exe", filepath.Join(dir, "x.exe")); err == nil {
		t.Fatal("应拒绝非 HTTPS 地址")
	}
	// 非 PE 文件拒绝
	if err := d.Download(t.Context(), srv.URL+"/bad", filepath.Join(dir, "bad.exe")); err == nil {
		t.Fatal("应拒绝非 PE 内容")
	}
	// HTTP 错误
	if err := d.Download(t.Context(), srv.URL+"/fail", filepath.Join(dir, "fail.exe")); err == nil {
		t.Fatal("应拒绝 HTTP 404")
	}
	// 超过大小上限
	small := Downloader{Client: srv.Client(), MaxSize: 2}
	if err := small.Download(t.Context(), srv.URL+"/ok", filepath.Join(dir, "small.exe")); err == nil {
		t.Fatal("应拒绝超过大小上限的响应")
	}
}

func TestLaunchUnsupportedPlatform(t *testing.T) {
	if runtime.GOOS == "windows" && runtime.GOARCH == "amd64" {
		t.Skip("仅验证非 Windows x64 平台降级行为")
	}
	if err := Launch(t.Context(), Options{URL: "https://example.com"}); err != ErrUnsupported {
		t.Fatalf("非 Windows x64 应返回 ErrUnsupported, got %v", err)
	}
}
