package score

import (
	"testing"
	"time"

	"github.com/real-web-world/hh-lol-prophet/internal/config"
	"github.com/real-web-world/hh-lol-prophet/internal/lcu/model"
)

const testSummonerID = int64(1001)

// cleanConfig 关闭所有加分项，便于逐条隔离测试单个规则。
func cleanConfig() config.CalcScoreConf {
	cfg := config.DefaultCalcScoreConf()
	cfg.FirstBlood = [2]float64{}
	cfg.PentaKills = [1]float64{}
	cfg.QuadraKills = [1]float64{}
	cfg.TripleKills = [1]float64{}
	cfg.JoinTeamRateRank = [4]float64{}
	cfg.GoldEarnedRank = [4]float64{}
	cfg.HurtRank = [2]float64{}
	cfg.Money2hurtRateRank = [2]float64{}
	cfg.VisionScoreRank = [2]float64{}
	cfg.MinionsKilled = nil
	cfg.KillRate = nil
	cfg.HurtRate = nil
	cfg.AssistRate = nil
	cfg.AdjustKDA = [2]float64{0, 0} // 第二项为 0 关闭微调，便于隔离单条规则
	return cfg
}

// makeSummary 构造 5v5 对局，目标玩家固定为 participantId=1，队伍 100。
func makeSummary(mutate func(user *model.Participant, others []*model.Participant)) model.GameSummary {
	s := model.GameSummary{GameDuration: 900}
	for i := 1; i <= 10; i++ {
		p := model.Participant{ParticipantId: i, TeamId: model.TeamIDBlue}
		if i > 5 {
			p.TeamId = model.TeamIDRed
		}
		s.Participants = append(s.Participants, p)
	}
	s.ParticipantIdentities = append(s.ParticipantIdentities, struct {
		ParticipantId int                     `json:"participantId"`
		Player        model.ParticipantPlayer `json:"player"`
	}{ParticipantId: 1, Player: model.ParticipantPlayer{SummonerId: testSummonerID, Puuid: "puuid-1"}})

	user := &s.Participants[0]
	var others []*model.Participant
	for i := 1; i < 5; i++ {
		others = append(others, &s.Participants[i])
	}
	if mutate != nil {
		mutate(user, others)
	}
	return s
}

func TestAssistRateUsesAssists(t *testing.T) {
	cfg := cleanConfig()
	cfg.AssistRate = []config.RateItemConf{
		{Limit: 50, ScoreConf: [][2]float64{{5, 7}}},
	}
	// 目标玩家助攻 6、击杀 0：助攻占比 100% > 50%，助攻数 6 > 5，应得 7 分。
	// 队友助攻全 0，保证其他项不干扰。
	s := makeSummary(func(user *model.Participant, others []*model.Participant) {
		user.Stats.Assists = 6
	})
	got, err := NewEngine(cfg).ScoreGame(PlayerIdentity{SummonerID: testSummonerID}, s)
	if err != nil {
		t.Fatal(err)
	}
	want := DefaultScore + 7
	if got != want {
		t.Fatalf("助攻占比规则应得 %.2f，实际 %.2f", want, got)
	}
}

func TestKillRatePercentComparison(t *testing.T) {
	cfg := cleanConfig()
	cfg.KillRate = []config.RateItemConf{
		{Limit: 50, ScoreConf: [][2]float64{{5, 10}}},
	}
	// 目标玩家击杀 6、队友各 0：击杀占比 100% > 50%，应得 10 分。
	s := makeSummary(func(user *model.Participant, others []*model.Participant) {
		user.Stats.Kills = 6
	})
	got, err := NewEngine(cfg).ScoreGame(PlayerIdentity{SummonerID: testSummonerID}, s)
	if err != nil {
		t.Fatal(err)
	}
	if want := DefaultScore + 10; got != want {
		t.Fatalf("击杀占比规则应得 %.2f，实际 %.2f", want, got)
	}
}

func TestMinionsUsesFloatDivision(t *testing.T) {
	cfg := cleanConfig()
	cfg.MinionsKilled = [][2]float64{{10, 20}, {9, 10}, {8, 5}}
	// 899 秒 = 14.983 分钟；140 刀 / 14.983 = 9.34，应命中 9 档得 10 分。
	// 若用整数除法会被算成 140/14=10 而误得 20 分。
	s := makeSummary(func(user *model.Participant, others []*model.Participant) {
		user.Stats.TotalMinionsKilled = 140
	})
	s.GameDuration = 899
	got, err := NewEngine(cfg).ScoreGame(PlayerIdentity{SummonerID: testSummonerID}, s)
	if err != nil {
		t.Fatal(err)
	}
	if want := DefaultScore + 10; got != want {
		t.Fatalf("补兵规则应得 %.2f，实际 %.2f", want, got)
	}
}

func TestMinionsZeroDurationNoPanic(t *testing.T) {
	cfg := cleanConfig()
	s := makeSummary(nil)
	s.GameDuration = 0
	if _, err := NewEngine(cfg).ScoreGame(PlayerIdentity{SummonerID: testSummonerID}, s); err != nil {
		t.Fatalf("零时长不应报错: %v", err)
	}
}

func TestKDAAdjustZeroDeaths(t *testing.T) {
	cfg := cleanConfig()
	cfg.AdjustKDA = [2]float64{2, 5}
	// K=3, A=1, D=0, 参团率=(3+1)/4=1 => (3+1)/1 - 2 + (3-0)/5*1 = 2.6
	s := makeSummary(func(user *model.Participant, others []*model.Participant) {
		user.Stats.Kills = 3
		user.Stats.Assists = 1
		others[0].Stats.Kills = 1
	})
	got, err := NewEngine(cfg).ScoreGame(PlayerIdentity{SummonerID: testSummonerID}, s)
	if err != nil {
		t.Fatal(err)
	}
	want := DefaultScore + 2.6
	if got < want-1e-9 || got > want+1e-9 {
		t.Fatalf("微调应得 %.2f，实际 %.2f", want, got)
	}
}

func TestScoreGameMatchesByPUUID(t *testing.T) {
	cfg := cleanConfig()
	cfg.AssistRate = []config.RateItemConf{
		{Limit: 50, ScoreConf: [][2]float64{{5, 7}}},
	}
	s := makeSummary(func(user *model.Participant, others []*model.Participant) {
		user.Stats.Assists = 6
	})
	engine := NewEngine(cfg)
	byID, err := engine.ScoreGame(PlayerIdentity{SummonerID: testSummonerID}, s)
	if err != nil {
		t.Fatal(err)
	}
	// 经典模式等场景下 summonerId 可能缺失/变化，按 puuid 兜底定位
	byPUUID, err := engine.ScoreGame(PlayerIdentity{PUUID: "puuid-1"}, s)
	if err != nil {
		t.Fatalf("按 puuid 定位失败: %v", err)
	}
	if byPUUID != byID {
		t.Fatalf("按 puuid 计分应一致，期望 %.2f，实际 %.2f", byID, byPUUID)
	}
}

func TestScoreGameUnknownUserWithMultipleParticipants(t *testing.T) {
	s := makeSummary(nil)
	if _, err := NewEngine(cleanConfig()).ScoreGame(PlayerIdentity{SummonerID: 999, PUUID: "unknown"}, s); err == nil {
		t.Fatal("多人对局中无法定位目标玩家应返回错误")
	}
}

func TestScoreGameSingleParticipantFallbackSkipsTeamRules(t *testing.T) {
	cfg := cleanConfig()
	cfg.JoinTeamRateRank = [4]float64{10, 5, 5, 10}
	cfg.GoldEarnedRank = [4]float64{10, 5, 5, 10}
	cfg.HurtRank = [2]float64{10, 5}
	cfg.Money2hurtRateRank = [2]float64{10, 5}
	cfg.VisionScoreRank = [2]float64{10, 5}
	cfg.KillRate = []config.RateItemConf{{Limit: 50, ScoreConf: [][2]float64{{0, 10}}}}
	cfg.HurtRate = []config.RateItemConf{{Limit: 40, ScoreConf: [][2]float64{{0, 10}}}}
	cfg.AssistRate = []config.RateItemConf{{Limit: 50, ScoreConf: [][2]float64{{0, 10}}}}

	// 仅返回本人参与者且无身份信息：应按唯一参与者计分，但不触发依赖队友的排名/占比加分
	s := model.GameSummary{
		GameDuration: 900,
		Participants: []model.Participant{{
			ParticipantId: 1,
			TeamId:        model.TeamIDBlue,
			Stats: model.ParticipantStats{
				Kills:                       1,
				GoldEarned:                  500,
				TotalDamageDealtToChampions: 1000,
				VisionScore:                 5,
			},
		}},
	}
	got, err := NewEngine(cfg).ScoreGame(PlayerIdentity{SummonerID: 42, PUUID: "missing"}, s)
	if err != nil {
		t.Fatalf("仅本人参与者应可计分: %v", err)
	}
	if got != DefaultScore {
		t.Fatalf("单参与者不应获得队内排名/占比加分，期望 %.2f，实际 %.2f", DefaultScore, got)
	}
}

func TestAggregateWeightAndEmptyGroup(t *testing.T) {
	now := time.Now()
	recent := now.Add(-time.Hour)
	older := now.Add(-48 * time.Hour)
	// 近 5 小时两局得分和为 0（有样本但总和为 0），旧战绩一局 100。
	// 期望 0.8*0 + 0.2*100 = 20；若错误地用 sum>0 判空会得到 100。
	got := Aggregate([]float64{-10, 10, 100}, []time.Time{recent, recent, older}, now)
	if want := 20.0; got < want-1e-9 || got > want+1e-9 {
		t.Fatalf("加权聚合应为 %.2f，实际 %.2f", want, got)
	}
	if got := Aggregate(nil, nil, now); got != DefaultScore {
		t.Fatalf("空战绩应返回默认分，实际 %.2f", got)
	}
}

func TestHorse(t *testing.T) {
	cfg := config.DefaultCalcScoreConf()
	names := config.DefaultClientUserConf().HorseNameConf
	cases := []struct {
		score float64
		want  string
	}{
		{190, "通天代"},
		{160, "小代"},
		{130, "上等马"},
		{110, "中等马"},
		{100, "下等马"},
		{0, "牛马"},
	}
	for _, tc := range cases {
		got, _ := Horse(tc.score, cfg.Horse, names)
		if got != tc.want {
			t.Errorf("score=%.0f 期望 %s，实际 %s", tc.score, tc.want, got)
		}
	}
}
