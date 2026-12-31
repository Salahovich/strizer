package disk

import (
	"cmp"
	"slices"
	"strings"

	"golang.org/x/sys/windows/registry"
)

// Programs are those that Windows would list to uninstall, and the apps of the Store.
func Programs() []Program {
	const uninstall = `SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall`
	list := []Program{}
	for _, place := range []struct {
		root registry.Key
		path string
	}{
		{registry.LOCAL_MACHINE, uninstall},
		{registry.LOCAL_MACHINE, `SOFTWARE\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall`},
		{registry.CURRENT_USER, uninstall},
	} {
		each(place.root, place.path, func(_ string, key registry.Key) {
			text := func(name string) string { value, _, _ := key.GetStringValue(name); return strings.TrimSpace(value) }
			if name := text("DisplayName"); name != "" {
				list = append(list, Program{Name: name, Version: text("DisplayVersion"), Publisher: text("Publisher"), Folder: text("InstallLocation")})
			}
		})
	}
	each(registry.CURRENT_USER, `Software\Classes\Local Settings\Software\Microsoft\Windows\CurrentVersion\AppModel\Repository\Packages`, func(name string, _ registry.Key) {
		name, _, _ = strings.Cut(name, "_")
		list = append(list, Program{Name: name, Publisher: "Microsoft Store"})
	})
	slices.SortFunc(list, func(a, b Program) int { return cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) })
	return slices.CompactFunc(list, func(a, b Program) bool { return strings.EqualFold(a.Name, b.Name) })
}

func each(root registry.Key, path string, do func(name string, key registry.Key)) {
	list, err := registry.OpenKey(root, path, registry.READ)
	if err != nil {
		return
	}
	defer list.Close()
	names, _ := list.ReadSubKeyNames(-1)
	for _, name := range names {
		if key, err := registry.OpenKey(list, name, registry.QUERY_VALUE); err == nil {
			do(name, key)
			key.Close()
		}
	}
}
