//go:build !windows

package platform

import (
	"os/exec"
	"syscall"
)

func HideConsole(c *exec.Cmd) {}

// WaitForProcessExit is only used by the Windows tray restart helper.
func WaitForProcessExit(int) error { return nil }

// IsolateProcessTree starts c in its own process group, so KillProcessTree
// also reaches the processes it starts (Firefox under GeckoDriver), even after
// c itself has exited.
func IsolateProcessTree(c *exec.Cmd) {
	if c.SysProcAttr == nil {
		c.SysProcAttr = &syscall.SysProcAttr{}
	}
	c.SysProcAttr.Setpgid = true
}

// KillProcessTree kills the process group started by IsolateProcessTree.
func KillProcessTree(c *exec.Cmd) error {
	if c.Process == nil {
		return nil
	}
	return syscall.Kill(-c.Process.Pid, syscall.SIGKILL)
}
