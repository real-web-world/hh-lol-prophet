// Package score 是纯计分引擎：只依赖配置与战绩数据，无 IO、无全局状态，便于单测。
package score

import (
	"errors"
	"sync"

	"github.com/real-web-world/hh-lol-prophet/internal/config"
	"github.com/real-web-world/hh-lol-prophet/internal/lcu/model"
)

const DefaultScore = 100.0

// PlayerIdentity 用于在 ParticipantIdentities 中定位目标玩家；SummonerID 与 PUUID 任一匹配即可。
type PlayerIdentity struct {
	SummonerID int64
	PUUID      string
}

func (id PlayerIdentity) matches(player model.ParticipantPlayer) bool {
	if id.SummonerID > 0 && player.SummonerId == id.SummonerID {
		return true
	}
	return id.PUUID != "" && player.Puuid == id.PUUID
}

// Engine 计分引擎，自身线程安全。
type Engine struct {
	mu  sync.RWMutex
	cfg config.CalcScoreConf
}

// NewEngine 创建计分引擎，内部持有配置的深拷贝。
func NewEngine(cfg config.CalcScoreConf) *Engine {
	return &Engine{cfg: cfg.Clone()}
}

// Config 返回配置的深拷贝。
func (e *Engine) Config() config.CalcScoreConf {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.cfg.Clone()
}

// SetConfig 替换配置（深拷贝）。
func (e *Engine) SetConfig(cfg config.CalcScoreConf) {
	cloned := cfg.Clone()
	e.mu.Lock()
	e.cfg = cloned
	e.mu.Unlock()
}

func (e *Engine) getConfig() config.CalcScoreConf {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.cfg.Clone()
}

// ScoreGame 计算单个玩家在单局中的得分。
func (e *Engine) ScoreGame(who PlayerIdentity, summary model.GameSummary) (float64, error) {
	var userParticipantID int
	for _, ident := range summary.ParticipantIdentities {
		if who.matches(ident.Player) {
			userParticipantID = ident.ParticipantId
			break
		}
	}
	// 经典模式等模式的对局详情可能仅返回本人参与者，此时直接采用唯一参与者，并跳过依赖队友的排名/占比规则。
	if userParticipantID == 0 && len(summary.Participants) == 1 {
		userParticipantID = summary.Participants[0].ParticipantId
	}
	if userParticipantID == 0 {
		return 0, errors.New("获取用户位置失败")
	}

	var userTeamID model.TeamID
	found := false
	for _, p := range summary.Participants {
		if p.ParticipantId == userParticipantID {
			userTeamID = p.TeamId
			found = true
			break
		}
	}
	if !found {
		return 0, errors.New("获取用户队伍id失败")
	}

	var (
		user        model.Participant
		teammates   []model.Participant
		totalKill   int
		totalAssist int
		totalHurt   int
		totalMoney  int
	)
	for _, p := range summary.Participants {
		if p.ParticipantId == userParticipantID {
			user = p
		}
		if p.TeamId != userTeamID {
			continue
		}
		teammates = append(teammates, p)
		totalKill += p.Stats.Kills
		totalAssist += p.Stats.Assists
		totalHurt += p.Stats.TotalDamageDealtToChampions
		totalMoney += p.Stats.GoldEarned
	}

	s := DefaultScore
	isSupport := user.Timeline.Lane == model.LaneBottom && user.Timeline.Role == model.ChampionRoleSupport
	ctx := gameContext{
		cfg:         e.getConfig(),
		user:        user,
		teammates:   teammates,
		totalKill:   totalKill,
		totalAssist: totalAssist,
		totalHurt:   totalHurt,
		totalMoney:  totalMoney,
		durationSec: summary.GameDuration,
		isSupport:   isSupport,
		hasTeam:     len(teammates) > 1,
	}

	s += scoreFirstBlood(ctx)
	s += scoreMultiKill(ctx)
	s += scoreRankRules(ctx)
	s += scoreMinions(ctx)
	s += scoreRateRules(ctx)
	s += scoreKDAAdjust(ctx)
	return s, nil
}
