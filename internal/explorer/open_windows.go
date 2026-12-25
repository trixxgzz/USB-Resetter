//go:build windows

package explorer

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

const swShowNormal = 1

var (
	shell32          = windows.NewLazySystemDLL("shell32.dll")
	procShellExecute = shell32.NewProc("ShellExecuteW")
)

// Open shows a visible File Explorer window for the formatted drive.
// explorer.exe must not be started with HideWindow or CREATE_NO_WINDOW.
func Open(letter string) error {
	root, err := RootPath(letter)
	if err != nil {
		return err
	}
	if _, err := os.Stat(root); err != nil {
		return fmt.Errorf("drive %s is not available: %w", root, err)
	}

	verb, err := syscall.UTF16PtrFromString("open")
	if err != nil {
		return err
	}
	file, err := syscall.UTF16PtrFromString(root)
	if err != nil {
		return err
	}
	ret, _, _ := procShellExecute.Call(
		0,
		uintptr(unsafe.Pointer(verb)),
		uintptr(unsafe.Pointer(file)),
		0,
		0,
		swShowNormal,
	)
	if ret <= 32 {
		return fmt.Errorf("could not open %s in File Explorer (ShellExecute=%d)", root, ret)
	}
	return nil
}
