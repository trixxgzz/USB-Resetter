//go:build !windows

package drives

import (
	"fmt"

	"usb-resetter/internal/model"
)

// WindowsLister is unavailable off Windows; callers should use DemoLister.
type WindowsLister struct{}

func (WindowsLister) List() ([]model.Drive, error) {
	return nil, fmt.Errorf("live USB inventory is only available on Windows")
}

func ListAllUnfiltered() ([]model.Drive, error) {
	return nil, fmt.Errorf("live USB inventory is only available on Windows")
}
