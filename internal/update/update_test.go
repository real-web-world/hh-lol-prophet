package update

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestValidateDownloadURL(t *testing.T) {
	ok := []string{
		"https://example.com/app.exe",
		"https://example.com:8443/download/app.exe?x=1",
	}
	for _, raw := range ok {
		if err := validateDownloadURL(raw); err != nil {
			t.Errorf("应允许 %q: %v", raw, err)
		}
	}
	bad := []string{
		"",
		"http://example.com/app.exe",
		"ftp://example.com/app.exe",
		"://bad",
	}
	for _, raw := range bad {
		if err := validateDownloadURL(raw); err == nil {
			t.Errorf("应拒绝 %q", raw)
		}
	}
}

func TestDownload(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ok":
			_, _ = w.Write([]byte("binary-data"))
		case "/404":
			w.WriteHeader(http.StatusNotFound)
		default:
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	defer srv.Close()

	u := &Update{client: srv.Client()}
	dir := t.TempDir()
	dst := filepath.Join(dir, "new.exe")
	if err := u.download(t.Context(), srv.URL+"/ok", dst); err != nil {
		t.Fatalf("下载失败: %v", err)
	}
	bts, err := os.ReadFile(dst)
	if err != nil || string(bts) != "binary-data" {
		t.Fatalf("下载内容不符: %q, %v", bts, err)
	}
	if err := u.download(t.Context(), srv.URL+"/404", filepath.Join(dir, "404.exe")); err == nil {
		t.Fatal("HTTP 404 应返回错误")
	}
	if err := u.download(t.Context(), srv.URL+"/500", filepath.Join(dir, "500.exe")); err == nil {
		t.Fatal("HTTP 500 应返回错误")
	}
}
