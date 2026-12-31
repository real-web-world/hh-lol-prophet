package bootstrap

import (
	"context"
	"errors"
	"net/http"
	"sync"

	"github.com/real-web-world/hh-lol-prophet/internal/config"
	"github.com/real-web-world/hh-lol-prophet/internal/lcu"
	"github.com/real-web-world/hh-lol-prophet/internal/lcu/model"
	"github.com/real-web-world/hh-lol-prophet/internal/prophet"
	"github.com/real-web-world/hh-lol-prophet/internal/server"
)

// backendAdapter 将 prophet 适配为 server.Backend 接口。
type backendAdapter struct {
	p         *prophet.Prophet
	mu        sync.Mutex
	cachedCli *lcu.Client
	cachedPrx http.Handler
}

func newBackendAdapter(p *prophet.Prophet) *backendAdapter {
	return &backendAdapter{p: p}
}

func (b *backendAdapter) IsActive() bool                    { return b.p.IsActive() }
func (b *backendAdapter) ClientConf() config.ClientUserConf { return b.p.ClientConf() }
func (b *backendAdapter) ScoreConf() config.CalcScoreConf   { return b.p.ScoreConf() }

func (b *backendAdapter) UpdateClientConf(ctx context.Context, req config.UpdateClientUserConfReq) (config.ClientUserConf, error) {
	return b.p.UpdateClientConf(ctx, req)
}

func (b *backendAdapter) GetUserScore(ctx context.Context, summoner model.Summoner) (float64, [][3]int, error) {
	res, err := b.p.GetUserScore(ctx, summoner)
	if err != nil {
		return 0, nil, err
	}
	return res.Score, res.CurrKDA, nil
}

func (b *backendAdapter) QuerySummonerByName(ctx context.Context, name string) (*model.Summoner, error) {
	cli := b.p.Client()
	if cli == nil {
		return nil, errors.New("LCU 客户端未就绪")
	}
	return cli.QuerySummonerByName(ctx, name)
}

func (b *backendAdapter) ConvertCurrentSummoner() *model.Summoner {
	cur := b.p.CurrentSummoner()
	if cur == nil {
		return nil
	}
	return &model.Summoner{
		SummonerId:  cur.SummonerId,
		GameName:    cur.GameName,
		TagLine:     cur.GameTag,
		DisplayName: cur.Name,
		Puuid:       cur.Puuid,
	}
}

func (b *backendAdapter) LcuAuth() (int, string, error) {
	cli := b.p.Client()
	if cli == nil {
		return 0, "", errors.New("LCU 客户端未就绪")
	}
	return cli.Port(), cli.Token(), nil
}

func (b *backendAdapter) LcuProxy() (http.Handler, error) {
	cli := b.p.Client()
	if cli == nil {
		return nil, errors.New("LCU 客户端未就绪")
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.cachedCli == cli && b.cachedPrx != nil {
		return b.cachedPrx, nil
	}
	prx, err := lcu.NewReverseProxy(cli)
	if err != nil {
		return nil, err
	}
	b.cachedCli = cli
	b.cachedPrx = prx
	return prx, nil
}

var _ server.Backend = (*backendAdapter)(nil)
