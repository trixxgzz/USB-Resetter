//go:build windows

package reset

import (
	"fmt"
	"os"
	"strings"
	"time"

	"usb-resetter/internal/diskpart"
	"usb-resetter/internal/drives"
	"usb-resetter/internal/fat32"
	"usb-resetter/internal/model"
	"usb-resetter/internal/safety"
	"usb-resetter/internal/winproc"
)

func liveInventory() ([]model.Drive, error) {
	return drives.ListAllUnfiltered()
}

func (e *Engine) runLive(drive model.Drive, plan diskpart.Plan) (string, error) {
	if err := safety.AssertSafeTarget(drive); err != nil {
		return "", err
	}

	e.setStep(1, "Wiping partition table and hidden boot layouts")
	if out, err := runDiskpart(diskpart.StepClean, plan.Clean); err != nil {
		return "", fmt.Errorf("clean failed: %w (%s)", err, out)
	} else {
		e.log(out)
	}

	e.setStep(2, "Initializing "+strings.ToUpper(plan.PartitionStyle))
	if out, err := runDiskpart(diskpart.StepConvert, plan.Convert); err != nil {
		return "", fmt.Errorf("convert failed: %w (%s)", err, out)
	} else {
		e.log(out)
	}

	e.setStep(3, "Creating one primary partition across the full drive")
	if out, err := runDiskpart(diskpart.StepCreate, plan.CreatePartition); err != nil {
		return "", fmt.Errorf("create partition failed: %w (%s)", err, out)
	} else {
		e.log(out)
	}

	e.setStep(4, "Formatting "+plan.Options.FileSystem)
	usedFallback := false
	if out, err := runDiskpart(diskpart.StepFormat, plan.Format); err != nil {
		e.log(out)
		if plan.NeedsLargeFAT32 || isFAT32SizeRefusal(out+err.Error()) {
			e.log("Native FAT32 format refused this volume; using the built-in FAT32 writer")
			if err := e.formatLargeFAT32(drive, plan); err != nil {
				return "", err
			}
			usedFallback = true
		} else {
			return "", fmt.Errorf("format failed: %w (%s)", err, out)
		}
	} else {
		e.log(out)
	}

	e.setStep(5, "Assigning a drive letter")
	if !usedFallback {
		if out, err := runDiskpart(diskpart.StepAssign, plan.Assign); err != nil {
			return "", fmt.Errorf("assign failed: %w (%s)", err, out)
		} else {
			e.log(out)
		}
	}

	letter, err := waitForLetter(drive.Number)
	if err != nil {
		return "", err
	}

	e.setStep(6, "Verifying the new factory volume")
	if err := verifyVolume(drive.Number, letter, plan.Options.FileSystem, plan.Options.Label); err != nil {
		return "", err
	}
	e.log(fmt.Sprintf("Verified %s: as %s labeled %q", letter, plan.Options.FileSystem, plan.Options.Label))
	return letter, nil
}

func (e *Engine) formatLargeFAT32(drive model.Drive, plan diskpart.Plan) error {
	if out, err := runDiskpart(diskpart.StepAssign, plan.Assign); err != nil {
		return fmt.Errorf("assign before FAT32 fallback failed: %w (%s)", err, out)
	}
	letter, err := waitForLetter(drive.Number)
	if err != nil {
		return err
	}
	e.log("Writing FAT32 structures to " + letter + ":")
	if err := formatVolumeFAT32(letter, drive.SizeBytes, plan.Options.Label, plan.Options.Quick); err != nil {
		return err
	}
	return nil
}

func runDiskpart(step diskpart.Step, script string) (string, error) {
	f, err := os.CreateTemp("", "usb-resetter-*.txt")
	if err != nil {
		return "", err
	}
	path := f.Name()
	defer os.Remove(path)
	if _, err := f.WriteString(script); err != nil {
		f.Close()
		return "", err
	}
	if err := f.Close(); err != nil {
		return "", err
	}
	cmd := winproc.Command("diskpart.exe", "/s", path)
	out, err := cmd.CombinedOutput()
	text := strings.TrimSpace(string(out))
	if checkErr := diskpart.Check(step, text, err); checkErr != nil {
		return text, checkErr
	}
	return text, nil
}

func isFAT32SizeRefusal(msg string) bool {
	l := strings.ToLower(msg)
	return strings.Contains(l, "too big") ||
		strings.Contains(l, "volume size is too") ||
		strings.Contains(l, "32 gb") ||
		strings.Contains(l, "32gb") ||
		strings.Contains(l, "fat32") && strings.Contains(l, "cannot")
}

func waitForLetter(disk int) (string, error) {
	var last error
	for i := 0; i < 20; i++ {
		letter, err := partitionLetter(disk)
		if err == nil && letter != "" {
			return letter, nil
		}
		last = err
		time.Sleep(250 * time.Millisecond)
	}
	if last == nil {
		last = fmt.Errorf("no drive letter assigned")
	}
	return "", last
}

func partitionLetter(disk int) (string, error) {
	return drives.PartitionLetter(disk)
}

func verifyVolume(disk int, letter, fs, label string) error {
	list, err := drives.ListAllUnfiltered()
	if err != nil {
		return err
	}
	drive, ok := safety.FindByNumber(list, disk)
	if !ok {
		return fmt.Errorf("disk %d disappeared after format", disk)
	}
	if err := safety.AssertSafeTarget(drive); err != nil {
		return err
	}
	if len(drive.Partitions) != 1 {
		return fmt.Errorf("expected a single partition after reset, found %d", len(drive.Partitions))
	}
	gotFS := drive.Partitions[0].FileSystem
	if !strings.EqualFold(gotFS, fs) && !(strings.EqualFold(fs, "FAT32") && strings.Contains(strings.ToUpper(gotFS), "FAT")) {
		return fmt.Errorf("filesystem is %s, expected %s", gotFS, fs)
	}
	if label != "" && drive.Partitions[0].Label != "" && !strings.EqualFold(drive.Partitions[0].Label, label) {
		return fmt.Errorf("volume label is %q, expected %q", drive.Partitions[0].Label, label)
	}
	_ = letter
	return nil
}

func formatVolumeFAT32(letter string, diskSize uint64, volumeLabel string, quick bool) error {
	path := `\\.\` + letter + `:`
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		return fmt.Errorf("open volume %s: %w", path, err)
	}
	defer f.Close()

	if err := lockAndDismount(f); err != nil {
		return err
	}
	defer unlockVolume(f)

	size, err := volumeSize(f, diskSize)
	if err != nil {
		return err
	}
	return fat32.Format(f, fat32.Options{
		Label:      volumeLabel,
		Quick:      quick,
		VolumeSize: size,
	})
}
