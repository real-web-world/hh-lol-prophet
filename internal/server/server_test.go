package server

import (
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/real-web-world/hh-lol-prophet/internal/config"
)

// TestListenServe 验证先 Listen 后 Serve：监听就绪即可访问，Shutdown 后 Serve 正常返回 nil。
func TestListenServe(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.App.Mode = config.ModeDebug
	cfg.App.HttpServer.Addr = "127.0.0.1:0"
	l := slog.New(slog.NewTextHandler(io.Discard, nil))
	srv := New(cfg, defaultFakeBackend(), l)

	if err := srv.Listen(); err != nil {
		t.Fatal(err)
	}
	addr := srv.Addr()
	if addr == cfg.App.HttpServer.Addr {
		t.Fatalf("Listen 后 Addr 应为实际监听地址, got %s", addr)
	}

	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.Serve() }()

	resp, err := http.Get("http://" + addr + "/version")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), "version") {
		t.Fatalf("unexpected response: %d %s", resp.StatusCode, body)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := srv.HTTPServer().Shutdown(ctx); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-serveErr:
		if err != nil {
			t.Fatalf("Shutdown 后 Serve 应返回 nil, got %v", err)
		}
	case <-ctx.Done():
		t.Fatal("Serve 未在 Shutdown 后退出")
	}

	// 关闭后端口可被重新监听，说明监听器已释放。
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		t.Fatalf("Shutdown 后端口未释放: %v", err)
	}
	_ = ln.Close()
}

// TestListenConflict 验证端口被占用时 Listen 立即返回包含地址的错误（GUI 打开前即可暴露）。
func TestListenConflict(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ln.Close() }()

	cfg := config.DefaultConfig()
	cfg.App.HttpServer.Addr = ln.Addr().String()
	l := slog.New(slog.NewTextHandler(io.Discard, nil))
	srv := New(cfg, defaultFakeBackend(), l)

	err = srv.Listen()
	if err == nil {
		t.Fatal("端口被占用时 Listen 应返回错误")
	}
	if !strings.Contains(err.Error(), ln.Addr().String()) {
		t.Fatalf("错误信息应包含监听地址: %v", err)
	}
}
