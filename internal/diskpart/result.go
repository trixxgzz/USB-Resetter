package diskpart

import (
	"fmt"
	"strings"
)

// Step identifies one DiskPart operation in a factory reset.
type Step string

const (
	StepClean   Step = "clean"
	StepConvert Step = "convert"
	StepCreate  Step = "create"
	StepFormat  Step = "format"
	StepAssign  Step = "assign"
)

// Check decides whether DiskPart output represents success for a step.
// DiskPart often prints benign Virtual Disk Service messages such as
// "This disk is already online" even when the requested command succeeded,
// and its process exit code is not reliable.
func Check(step Step, output string, exitErr error) error {
	if Succeeded(step, output) {
		return nil
	}
	if exitErr != nil {
		return fmt.Errorf("diskpart reported an error: %w", exitErr)
	}
	return fmt.Errorf("diskpart reported an error")
}

// Succeeded reports whether the step's real operation completed.
func Succeeded(step Step, output string) bool {
	text := normalizeOutput(output)
	if text == "" {
		return false
	}
	if hasHardFailure(text) && !hasSuccessLine(step, text) {
		return false
	}
	if hasSuccessLine(step, text) {
		return true
	}
	// A retry can land on a disk that is already in the requested state.
	return alreadyDone(step, text) && !hasHardFailure(stripBenign(text))
}

func hasSuccessLine(step Step, text string) bool {
	switch step {
	case StepClean:
		return containsAny(text,
			"succeeded in cleaning the disk",
			"successfully cleaned the disk",
		)
	case StepConvert:
		return containsAny(text,
			"successfully converted the selected disk",
			"successfully converted the selected disk to mbr",
			"successfully converted the selected disk to gpt",
		)
	case StepCreate:
		return containsAny(text,
			"succeeded in creating the specified partition",
			"successfully created the specified partition",
		)
	case StepFormat:
		return containsAny(text,
			"successfully formatted the volume",
			"diskpart successfully formatted",
		)
	case StepAssign:
		return containsAny(text,
			"successfully assigned the drive letter",
			"successfully assigned the drive letter or mount point",
		)
	default:
		return false
	}
}

func alreadyDone(step Step, text string) bool {
	switch step {
	case StepClean:
		return containsAny(text, "succeeded in cleaning the disk")
	case StepConvert:
		return containsAny(text,
			"already mbr",
			"already gpt",
			"already in the mbr",
			"already in the gpt",
			"already converted",
		)
	case StepAssign:
		return containsAny(text,
			"already has a drive letter",
			"already assigned",
		)
	default:
		return false
	}
}

func hasHardFailure(text string) bool {
	cleaned := stripBenign(text)
	return containsAny(cleaned,
		"diskpart has encountered an error",
		"the arguments specified for this command are not valid",
		"there is no volume selected",
		"there is no disk selected",
		"access is denied",
		"the media is write protected",
		"there is not enough usable space",
		"the specified disk is not convertible",
		"cannot be formatted",
		"failed to format",
	)
}

func stripBenign(text string) string {
	lines := strings.Split(text, "\n")
	kept := make([]string, 0, len(lines))
	for _, line := range lines {
		if isBenignLine(line) {
			continue
		}
		kept = append(kept, line)
	}
	return strings.Join(kept, "\n")
}

func isBenignLine(line string) bool {
	return containsAny(line,
		"already online",
		"already offline",
		"disk attributes cleared successfully",
		"attributes cleared successfully",
		"is now the selected disk",
		"diskpart successfully onlined",
		"the selected disk is now online",
	)
}

func normalizeOutput(output string) string {
	text := strings.ToLower(output)
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	return strings.TrimSpace(text)
}

func containsAny(text string, needles ...string) bool {
	for _, needle := range needles {
		if strings.Contains(text, needle) {
			return true
		}
	}
	return false
}
