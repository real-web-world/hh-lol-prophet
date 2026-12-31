// Package update 负责版本检查与自更新流程。
package update

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	appProj "github.com/real-web-world/hh-lol-prophet"
	"github.com/real-web-world/hh-lol-prophet/internal/bdk"
	"github.com/real-web-world/hh-lol-prophet/internal/config"
	"github.com/real-web-world/hh-lol-prophet/internal/platform"
	"github.com/real-web-world/hh-lol-prophet/internal/third/buffapi"
)

// Update 执行一次完整的自更新检查与替换。
type Update struct {
	api    *buffapi.Client
	client *http.Client
}

// New 创建更新器。
func New(api *buffapi.Client) *Update {
	return &Update{
		api:    api,
		client: &http.Client{Timeout: 2 * time.Minute},
	}
}

// CheckAndApply 检测新版本，若存在则下载并原子替换当前可执行文件。
// 替换成功后返回 true，调用方应退出并由新进程重启。
func (u *Update) CheckAndApply(ctx context.Context) (bool, error) {
	info, err := u.api.GetCurrVersion(ctx)
	if err != nil {
		return false, err
	}
	version := strings.TrimPrefix(strings.TrimSpace(info.VersionTag), "v")
	if version == "" || info.DownloadUrl == "" {
		return false, nil
	}
	if bdk.CompareVersion(version, appProj.APPVersion) <= 0 {
		return false, nil
	}
	if err := validateDownloadURL(info.DownloadUrl); err != nil {
		return false, err
	}

	curBin, err := os.Executable()
	if err != nil {
		return false, err
	}
	dir := filepath.Dir(curBin)
	tmp := filepath.Join(dir, config.ProcNewName+".download")
	if err := u.download(ctx, info.DownloadUrl, tmp); err != nil {
		_ = os.Remove(tmp)
		return false, fmt.Errorf("下载新版本失败: %w", err)
	}
	// 先重名为 _new 供 -u 阶段使用（保持既有升级协议）
	newBin := filepath.Join(dir, config.ProcNewName)
	if err := os.Rename(tmp, newBin); err != nil {
		_ = os.Remove(tmp)
		return false, err
	}
	if err := platform.StartDetached(newBin, "-u", "true"); err != nil {
		return false, fmt.Errorf("启动更新进程失败: %w", err)
	}
	return true, nil
}

// ApplyNewBinary 在 -u 阶段由 _new 进程调用，原子替换主程序并重启。
func ApplyNewBinary() error {
	curBin, err := os.Executable()
	if err != nil {
		return err
	}
	if filepath.Base(curBin) != config.ProcNewName {
		return nil
	}
	dir := filepath.Dir(curBin)
	target := filepath.Join(dir, config.ProcName)
	if err := platform.ReplaceExecutable(curBin, target); err != nil {
		return err
	}
	return platform.StartDetached(target, "-delUpgradeBin", "true")
}

// RemoveUpgradeBin 清理升级临时文件。
func RemoveUpgradeBin() error {
	curBin, err := os.Executable()
	if err != nil {
		return err
	}
	if filepath.Base(curBin) != config.ProcName {
		return nil
	}
	dir := filepath.Dir(curBin)
	return os.Remove(filepath.Join(dir, config.ProcNewName))
}

func (u *Update) download(ctx context.Context, url, dst string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := u.client.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	f, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, resp.Body); err != nil {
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

func validateDownloadURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return err
	}
	if u.Scheme != "https" {
		return fmt.Errorf("拒绝非 HTTPS 下载地址: %s", raw)
	}
	return nil
}
