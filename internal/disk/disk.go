// Package disk knows the drives, the folders of the person, and the recycle bin.
package disk

import (
	"os"
	"path/filepath"
)

// Places are the folders that caches and programs live in. Those that a system does not have are empty.
type Places struct {
	Home, Local, Roaming, Downloads string
	// Cache only has caches in it. Windows has no such folder.
	Cache                string
	Windows, ProgramData string
	Programs             []string
	// Drive is the one with the system.
	Drive string
}

func home() string {
	path, _ := os.UserHomeDir()
	return filepath.Clean(path)
}

// Program is one that is installed on this computer.
type Program struct {
	Name, Version, Publisher, Folder string
}
