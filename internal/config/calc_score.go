package config

import "maps"

// RateItemConf 占比分档：[Limit 为占比下限(百分比)，ScoreConf 为 [击杀/助攻阈值, 加分]]。
type RateItemConf struct {
	Limit     float64      `json:"limit"`
	ScoreConf [][2]float64 `json:"scoreConf"`
}

// HorseScoreConf 马匹分档阈值。
type HorseScoreConf struct {
	Score float64 `json:"score"`
	Name  string  `json:"name"`
}

// CalcScoreConf 计分规则配置。数组顺序按「阈值从高到低」排列，由计分引擎负责校验。
type CalcScoreConf struct {
	Enabled            bool              `json:"enabled"`
	GameMinDuration    int               `json:"gameMinDuration"`
	AllowQueueIDList   []int             `json:"allowQueueIDList"`
	FirstBlood         [2]float64        `json:"firstBlood"`
	PentaKills         [1]float64        `json:"pentaKills"`
	QuadraKills        [1]float64        `json:"quadraKills"`
	TripleKills        [1]float64        `json:"tripleKills"`
	JoinTeamRateRank   [4]float64        `json:"joinTeamRate"`
	GoldEarnedRank     [4]float64        `json:"goldEarned"`
	HurtRank           [2]float64        `json:"hurtRank"`
	Money2hurtRateRank [2]float64        `json:"money2HurtRateRank"`
	VisionScoreRank    [2]float64        `json:"visionScoreRank"`
	MinionsKilled      [][2]float64      `json:"minionsKilled"`
	KillRate           []RateItemConf    `json:"killRate"`
	HurtRate           []RateItemConf    `json:"hurtRate"`
	AssistRate         []RateItemConf    `json:"assistRate"`
	AdjustKDA          [2]float64        `json:"adjustKDA"`
	Horse              [6]HorseScoreConf `json:"horse"`
	MergeMsg           bool              `json:"mergeMsg"`
	StrReplaceMap      map[string]string `json:"strReplaceMap"`
}

// DefaultCalcScoreConf 返回默认计分规则（深拷贝）。
func DefaultCalcScoreConf() CalcScoreConf {
	return CalcScoreConf{
		Enabled:         true,
		GameMinDuration: 900,
		// 匹配/排位/大乱斗/斗魂竞技场 + 经典模式 5v5（4300/4310）+ 海克斯大乱斗（2400/2401/2403/2405，含经典海斗 2450）。
		// 海克斯大乱斗锦标赛（2410）与自定义（3240/3270/3280）、经典人机/自定义不在此列。
		AllowQueueIDList:   []int{430, 420, 450, 440, 1700, 4300, 4310, 2400, 2401, 2403, 2405, 2450},
		FirstBlood:         [2]float64{10, 5},
		PentaKills:         [1]float64{20},
		QuadraKills:        [1]float64{10},
		TripleKills:        [1]float64{5},
		JoinTeamRateRank:   [4]float64{10, 5, 5, 10},
		GoldEarnedRank:     [4]float64{10, 5, 5, 10},
		HurtRank:           [2]float64{10, 5},
		Money2hurtRateRank: [2]float64{10, 5},
		VisionScoreRank:    [2]float64{10, 5},
		MinionsKilled: [][2]float64{
			{10, 20},
			{9, 10},
			{8, 5},
		},
		KillRate: []RateItemConf{
			{Limit: 50, ScoreConf: [][2]float64{{15, 40}, {10, 20}, {5, 10}}},
			{Limit: 40, ScoreConf: [][2]float64{{15, 20}, {10, 10}, {5, 5}}},
		},
		HurtRate: []RateItemConf{
			{Limit: 40, ScoreConf: [][2]float64{{15, 40}, {10, 20}, {5, 10}}},
			{Limit: 30, ScoreConf: [][2]float64{{15, 20}, {10, 10}, {5, 5}}},
		},
		AssistRate: []RateItemConf{
			{Limit: 50, ScoreConf: [][2]float64{{20, 30}, {18, 25}, {15, 20}, {10, 10}, {5, 5}}},
			{Limit: 40, ScoreConf: [][2]float64{{20, 15}, {15, 10}, {10, 5}, {5, 3}}},
		},
		AdjustKDA: [2]float64{2, 5},
		Horse: [6]HorseScoreConf{
			{Score: 180, Name: "通天代"},
			{Score: 150, Name: "小代"},
			{Score: 125, Name: "上等马"},
			{Score: 105, Name: "中等马"},
			{Score: 95, Name: "下等马"},
			{Score: 0.0001, Name: "牛马"},
		},
		MergeMsg: false,
		StrReplaceMap: map[string]string{
			"0": "𝟘", "1": "𝟙", "2": "𝟚", "3": "𝟛", "4": "𝟜",
			"5": "𝟝", "6": "𝟞", "7": "𝟟", "8": "𝟠", "9": "𝟡",
			"马": "⾺",
		},
	}
}

// Clone 深拷贝计分配置。
func (c CalcScoreConf) Clone() CalcScoreConf {
	out := c
	out.AllowQueueIDList = append([]int(nil), c.AllowQueueIDList...)
	out.MinionsKilled = append([][2]float64(nil), c.MinionsKilled...)
	out.KillRate = cloneRateItems(c.KillRate)
	out.HurtRate = cloneRateItems(c.HurtRate)
	out.AssistRate = cloneRateItems(c.AssistRate)
	if c.StrReplaceMap != nil {
		out.StrReplaceMap = make(map[string]string, len(c.StrReplaceMap))
		maps.Copy(out.StrReplaceMap, c.StrReplaceMap)
	}
	return out
}

func cloneRateItems(items []RateItemConf) []RateItemConf {
	out := make([]RateItemConf, len(items))
	for i, it := range items {
		out[i] = RateItemConf{
			Limit:     it.Limit,
			ScoreConf: append([][2]float64(nil), it.ScoreConf...),
		}
	}
	return out
}
