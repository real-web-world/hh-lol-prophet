package server

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/real-web-world/hh-lol-prophet/internal/config"
	"github.com/real-web-world/hh-lol-prophet/internal/jsonx"
	"github.com/real-web-world/hh-lol-prophet/internal/lcu/model"
)

type fakeBackend struct {
	active     bool
	clientConf config.ClientUserConf
	scoreConf  config.CalcScoreConf
	cur        *model.Summoner
	queryFn    func(ctx context.Context, name string) (*model.Summoner, error)
	scoreFn    func(ctx context.Context, s model.Summoner) (float64, [][3]int, error)
	updateFn   func(ctx context.Context, req config.UpdateClientUserConfReq) (config.ClientUserConf, error)
	port       int
	token      string
	lcuErr     error
	proxy      http.Handler
}

func (f *fakeBackend) IsActive() bool                    { return f.active }
func (f *fakeBackend) ClientConf() config.ClientUserConf { return f.clientConf }
func (f *fakeBackend) ScoreConf() config.CalcScoreConf   { return f.scoreConf }

func (f *fakeBackend) UpdateClientConf(ctx context.Context, req config.UpdateClientUserConfReq) (config.ClientUserConf, error) {
	if f.updateFn != nil {
		return f.updateFn(ctx, req)
	}
	return f.clientConf, nil
}

func (f *fakeBackend) GetUserScore(ctx context.Context, s model.Summoner) (float64, [][3]int, error) {
	if f.scoreFn != nil {
		return f.scoreFn(ctx, s)
	}
	return 100, nil, nil
}

func (f *fakeBackend) QuerySummonerByName(ctx context.Context, name string) (*model.Summoner, error) {
	if f.queryFn != nil {
		return f.queryFn(ctx, name)
	}
	return nil, errors.New("not found")
}

func (f *fakeBackend) ConvertCurrentSummoner() *model.Summoner { return f.cur }

func (f *fakeBackend) LcuAuth() (int, string, error) {
	return f.port, f.token, f.lcuErr
}

func (f *fakeBackend) LcuProxy() (http.Handler, error) {
	if f.proxy != nil {
		return f.proxy, nil
	}
	return http.NotFoundHandler(), nil
}

func newHandlerTestServer(t *testing.T, b *fakeBackend) (*Server, http.Handler) {
	t.Helper()
	cfg := config.DefaultConfig()
	cfg.App.Mode = config.ModeDebug
	l := slog.New(slog.NewTextHandler(io.Discard, nil))
	srv := New(cfg, b, l)
	return srv, srv.HTTPServer().Handler
}

func defaultFakeBackend() *fakeBackend {
	cfg := config.DefaultConfig()
	return &fakeBackend{
		active:     true,
		clientConf: cfg.Client,
		scoreConf:  cfg.App.CalcScore,
		port:       12345,
		token:      "lcu-token",
	}
}

func decodeResp(t *testing.T, rec *httptest.ResponseRecorder) Response {
	t.Helper()
	var resp Response
	if err := jsonx.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("解析响应失败: %v, body=%s", err, rec.Body.String())
	}
	return resp
}

func doRequest(h http.Handler, method, target, body string, headers map[string]string) *httptest.ResponseRecorder {
	var r io.Reader
	if body != "" {
		r = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, target, r)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestSensitiveEndpointsRequireToken(t *testing.T) {
	_, h := newHandlerTestServer(t, defaultFakeBackend())
	cases := []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/v1/lcu/auth"},
		{http.MethodPost, "/api/v1/client/conf/update"},
		{http.MethodGet, "/v1/lcu/proxy/lol-summoner/v1/current-summoner"},
	}
	for _, c := range cases {
		rec := doRequest(h, c.method, c.path, `{}`, nil)
		resp := decodeResp(t, rec)
		if resp.Code == 0 || !strings.Contains(resp.Msg, "访问令牌") {
			t.Errorf("%s %s 未校验令牌: %+v", c.method, c.path, resp)
		}
	}
}

func TestSensitiveEndpointsAcceptToken(t *testing.T) {
	b := defaultFakeBackend()
	srv, h := newHandlerTestServer(t, b)
	tok := srv.APIToken()
	if tok == "" {
		t.Fatal("未生成访问令牌")
	}

	// 请求头携带令牌
	rec := doRequest(h, http.MethodGet, "/api/v1/lcu/auth", "", map[string]string{"X-Prophet-Token": tok})
	if resp := decodeResp(t, rec); resp.Code != 0 {
		t.Fatalf("请求头令牌未通过: %+v", resp)
	}
	// 查询参数携带令牌
	rec = doRequest(h, http.MethodGet, "/api/v1/lcu/auth?token="+tok, "", nil)
	if resp := decodeResp(t, rec); resp.Code != 0 {
		t.Fatalf("查询参数令牌未通过: %+v", resp)
	}
	// 白名单 Origin 免令牌
	rec = doRequest(h, http.MethodGet, "/api/v1/lcu/auth", "", map[string]string{"Origin": "https://lol.buffge.com"})
	if resp := decodeResp(t, rec); resp.Code != 0 {
		t.Fatalf("白名单 Origin 未通过: %+v", resp)
	}
	// 错误令牌被拒绝
	rec = doRequest(h, http.MethodGet, "/api/v1/lcu/auth", "", map[string]string{"X-Prophet-Token": "wrong"})
	if resp := decodeResp(t, rec); resp.Code == 0 {
		t.Fatal("错误令牌不应通过")
	}
	// 非法 Origin 即使带正确令牌也被全局中间件拦截
	rec = doRequest(h, http.MethodGet, "/api/v1/lcu/auth", "", map[string]string{
		"Origin":          "https://evil.com",
		"X-Prophet-Token": tok,
	})
	if resp := decodeResp(t, rec); resp.Code == 0 || resp.Msg != "来源不被允许" {
		t.Fatalf("非法 Origin 未被拦截: %+v", resp)
	}
}

func TestUpdateClientConfWithToken(t *testing.T) {
	b := defaultFakeBackend()
	var gotReq config.UpdateClientUserConfReq
	b.updateFn = func(_ context.Context, req config.UpdateClientUserConfReq) (config.ClientUserConf, error) {
		gotReq = req
		out := b.clientConf.Apply(req)
		return out, nil
	}
	srv, h := newHandlerTestServer(t, b)
	tok := srv.APIToken()

	rec := doRequest(h, http.MethodPost, "/api/v1/client/conf/update", `{"autoAcceptGame":true}`,
		map[string]string{"X-Prophet-Token": tok})
	if resp := decodeResp(t, rec); resp.Code != 0 {
		t.Fatalf("更新配置失败: %+v", resp)
	}
	if gotReq.AutoAcceptGame == nil || !*gotReq.AutoAcceptGame {
		t.Fatal("请求体未正确解析")
	}

	rec = doRequest(h, http.MethodPost, "/api/v1/client/conf/update", `{bad`,
		map[string]string{"X-Prophet-Token": tok})
	if resp := decodeResp(t, rec); resp.Code == 0 || resp.Msg != "请求格式错误" {
		t.Fatalf("非法 JSON 应报错: %+v", resp)
	}
}

func TestQueryHorseHandler(t *testing.T) {
	b := defaultFakeBackend()
	b.cur = &model.Summoner{SummonerId: 7, GameName: "self", TagLine: "0001"}
	b.scoreFn = func(_ context.Context, s model.Summoner) (float64, [][3]int, error) {
		if s.SummonerId != 7 {
			return 0, nil, errors.New("unexpected summoner")
		}
		return 150, [][3]int{{1, 2, 3}, {4, 5, 6}}, nil
	}
	_, h := newHandlerTestServer(t, b)

	rec := doRequest(h, http.MethodGet, "/api/v1/horse/query", "", nil)
	var out struct {
		Code int         `json:"code"`
		Data HorseResult `json:"data"`
	}
	if err := jsonx.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("解析响应失败: %v, body=%s", err, rec.Body.String())
	}
	if out.Code != 0 || out.Data.Score != 150 || len(out.Data.CurrKDA) != 2 || out.Data.Horse == "" {
		t.Fatalf("查询当前召唤师结果异常: %+v", out)
	}

	// 未查询到召唤师
	rec = doRequest(h, http.MethodPost, "/api/v1/horse/query", `{"summonerName":"nobody"}`, nil)
	if resp := decodeResp(t, rec); resp.Code == 0 || resp.Msg != "未查询到召唤师" {
		t.Fatalf("应提示未查询到召唤师: %+v", resp)
	}
}

func TestGenerateAndResolveAPIToken(t *testing.T) {
	a, b := generateAPIToken(), generateAPIToken()
	if len(a) != 64 || a == b {
		t.Fatalf("令牌生成异常: %q %q", a, b)
	}
	t.Setenv(config.APITokenEnv, "fixed-token")
	if got := resolveAPIToken(); got != "fixed-token" {
		t.Fatalf("环境变量未生效: %q", got)
	}
}

func TestClientConfAndVersionHandlers(t *testing.T) {
	b := defaultFakeBackend()
	_, h := newHandlerTestServer(t, b)
	for _, path := range []string{"/version", "/api/v1/app/info", "/api/v1/client/conf"} {
		rec := doRequest(h, http.MethodGet, path, "", nil)
		if rec.Code != http.StatusOK {
			t.Errorf("%s 状态码异常: %d", path, rec.Code)
		}
		if resp := decodeResp(t, rec); resp.Code != 0 {
			t.Errorf("%s 响应异常: %+v", path, resp)
		}
	}
}
