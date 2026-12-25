package drives

import "usb-resetter/internal/model"

// Lister enumerates physical disks.
type Lister interface {
	List() ([]model.Drive, error)
}
