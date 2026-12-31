package score

import "time"

const (
	recentWindow = 5 * time.Hour
	recentWeight = 0.8
	olderWeight  = 0.2
)

// Aggregate 按「最近 5 小时 80% + 其余 20%」加权聚合各局得分。
// scores 与 createdAt 一一对应；无对局时返回 DefaultScore。
// 若某一组无样本，则由另一组的均值兜底（等价于总体均值）。
func Aggregate(scores []float64, createdAt []time.Time, now time.Time) float64 {
	n := min(len(scores), len(createdAt))
	if n == 0 {
		return DefaultScore
	}
	var (
		recentSum, olderSum     float64
		recentCount, olderCount int
	)
	for i := 0; i < n; i++ {
		if now.Before(createdAt[i].Add(recentWindow)) {
			recentSum += scores[i]
			recentCount++
		} else {
			olderSum += scores[i]
			olderCount++
		}
	}
	totalAvg := (recentSum + olderSum) / float64(n)
	recentAvg := totalAvg
	if recentCount > 0 {
		recentAvg = recentSum / float64(recentCount)
	}
	olderAvg := totalAvg
	if olderCount > 0 {
		olderAvg = olderSum / float64(olderCount)
	}
	return recentWeight*recentAvg + olderWeight*olderAvg
}
