//go:build windows

package drives

import (
	"usb-resetter/internal/model"
	"usb-resetter/internal/safety"
)

// WindowsLister enumerates disks with native Windows APIs. It never launches
// PowerShell, so the periodic UI refresh cannot flash a console window.
type WindowsLister struct{}

func (WindowsLister) List() ([]model.Drive, error) {
	all, err := listNativeDisks()
	if err != nil {
		return nil, err
	}
	return safety.USBCandidates(all), nil
}

// ListAllUnfiltered is used immediately before a wipe so safety can re-check
// the live disk, including non-USB devices that must never be targeted.
func ListAllUnfiltered() ([]model.Drive, error) {
	all, err := listNativeDisks()
	if err != nil {
		return nil, err
	}
	return safety.Annotate(all), nil
}
