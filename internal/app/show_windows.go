package app

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
)

func show(path string) error {
	if _, err := os.Lstat(path); err != nil {
		return errors.New("It is not there any more.")
	}
	// Explorer wants the quotes only around the path, which Go would not do.
	command := exec.Command("explorer.exe")
	command.SysProcAttr = &syscall.SysProcAttr{CmdLine: `explorer.exe /select,"` + path + `"`}
	return command.Start()
}
