package prophet

import (
	"sync"

	"github.com/real-web-world/hh-lol-prophet/internal/config"
	"github.com/real-web-world/hh-lol-prophet/internal/lcu"
	"github.com/real-web-world/hh-lol-prophet/internal/lcu/model"
	"github.com/real-web-world/hh-lol-prophet/internal/score"
)

// GameState 游戏流程状态。
type GameState string

const (
	GameStateNone        GameState = "none"
	GameStateChampSelect GameState = "champSelect"
	GameStateReadyCheck  GameState = "ReadyCheck"
	GameStateInGame      GameState = "inGame"
	GameStateOther       GameState = "other"
	GameStateMatchmaking GameState = "Matchmaking"
)

// runtimeState 受 mu 保护的运行时状态，集中管理以消除竞态。
type runtimeState struct {
	lcuActive    bool
	gameState    GameState
	client       *lcu.Client
	currSummoner *model.SummonerProfileData
	clientCfg    config.ClientUserConf
	scoreEngine  *score.Engine
}

// State 对外提供并发安全的只读状态访问。
type State struct {
	mu    sync.RWMutex
	state runtimeState
}

func newState(cfg config.Config, engine *score.Engine) *State {
	return &State{
		state: runtimeState{
			clientCfg:   cfg.Client,
			scoreEngine: engine,
		},
	}
}

func (s *State) IsActive() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.state.lcuActive
}

func (s *State) GameState() GameState {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.state.gameState
}

func (s *State) Client() *lcu.Client {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.state.client
}

func (s *State) CurrentSummoner() *model.SummonerProfileData {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.state.currSummoner
}

func (s *State) ClientConf() config.ClientUserConf {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.state.clientCfg
}

func (s *State) ScoreConf() config.CalcScoreConf {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.state.scoreEngine.Config()
}

func (s *State) SetActive(active bool, client *lcu.Client, summoner *model.SummonerProfileData) {
	s.mu.Lock()
	s.state.lcuActive = active
	s.state.client = client
	s.state.currSummoner = summoner
	s.mu.Unlock()
}

func (s *State) SetSummoner(summoner *model.SummonerProfileData) {
	s.mu.Lock()
	s.state.currSummoner = summoner
	s.mu.Unlock()
}

func (s *State) SetGameState(st GameState) {
	s.mu.Lock()
	s.state.gameState = st
	s.mu.Unlock()
}

// UpdateClientConf 应用增量更新，返回新配置；校验失败时不修改状态。
func (s *State) UpdateClientConf(req config.UpdateClientUserConfReq) (config.ClientUserConf, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	updated := s.state.clientCfg.Apply(req)
	if err := updated.Validate(); err != nil {
		return s.state.clientCfg, err
	}
	s.state.clientCfg = updated
	return updated, nil
}

// SetScoreConf 替换计分引擎配置。
func (s *State) SetScoreConf(cfg config.CalcScoreConf) {
	s.mu.Lock()
	s.state.scoreEngine.SetConfig(cfg)
	s.mu.Unlock()
}

// ScoreEngine 返回计分引擎指针（Engine 自身线程安全，配置通过 Clone 读取）。
func (s *State) ScoreEngine() *score.Engine {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.state.scoreEngine
}
