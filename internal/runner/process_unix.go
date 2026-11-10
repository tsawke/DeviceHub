//go:build !windows

package runner

import (
	"os/exec"
	"syscall"
)

func prepareProcess(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} }
func protectProcess(cmd *exec.Cmd) (func() error, func()) {
	return func() error { return killProcess(cmd) }, func() {}
}
func killProcess(cmd *exec.Cmd) error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
