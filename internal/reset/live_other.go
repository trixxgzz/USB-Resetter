//go:build !windows

package reset

import (
	"fmt"

	"usb-resetter/internal/diskpart"
	"usb-resetter/internal/model"
)

func liveInventory() ([]model.Drive, error) {
	return nil, fmt.Errorf("live disk inventory is only available on Windows")
}

func (e *Engine) runLive(drive model.Drive, plan diskpart.Plan) (string, error) {
	return "", fmt.Errorf("live USB reset is only available on Windows")
}
