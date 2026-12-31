package agent

import (
	"os/exec"
	"strconv"
	"syscall"

	"golang.org/x/sys/windows"
)

// hide keeps the black window of a command away.
func hide(command *exec.Cmd) {
	command.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NO_WINDOW}
}

// end stops a program and everything that it has started. Many agents come
// with a small script around them, which would leave the agent itself running.
func end(command *exec.Cmd) error {
	kill := exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(command.Process.Pid))
	hide(kill)
	if kill.Run() != nil {
		return command.Process.Kill()
	}
	return nil
}
