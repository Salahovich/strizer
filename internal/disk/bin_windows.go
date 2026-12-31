package disk

import (
	"errors"
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	shell32       = windows.NewLazySystemDLL("shell32.dll")
	fileOperation = shell32.NewProc("SHFileOperationW")
	emptyBin      = shell32.NewProc("SHEmptyRecycleBinW")
)

// ErrTooLong is for a path that the recycle bin of Windows does not take.
var ErrTooLong = errors.New("The path is too long for the recycle bin.")

// operation is SHFILEOPSTRUCTW.
type operation struct {
	window   uintptr
	what     uint32
	from     *uint16
	to       *uint16
	flags    uint16
	canceled int32
	names    uintptr
	title    *uint16
}

// Recycle moves something to the recycle bin. Windows itself asks when it
// would have to delete it for good, such as when it is bigger than the bin.
func Recycle(path string) error {
	const (
		remove   = 3
		undo     = 0x40
		silent   = 0x4
		noAsking = 0x10
		noErrors = 0x400
		warnNuke = 0x4000
	)
	name, err := windows.UTF16FromString(path)
	if err != nil {
		return err
	}
	if len(name) > windows.MAX_PATH {
		return ErrTooLong
	}
	// It is a list, which ends with one more zero.
	name = append(name, 0)
	job := operation{what: remove, from: &name[0], flags: undo | silent | noAsking | noErrors | warnNuke}
	result, _, _ := fileOperation.Call(uintptr(unsafe.Pointer(&job)))
	if job.canceled != 0 {
		return errors.New("It was not deleted, because you said no.")
	}
	if result != 0 {
		return errors.New("Windows could not move it to the recycle bin.")
	}
	if _, err := os.Lstat(path); err == nil {
		return errors.New("Windows left it where it is.")
	}
	return nil
}

// EmptyBin deletes what is in the recycle bin of a drive.
func EmptyBin(root string) error {
	const quiet = 0x1 | 0x2 | 0x4
	path, err := windows.UTF16PtrFromString(root)
	if err != nil {
		return err
	}
	if result, _, _ := emptyBin.Call(0, uintptr(unsafe.Pointer(path)), quiet); int32(result) < 0 {
		return errors.New("Windows could not empty the recycle bin.")
	}
	return nil
}
