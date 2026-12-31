package prophet

import (
	"testing"

	"github.com/real-web-world/hh-lol-prophet/internal/jsonx"
	"github.com/real-web-world/hh-lol-prophet/internal/lcu/model"
)

func TestFilterGames(t *testing.T) {
	games := []model.GameInfo{
		{GameId: 1, QueueId: 420, GameDuration: 1200},
		{GameId: 2, QueueId: 450, GameDuration: 1200},
		{GameId: 3, QueueId: 999, GameDuration: 1200},
		{GameId: 4, QueueId: 420, GameDuration: 600},
	}
	got := filterGames(games, []int{420, 450}, 900)
	if len(got) != 2 || got[0].GameId != 1 || got[1].GameId != 2 {
		t.Fatalf("过滤结果异常: %+v", got)
	}
	if got := filterGames(nil, []int{420}, 900); len(got) != 0 {
		t.Fatalf("空输入应返回空切片: %+v", got)
	}
}

func mustGameInfo(t *testing.T, raw string) model.GameInfo {
	t.Helper()
	var g model.GameInfo
	if err := jsonx.Unmarshal([]byte(raw), &g); err != nil {
		t.Fatalf("构造 GameInfo 失败: %v", err)
	}
	return g
}

const sampleGameJSON = `{
  "gameId": 1,
  "participantIdentities": [
    {"participantId": 1, "player": {"summonerId": 100, "puuid": "p1"}},
    {"participantId": 2, "player": {"summonerId": 200, "puuid": "p2"}}
  ],
  "participants": [
    {"participantId": 1, "stats": {"kills": 10, "deaths": 2, "assists": 3}},
    {"participantId": 2, "stats": {"kills": 1, "deaths": 5, "assists": 9}}
  ]
}`

func TestExtractKDA(t *testing.T) {
	game := mustGameInfo(t, sampleGameJSON)

	// 按 puuid 精确定位
	if got := extractKDA([]model.GameInfo{game}, 0, "p2"); len(got) != 1 || got[0] != [3]int{1, 5, 9} {
		t.Fatalf("按 puuid 提取异常: %v", got)
	}
	// 按 summonerId 精确定位
	if got := extractKDA([]model.GameInfo{game}, 100, ""); len(got) != 1 || got[0] != [3]int{10, 2, 3} {
		t.Fatalf("按 summonerId 提取异常: %v", got)
	}
	// 未匹配身份时回退到第一名参与者
	if got := extractKDA([]model.GameInfo{game}, 999, "unknown"); len(got) != 1 || got[0] != [3]int{10, 2, 3} {
		t.Fatalf("回退第一条参与者异常: %v", got)
	}
	// 输入每局各生成一条记录
	if got := extractKDA([]model.GameInfo{game, game, game, game, game, game}, 200, "p2"); len(got) != 6 {
		t.Fatalf("输出长度异常: %d", len(got))
	}
}
