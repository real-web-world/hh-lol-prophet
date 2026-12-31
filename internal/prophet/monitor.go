package prophet

import (
	"context"
	"errors"
	"github.com/real-web-world/hh-lol-prophet/internal/jsonx"
	"log/slog"
	"time"

	"github.com/real-web-world/hh-lol-prophet/internal/lcu"
	"github.com/real-web-world/hh-lol-prophet/internal/lcu/model"
	"github.com/real-web-world/hh-lol-prophet/internal/platform"
)

const (
	evtGameFlowChanged  = "/lol-gameflow/v1/gameflow-phase"
	evtChampSelectEvent = "/lol-champ-select/v1/session"

	// monitorIdleInterval 未发现 LOL 进程时的轮询间隔：降低空闲时的唤醒次数与 CPU 占用。
	monitorIdleInterval = 3 * time.Second
	// monitorRetryInterval 已发现 LOL 进程但尚未连上/连接断开后的重连间隔：保证尽快恢复事件监听。
	monitorRetryInterval = time.Second
)

func (p *Prophet) monitor(ctx context.Context) {
	timer := time.NewTimer(monitorIdleInterval)
	timer.Stop()
	defer timer.Stop()
	for {
		if ctx.Err() != nil {
			return
		}
		wait := monitorRetryInterval
		if !p.IsActive() {
			if err := p.connectAndWatch(ctx); err != nil {
				if errors.Is(err, platform.ErrLolProcessNotFound) {
					wait = monitorIdleInterval
				} else if !errors.Is(err, context.Canceled) {
					p.l.Debug("LCU 监控重连", slog.Any("err", err))
				}
			}
		}
		timer.Reset(wait)
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}
	}
}

func (p *Prophet) connectAndWatch(ctx context.Context) error {
	port, token, err := platform.GetLolClientApiInfo()
	if err != nil {
		return err
	}
	client := lcu.NewClient(port, token)
	// 断开后主动关闭空闲连接，避免反复重连堆积连接与后台读写协程。
	defer client.HTTPClient().CloseIdleConnections()
	summoner, err := client.GetSummonerProfile(ctx)
	if err != nil {
		return err
	}
	events := lcu.NewEventClient(port, token)
	if err := events.Connect(ctx); err != nil {
		return err
	}
	defer func() { _ = events.Close() }()

	p.SetActive(true, client, summoner)
	p.l.Info("已连接 LCU", slog.Int("port", port))
	defer p.SetActive(false, nil, nil)

	for {
		ev, err := events.ReadEvent(ctx)
		if err != nil {
			return err
		}
		switch ev.URI {
		case evtGameFlowChanged:
			var phase model.GameFlow
			if err := jsonx.Unmarshal(ev.Data, &phase); err == nil {
				p.onGameFlowUpdate(ctx, phase)
			}
		case evtChampSelectEvent:
			var session model.ChampSelectSessionInfo
			if err := jsonx.Unmarshal(ev.Data, &session); err != nil {
				continue
			}
			go func() {
				if err := p.onChampSelectSessionUpdate(ctx, &session); err != nil {
					p.l.Debug("处理选人会话失败", slog.Any("err", err))
				}
			}()
		}
	}
}

func (p *Prophet) onGameFlowUpdate(ctx context.Context, phase model.GameFlow) {
	p.l.Debug("游戏状态切换", slog.String("phase", string(phase)))
	switch phase {
	case model.GameFlowChampionSelect:
		p.SetGameState(GameStateChampSelect)
		p.l.Info("进入英雄选择阶段，正在计算用户分数")
		go p.championSelectStart(ctx)
	case model.GameFlowNone:
		p.SetGameState(GameStateNone)
	case model.GameFlowMatchmaking:
		p.SetGameState(GameStateMatchmaking)
	case model.GameFlowInProgress:
		p.SetGameState(GameStateInGame)
		go p.calcEnemyTeamScore(ctx)
	case model.GameFlowReadyCheck:
		p.SetGameState(GameStateReadyCheck)
		if p.ClientConf().AutoAcceptGame {
			go func() {
				if c := p.Client(); c != nil {
					_ = c.AcceptGame(ctx)
				}
			}()
		}
	default:
		p.SetGameState(GameStateOther)
	}
}
