//go:build !windows

package admin

import "fmt"

func IsAdmin() bool { return true }

func RelaunchElevated() error {
	return fmt.Errorf("UAC elevation is only available on Windows")
}
