package lcu

import (
	"encoding/base64"
	"strings"
	"testing"
)

func TestNewClient(t *testing.T) {
	c := NewClient(1234, "tok")
	if c.Port() != 1234 || c.Token() != "tok" {
		t.Fatalf("端口或令牌异常: %d %q", c.Port(), c.Token())
	}
	if c.BaseURL() != "https://127.0.0.1:1234" {
		t.Fatalf("BaseURL 异常: %q", c.BaseURL())
	}
	want := "Basic " + base64.StdEncoding.EncodeToString([]byte("riot:tok"))
	if c.authHeader != want {
		t.Fatalf("Basic Auth 头异常: %q", c.authHeader)
	}
	if c.HTTPClient() == nil || c.HTTPClient().Timeout <= 0 {
		t.Fatal("HTTP 客户端未正确初始化")
	}
}

func TestCheckCommonResp(t *testing.T) {
	cases := []struct {
		name    string
		body    string
		wantErr bool
		wantSub string
	}{
		{"正常", `{"errorCode":"","message":""}`, false, ""},
		{"错误码", `{"errorCode":"RPC_ERROR","message":"bad request"}`, true, "RPC_ERROR"},
		{"非法 JSON", `{bad`, true, ""},
	}
	for _, c := range cases {
		err := checkCommonResp([]byte(c.body))
		if c.wantErr != (err != nil) {
			t.Errorf("%s: err = %v, wantErr = %v", c.name, err, c.wantErr)
			continue
		}
		if c.wantSub != "" && !strings.Contains(err.Error(), c.wantSub) {
			t.Errorf("%s: err = %v, 应包含 %q", c.name, err, c.wantSub)
		}
	}
}
