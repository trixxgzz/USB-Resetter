package diskpart

import (
	"fmt"
	"strings"

	"usb-resetter/internal/label"
	"usb-resetter/internal/model"
)

const (
	mbrMaxBytes      = 2 * 1024 * 1024 * 1024 * 1024 // 2 TiB
	fat32NativeLimit = 32 * 1024 * 1024 * 1024       // Windows GUI/tooling 32 GB FAT32 ceiling
)

// Options describes one factory-reset format request.
type Options struct {
	DiskNumber int
	FileSystem string
	Label      string
	Quick      bool
	SizeBytes  uint64
}

// Plan is the ordered diskpart work for a true factory reset.
type Plan struct {
	Options         Options
	PartitionStyle  string
	NeedsLargeFAT32 bool
	Clean           string
	Convert         string
	CreatePartition string
	Format          string
	Assign          string
	Full            string
	Steps           []NamedScript
}

// NamedScript is one diskpart invocation with a progress label.
type NamedScript struct {
	Name   string
	Script string
}

// NormalizeFS maps user input onto the three supported filesystems.
func NormalizeFS(fs string) (string, error) {
	switch strings.ToUpper(strings.TrimSpace(fs)) {
	case "EXFAT":
		return model.FSExFAT, nil
	case "FAT32", "FAT":
		return model.FSFAT32, nil
	case "NTFS":
		return model.FSNTFS, nil
	default:
		return "", fmt.Errorf("unsupported filesystem %q", fs)
	}
}

// DiskpartFS is the token diskpart expects after "format fs=".
func DiskpartFS(fs string) (string, error) {
	n, err := NormalizeFS(fs)
	if err != nil {
		return "", err
	}
	switch n {
	case model.FSExFAT:
		return "exfat", nil
	case model.FSFAT32:
		return "fat32", nil
	default:
		return "ntfs", nil
	}
}

// PartitionStyle chooses MBR for typical USB sticks and GPT above 2 TiB.
func PartitionStyle(sizeBytes uint64) string {
	if sizeBytes > mbrMaxBytes {
		return "gpt"
	}
	return "mbr"
}

// NeedsLargeFAT32 reports whether native Windows tools may refuse FAT32.
func NeedsLargeFAT32(fs string, sizeBytes uint64) bool {
	n, err := NormalizeFS(fs)
	if err != nil {
		return false
	}
	return n == model.FSFAT32 && sizeBytes > fat32NativeLimit
}

// BuildPlan validates inputs and returns every diskpart script for the reset.
func BuildPlan(opts Options) (Plan, error) {
	if opts.DiskNumber < 0 {
		return Plan{}, fmt.Errorf("disk number is invalid")
	}
	fs, err := NormalizeFS(opts.FileSystem)
	if err != nil {
		return Plan{}, err
	}
	cleanLabel, err := label.MustValid(fs, opts.Label)
	if err != nil {
		return Plan{}, err
	}
	opts.FileSystem = fs
	opts.Label = cleanLabel

	style := PartitionStyle(opts.SizeBytes)
	plan := Plan{
		Options:         opts,
		PartitionStyle:  style,
		NeedsLargeFAT32: NeedsLargeFAT32(fs, opts.SizeBytes),
		Clean:           CleanScript(opts.DiskNumber),
		Convert:         ConvertScript(opts.DiskNumber, style),
		CreatePartition: CreatePartitionScript(opts.DiskNumber),
		Format:          FormatScript(opts.DiskNumber, fs, cleanLabel, opts.Quick),
		Assign:          AssignScript(opts.DiskNumber),
	}
	plan.Full = strings.Join([]string{
		plan.Clean,
		plan.Convert,
		plan.CreatePartition,
		plan.Format,
		plan.Assign,
	}, "\n")
	plan.Steps = []NamedScript{
		{Name: "Wipe partition table", Script: plan.Clean},
		{Name: "Initialize partition style", Script: plan.Convert},
		{Name: "Create full-size partition", Script: plan.CreatePartition},
		{Name: "Format volume", Script: plan.Format},
		{Name: "Assign drive letter", Script: plan.Assign},
	}
	return plan, nil
}

// CleanScript wipes the partition table and all hidden/bootable layouts.
// online/attributes use noerr because a USB stick is often already online and
// writable; DiskPart still prints "This disk is already online" in that case.
func CleanScript(disk int) string {
	return strings.Join([]string{
		fmt.Sprintf("select disk %d", disk),
		"online disk noerr",
		"attributes disk clear readonly noerr",
		"clean",
	}, "\r\n") + "\r\n"
}

// ConvertScript initializes MBR, or GPT when the stick is larger than 2 TiB.
func ConvertScript(disk int, style string) string {
	cmd := "convert mbr noerr"
	if strings.EqualFold(style, "gpt") {
		cmd = "convert gpt noerr"
	}
	return strings.Join([]string{
		fmt.Sprintf("select disk %d", disk),
		cmd,
	}, "\r\n") + "\r\n"
}

// CreatePartitionScript creates one primary partition spanning the whole disk.
func CreatePartitionScript(disk int) string {
	return strings.Join([]string{
		fmt.Sprintf("select disk %d", disk),
		"create partition primary",
	}, "\r\n") + "\r\n"
}

// FormatScript formats partition 1 with the chosen filesystem and label.
func FormatScript(disk int, fs, volumeLabel string, quick bool) string {
	token, err := DiskpartFS(fs)
	if err != nil {
		token = "exfat"
	}
	line := fmt.Sprintf("format fs=%s label=%s", token, quoteLabel(volumeLabel))
	if quick {
		line += " quick"
	}
	return strings.Join([]string{
		fmt.Sprintf("select disk %d", disk),
		"select partition 1",
		line,
	}, "\r\n") + "\r\n"
}

// AssignScript gives the new volume the next free drive letter.
func AssignScript(disk int) string {
	return strings.Join([]string{
		fmt.Sprintf("select disk %d", disk),
		"select partition 1",
		"assign",
	}, "\r\n") + "\r\n"
}

// AssignBeforeFormatScript mounts the volume so a fallback formatter can open it.
func AssignBeforeFormatScript(disk int) string {
	return AssignScript(disk)
}

func quoteLabel(s string) string {
	escaped := strings.ReplaceAll(s, `"`, "")
	return `"` + escaped + `"`
}
