package door

import (
	"os"
	"os/exec"
	"syscall"
)

// StartHidden runs Strizer on its own.
func StartHidden() error {
	path, err := os.Executable()
	if err != nil {
		return err
	}
	command := exec.Command(path, "--hidden")
	command.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := command.Start(); err != nil {
		return err
	}
	return command.Process.Release()
}

func allowForeground() {}
