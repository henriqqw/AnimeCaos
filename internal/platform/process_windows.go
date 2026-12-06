//go:build windows

package platform

import (
	"context"
	"errors"
	"io"
	"os/exec"
	"strconv"
	"syscall"
	"time"

	"golang.org/x/sys/windows"
)

// IsolateProcessTree needs no setup on Windows: taskkill /T follows the
// parent process links.
func IsolateProcessTree(*exec.Cmd) {}

// KillProcessTree ends c and every process it started. It must run while c is
// still alive: once the parent exits, taskkill can no longer find the tree.
func KillProcessTree(c *exec.Cmd) error {
	if c.Process == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	stop := exec.CommandContext(ctx, "taskkill", "/T", "/F", "/PID", strconv.Itoa(c.Process.Pid))
	HideConsole(stop)
	stop.Stdout, stop.Stderr = io.Discard, io.Discard
	if err := stop.Run(); err != nil {
		_ = c.Process.Kill()
		return err
	}
	return nil
}

// HideConsole prevents console-subsystem tools from opening a console while
// leaving GUI windows created by the child process visible. HideWindow also
// sets STARTF_USESHOWWINDOW/SW_HIDE and can hide a GUI child's initial window.
func HideConsole(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x08000000}
}

// WaitForProcessExit lets a restart helper wait until the current app releases
// its single-instance mutex before starting the replacement process.
func WaitForProcessExit(pid int) error {
	process, err := windows.OpenProcess(windows.SYNCHRONIZE, false, uint32(pid))
	if errors.Is(err, windows.ERROR_INVALID_PARAMETER) {
		return nil
	}
	if err != nil {
		return err
	}
	defer windows.CloseHandle(process)
	_, err = windows.WaitForSingleObject(process, windows.INFINITE)
	return err
}
