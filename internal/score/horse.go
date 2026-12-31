package score

import "github.com/real-web-world/hh-lol-prophet/internal/config"

// Horse 根据得分与马匹阈值表返回马匹名称与档位索引。
// names 为客户端自定义名称，长度需与 thresholds 一致（默认 6 档）。
func Horse(s float64, thresholds [6]config.HorseScoreConf, names [6]string) (string, int) {
	for i, t := range thresholds {
		if s >= t.Score {
			if i < len(names) {
				return names[i], i
			}
			return t.Name, i
		}
	}
	// 低于所有阈值时归入最后一档
	last := len(thresholds) - 1
	if last >= 0 && last < len(names) {
		return names[last], last
	}
	return "牛马", last
}
