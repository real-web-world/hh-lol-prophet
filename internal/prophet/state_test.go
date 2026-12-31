package prophet

import (
	"testing"

	"github.com/real-web-world/hh-lol-prophet/internal/config"
	"github.com/real-web-world/hh-lol-prophet/internal/score"
)

func TestStateUpdateClientConf(t *testing.T) {
	cfg := config.DefaultConfig()
	st := newState(cfg, score.NewEngine(cfg.App.CalcScore))
	before := st.ClientConf()

	enabled := true
	got, err := st.UpdateClientConf(config.UpdateClientUserConfReq{AutoAcceptGame: &enabled})
	if err != nil || !got.AutoAcceptGame || !st.ClientConf().AutoAcceptGame {
		t.Fatalf("更新配置失败: got=%+v err=%v", got, err)
	}
	if before.AutoAcceptGame {
		t.Fatal("原配置不应被修改")
	}

	// 非法更新应失败且不修改状态
	emptyNames := [6]string{}
	if _, err := st.UpdateClientConf(config.UpdateClientUserConfReq{HorseNameConf: &emptyNames}); err == nil {
		t.Fatal("空马匹名称应校验失败")
	}
	if !st.ClientConf().AutoAcceptGame {
		t.Fatal("失败的更新不应污染已有配置")
	}
	if st.ClientConf().HorseNameConf[0] == "" {
		t.Fatal("失败的更新不应清空马匹名称")
	}
}

func TestStateSetActiveAndGameState(t *testing.T) {
	cfg := config.DefaultConfig()
	st := newState(cfg, score.NewEngine(cfg.App.CalcScore))
	if st.IsActive() || st.GameState() != "" {
		t.Fatal("初始状态异常")
	}
	st.SetActive(true, nil, nil)
	st.SetGameState(GameStateChampSelect)
	if !st.IsActive() || st.GameState() != GameStateChampSelect {
		t.Fatal("状态更新未生效")
	}
	st.SetActive(false, nil, nil)
	if st.IsActive() {
		t.Fatal("SetActive(false) 未生效")
	}
}
