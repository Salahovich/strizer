package door

import (
	"os"
	"os/exec"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// StartHidden runs Strizer on its own.
func StartHidden() error {
	path, err := os.Executable()
	if err != nil {
		return err
	}
	return startAlone(path, packaged(), "--hidden")
}

// startAlone runs a program that does not end with this one. Firefox ends all
// programs that belong to the one it started, unless they leave its job.
//
// An app from a package, such as Claude Desktop, gives its programs another
// folder for their data without telling them. Strizer would have an empty list
// there, so then the shell of Windows has to be the one that starts it.
func startAlone(path string, byShell bool, args ...string) error {
	var parent syscall.Handle
	if byShell {
		shell, err := openShell()
		if err != nil {
			return err
		}
		defer func() { _ = windows.CloseHandle(shell) }()
		parent = syscall.Handle(shell)
	}
	var err error
	for _, flags := range []uint32{windows.CREATE_BREAKAWAY_FROM_JOB, 0} {
		cmd := exec.Command(path, args...)
		cmd.SysProcAttr = &syscall.SysProcAttr{
			CreationFlags: flags | windows.DETACHED_PROCESS | windows.CREATE_NEW_PROCESS_GROUP,
			ParentProcess: parent,
		}
		if err = cmd.Start(); err == nil {
			return cmd.Process.Release()
		}
	}
	return err
}

func openShell() (windows.Handle, error) {
	var id uint32
	if _, err := windows.GetWindowThreadProcessId(windows.GetShellWindow(), &id); err != nil {
		return 0, err
	}
	return windows.OpenProcess(windows.PROCESS_CREATE_PROCESS|windows.PROCESS_DUP_HANDLE, false, id)
}

var (
	packageName = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetCurrentPackageFullName")
	allow       = windows.NewLazySystemDLL("user32.dll").NewProc("AllowSetForegroundWindow")
)

// packaged tells whether this program belongs to an app from a package.
func packaged() bool {
	const noPackage = windows.Errno(15700)
	var length uint32
	result, _, _ := packageName.Call(uintptr(unsafe.Pointer(&length)), 0)
	return windows.Errno(result) != noPackage
}

// allowForeground lets the window of Strizer come to the front. Windows gives that
// right to a program that the one in front has started, and it can hand it on.
func allowForeground() {
	const anyProcess = 0xFFFFFFFF
	_, _, _ = allow.Call(anyProcess)
}
