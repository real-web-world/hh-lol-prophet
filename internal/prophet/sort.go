package prophet

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/real-web-world/hh-lol-prophet/internal/config"
	"github.com/real-web-world/hh-lol-prophet/internal/score"
)

func sortScores(scores []*UserScore) {
	slices.SortFunc(scores, func(a, b *UserScore) int {
		return cmp.Compare(b.Score, a.Score)
	})
}

// formatKDA 格式化最近最多 5 局 KDA。
func formatKDA(kdas [][3]int) string {
	var sb strings.Builder
	for i := 0; i < 5 && i < len(kdas); i++ {
		if i > 0 {
			sb.WriteByte(' ')
		}
		fmt.Fprintf(&sb, "%d-%d-%d", kdas[i][0], kdas[i][1], kdas[i][2])
	}
	return sb.String()
}

// formatHorseMsg 生成单条马匹消息；返回是否发送。
func formatHorseMsg(scoreInfo *UserScore, cfg config.ClientUserConf, scoreCfg config.CalcScoreConf,
	selfID int64, suffix string,
) (string, int, bool) {
	horse, idx := score.Horse(scoreInfo.Score, scoreCfg.Horse, cfg.HorseNameConf)
	if len(scoreInfo.CurrKDA) == 0 {
		horse = "未查询到战绩"
	}
	if !cfg.ShouldSendSelfHorse && selfID > 0 && scoreInfo.SummonerID == selfID {
		return "", idx, false
	}
	if !cfg.ChooseSendHorseMsg[idx] {
		return "", idx, false
	}
	msg := fmt.Sprintf("%s(%d): %s %s", horse, int(scoreInfo.Score), scoreInfo.SummonerName,
		formatKDA(scoreInfo.CurrKDA))
	if suffix != "" {
		msg += "  -- " + suffix
	}
	return msg, idx, true
}

func replaceSensitiveChars(msg string, replaceMap map[string]string) string {
	for k, v := range replaceMap {
		msg = strings.ReplaceAll(msg, k, v)
	}
	return msg
}
