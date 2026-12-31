package prophet

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/real-web-world/hh-lol-prophet/internal/bdk"
	"github.com/real-web-world/hh-lol-prophet/internal/lcu/model"
	"github.com/real-web-world/hh-lol-prophet/internal/score"
)

// UserScore 玩家分析结果。
type UserScore struct {
	SummonerID   int64    `json:"summonerID"`
	SummonerName string   `json:"summonerName"`
	Score        float64  `json:"score"`
	CurrKDA      [][3]int `json:"currKDA"`
}

// GetUserScore 查询指定召唤师的加权得分与近期 KDA。
func (p *Prophet) GetUserScore(ctx context.Context, summoner model.Summoner) (*UserScore, error) {
	client := p.Client()
	if client == nil {
		return nil, errors.New("LCU 客户端未就绪")
	}
	cfg := p.ScoreConf()
	result := &UserScore{
		SummonerID:   summoner.SummonerId,
		SummonerName: fmt.Sprintf("%s#%s", summoner.GameName, summoner.TagLine),
		Score:        score.DefaultScore,
	}
	resp, err := client.ListGamesByPUUID(ctx, summoner.Puuid, 0, 20)
	if err != nil {
		return nil, fmt.Errorf("查询战绩失败: %w", err)
	}
	games := filterGames(resp.Games.Games, cfg.AllowQueueIDList, cfg.GameMinDuration)
	if len(games) == 0 {
		return result, nil
	}
	// 转为时间正序（旧 -> 新）
	for i, j := 0, len(games)-1; i < j; i, j = i+1, j-1 {
		games[i], games[j] = games[j], games[i]
	}
	result.CurrKDA = extractKDA(games, summoner.SummonerId, summoner.Puuid)

	engine := p.ScoreEngine()
	gameScores := make([]float64, len(games))
	createdAt := make([]time.Time, len(games))
	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(5) // 限制并发，降低 LCU 压力
	for i, info := range games {
		retrier := bdk.Retrier{Delay: 50 * time.Millisecond, Attempts: 3, Jitter: true}
		g.Go(func() error {
			summary, err := retrier.DoCtx(gctx, func() (*model.GameSummary, error) {
				return client.QueryGameSummary(gctx, info.GameId)
			})
			if err != nil {
				p.l.Debug("获取对局详情失败", slog.Int64("gameID", info.GameId), slog.Any("err", err))
				return nil // 单局失败不阻断整体
			}
			val, err := engine.ScoreGame(score.PlayerIdentity{
				SummonerID: summoner.SummonerId,
				PUUID:      summoner.Puuid,
			}, *summary)
			if err != nil {
				p.l.Debug("计算单局得分失败", slog.Int64("gameID", info.GameId), slog.Any("err", err))
				return nil
			}
			gameScores[i] = val
			createdAt[i] = summary.GameCreationDate
			return nil
		})
	}
	_ = g.Wait()
	// 仅聚合成功获取的对局
	var validScores []float64
	var validTimes []time.Time
	for i := range gameScores {
		if !createdAt[i].IsZero() {
			validScores = append(validScores, gameScores[i])
			validTimes = append(validTimes, createdAt[i])
		}
	}
	result.Score = score.Aggregate(validScores, validTimes, time.Now())
	return result, nil
}

func filterGames(games []model.GameInfo, allowQueues []int, minDuration int) []model.GameInfo {
	allowed := make(map[int]struct{}, len(allowQueues))
	for _, q := range allowQueues {
		allowed[q] = struct{}{}
	}
	out := make([]model.GameInfo, 0, len(games))
	for _, g := range games {
		if _, ok := allowed[int(g.QueueId)]; !ok {
			continue
		}
		if g.GameDuration < minDuration {
			continue
		}
		out = append(out, g)
	}
	return out
}

// extractKDA 通过 ParticipantIdentities 精确定位目标玩家，避免假设 Participants[0] 即本人。
func extractKDA(games []model.GameInfo, summonerID int64, puuid string) [][3]int {
	out := make([][3]int, 0, min(len(games), 5))
	for _, g := range games {
		pid := 0
		for _, id := range g.ParticipantIdentities {
			if (puuid != "" && id.Player.Puuid == puuid) || (summonerID > 0 && id.Player.SummonerId == summonerID) {
				pid = id.ParticipantId
				break
			}
		}
		if pid == 0 && len(g.Participants) > 0 {
			pid = g.Participants[0].ParticipantId
		}
		found := false
		for _, part := range g.Participants {
			if part.ParticipantId == pid {
				out = append(out, [3]int{part.Stats.Kills, part.Stats.Deaths, part.Stats.Assists})
				found = true
				break
			}
		}
		if !found && len(g.Participants) > 0 {
			st := g.Participants[0].Stats
			out = append(out, [3]int{st.Kills, st.Deaths, st.Assists})
		}
	}
	return out
}

// ListSummoner 批量查询召唤师并转为 map。
func (p *Prophet) ListSummoner(ctx context.Context, ids []int64) (map[int64]*model.Summoner, error) {
	client := p.Client()
	if client == nil {
		return nil, errors.New("LCU 客户端未就绪")
	}
	list, err := client.ListSummoner(ctx, ids)
	if err != nil {
		return nil, err
	}
	res := make(map[int64]*model.Summoner, len(list))
	for i := range list {
		s := list[i]
		res[s.SummonerId] = &s
	}
	return res, nil
}

// ScoreAll 并发计算一组召唤师的得分并返回按分数降序排列的结果。
func (p *Prophet) ScoreAll(ctx context.Context, summoners []*model.Summoner) []*UserScore {
	var (
		mu     sync.Mutex
		scores []*UserScore
	)
	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(5)
	for _, s := range summoners {
		g.Go(func() error {
			val, err := p.GetUserScore(gctx, *s)
			if err != nil {
				p.l.Error("计算用户得分失败", slog.Int64("summonerID", s.SummonerId), slog.Any("err", err))
				return nil
			}
			mu.Lock()
			scores = append(scores, val)
			mu.Unlock()
			return nil
		})
	}
	_ = g.Wait()
	sortScores(scores)
	return scores
}
