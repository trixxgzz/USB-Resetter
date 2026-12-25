package drives

import (
	"sync"

	"usb-resetter/internal/model"
	"usb-resetter/internal/safety"
)

// DemoStore is a mutable mock inventory used by --demo and the preview harness.
type DemoStore struct {
	mu     sync.Mutex
	drives []model.Drive
}

// DemoLister serves the mock inventory. Prefer NewDemoStore for a live preview.
type DemoLister struct {
	store *DemoStore
}

func NewDemoStore() *DemoStore {
	return &DemoStore{drives: DemoDrives()}
}

func (s *DemoStore) List() ([]model.Drive, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]model.Drive, len(s.drives))
	copy(out, s.drives)
	return out, nil
}

func (l DemoLister) List() ([]model.Drive, error) {
	if l.store != nil {
		return l.store.List()
	}
	return NewDemoStore().List()
}

// ApplyReset rewrites one mock USB stick as a single factory volume.
func (s *DemoStore) ApplyReset(disk int, fs, label string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	letter := nextFreeLetter(s.drives, disk)
	for i, d := range s.drives {
		if d.Number != disk {
			continue
		}
		if len(d.DriveLetters) > 0 && d.DriveLetters[0] != "" {
			letter = d.DriveLetters[0]
		}
		d.PartitionStyle = "MBR"
		if d.SizeBytes > 2*1024*1024*1024*1024 {
			d.PartitionStyle = "GPT"
		}
		d.DriveLetters = []string{letter}
		d.Partitions = []model.Partition{{
			Number:     1,
			Letter:     letter,
			FileSystem: fs,
			Label:      label,
			SizeBytes:  d.SizeBytes,
			Type:       "Primary",
		}}
		s.drives[i] = d
		return letter
	}
	return letter
}

func nextFreeLetter(drives []model.Drive, exceptDisk int) string {
	used := map[string]bool{"C": true}
	for _, d := range drives {
		if d.Number == exceptDisk {
			continue
		}
		for _, letter := range d.DriveLetters {
			if letter != "" {
				used[letter] = true
			}
		}
	}
	for c := 'D'; c <= 'Z'; c++ {
		letter := string(c)
		if !used[letter] {
			return letter
		}
	}
	return "Z"
}

// DemoDrives returns mock USB sticks plus internal disks that the safety
// filter must hide. Used by --demo and the preview harness.
func DemoDrives() []model.Drive {
	all := []model.Drive{
		{
			Number:         2,
			FriendlyName:   "SanDisk Ultra USB 3.0",
			SerialNumber:   "4C530001A1B2",
			SizeBytes:      32 * 1000 * 1000 * 1000,
			BusType:        "USB",
			MediaType:      "Removable Media",
			PartitionStyle: "MBR",
			IsRemovable:    true,
			DriveLetters:   []string{"E"},
			Partitions: []model.Partition{
				{Number: 1, Letter: "E", FileSystem: "FAT32", Label: "ULTRA", SizeBytes: 32 * 1000 * 1000 * 1000, Type: "Primary"},
			},
		},
		{
			Number:         3,
			FriendlyName:   "Kingston DataTraveler 3.0",
			SerialNumber:   "0019E06B8A12",
			SizeBytes:      64 * 1000 * 1000 * 1000,
			BusType:        "USB",
			MediaType:      "Removable Media",
			PartitionStyle: "GPT",
			IsRemovable:    true,
			DriveLetters:   []string{},
			Partitions: []model.Partition{
				{Number: 1, FileSystem: "ISO9660", Label: "ESD-ISO", SizeBytes: 5 * 1000 * 1000 * 1000, Type: "Primary", IsHidden: true},
				{Number: 2, FileSystem: "FAT32", Label: "UEFI_NTFS", SizeBytes: 1 * 1000 * 1000, Type: "System", IsEFI: true, IsHidden: true},
				{Number: 3, FileSystem: "NTFS", Label: "Windows USB", SizeBytes: 58 * 1000 * 1000 * 1000, Type: "Primary", IsHidden: true},
			},
		},
		{
			Number:         4,
			FriendlyName:   "Samsung BAR Plus",
			SerialNumber:   "0375221060001234",
			SizeBytes:      128 * 1000 * 1000 * 1000,
			BusType:        "USB",
			MediaType:      "Removable Media",
			PartitionStyle: "MBR",
			IsRemovable:    true,
			DriveLetters:   []string{"F"},
			Partitions: []model.Partition{
				{Number: 1, Letter: "F", FileSystem: "exFAT", Label: "BARPLUS", SizeBytes: 128 * 1000 * 1000 * 1000, Type: "Primary"},
			},
		},
		{
			Number:         0,
			FriendlyName:   "Samsung SSD 980 PRO 1TB",
			SerialNumber:   "S5GXNX0R123456",
			SizeBytes:      1000 * 1000 * 1000 * 1000,
			BusType:        "NVMe",
			MediaType:      "SSD",
			PartitionStyle: "GPT",
			IsBoot:         true,
			IsSystem:       true,
			DriveLetters:   []string{"C"},
			Partitions: []model.Partition{
				{Number: 1, FileSystem: "FAT32", Label: "SYSTEM", SizeBytes: 100 * 1000 * 1000, Type: "System", IsEFI: true, IsSystem: true},
				{Number: 2, Letter: "C", FileSystem: "NTFS", Label: "Windows", SizeBytes: 998 * 1000 * 1000 * 1000, Type: "Primary", IsBoot: true, IsSystem: true},
			},
		},
		{
			Number:         1,
			FriendlyName:   "WDC WD20EZBX-00AYRA0",
			SerialNumber:   "WD-WX12A3456789",
			SizeBytes:      2000 * 1000 * 1000 * 1000,
			BusType:        "SATA",
			MediaType:      "HDD",
			PartitionStyle: "GPT",
			HasPagefile:    true,
			DriveLetters:   []string{"D"},
			Partitions: []model.Partition{
				{Number: 1, Letter: "D", FileSystem: "NTFS", Label: "Data", SizeBytes: 2000 * 1000 * 1000 * 1000, Type: "Primary"},
			},
		},
	}
	return safety.USBCandidates(all)
}

// DemoRawInventory is the unfiltered list used by tests to prove internals are dropped.
func DemoRawInventory() []model.Drive {
	return []model.Drive{
		{Number: 0, FriendlyName: "Samsung SSD 980 PRO 1TB", SizeBytes: 1000 << 30, BusType: "NVMe", IsSystem: true, IsBoot: true, DriveLetters: []string{"C"}},
		{Number: 1, FriendlyName: "WDC WD20EZBX", SizeBytes: 2000 << 30, BusType: "SATA", HasPagefile: true},
		{Number: 2, FriendlyName: "SanDisk Ultra USB 3.0", SizeBytes: 32 << 30, BusType: "USB", IsRemovable: true, DriveLetters: []string{"E"}},
	}
}
