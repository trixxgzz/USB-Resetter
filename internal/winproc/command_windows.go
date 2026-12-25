//go:build windows

package winproc

import (
	"os/exec"
	"syscall"
)

const (
	// CREATE_NO_WINDOW prevents a console from being allocated for the child.
	CREATE_NO_WINDOW = 0x08000000
)

// Command builds a child process that never shows a console, PowerShell,
// or diskpart window. GUI parents otherwise flash a console for every spawn.
func Command(name string, args ...string) *exec.Cmd {
	cmd := exec.Command(name, args...)
	Hide(cmd)
	return cmd
}

// Hide marks an existing command so Windows will not create a visible window.
func Hide(cmd *exec.Cmd) {
	if cmd == nil {
		return
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: CREATE_NO_WINDOW,
	}
}
