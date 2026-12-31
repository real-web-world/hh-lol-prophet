package prophet

import (
	"context"
	"log/slog"
	"strings"
	"time"

	"github.com/real-web-world/hh-lol-prophet/internal/lcu"
	"github.com/real-web-world/hh-lol-prophet/internal/lcu/model"
	"github.com/real-web-world/hh-lol-prophet/internal/platform"
)

func sleepCtx(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

const (
	// teamPollAttempts/teamPollInterval 控制选人阶段等待队伍成员全部就绪的轮询：
	// 首次立即查询（多数情况房间成员已齐），之后每 500ms 重试，最长约 2.5s。
	teamPollAttempts = 6
	teamPollInterval = 500 * time.Millisecond
)

func (p *Prophet) championSelectStart(ctx context.Context) {
	cfg := p.ClientConf()
	scoreCfg := p.ScoreConf()
	client := p.Client()
	if client == nil {
		return
	}
	var (
		conversationID string
		summonerIDList []int64
	)
	for i := range teamPollAttempts {
		if i > 0 && !sleepCtx(ctx, teamPollInterval) {
			return
		}
		id, ids, err := p.getTeamUsers(ctx)
		if err == nil {
			conversationID, summonerIDList = id, ids
		}
		if len(summonerIDList) == 5 {
			break
		}
	}
	if len(summonerIDList) == 0 {
		return
	}
	summonerMap, err := p.ListSummoner(ctx, summonerIDList)
	if err != nil {
		p.l.Error("查询召唤师信息失败", slog.Any("err", err))
		return
	}
	summoners := make([]*model.Summoner, 0, len(summonerMap))
	for _, s := range summonerMap {
		summoners = append(summoners, s)
	}
	scores := p.ScoreAll(ctx, summoners)
	p.l.Debug("队伍得分计算完成", slog.Int("count", len(scores)))

	var selfID int64
	if self := p.CurrentSummoner(); self != nil {
		selfID = self.SummonerId
	}

	if !cfg.AutoSendTeamHorse {
		var allMsg strings.Builder
		for _, s := range scores {
			msg, _, ok := formatHorseMsg(s, cfg, scoreCfg, selfID, "")
			if ok {
				allMsg.WriteString(msg + "\n")
			}
		}
		text := allMsg.String()
		if text != "" {
			_ = platform.WriteClipboard(text)
			p.l.Info("已将队伍马匹信息复制到剪贴板")
		}
		return
	}

	var merged strings.Builder
	delay := time.Duration(cfg.ChooseChampSendMsgDelaySec) * time.Second
	for _, s := range scores {
		msg, _, ok := formatHorseMsg(s, cfg, scoreCfg, selfID, "")
		if !ok {
			continue
		}
		msg = replaceSensitiveChars(msg, scoreCfg.StrReplaceMap)
		if scoreCfg.MergeMsg {
			merged.WriteString(msg + "\n")
			continue
		}
		if !sleepCtx(ctx, delay) {
			return
		}
		_ = client.SendConversationMsg(ctx, msg, conversationID)
		if !sleepCtx(ctx, 2100*time.Millisecond) {
			return
		}
	}
	if scoreCfg.MergeMsg && merged.Len() > 0 {
		_ = client.SendConversationMsg(ctx, merged.String(), conversationID)
	}
}

func (p *Prophet) getTeamUsers(ctx context.Context) (string, []int64, error) {
	client := p.Client()
	if client == nil {
		return "", nil, context.Canceled
	}
	conversationID, err := client.GetCurrConversationID(ctx)
	if err != nil {
		return "", nil, err
	}
	msgs, err := client.ListConversationMsg(ctx, conversationID)
	if err != nil {
		return "", nil, err
	}
	ids := make([]int64, 0, 5)
	for _, m := range msgs {
		if m.Type == lcu.ConversationMsgTypeSystem && m.Body == lcu.JoinedRoomMsg && m.FromSummonerId > 0 {
			ids = append(ids, m.FromSummonerId)
		}
	}
	return conversationID, ids, nil
}

func (p *Prophet) onChampSelectSessionUpdate(ctx context.Context, session *model.ChampSelectSessionInfo) error {
	client := p.Client()
	if client == nil || len(session.Actions) == 0 {
		return nil
	}
	var userPickActionID, userBanActionID, pickChampionID int
	var isSelfPick, isSelfBan, pickInProgress, banInProgress bool
	allyPrePicks := make(map[int]struct{}, 5)

	for _, actions := range session.Actions {
		for _, action := range actions {
			if action.IsAllyAction && action.Type == lcu.ChampSelectPatchTypePick && action.ChampionId > 0 {
				allyPrePicks[action.ChampionId] = struct{}{}
			}
			if action.ActorCellId != session.LocalPlayerCellId {
				continue
			}
			switch action.Type {
			case lcu.ChampSelectPatchTypePick:
				isSelfPick = true
				userPickActionID = action.Id
				pickChampionID = action.ChampionId
				pickInProgress = action.IsInProgress
			case lcu.ChampSelectPatchTypeBan:
				isSelfBan = true
				userBanActionID = action.Id
				banInProgress = action.IsInProgress
			}
			break
		}
	}

	cfg := p.ClientConf()
	if cfg.AutoPickChampID != 0 && isSelfPick {
		switch {
		case pickInProgress:
			_ = client.PickChampion(ctx, cfg.AutoPickChampID, userPickActionID)
		case pickChampionID == 0:
			_ = client.PrePickChampion(ctx, cfg.AutoPickChampID, userPickActionID)
		}
	}
	if cfg.AutoBanChampID != 0 && isSelfBan && banInProgress {
		if _, exists := allyPrePicks[cfg.AutoBanChampID]; !exists {
			_ = client.BanChampion(ctx, cfg.AutoBanChampID, userBanActionID)
		}
	}
	return nil
}
