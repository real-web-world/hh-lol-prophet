//go:build windows

package platform

import (
	"errors"
	"regexp"
	"strconv"
	"unsafe"

	"golang.org/x/sys/windows"
)

// ErrLolProcessNotFound 未找到 LOL 客户端进程。
var ErrLolProcessNotFound = errors.New("未找到lol进程")

const lolUxProcessName = "LeagueClientUx.exe"

var lolCommandlineReg = regexp.MustCompile(`--remoting-auth-token=(.+?)" ".*?--app-port=(\d+)"`)

// GetLolClientApiInfo 从 LeagueClientUx.exe 命令行提取 LCU 端口与鉴权 token。
func GetLolClientApiInfo() (int, string, error) {
	cmdline, err := GetProcessCommand(lolUxProcessName)
	if err != nil || cmdline == "" {
		return 0, "", ErrLolProcessNotFound
	}
	m := lolCommandlineReg.FindStringSubmatch(cmdline)
	if len(m) < 3 {
		return 0, "", ErrLolProcessNotFound
	}
	port, err := strconv.Atoi(m[2])
	if err != nil {
		return 0, "", ErrLolProcessNotFound
	}
	return port, m[1], nil
}

// GetProcessCommand 读取指定名称进程的命令行。
func GetProcessCommand(targetName string) (string, error) {
	pid, err := findProcessByName(targetName)
	if err != nil || pid == 0 {
		return "", ErrLolProcessNotFound
	}
	return readProcessCommandLine(pid)
}

func findProcessByName(name string) (uint32, error) {
	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return 0, err
	}
	defer func() { _ = windows.CloseHandle(snapshot) }()

	var entry windows.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))
	if err := windows.Process32First(snapshot, &entry); err != nil {
		return 0, err
	}
	for {
		if windows.UTF16ToString(entry.ExeFile[:]) == name {
			return entry.ProcessID, nil
		}
		if err := windows.Process32Next(snapshot, &entry); err != nil {
			return 0, nil // 遍历结束
		}
	}
}

// readProcessCommandLine 通过 PEB 读取远程进程命令行（仅 64 位 Windows）。
func readProcessCommandLine(pid uint32) (string, error) {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_INFORMATION|windows.PROCESS_VM_READ, false, pid)
	if err != nil {
		return "", err
	}
	defer func() { _ = windows.CloseHandle(h) }()

	var pbi struct {
		ExitStatus                   uint32
		PebBaseAddress               uintptr
		AffinityMask                 uintptr
		BasePriority                 int32
		UniqueProcessID              uintptr
		InheritedFromUniqueProcessID uintptr
	}
	var retLen uint32
	if err := windows.NtQueryInformationProcess(
		h, windows.ProcessBasicInformation, unsafe.Pointer(&pbi), uint32(unsafe.Sizeof(pbi)), &retLen,
	); err != nil {
		return "", err
	}

	// PEB+0x20 为 ProcessParameters 指针（x64）
	var procParams uintptr
	if err := windows.ReadProcessMemory(
		h, pbi.PebBaseAddress+32, (*byte)(unsafe.Pointer(&procParams)), unsafe.Sizeof(procParams), nil,
	); err != nil {
		return "", err
	}
	// RTL_USER_PROCESS_PARAMETERS+0x70 为 CommandLine (UNICODE_STRING)
	var cmdLine windows.NTUnicodeString
	if err := windows.ReadProcessMemory(
		h, procParams+112, (*byte)(unsafe.Pointer(&cmdLine)), unsafe.Sizeof(cmdLine), nil,
	); err != nil {
		return "", err
	}
	if cmdLine.Length == 0 || cmdLine.Buffer == nil {
		return "", nil
	}
	buf := make([]uint16, cmdLine.Length/2)
	if err := windows.ReadProcessMemory(
		h, uintptr(unsafe.Pointer(cmdLine.Buffer)), (*byte)(unsafe.Pointer(&buf[0])), uintptr(cmdLine.Length), nil,
	); err != nil {
		return "", err
	}
	return windows.UTF16ToString(buf), nil
}
