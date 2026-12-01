//go:build !windows

package system

import "fmt"

func listPortsPlatform() ([]PortEntry, error) {
	return nil, fmt.Errorf("当前平台暂未实现端口扫描")
}

func listProcessesPlatform() ([]ProcessEntry, error) {
	return nil, fmt.Errorf("当前平台暂未实现进程列表")
}

func killProcessPlatform(pid uint32) error {
	return fmt.Errorf("当前平台暂未实现进程终止 (PID %d)", pid)
}
