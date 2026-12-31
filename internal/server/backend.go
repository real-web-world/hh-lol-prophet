package server

import (
	"context"
	"net/http"

	"github.com/real-web-world/hh-lol-prophet/internal/config"
	"github.com/real-web-world/hh-lol-prophet/internal/lcu/model"
)

// HorseResult 马匹查询结果。
type HorseResult struct {
	Score   float64  `json:"score"`
	CurrKDA [][3]int `json:"currKDA"`
	Horse   string   `json:"horse"`
}

// Backend HTTP 层依赖的业务抽象，避免直接依赖 prophet 具体实现。
type Backend interface {
	IsActive() bool
	ClientConf() config.ClientUserConf
	ScoreConf() config.CalcScoreConf
	UpdateClientConf(ctx context.Context, req config.UpdateClientUserConfReq) (config.ClientUserConf, error)
	GetUserScore(ctx context.Context, summoner model.Summoner) (float64, [][3]int, error)
	QuerySummonerByName(ctx context.Context, name string) (*model.Summoner, error)
	ConvertCurrentSummoner() *model.Summoner
	LcuAuth() (int, string, error)
	LcuProxy() (http.Handler, error)
}
