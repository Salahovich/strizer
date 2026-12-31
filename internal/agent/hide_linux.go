package agent

import (
	"os/exec"
	"syscall"
)

// hide has no window to hide here, but it keeps a program and what it starts together.
func hide(command *exec.Cmd) { command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} }

// end stops a program and everything that it has started.
func end(command *exec.Cmd) error { return syscall.Kill(-command.Process.Pid, syscall.SIGKILL) }
