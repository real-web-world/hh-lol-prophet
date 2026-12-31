package platform

import (
	"os"
	"path/filepath"
	"testing"
)

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestReplaceExecutable(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "app.exe")
	newBin := filepath.Join(dir, "app_new.exe")
	writeTestFile(t, target, "old")
	writeTestFile(t, newBin, "new")

	if err := ReplaceExecutable(newBin, target); err != nil {
		t.Fatalf("替换失败: %v", err)
	}
	got, err := os.ReadFile(target)
	if err != nil || string(got) != "new" {
		t.Fatalf("目标内容未更新: %q, %v", got, err)
	}
	for _, leftover := range []string{target + ".tmp", target + ".bak"} {
		if _, err := os.Stat(leftover); !os.IsNotExist(err) {
			t.Errorf("残留文件未清理: %s", leftover)
		}
	}
}

func TestReplaceExecutableErrors(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "app.exe")
	writeTestFile(t, target, "old")

	if err := ReplaceExecutable(filepath.Join(dir, "missing.exe"), target); err == nil {
		t.Error("新程序不存在应报错")
	}
	empty := filepath.Join(dir, "empty.exe")
	writeTestFile(t, empty, "")
	if err := ReplaceExecutable(empty, target); err == nil {
		t.Error("空的新程序应报错")
	}
	if err := ReplaceExecutable(target, target); err == nil {
		t.Error("相同路径应报错")
	}
	got, err := os.ReadFile(target)
	if err != nil || string(got) != "old" {
		t.Fatalf("失败后目标文件被破坏: %q, %v", got, err)
	}
}
