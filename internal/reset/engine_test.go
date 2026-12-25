package reset

import (
	"testing"
	"time"

	"usb-resetter/internal/drives"
	"usb-resetter/internal/model"
	"usb-resetter/internal/safety"
)

func TestDemoResetSucceedsOnUSB(t *testing.T) {
	store := drives.NewDemoStore()
	engine := New(true, store)
	drive := drives.DemoDrives()[1] // Kingston: bootable leftover layout, no drive letter
	err := engine.Start(model.ResetRequest{
		DiskNumber:       drive.Number,
		ConfirmName:      drive.FriendlyName,
		ConfirmSizeBytes: drive.SizeBytes,
		FileSystem:       "exFAT",
		Label:            "USB Drive",
		Quick:            true,
	})
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		p := engine.Progress()
		if p.Done {
			if !p.Success {
				t.Fatalf("demo reset failed: %s", p.Error)
			}
			if p.DriveLetter == "E" || p.DriveLetter == "F" || p.DriveLetter == "" {
				t.Fatalf("demo reset assigned a conflicting letter %q", p.DriveLetter)
			}
			list, _ := store.List()
			updated, _ := safety.FindByNumber(list, drive.Number)
			if len(updated.Partitions) != 1 || updated.Partitions[0].FileSystem != "exFAT" {
				t.Fatalf("demo inventory was not updated: %+v", updated)
			}
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("demo reset timed out")
}

func TestResetRefusesInternalDiskNumber(t *testing.T) {
	engine := New(false, drives.DemoLister{})
	engine.Demo = true
	err := engine.Start(model.ResetRequest{
		DiskNumber: 0,
		FileSystem: "NTFS",
		Label:      "NOPE",
		Quick:      true,
	})
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		p := engine.Progress()
		if p.Done {
			if p.Success {
				t.Fatal("reset of missing/internal disk 0 must not succeed")
			}
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("expected refusal to finish")
}

type staticLister struct{ drives []model.Drive }

func (s staticLister) List() ([]model.Drive, error) { return s.drives, nil }

func TestResetRefusesSpoofedInternalDisk(t *testing.T) {
	internal := model.Drive{
		Number:       0,
		FriendlyName: "Samsung NVMe",
		SizeBytes:    512 << 30,
		BusType:      "NVMe",
		IsSystem:     true,
		IsBoot:       true,
		DriveLetters: []string{"C"},
	}
	if safety.Evaluate(internal).Allowed {
		t.Fatal("precondition: internal disk must fail safety")
	}
	engine := New(true, staticLister{drives: []model.Drive{internal}})
	if err := engine.Start(model.ResetRequest{
		DiskNumber:       0,
		ConfirmName:      internal.FriendlyName,
		ConfirmSizeBytes: internal.SizeBytes,
		FileSystem:       "exFAT",
		Label:            "USB Drive",
		Quick:            true,
	}); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		p := engine.Progress()
		if p.Done {
			if p.Success {
				t.Fatal("internal NVMe disk was reset")
			}
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("expected safety refusal")
}
