package score

import (
	"github.com/real-web-world/hh-lol-prophet/internal/config"
	"github.com/real-web-world/hh-lol-prophet/internal/lcu/model"
)

type gameContext struct {
	cfg         config.CalcScoreConf
	user        model.Participant
	teammates   []model.Participant
	totalKill   int
	totalAssist int
	totalHurt   int
	totalMoney  int
	durationSec int
	isSupport   bool
	hasTeam     bool
}

// joinRate 参团率 (K+A)/团队总击杀；无队友数据或总击杀为 0 时返回 1。
func (c gameContext) joinRate() float64 {
	if !c.hasTeam || c.totalKill <= 0 {
		return 1
	}
	return float64(c.user.Stats.Kills+c.user.Stats.Assists) / float64(c.totalKill)
}

// rankOf 计算用户在队友中的名次（数值越大排名越靠前，严格大于才计入）。
func rankOf(value float64, teammates []model.Participant, extract func(model.Participant) float64) int {
	rank := 1
	for _, p := range teammates {
		if extract(p) > value {
			rank++
		}
	}
	return rank
}

func scoreFirstBlood(c gameContext) float64 {
	if c.user.Stats.FirstBloodKill {
		return c.cfg.FirstBlood[0]
	}
	if c.user.Stats.FirstBloodAssist {
		return c.cfg.FirstBlood[1]
	}
	return 0
}

func scoreMultiKill(c gameContext) float64 {
	switch {
	case c.user.Stats.PentaKills > 0:
		return c.cfg.PentaKills[0]
	case c.user.Stats.QuadraKills > 0:
		return c.cfg.QuadraKills[0]
	case c.user.Stats.TripleKills > 0:
		return c.cfg.TripleKills[0]
	default:
		return 0
	}
}

func scoreRankRules(c gameContext) float64 {
	if !c.hasTeam {
		return 0 // 仅返回本人参与者时无法计算队内排名
	}
	var total float64
	st := c.user.Stats

	// 参团率排名
	if c.totalKill > 0 {
		rate := func(p model.Participant) float64 {
			return float64(p.Stats.Kills+p.Stats.Assists) / float64(c.totalKill)
		}
		switch rankOf(rate(c.user), c.teammates, rate) {
		case 1:
			total += c.cfg.JoinTeamRateRank[0]
		case 2:
			total += c.cfg.JoinTeamRateRank[1]
		case 4:
			total -= c.cfg.JoinTeamRateRank[2]
		case 5:
			total -= c.cfg.JoinTeamRateRank[3]
		}
	}

	// 金钱排名（辅助不扣负分）
	if c.totalMoney > 0 {
		gold := func(p model.Participant) float64 { return float64(p.Stats.GoldEarned) }
		switch rankOf(gold(c.user), c.teammates, gold) {
		case 1:
			total += c.cfg.GoldEarnedRank[0]
		case 2:
			total += c.cfg.GoldEarnedRank[1]
		case 4:
			if !c.isSupport {
				total -= c.cfg.GoldEarnedRank[2]
			}
		case 5:
			if !c.isSupport {
				total -= c.cfg.GoldEarnedRank[3]
			}
		}
	}

	// 伤害排名
	if c.totalHurt > 0 {
		hurt := func(p model.Participant) float64 { return float64(p.Stats.TotalDamageDealtToChampions) }
		switch rankOf(hurt(c.user), c.teammates, hurt) {
		case 1:
			total += c.cfg.HurtRank[0]
		case 2:
			total += c.cfg.HurtRank[1]
		}
	}

	// 金钱转化伤害比排名（防除零）
	if c.totalMoney > 0 && c.totalHurt > 0 {
		rate := func(p model.Participant) float64 {
			gold := p.Stats.GoldEarned
			if gold <= 0 {
				return 0
			}
			return float64(p.Stats.TotalDamageDealtToChampions) / float64(gold)
		}
		switch rankOf(rate(c.user), c.teammates, rate) {
		case 1:
			total += c.cfg.Money2hurtRateRank[0]
		case 2:
			total += c.cfg.Money2hurtRateRank[1]
		}
	}

	// 视野得分排名
	vision := func(p model.Participant) float64 { return float64(p.Stats.VisionScore) }
	switch rankOf(vision(c.user), c.teammates, vision) {
	case 1:
		total += c.cfg.VisionScoreRank[0]
	case 2:
		total += c.cfg.VisionScoreRank[1]
	}

	_ = st
	return total
}

// scoreMinions 每分钟补兵分档（使用浮点除法，配置按阈值降序）。
func scoreMinions(c gameContext) float64 {
	if c.durationSec <= 0 {
		return 0
	}
	perMinute := float64(c.user.Stats.TotalMinionsKilled) / (float64(c.durationSec) / 60.0)
	for _, item := range c.cfg.MinionsKilled {
		if perMinute >= item[0] {
			return item[1]
		}
	}
	return 0
}

// scoreRateRules 击杀占比 / 伤害占比 / 助攻占比规则。
// 原实现将占比(0~1)与百分比阈值(50/40)直接比较导致规则永不生效，这里统一按百分比比较。
func scoreRateRules(c gameContext) float64 {
	if !c.hasTeam {
		return 0 // 仅返回本人参与者时占比恒为 100%，不参与评分
	}
	var total float64
	st := c.user.Stats

	if c.totalKill > 0 {
		killRatePct := float64(st.Kills) / float64(c.totalKill) * 100
		total += matchRate(c.cfg.KillRate, killRatePct, st.Kills)
	}
	if c.totalHurt > 0 {
		hurtRatePct := float64(st.TotalDamageDealtToChampions) / float64(c.totalHurt) * 100
		total += matchRate(c.cfg.HurtRate, hurtRatePct, st.Kills)
	}
	if c.totalAssist > 0 {
		assistRatePct := float64(st.Assists) / float64(c.totalAssist) * 100
		// 助攻占比按助攻数分档（修复原实现误用击杀数）
		total += matchRate(c.cfg.AssistRate, assistRatePct, st.Assists)
	}
	return total
}

func matchRate(items []config.RateItemConf, ratePct float64, count int) float64 {
	for _, item := range items {
		if ratePct > item.Limit {
			for _, tier := range item.ScoreConf {
				if float64(count) > tier[0] {
					return tier[1]
				}
			}
		}
	}
	return 0
}

// scoreKDAAdjust 微调：(k+a)/d - 2 + (k-d)/5 * 参团率。
// 死亡数为 0 时按 1 处理，两个分母口径一致；AdjustKDA[1] <= 0 表示关闭微调并避免除零。
func scoreKDAAdjust(c gameContext) float64 {
	if c.cfg.AdjustKDA[1] <= 0 {
		return 0
	}
	st := c.user.Stats
	d := st.Deaths
	if d == 0 {
		d = 1
	}
	base := float64(st.Kills+st.Assists)/float64(d) - c.cfg.AdjustKDA[0]
	delta := float64(st.Kills-st.Deaths) / c.cfg.AdjustKDA[1] * c.joinRate()
	return base + delta
}
