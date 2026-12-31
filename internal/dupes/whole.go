package dupes

import (
	"path/filepath"
	"strings"

	"github.com/Salahovich/strizer/internal/disk"
	"github.com/Salahovich/strizer/internal/scan"
)

// installed are folders whose files a tool has put there. It needs all of them, also those that are the same.
var installed = map[string]bool{
	"node_modules": true, "site-packages": true, "venv": true, "vendor": true, "intermediates": true,
}

func ends(name []byte, ending string) bool {
	return len(name) > len(ending) && strings.EqualFold(string(name[len(name)-len(ending):]), ending)
}

// belongs marks what is a part of something whole: a repository, or a program
// or game that somebody has unpacked anywhere. Two files in it can be the same,
// and it still needs both. So does a tool that keeps its data in a folder such
// as .cache. The numbers are 1 for such a part and 0 for the rest.
func belongs(tree *scan.Tree, places disk.Places) []uint8 {
	const mine, whole = 0, 1
	parents := []scan.ID{}
	libraries, programs := map[scan.ID]bool{}, map[scan.ID]bool{}
	tree.Sort(func(id scan.ID, name []byte, flags scan.Flags, _ uint8) uint8 {
		switch {
		case ends(name, ".dll") && !flags.Has(scan.Dir), string(name) == ".git":
			parents = append(parents, id)
		case ends(name, ".exe") && !flags.Has(scan.Dir):
			parents = append(parents, -id)
		}
		return 0
	})
	for _, id := range parents {
		if id > 0 {
			libraries[tree.Parent(id)] = true
		} else {
			programs[tree.Parent(-id)] = true
		}
	}
	// Everything lands in these, so one program in them says nothing about the rest.
	for _, path := range []string{tree.Root, places.Home, places.Downloads, filepath.Join(places.Home, "Desktop"), filepath.Join(places.Home, "Documents")} {
		if id, ok := tree.Find(path); ok && path != "" {
			delete(libraries, id)
			delete(programs, id)
		}
	}
	// A folder with an .exe can also be a collection of installers, so only the folders in it count.
	const collection = 2
	marks := tree.Sort(func(id scan.ID, name []byte, flags scan.Flags, above uint8) uint8 {
		dir := flags.Has(scan.Dir)
		switch {
		case above == whole, dir && above == collection, dir && (libraries[id] || installed[string(name)] || id > 0 && name[0] == '.'):
			return whole
		case dir && programs[id]:
			return collection
		}
		return mine
	})
	return marks
}
