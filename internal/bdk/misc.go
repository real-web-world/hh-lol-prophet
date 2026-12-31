package bdk

import (
	"context"
	"os"
	"slices"
)

// IsFile 路径存在且不是目录。
func IsFile(filename string) bool {
	fd, err := os.Stat(filename)
	return err == nil && !fd.IsDir()
}

// InArray 判断元素是否存在于切片中。
func InArray[T comparable](a T, arr []T) bool {
	return slices.Contains(arr, a)
}

// IsCtxDone 判断 context 是否已结束。
func IsCtxDone(c context.Context) bool {
	select {
	case <-c.Done():
		return true
	default:
		return false
	}
}
