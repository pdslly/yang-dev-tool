//go:build !windows

package network

import "os/exec"

func configureCmdWindow(_ *exec.Cmd) {}
