// Package server 提供 HTTP 接口层，依赖 Backend 接口与业务解耦。
package server

import (
	"github.com/real-web-world/hh-lol-prophet/internal/jsonx"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	appProj "github.com/real-web-world/hh-lol-prophet"
	"github.com/real-web-world/hh-lol-prophet/internal/config"
	"github.com/real-web-world/hh-lol-prophet/internal/lcu/model"
	"github.com/real-web-world/hh-lol-prophet/internal/score"
)

// Server HTTP 服务封装。
type Server struct {
	cfg        config.Config
	backend    Backend
	l          *slog.Logger
	httpServer *http.Server
}

// New 创建 HTTP server 实例（尚未监听）。
func New(cfg config.Config, backend Backend, l *slog.Logger) *Server {
	s := &Server{cfg: cfg, backend: backend, l: l}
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
	mux.HandleFunc("/api/v1/client/conf/update", s.updateClientConf)
	mux.HandleFunc("/api/v1/horse/query", s.activeOnly(s.queryHorse))
	mux.HandleFunc("/api/v1/lcu/auth", s.activeOnly(s.getLcuAuth))
	mux.HandleFunc("/v1/lcu/proxy/{path...}", s.activeOnly(s.lcuProxy))
	if s.cfg.IsDebug() {
		mux.HandleFunc("/test", func(w http.ResponseWriter, r *http.Request) {
			commonData(w, "dev")
		})
	}
}

// HTTPServer 返回底层 http.Server。
func (s *Server) HTTPServer() *http.Server { return s.httpServer }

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
