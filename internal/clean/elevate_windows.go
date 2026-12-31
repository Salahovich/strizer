package clean

import (
	"errors"
	"os"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

var shellExecute = windows.NewLazySystemDLL("shell32.dll").NewProc("ShellExecuteExW")

// execution is SHELLEXECUTEINFOW.
type execution struct {
	size                              uint32
	mask                              uint32
	window                            windows.HWND
	verb, file, parameters, directory *uint16
	show                              int32
	instance                          windows.Handle
	list                              uintptr
	class                             *uint16
	key                               windows.Handle
	hotkey                            uint32
	icon                              windows.Handle
	process                           windows.Handle
}

// Elevate lets Windows ask the person for the rights of an administrator, and then deletes what these
// rules take. It returns when that is done.
func Elevate(names []string) error {
	program, err := os.Executable()
	if err != nil {
		return err
	}
	return start("runas", program, AdminFlag+" "+strings.Join(names, ","))
}

func start(verb, program, parameters string) error {
	const keepProcess, noWindows, hidden = 0x40, 0x400, 0
	text := func(s string) *uint16 {
		pointer, _ := windows.UTF16PtrFromString(s)
		return pointer
	}
	e := execution{mask: keepProcess | noWindows, verb: text(verb), file: text(program), parameters: text(parameters), show: hidden}
	e.size = uint32(unsafe.Sizeof(e))
	if ok, _, err := shellExecute.Call(uintptr(unsafe.Pointer(&e))); ok == 0 {
		if errors.Is(err, windows.ERROR_CANCELLED) {
			return errors.New("You did not give the permission that Windows asked for.")
		}
		return errors.New("Windows did not start the part of Strizer that needs an administrator.")
	}
	defer windows.CloseHandle(e.process)
	if _, err := windows.WaitForSingleObject(e.process, windows.INFINITE); err != nil {
		return err
	}
	var code uint32
	if err := windows.GetExitCodeProcess(e.process, &code); err != nil {
		return err
	}
	if code != 0 {
		return errors.New("Windows still uses a part of it.")
	}
	return nil
}
