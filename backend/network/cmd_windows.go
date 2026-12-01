//go:build windows

package network

import (
	"os/exec"
	"syscall"
)

func configureCmdWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
}
