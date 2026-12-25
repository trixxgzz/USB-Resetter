package safety

import (
	"testing"

	"usb-resetter/internal/model"
)

func usbStick() model.Drive {
	return model.Drive{
		Number:         2,
		FriendlyName:   "SanDisk Ultra USB 3.0",
		SizeBytes:      32 * 1024 * 1024 * 1024,
		BusType:        "USB",
		MediaType:      "Removable Media",
		PartitionStyle: "MBR",
		IsRemovable:    true,
		DriveLetters:   []string{"E"},
		Partitions: []model.Partition{
			{Number: 1, Letter: "E", FileSystem: "FAT32", SizeBytes: 32 * 1024 * 1024 * 1024},
		},
	}
}

func TestSafeUSBStickPasses(t *testing.T) {
	dec := Evaluate(usbStick())
	if !dec.Allowed {
		t.Fatalf("expected USB stick to pass, got %s", dec.Reason)
	}
	if err := AssertSafeTarget(usbStick()); err != nil {
		t.Fatal(err)
	}
}

func TestCleanedUSBWithNoPartitionOrLetterStillPasses(t *testing.T) {
	cleaned := model.Drive{
		Number:         1,
		FriendlyName:   "SanDisk Ultra USB 3.0",
		SizeBytes:      32 * 1024 * 1024 * 1024,
		BusType:        "USB",
		MediaType:      "Removable Media",
		PartitionStyle: "RAW",
		IsRemovable:    true,
		DriveLetters:   nil,
		Partitions:     nil,
	}
	if err := AssertSafeTarget(cleaned); err != nil {
		t.Fatalf("a just-cleaned USB with no partition or letter must remain resettable: %v", err)
	}
	listed := USBCandidates([]model.Drive{cleaned})
	if len(listed) != 1 || !listed[0].Safe {
		t.Fatalf("cleaned USB should stay visible and selectable, got %+v", listed)
	}
}

func TestInternalAndSystemDisksNeverPass(t *testing.T) {
	cases := []model.Drive{
		{Number: 0, FriendlyName: "Samsung NVMe", SizeBytes: 512 << 30, BusType: "NVMe", IsSystem: true, IsBoot: true, DriveLetters: []string{"C"}},
		{Number: 0, FriendlyName: "NVMe even if USB flag spoofed", SizeBytes: 512 << 30, BusType: "NVMe", IsRemovable: true},
		{Number: 1, FriendlyName: "WDC SATA HDD", SizeBytes: 1000 << 30, BusType: "SATA"},
		{Number: 1, FriendlyName: "ATA disk", SizeBytes: 1000 << 30, BusType: "ATA"},
		{Number: 1, FriendlyName: "RAID volume", SizeBytes: 1000 << 30, BusType: "RAID"},
		{Number: 1, FriendlyName: "SAS array", SizeBytes: 1000 << 30, BusType: "SAS"},
		{Number: 1, FriendlyName: "SCSI disk", SizeBytes: 1000 << 30, BusType: "SCSI"},
		{Number: 3, FriendlyName: "Storage Space", SizeBytes: 1000 << 30, BusType: "Spaces"},
		{Number: 4, FriendlyName: "iSCSI lun", SizeBytes: 1000 << 30, BusType: "iSCSI"},
		{Number: 5, FriendlyName: "Unknown bus", SizeBytes: 64 << 30, BusType: ""},
		{Number: 6, FriendlyName: "SD reader internal", SizeBytes: 64 << 30, BusType: "SD"},
	}
	for _, d := range cases {
		dec := Evaluate(d)
		if dec.Allowed {
			t.Errorf("disk %d (%s, bus %s) must never pass", d.Number, d.FriendlyName, d.BusType)
		}
		if err := AssertSafeTarget(d); err == nil {
			t.Errorf("AssertSafeTarget allowed disk %d bus %s", d.Number, d.BusType)
		}
	}
}

func TestUSBSystemBootPagefileRejected(t *testing.T) {
	base := usbStick()

	sys := base
	sys.IsSystem = true
	if Evaluate(sys).Allowed {
		t.Fatal("USB system disk must be rejected")
	}

	boot := base
	boot.IsBoot = true
	if Evaluate(boot).Allowed {
		t.Fatal("USB boot disk must be rejected")
	}

	page := base
	page.HasPagefile = true
	if Evaluate(page).Allowed {
		t.Fatal("USB disk with pagefile must be rejected")
	}

	cDrive := base
	cDrive.DriveLetters = []string{"C"}
	if Evaluate(cDrive).Allowed {
		t.Fatal("disk holding C: must be rejected")
	}

	partSys := base
	partSys.Partitions = []model.Partition{{Number: 1, Letter: "C", IsSystem: true, IsBoot: true}}
	if Evaluate(partSys).Allowed {
		t.Fatal("disk with system partition must be rejected")
	}
}

func TestUSBCandidatesHidesInternalDisks(t *testing.T) {
	list := USBCandidates([]model.Drive{
		usbStick(),
		{Number: 0, FriendlyName: "System NVMe", SizeBytes: 512 << 30, BusType: "NVMe", IsSystem: true, DriveLetters: []string{"C"}},
		{Number: 1, FriendlyName: "Data SATA", SizeBytes: 2000 << 30, BusType: "SATA"},
	})
	if len(list) != 1 {
		t.Fatalf("expected only the USB stick, got %d drives", len(list))
	}
	if list[0].Number != 2 || !list[0].Safe {
		t.Fatalf("unexpected candidate: %+v", list[0])
	}
}

func TestReadOnlyAndTinyUSBRejected(t *testing.T) {
	ro := usbStick()
	ro.IsReadOnly = true
	if Evaluate(ro).Allowed {
		t.Fatal("read-only USB must be rejected")
	}
	tiny := usbStick()
	tiny.SizeBytes = 1024
	if Evaluate(tiny).Allowed {
		t.Fatal("tiny USB must be rejected")
	}
}
