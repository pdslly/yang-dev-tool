//go:build windows

package system

import (
	"fmt"
	"math"
	"sort"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	psapi                   = windows.NewLazySystemDLL("psapi.dll")
	procGetProcessMemoryInfo = psapi.NewProc("GetProcessMemoryInfo")
)

type processMemoryCounters struct {
	CB                         uint32
	PageFaultCount             uint32
	PeakWorkingSetSize         uintptr
	WorkingSetSize             uintptr
	QuotaPeakPagedPoolUsage    uintptr
	QuotaPagedPoolUsage        uintptr
	QuotaPeakNonPagedPoolUsage uintptr
	QuotaNonPagedPoolUsage     uintptr
	PagefileUsage              uintptr
	PeakPagefileUsage          uintptr
}

type procMeta struct {
	Name string
	Path string
}

func queryProcessPath(pid uint32) string {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(h)

	buf := make([]uint16, 1024)
	size := uint32(len(buf))
	if err := windows.QueryFullProcessImageName(h, 0, &buf[0], &size); err != nil {
		return ""
	}
	return windows.UTF16ToString(buf[:size])
}

func queryProcessMemoryMB(pid uint32) float64 {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION|windows.PROCESS_VM_READ, false, pid)
	if err != nil {
		h, err = windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
		if err != nil {
			return 0
		}
	}
	defer windows.CloseHandle(h)

	var pmc processMemoryCounters
	pmc.CB = uint32(unsafe.Sizeof(pmc))
	ret, _, _ := procGetProcessMemoryInfo.Call(
		uintptr(h),
		uintptr(unsafe.Pointer(&pmc)),
		uintptr(pmc.CB),
	)
	if ret == 0 {
		return 0
	}
	mb := float64(pmc.WorkingSetSize) / (1024 * 1024)
	return math.Round(mb*100) / 100
}

func buildProcessInfoMap() map[uint32]procMeta {
	result := make(map[uint32]procMeta)
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return result
	}
	defer windows.CloseHandle(snap)

	var entry windows.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))
	if err := windows.Process32First(snap, &entry); err != nil {
		return result
	}

	for {
		name := windows.UTF16ToString(entry.ExeFile[:])
		path := queryProcessPath(entry.ProcessID)
		result[entry.ProcessID] = procMeta{Name: name, Path: path}

		if err := windows.Process32Next(snap, &entry); err != nil {
			break
		}
	}
	return result
}

func listProcessesPlatform() ([]ProcessEntry, error) {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil, fmt.Errorf("CreateToolhelp32Snapshot 失败: %w", err)
	}
	defer windows.CloseHandle(snap)

	var entry windows.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))
	if err := windows.Process32First(snap, &entry); err != nil {
		return nil, fmt.Errorf("Process32First 失败: %w", err)
	}

	var list []ProcessEntry
	for {
		name := windows.UTF16ToString(entry.ExeFile[:])
		list = append(list, ProcessEntry{
			PID:      entry.ProcessID,
			PPID:     entry.ParentProcessID,
			Name:     name,
			Path:     queryProcessPath(entry.ProcessID),
			Threads:  entry.Threads,
			MemoryMB: queryProcessMemoryMB(entry.ProcessID),
		})
		if err := windows.Process32Next(snap, &entry); err != nil {
			break
		}
	}

	sort.Slice(list, func(i, j int) bool {
		return list[i].MemoryMB > list[j].MemoryMB
	})
	return list, nil
}

func killProcessPlatform(pid uint32) error {
	if pid == 0 || pid == 4 {
		return fmt.Errorf("禁止终止系统核心进程 (PID %d)", pid)
	}
	h, err := windows.OpenProcess(windows.PROCESS_TERMINATE, false, pid)
	if err != nil {
		return fmt.Errorf("无法打开进程 PID %d（可能需要管理员权限）: %w", pid, err)
	}
	defer windows.CloseHandle(h)

	if err := windows.TerminateProcess(h, 1); err != nil {
		return fmt.Errorf("结束进程 PID %d 失败: %w", pid, err)
	}
	return nil
}
