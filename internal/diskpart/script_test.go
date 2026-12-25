package diskpart

import (
	"fmt"
	"strings"
	"testing"
)

func TestBuildPlanEveryFilesystemLabelAndQuickCombination(t *testing.T) {
	filesystems := []string{"exFAT", "FAT32", "NTFS"}
	labels := map[string][]string{
		"exFAT": {"USB Drive", "KINGSTON", "My Stick"},
		"FAT32": {"USB DRIVE", "KINGSTON", "MY STICK"},
		"NTFS":  {"USB Drive", "Factory Reset", "Backup Volume 01"},
	}
	quicks := []bool{true, false}

	for _, fs := range filesystems {
		for _, label := range labels[fs] {
			for _, quick := range quicks {
				name := fmt.Sprintf("%s/%s/quick=%v", fs, label, quick)
				t.Run(name, func(t *testing.T) {
					plan, err := BuildPlan(Options{
						DiskNumber: 3,
						FileSystem: fs,
						Label:      label,
						Quick:      quick,
						SizeBytes:  64 * 1024 * 1024 * 1024,
					})
					if err != nil {
						t.Fatal(err)
					}
					assertContains(t, plan.Clean, "select disk 3")
					assertContains(t, plan.Clean, "clean")
					assertContains(t, plan.Clean, "online disk noerr")
					assertContains(t, plan.Convert, "convert mbr")
					assertContains(t, plan.CreatePartition, "create partition primary")
					assertContains(t, plan.Assign, "assign")

					token, err := DiskpartFS(fs)
					if err != nil {
						t.Fatal(err)
					}
					assertContains(t, plan.Format, "format fs="+token)
					assertContains(t, plan.Format, `label="`+plan.Options.Label+`"`)
					if quick {
						if !strings.Contains(plan.Format, " quick") {
							t.Fatalf("quick format script missing quick: %s", plan.Format)
						}
					} else if strings.Contains(plan.Format, " quick") {
						t.Fatalf("full format script must omit quick: %s", plan.Format)
					}

					if !strings.Contains(plan.Full, "clean") || !strings.Contains(plan.Full, "create partition primary") {
						t.Fatalf("full script incomplete: %s", plan.Full)
					}
					if fs == "FAT32" && !plan.NeedsLargeFAT32 {
						t.Fatal("64 GB FAT32 should be flagged as exceeding the native 32 GB Windows limit")
					}
					if fs != "FAT32" && plan.NeedsLargeFAT32 {
						t.Fatal("only FAT32 should set the large-volume flag")
					}
				})
			}
		}
	}
}

func TestSmallFAT32DoesNotNeedFallback(t *testing.T) {
	plan, err := BuildPlan(Options{
		DiskNumber: 2,
		FileSystem: "FAT32",
		Label:      "USB DRIVE",
		Quick:      true,
		SizeBytes:  16 * 1024 * 1024 * 1024,
	})
	if err != nil {
		t.Fatal(err)
	}
	if plan.NeedsLargeFAT32 {
		t.Fatal("16 GB FAT32 should use native Windows formatting")
	}
}

func TestGPTUsedAbove2TiB(t *testing.T) {
	plan, err := BuildPlan(Options{
		DiskNumber: 4,
		FileSystem: "exFAT",
		Label:      "BIG USB",
		Quick:      true,
		SizeBytes:  3 * 1024 * 1024 * 1024 * 1024,
	})
	if err != nil {
		t.Fatal(err)
	}
	if plan.PartitionStyle != "gpt" {
		t.Fatalf("expected GPT above 2 TiB, got %s", plan.PartitionStyle)
	}
	assertContains(t, plan.Convert, "convert gpt")
}

func TestRejectsUnknownFilesystemAndBadDisk(t *testing.T) {
	if _, err := BuildPlan(Options{DiskNumber: 2, FileSystem: "ISO9660", Label: "USB", Quick: true}); err == nil {
		t.Fatal("expected unknown filesystem to fail")
	}
	if _, err := BuildPlan(Options{DiskNumber: -1, FileSystem: "NTFS", Label: "USB", Quick: true}); err == nil {
		t.Fatal("expected negative disk number to fail")
	}
}

func TestScriptsNeverTargetDiskZeroByAccident(t *testing.T) {
	plan, err := BuildPlan(Options{DiskNumber: 7, FileSystem: "NTFS", Label: "DATA", Quick: false, SizeBytes: 32 << 30})
	if err != nil {
		t.Fatal(err)
	}
	for _, script := range []string{plan.Clean, plan.Convert, plan.CreatePartition, plan.Format, plan.Assign, plan.Full} {
		if strings.Contains(script, "select disk 0") {
			t.Fatalf("script unexpectedly selects disk 0: %s", script)
		}
		if !strings.Contains(script, "select disk 7") {
			t.Fatalf("script does not select the requested disk: %s", script)
		}
	}
}

func assertContains(t *testing.T, haystack, needle string) {
	t.Helper()
	if !strings.Contains(haystack, needle) {
		t.Fatalf("expected %q in:\n%s", needle, haystack)
	}
}
