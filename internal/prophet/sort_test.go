package prophet

import (
	"strings"
	"testing"

	"github.com/real-web-world/hh-lol-prophet/internal/config"
)

func TestFormatKDA(t *testing.T) {
	if got := formatKDA(nil); got != "" {
		t.Fatalf("空 KDA 应返回空串: %q", got)
	}
	kdas := [][3]int{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}, {1, 1, 1}, {2, 2, 2}, {3, 3, 3}}
	want := "1-2-3 4-5-6 7-8-9 1-1-1 2-2-2"
	if got := formatKDA(kdas); got != want {
		t.Fatalf("formatKDA = %q, want %q", got, want)
	}
}

func TestReplaceSensitiveChars(t *testing.T) {
	got := replaceSensitiveChars("马123", map[string]string{"马": "⾺", "1": "𝟙"})
	if got != "⾺𝟙23" {
		t.Fatalf("replaceSensitiveChars = %q", got)
	}
}

func TestSortScores(t *testing.T) {
	scores := []*UserScore{{Score: 100}, {Score: 180}, {Score: 90}}
	sortScores(scores)
	if scores[0].Score != 180 || scores[1].Score != 100 || scores[2].Score != 90 {
		t.Fatalf("排序结果异常: %v %v %v", scores[0].Score, scores[1].Score, scores[2].Score)
	}
}

func TestFormatHorseMsg(t *testing.T) {
	clientCfg := config.DefaultClientUserConf()
	scoreCfg := config.DefaultCalcScoreConf()
	info := &UserScore{
		SummonerID:   2,
		SummonerName: "player#0001",
		Score:        130,
		CurrKDA:      [][3]int{{1, 2, 3}},
	}

	msg, idx, ok := formatHorseMsg(info, clientCfg, scoreCfg, 1, "suffix")
	if !ok || idx != 2 || !strings.Contains(msg, "上等马") || !strings.Contains(msg, "suffix") {
		t.Fatalf("消息生成异常: ok=%v idx=%d msg=%q", ok, idx, msg)
	}
	if !strings.Contains(msg, "1-2-3") {
		t.Fatalf("消息缺少 KDA: %q", msg)
	}

	// 关闭对应档位不发送
	clientCfg.ChooseSendHorseMsg[idx] = false
	if _, _, ok := formatHorseMsg(info, clientCfg, scoreCfg, 1, ""); ok {
		t.Fatal("关闭档位后仍应返回不发送")
	}

	// 不发送自己的马匹
	clientCfg.ChooseSendHorseMsg[idx] = true
	clientCfg.ShouldSendSelfHorse = false
	if _, _, ok := formatHorseMsg(info, clientCfg, scoreCfg, 2, ""); ok {
		t.Fatal("关闭自己马匹后仍应返回不发送")
	}

	// 无战绩时文案
	noKDA := &UserScore{SummonerID: 3, SummonerName: "x", Score: 130}
	msg, _, ok = formatHorseMsg(noKDA, config.DefaultClientUserConf(), scoreCfg, 1, "")
	if !ok || !strings.Contains(msg, "未查询到战绩") {
		t.Fatalf("无战绩文案异常: ok=%v msg=%q", ok, msg)
	}
}
