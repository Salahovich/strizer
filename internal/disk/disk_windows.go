package disk

import (
	"os"
	"path/filepath"
	"strings"
	"unsafe"

	"github.com/Salahovich/strizer/internal/model"
	"golang.org/x/sys/windows"
)

// Volumes are the drives with a letter that are in this computer or plugged into it.
func Volumes() []model.Volume {
	list := []model.Volume{}
	letters, _ := windows.GetLogicalDrives()
	for i := range 26 {
		if letters&(1<<i) == 0 {
			continue
		}
		root := string(rune('A'+i)) + `:\`
		path, _ := windows.UTF16PtrFromString(root)
		kind := windows.GetDriveType(path)
		if kind != windows.DRIVE_FIXED && kind != windows.DRIVE_REMOVABLE {
			continue
		}
		volume := model.Volume{ID: root, Removable: kind == windows.DRIVE_REMOVABLE}
		if volume.Total, volume.Free = Space(root); volume.Total == 0 {
			continue
		}
		var name [windows.MAX_PATH + 1]uint16
		if windows.GetVolumeInformation(path, &name[0], uint32(len(name)), nil, nil, nil, nil, 0) == nil {
			volume.Name = windows.UTF16ToString(name[:])
		}
		list = append(list, volume)
	}
	return list
}

// Space is the size of a drive, and how much of it is free.
func Space(root string) (total, free int64) {
	path, err := windows.UTF16PtrFromString(root)
	if err != nil {
		return 0, 0
	}
	var all, left uint64
	if windows.GetDiskFreeSpaceEx(path, nil, &all, &left) != nil {
		return 0, 0
	}
	return int64(all), int64(left)
}

// Here are the places of the person who runs Strizer.
func Here() Places {
	known := func(id *windows.KNOWNFOLDERID, otherwise string) string {
		if path, err := windows.KnownFolderPath(id, windows.KF_FLAG_DONT_VERIFY); err == nil {
			return filepath.Clean(path)
		}
		return otherwise
	}
	p := Places{Home: home()}
	p.Local = known(windows.FOLDERID_LocalAppData, filepath.Join(p.Home, "AppData", "Local"))
	p.Roaming = known(windows.FOLDERID_RoamingAppData, filepath.Join(p.Home, "AppData", "Roaming"))
	p.Downloads = known(windows.FOLDERID_Downloads, filepath.Join(p.Home, "Downloads"))
	p.Windows = known(windows.FOLDERID_Windows, `C:\Windows`)
	p.ProgramData = known(windows.FOLDERID_ProgramData, `C:\ProgramData`)
	p.Drive = filepath.VolumeName(p.Windows) + `\`
	for _, name := range []string{"ProgramFiles", "ProgramFiles(x86)"} {
		if path := os.Getenv(name); path != "" {
			p.Programs = append(p.Programs, filepath.Clean(path))
		}
	}
	return p
}

// Admin tells whether Strizer runs as administrator.
func Admin() bool { return windows.GetCurrentProcessToken().IsElevated() }

// Running are the names of the programs that are open, in small letters.
func Running() map[string]bool {
	found := map[string]bool{}
	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return found
	}
	defer func() { _ = windows.CloseHandle(snapshot) }()
	entry := windows.ProcessEntry32{Size: uint32(unsafe.Sizeof(windows.ProcessEntry32{}))}
	for err = windows.Process32First(snapshot, &entry); err == nil; err = windows.Process32Next(snapshot, &entry) {
		found[strings.ToLower(windows.UTF16ToString(entry.ExeFile[:]))] = true
	}
	return found
}
