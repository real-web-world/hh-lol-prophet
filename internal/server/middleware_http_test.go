package server

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"uuid"
)

func TestGlobalMiddlewareRequestIDAndPanic(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		logger := slog.New(slog.NewTextHandler(io.Discard, nil))
		srv := httptest.NewTestServer(t, globalMiddleware(logger, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			panic("boom")
		})))
		resp, err := srv.Client().Get("http://example.com/")
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = resp.Body.Close() }()
		reqID := resp.Header.Get("X-Request-ID")
		if _, err := uuid.Parse(reqID); err != nil {
			t.Fatalf("非法 X-Request-ID: %q (%v)", reqID, err)
		}
		bts, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatal(err)
		}
		if string(bts) != `{"code":1,"msg":"服务器错误"}` {
			t.Fatalf("panic 响应异常: %s", bts)
		}
	})
}

func TestGlobalMiddlewarePrivateNetworkPreflight(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		logger := slog.New(slog.NewTextHandler(io.Discard, nil))
		srv := httptest.NewTestServer(t, globalMiddleware(logger, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			commonOK(w)
		})))
		req, err := http.NewRequestWithContext(t.Context(), http.MethodOptions, "http://example.com/v1/lcu/proxy/", nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Origin", "https://lol.buffge.com")
		req.Header.Set("Access-Control-Request-Private-Network", "true")
		resp, err := srv.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = resp.Body.Close() }()
		if got := resp.Header.Get("Access-Control-Allow-Private-Network"); got != "true" {
			t.Fatalf("PNA 预检未放行: %q", got)
		}
		if got := resp.Header.Get("Access-Control-Allow-Origin"); got != "https://lol.buffge.com" {
			t.Fatalf("CORS Origin 未回显: %q", got)
		}
	})
}

func TestGlobalMiddlewareOrigin(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		logger := slog.New(slog.NewTextHandler(io.Discard, nil))
		srv := httptest.NewTestServer(t, globalMiddleware(logger, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			commonOK(w)
		})))
		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://example.com/", nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Origin", "https://evil.com")
		resp, err := srv.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = resp.Body.Close() }()
		bts, _ := io.ReadAll(resp.Body)
		if string(bts) != `{"code":1,"msg":"来源不被允许"}` {
			t.Fatalf("非法 Origin 未被拦截: %s", bts)
		}
	})
}
