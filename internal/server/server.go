// Package server 提供 HTTP 接口层，依赖 Backend 接口与业务解耦。
package server

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"time"

	appProj "github.com/real-web-world/hh-lol-prophet"
	"github.com/real-web-world/hh-lol-prophet/internal/config"
	"github.com/real-web-world/hh-lol-prophet/internal/jsonx"
	"github.com/real-web-world/hh-lol-prophet/internal/lcu/model"
	"github.com/real-web-world/hh-lol-prophet/internal/score"
)

// Server HTTP 服务封装。
type Server struct {
	cfg        config.Config
	backend    Backend
	l          *slog.Logger
	apiToken   string
	httpServer *http.Server
	ln         net.Listener
}

// New 创建 HTTP server 实例（尚未监听）。
func New(cfg config.Config, backend Backend, l *slog.Logger) *Server {
	s := &Server{cfg: cfg, backend: backend, l: l, apiToken: resolveAPIToken()}
	mux := http.NewServeMux()
	s.registerRoutes(mux)
	s.httpServer = &http.Server{
		Addr:                cfg.App.HttpServer.Addr,
		Handler:             globalMiddleware(l, mux),
		ReadTimeout:         10 * time.Second,
		WriteTimeout:        60 * time.Second,
		IdleTimeout:         120 * time.Second,
		MaxHeaderBytes:      16 * 1024,
		MaxHeaderValueCount: http.DefaultMaxHeaderValueCount,
	}
	return s
}

func (s *Server) registerRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/version", s.showVersion)
	mux.HandleFunc("/api/v1/app/info", s.getAppInfo)
	mux.HandleFunc("/api/v1/client/conf", s.getClientConf)
	mux.HandleFunc("/api/v1/client/conf/update", s.sensitive(s.updateClientConf))
	mux.HandleFunc("/api/v1/horse/query", s.activeOnly(s.queryHorse))
	mux.HandleFunc("/api/v1/lcu/auth", s.sensitive(s.activeOnly(s.getLcuAuth)))
	mux.HandleFunc("/v1/lcu/proxy/{path...}", s.sensitive(s.activeOnly(s.lcuProxy)))
	if s.cfg.IsDebug() {
		mux.HandleFunc("/test", func(w http.ResponseWriter, r *http.Request) {
			commonData(w, "dev")
		})
	}
}

// HTTPServer 返回底层 http.Server。
func (s *Server) HTTPServer() *http.Server { return s.httpServer }

// Listen 绑定监听地址但不开始处理请求，尽早暴露端口占用等错误，
// 并保证调用方在打开窗口/浏览器前本地接口已就绪，避免首屏白屏或请求失败。
func (s *Server) Listen() error {
	if s.ln != nil {
		return nil
	}
	ln, err := net.Listen("tcp", s.httpServer.Addr)
	if err != nil {
		return fmt.Errorf("监听 %s 失败: %w", s.httpServer.Addr, err)
	}
	s.ln = ln
	return nil
}

// Serve 在已绑定的监听上处理 HTTP 请求，直到服务关闭；未调用 Listen 时自动绑定。
func (s *Server) Serve() error {
	if s.ln == nil {
		if err := s.Listen(); err != nil {
			return err
		}
	}
	err := s.httpServer.Serve(s.ln)
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

// Addr 返回实际监听地址；未监听时为配置地址。
func (s *Server) Addr() string {
	if s.ln != nil {
		return s.ln.Addr().String()
	}
	return s.httpServer.Addr
}

// APIToken 返回本地敏感接口使用的访问令牌。
func (s *Server) APIToken() string { return s.apiToken }

func (s *Server) showVersion(w http.ResponseWriter, r *http.Request) {
	commonData(w, map[string]any{
		"version":   appProj.APPVersion,
		"commit":    appProj.Commit,
		"buildTime": appProj.BuildTime,
		"buildUser": appProj.BuildUser,
	})
}

func (s *Server) getAppInfo(w http.ResponseWriter, r *http.Request) {
	commonData(w, map[string]any{
		"appName":      s.cfg.App.AppName,
		"websiteTitle": s.cfg.App.WebsiteTitle,
		"version":      appProj.APPVersion,
	})
}

func (s *Server) getClientConf(w http.ResponseWriter, r *http.Request) {
	commonData(w, s.backend.ClientConf())
}

func (s *Server) updateClientConf(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 64*1024))
	if err != nil {
		commonError(w, "读取请求体失败")
		return
	}
	var req config.UpdateClientUserConfReq
	if err := jsonx.Unmarshal(body, &req); err != nil {
		commonError(w, "请求格式错误")
		return
	}
	updated, err := s.backend.UpdateClientConf(r.Context(), req)
	if err != nil {
		s.l.Debug("更新用户配置失败", slog.Any("err", err))
		commonError(w, "更新配置失败: "+err.Error())
		return
	}
	commonData(w, updated)
}

func (s *Server) queryHorse(w http.ResponseWriter, r *http.Request) {
	var req struct {
		SummonerName string `json:"summonerName"`
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 16*1024))
	if err != nil {
		commonError(w, "读取请求体失败")
		return
	}
	if len(body) > 0 {
		if err := jsonx.Unmarshal(body, &req); err != nil {
			commonError(w, "请求格式错误")
			return
		}
	}
	var summoner model.Summoner
	if name := strings.TrimSpace(req.SummonerName); name == "" {
		cur := s.backend.ConvertCurrentSummoner()
		if cur == nil {
			commonError(w, "系统错误")
			return
		}
		summoner = *cur
	} else {
		info, err := s.backend.QuerySummonerByName(r.Context(), name)
		if err != nil || info.SummonerId <= 0 {
			commonError(w, "未查询到召唤师")
			return
		}
		summoner = *info
	}
	val, kda, err := s.backend.GetUserScore(r.Context(), summoner)
	if err != nil {
		commonError(w, err.Error())
		return
	}
	cfg := s.backend.ScoreConf()
	clientCfg := s.backend.ClientConf()
	horse, _ := score.Horse(val, cfg.Horse, clientCfg.HorseNameConf)
	commonData(w, HorseResult{Score: val, CurrKDA: kda, Horse: horse})
}

func (s *Server) getLcuAuth(w http.ResponseWriter, r *http.Request) {
	port, token, err := s.backend.LcuAuth()
	if err != nil {
		commonError(w, err.Error())
		return
	}
	commonData(w, map[string]any{"port": port, "token": token})
}

func (s *Server) lcuProxy(w http.ResponseWriter, r *http.Request) {
	proxy, err := s.backend.LcuProxy()
	if err != nil {
		commonError(w, "反向代理未初始化")
		return
	}
	path := r.PathValue("path")
	r.URL.Path = "/" + path
	proxy.ServeHTTP(w, r)
}
