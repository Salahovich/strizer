package scan

import (
	"errors"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

// line is FILE_ID_BOTH_DIR_INFO. It has the size on the drive and the number of
// the file, so no file has to be opened to know them.
type line struct {
	next        uint32
	_           uint32
	created     int64
	accessed    int64
	written     int64
	changed     int64
	size        int64
	alloc       int64
	attributes  uint32
	nameLength  uint32
	tag         uint32 // of a reparse point
	shortLength int8
	short       [12]uint16
	file        uint64
	name        [1]uint16
}

const (
	bufferSize = 128 << 10
	// A link that stands for another place, unlike the files of OneDrive.
	surrogate = 0x20000000
	// epoch is 1970 in the time of Windows, and tick how many of its steps are a second.
	epoch = 116444736000000000
	tick  = 10_000_000
)

type reader struct{ buffer []uint64 }

func newReader() *reader { return &reader{buffer: make([]uint64, bufferSize/8)} }

// prepare lets an administrator read the folders of other people, too.
func prepare() {
	var token windows.Token
	if windows.OpenProcessToken(windows.CurrentProcess(), windows.TOKEN_ADJUST_PRIVILEGES|windows.TOKEN_QUERY, &token) != nil {
		return
	}
	defer token.Close()
	name, _ := windows.UTF16PtrFromString("SeBackupPrivilege")
	privileges := windows.Tokenprivileges{PrivilegeCount: 1}
	if windows.LookupPrivilegeValue(nil, name, &privileges.Privileges[0].Luid) != nil {
		return
	}
	privileges.Privileges[0].Attributes = windows.SE_PRIVILEGE_ENABLED
	_ = windows.AdjustTokenPrivileges(token, false, &privileges, 0, nil, nil)
}

// long makes a path that can have more than 260 characters.
func long(path string) string {
	if strings.HasPrefix(path, `\\`) {
		return path
	}
	return `\\?\` + path
}

func (r *reader) read(path string, into []entry) ([]entry, error) {
	name, err := windows.UTF16PtrFromString(long(path))
	if err != nil {
		return into, err
	}
	handle, err := windows.CreateFile(name, windows.FILE_LIST_DIRECTORY|windows.SYNCHRONIZE,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil,
		windows.OPEN_EXISTING, windows.FILE_FLAG_BACKUP_SEMANTICS, 0)
	if err != nil {
		return into, err
	}
	defer func() { _ = windows.CloseHandle(handle) }()
	start := unsafe.Pointer(&r.buffer[0])
	for {
		err := windows.GetFileInformationByHandleEx(handle, windows.FileIdBothDirectoryInfo, (*byte)(start), bufferSize)
		if errors.Is(err, windows.ERROR_NO_MORE_FILES) {
			return into, nil
		}
		if err != nil {
			return into, err
		}
		for at := start; ; {
			l := (*line)(at)
			letters := unsafe.Slice(&l.name[0], l.nameLength/2)
			if name := windows.UTF16ToString(letters); name != "." && name != ".." {
				into = append(into, l.entry(path, name))
			}
			if l.next == 0 {
				break
			}
			at = unsafe.Add(at, l.next)
		}
	}
}

func (l *line) entry(folder, name string) entry {
	e := entry{name: name, size: l.size, alloc: l.alloc, changed: (l.written - epoch) / tick, file: l.file}
	has := func(attribute uint32) bool { return l.attributes&attribute != 0 }
	if has(windows.FILE_ATTRIBUTE_SYSTEM) {
		e.flags |= System
	}
	if has(windows.FILE_ATTRIBUTE_REPARSE_POINT) && l.tag&surrogate != 0 {
		e.flags |= Link
	}
	if has(windows.FILE_ATTRIBUTE_RECALL_ON_DATA_ACCESS | windows.FILE_ATTRIBUTE_RECALL_ON_OPEN | windows.FILE_ATTRIBUTE_OFFLINE) {
		e.flags |= Cloud
	}
	if has(windows.FILE_ATTRIBUTE_DIRECTORY) {
		e.flags |= Dir
		e.size, e.alloc, e.changed = 0, 0, 0
		return e
	}
	if has(windows.FILE_ATTRIBUTE_COMPRESSED | windows.FILE_ATTRIBUTE_SPARSE_FILE) {
		e.alloc = sizeOnDrive(folder, name, e.alloc)
	}
	return e
}

var compressedSize = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetCompressedFileSizeW")

// sizeOnDrive asks for a file that is compressed or has holes in it.
func sizeOnDrive(folder, name string, otherwise int64) int64 {
	path, err := windows.UTF16PtrFromString(long(strings.TrimSuffix(folder, `\`) + `\` + name))
	if err != nil {
		return otherwise
	}
	var high uint32
	low, _, err := compressedSize.Call(uintptr(unsafe.Pointer(path)), uintptr(unsafe.Pointer(&high)))
	if uint32(low) == ^uint32(0) && !errors.Is(err, windows.ERROR_SUCCESS) {
		return otherwise
	}
	return int64(high)<<32 | int64(uint32(low))
}
