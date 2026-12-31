package clean

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Salahovich/strizer/internal/disk"
	"github.com/Salahovich/strizer/internal/rules"
)

// AdminFlag starts a Strizer without a window that only deletes what some rules take. The names of the
// rules follow it.
const AdminFlag = "--as-administrator"

// AsAdministrator deletes what these rules take in the folders of Windows. It runs with the rights of an
// administrator, so it finds the places itself, and asks the guard like everybody else.
func AsAdministrator(places disk.Places, names string) error {
	guard := NewGuard(places)
	var first error
	for _, spot := range rules.OfAdmin(places, strings.Split(names, ","), time.Now()) {
		path := filepath.Join(spot.Base, spot.Path)
		err := guard.Check(path)
		if err == nil {
			err = guard.CheckWay(path)
		}
		if err == nil {
			err = eraseIn(spot)
		}
		if first == nil {
			first = err
		}
	}
	return first
}

// eraseIn cannot leave the folder of the system, also when somebody puts a link in its way meanwhile.
func eraseIn(spot rules.Spot) error {
	root, err := os.OpenRoot(spot.Base)
	if err != nil {
		return err
	}
	defer root.Close()
	return root.RemoveAll(spot.Path)
}
