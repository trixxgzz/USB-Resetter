//go:build windows

package reset

import (
	"fmt"
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	fsctlLockVolume     = 0x00090018
	fsctlUnlockVolume   = 0x0009001C
	fsctlDismountVolume = 0x00090020
	ioctlDiskGetLength  = 0x0007405C
)

func lockAndDismount(f *os.File) error {
	if err := deviceIoControl(f, fsctlLockVolume); err != nil {
		return fmt.Errorf("lock volume: %w", err)
	}
	if err := deviceIoControl(f, fsctlDismountVolume); err != nil {
		return fmt.Errorf("dismount volume: %w", err)
	}
	return nil
}

func unlockVolume(f *os.File) {
	_ = deviceIoControl(f, fsctlUnlockVolume)
}

func deviceIoControl(f *os.File, code uint32) error {
	var bytesReturned uint32
	return windows.DeviceIoControl(
		windows.Handle(f.Fd()),
		code,
		nil,
		0,
		nil,
		0,
		&bytesReturned,
		nil,
	)
}

func volumeSize(f *os.File, fallback uint64) (int64, error) {
	var length int64
	var bytesReturned uint32
	err := windows.DeviceIoControl(
		windows.Handle(f.Fd()),
		ioctlDiskGetLength,
		nil,
		0,
		(*byte)(unsafe.Pointer(&length)),
		uint32(unsafe.Sizeof(length)),
		&bytesReturned,
		nil,
	)
	if err != nil || length <= 0 {
		if fallback == 0 {
			if err != nil {
				return 0, err
			}
			return 0, fmt.Errorf("could not read volume size")
		}
		return int64(fallback), nil
	}
	return length, nil
}
