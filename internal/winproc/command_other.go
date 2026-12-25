//go:build !windows

package winproc

import "os/exec"

const CREATE_NO_WINDOW = 0x08000000

func Command(name string, args ...string) *exec.Cmd {
	return exec.Command(name, args...)
}

func Hide(cmd *exec.Cmd) {}
