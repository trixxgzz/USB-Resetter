package safety

import (
	"fmt"
	"strings"

	"usb-resetter/internal/model"
)

const (
	minUSBSizeBytes = 8 * 1024 * 1024 // 8 MiB; smaller devices are not treated as resettable sticks
)

// Decision is the result of evaluating one disk against the safety policy.
type Decision struct {
	Allowed bool
	Reason  string
}

// Evaluate applies the USB-only safety policy. Internal, system, boot, and
// pagefile disks never pass, even if a caller spoofs other fields.
func Evaluate(d model.Drive) Decision {
	bus := normalizeBus(d.BusType)

	if d.Number < 0 {
		return deny("disk number is invalid")
	}
	if d.SizeBytes == 0 {
		return deny("disk reports a size of zero")
	}
	if d.IsSystem {
		return deny("disk is marked as a system disk")
	}
	if d.IsBoot {
		return deny("disk is marked as a boot disk")
	}
	if d.HasPagefile {
		return deny("disk hosts a pagefile")
	}
	if hostsProtectedPartition(d) {
		return deny("disk contains a system, boot, or EFI-protected OS partition")
	}
	if hostsSystemLetter(d) {
		return deny("disk holds the Windows system volume")
	}
	if isInternalBus(bus) {
		return deny(fmt.Sprintf("bus type %s is internal storage", displayBus(d.BusType)))
	}
	if bus != "USB" {
		return deny(fmt.Sprintf("bus type %s is not USB", displayBus(d.BusType)))
	}
	if d.IsOffline {
		return deny("disk is offline")
	}
	if d.IsReadOnly {
		return deny("disk is read-only")
	}
	if d.SizeBytes < minUSBSizeBytes {
		return deny("disk is too small to reset safely")
	}
	if looksLikeSystemName(d.FriendlyName) {
		return deny("disk name matches a known internal/system device")
	}

	return Decision{Allowed: true}
}

// AssertSafeTarget is the last check before any wipe command is issued.
func AssertSafeTarget(d model.Drive) error {
	dec := Evaluate(d)
	if !dec.Allowed {
		return fmt.Errorf("refusing to reset disk %d (%s): %s", d.Number, d.FriendlyName, dec.Reason)
	}
	if normalizeBus(d.BusType) != "USB" {
		return fmt.Errorf("refusing to reset disk %d: bus type is not USB", d.Number)
	}
	return nil
}

// Annotate copies safety results onto each drive for the UI.
func Annotate(drives []model.Drive) []model.Drive {
	out := make([]model.Drive, len(drives))
	for i, d := range drives {
		dec := Evaluate(d)
		d.Safe = dec.Allowed
		d.UnsafeReason = dec.Reason
		out[i] = d
	}
	return out
}

// USBCandidates returns disks that should appear in the picker: USB bus only.
// Unsafe USB disks (for example a Windows-to-Go boot stick) stay visible but locked.
func USBCandidates(drives []model.Drive) []model.Drive {
	annotated := Annotate(drives)
	out := make([]model.Drive, 0, len(annotated))
	for _, d := range annotated {
		if normalizeBus(d.BusType) == "USB" {
			out = append(out, d)
		}
	}
	return out
}

// FindByNumber locates a disk in a freshly enumerated list.
func FindByNumber(drives []model.Drive, number int) (model.Drive, bool) {
	for _, d := range drives {
		if d.Number == number {
			return d, true
		}
	}
	return model.Drive{}, false
}

func deny(reason string) Decision {
	return Decision{Allowed: false, Reason: reason}
}

func normalizeBus(bus string) string {
	b := strings.ToUpper(strings.TrimSpace(bus))
	b = strings.ReplaceAll(b, " ", "")
	b = strings.ReplaceAll(b, "-", "")
	b = strings.ReplaceAll(b, "_", "")
	switch b {
	case "USB", "USBATTACHEDSCSI", "UAS":
		return "USB"
	default:
		return b
	}
}

func displayBus(bus string) string {
	if strings.TrimSpace(bus) == "" {
		return "(unknown)"
	}
	return bus
}

func isInternalBus(bus string) bool {
	switch bus {
	case "NVME", "SATA", "ATA", "SAS", "SCSI", "RAID", "PCIE", "PCI",
		"SPACES", "STORAGESPACES", "FILEBACKEDVIRTUAL", "VIRTUAL",
		"ISCSI", "FibreChannel", "FIBRECHANNEL", "FC", "SCM", "PMEM":
		return true
	default:
		return false
	}
}

func hostsProtectedPartition(d model.Drive) bool {
	for _, p := range d.Partitions {
		if p.IsBoot || p.IsSystem {
			return true
		}
	}
	return false
}

func hostsSystemLetter(d model.Drive) bool {
	for _, letter := range d.DriveLetters {
		if strings.EqualFold(strings.TrimSuffix(letter, ":"), "C") {
			return true
		}
	}
	for _, p := range d.Partitions {
		if strings.EqualFold(strings.TrimSuffix(p.Letter, ":"), "C") {
			return true
		}
	}
	return false
}

func looksLikeSystemName(name string) bool {
	n := strings.ToLower(name)
	needles := []string{
		"nvme",
		"samsung ssd 9",
		"windows boot",
	}
	for _, needle := range needles {
		if strings.Contains(n, needle) && !strings.Contains(n, "usb") {
			return true
		}
	}
	return false
}
