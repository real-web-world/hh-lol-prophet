package prophet

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/real-web-world/hh-lol-prophet/internal/lcu/model"
	"github.com/real-web-world/hh-lol-prophet/internal/platform"
	"github.com/real-web-world/hh-lol-prophet/internal/score"
)

func (p *Prophet) calcEnemyTeamScore(ctx context.Context) {
	client := p.Client()
	self := p.CurrentSummoner()
	if client == nil || self == nil {
		return
	}
	session, err := client.QueryGameFlowSession(ctx)
	if err != nil || session.Phase != model.GameFlowInProgress {
		return
	}
	_, enemyIDs := splitTeams(self.SummonerId, session)
	if len(enemyIDs) == 0 {
		return
	}
	summonerMap, err := p.ListSummoner(ctx, enemyIDs)
	if err != nil {
		p.l.Error("查询敌方召唤师失败", slog.Any("err", err))
		return
	}
	summoners := make([]*model.Summoner, 0, len(summonerMap))
	for _, s := range summonerMap {
		summoners = append(summoners, s)
	}
	scores := p.ScoreAll(ctx, summoners)
	scoreCfg := p.ScoreConf()
	cfg := p.ClientConf()

	var allMsg strings.Builder
	for _, s := range scores {
		horse, _ := score.Horse(s.Score, scoreCfg.Horse, cfg.HorseNameConf)
		msg := fmt.Sprintf("%s(%d): %s %s  -- %s", horse, int(s.Score), s.SummonerName,
			formatKDA(s.CurrKDA), p.cfg.App.AdaptChatWebsiteTitle)
		allMsg.WriteString(msg + "\n")
	}
	if allMsg.Len() > 0 {
		if cfg.ShouldInGameSaveMsgToClipBoard {
			_ = platform.WriteClipboard(allMsg.String())
		}
		fmt.Print(allMsg.String())
	}
}

func splitTeams(selfID int64, session *model.GameFlowSession) (selfTeam, enemyTeam []int64) {
	selfTeam = make([]int64, 0, 5)
	enemyTeam = make([]int64, 0, 5)
	selfInOne := false
	for _, u := range session.GameData.TeamOne {
		if int64(u.SummonerId) == selfID {
			selfInOne = true
			break
		}
	}
	selfInTwo := false
	if !selfInOne {
		for _, u := range session.GameData.TeamTwo {
			if int64(u.SummonerId) == selfID {
				selfInTwo = true
				break
			}
		}
	}
	if !selfInOne && !selfInTwo {
		return nil, nil
	}
	for _, u := range session.GameData.TeamOne {
		id := int64(u.SummonerId)
		if id <= 0 {
			return nil, nil
		}
		if selfInOne {
			selfTeam = append(selfTeam, id)
		} else {
			enemyTeam = append(enemyTeam, id)
		}
	}
	for _, u := range session.GameData.TeamTwo {
		id := int64(u.SummonerId)
		if id <= 0 {
			return nil, nil
		}
		if selfInTwo {
			selfTeam = append(selfTeam, id)
		} else {
			enemyTeam = append(enemyTeam, id)
		}
	}
	return selfTeam, enemyTeam
}
