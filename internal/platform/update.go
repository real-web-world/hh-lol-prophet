package platform

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// ReplaceExecutable 用 newBin 原子替换 targetBin，失败时回滚。
// Windows 允许重命名正在运行的 exe，但不允许直接覆盖，因此采用「改名旧文件 + 改名新文件」策略。
func ReplaceExecutable(newBin, targetBin string) error {
	newInfo, err := os.Stat(newBin)
	if err != nil {
		return fmt.Errorf("新程序不存在: %w", err)
	}
	if newInfo.Size() == 0 {
		return errors.New("新程序为空")
	}
	absNew, err := filepath.Abs(newBin)
	if err != nil {
		return err
	}
	absTarget, err := filepath.Abs(targetBin)
	if err != nil {
		return err
	}
	if absNew == absTarget {
		return errors.New("新旧程序路径相同")
	}

	dir := filepath.Dir(absTarget)
	tmp := filepath.Join(dir, filepath.Base(absTarget)+".tmp")
	backup := filepath.Join(dir, filepath.Base(absTarget)+".bak")

	if err := copyFile(absNew, tmp); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	_ = os.Remove(backup)
	if err := os.Rename(absTarget, backup); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("备份旧程序失败: %w", err)
	}
	if err := os.Rename(tmp, absTarget); err != nil {
		if rbErr := os.Rename(backup, absTarget); rbErr != nil {
			return fmt.Errorf("替换失败且回滚失败: %v / %w", err, rbErr)
		}
		_ = os.Remove(tmp)
		return fmt.Errorf("替换失败，已回滚: %w", err)
	}
	_ = os.Remove(backup)
	return nil
}

func copyFile(src, dst string) error {
	f, err := os.Open(src)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	return copyFileFromReader(f, dst)
}

func copyFileFromReader(r io.Reader, dst string) error {
	f, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, r); err != nil {
		_ = f.Close()
		_ = os.Remove(dst)
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		_ = os.Remove(dst)
		return err
	}
	return f.Close()
}
