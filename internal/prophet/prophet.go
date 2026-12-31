// Package prophet 负责业务编排：监控 LCU 事件、计算马匹、自动接受/Ban/Pick 与消息推送。
package prophet

import (
	"context"
	"log/slog"

	"github.com/real-web-world/hh-lol-prophet/internal/config"
	"github.com/real-web-world/hh-lol-prophet/internal/score"
)

// Prophet 核心业务编排器。
type Prophet struct {
	*State
	cfg          config.Config
	l            *slog.Logger
	saveClientFn func(config.ClientUserConf) error
}

// New 创建 Prophet，由外部注入配置、计分引擎与持久化回调。
func New(cfg config.Config, engine *score.Engine, l *slog.Logger,
	saveClientFn func(config.ClientUserConf) error,
) *Prophet {
	return &Prophet{
		State:        newState(cfg, engine),
		cfg:          cfg,
		l:            l,
		saveClientFn: saveClientFn,
	}
}

// Run 启动后台监控，直到 ctx 取消后优雅退出。
func (p *Prophet) Run(ctx context.Context) error {
	go p.monitor(ctx)
	<-ctx.Done()
	p.SetActive(false, nil, nil)
	return nil
}

// UpdateClientConf 更新用户配置并持久化。
func (p *Prophet) UpdateClientConf(ctx context.Context, req config.UpdateClientUserConfReq) (config.ClientUserConf, error) {
	updated, err := p.State.UpdateClientConf(req)
	if err != nil {
		return updated, err
	}
	if p.saveClientFn != nil {
		if err := p.saveClientFn(updated); err != nil {
			p.l.Warn("保存用户配置失败", slog.Any("err", err))
			return updated, err
		}
	}
	return updated, nil
}
