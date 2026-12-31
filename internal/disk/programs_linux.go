package disk

import (
	"os"
	"path/filepath"
	"strings"
)

// Programs are those with an entry in a menu.
func Programs() []Program {
	list := []Program{}
	for _, folder := range []string{"/usr/share/applications", "/var/lib/flatpak/exports/share/applications", filepath.Join(home(), ".local/share/applications")} {
		files, _ := os.ReadDir(folder)
		for _, file := range files {
			if name, ok := strings.CutSuffix(file.Name(), ".desktop"); ok {
				list = append(list, Program{Name: name})
			}
		}
	}
	return list
}
