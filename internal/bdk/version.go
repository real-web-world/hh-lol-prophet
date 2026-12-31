package bdk

import (
	"strconv"
	"strings"
)

// CompareVersion 比较语义化版本 v1 与 v2，返回 1/0/-1。
// 支持 "v1.2.3"、"1.2.3"、"1.2.3-beta.1" 等格式；非法段按 0 处理。
func CompareVersion(v1, v2 string) int {
	a := parseVersion(v1)
	b := parseVersion(v2)
	for i := 0; i < 3; i++ {
		if a[i] > b[i] {
			return 1
		}
		if a[i] < b[i] {
			return -1
		}
	}
	return 0
}

func parseVersion(ver string) [3]int {
	var out [3]int
	ver = strings.TrimPrefix(strings.TrimSpace(ver), "v")
	// 去掉预发布/构建元数据，只比较主版本号
	if idx := strings.IndexAny(ver, "-+"); idx >= 0 {
		ver = ver[:idx]
	}
	parts := strings.Split(ver, ".")
	for i := 0; i < 3 && i < len(parts); i++ {
		// 忽略数字后缀的非数字字符
		n, _ := strconv.Atoi(parts[i])
		out[i] = n
	}
	return out
}
