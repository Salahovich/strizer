package app

import (
	"os/exec"
	"path/filepath"
)

func show(path string) error { return exec.Command("xdg-open", filepath.Dir(path)).Start() }
