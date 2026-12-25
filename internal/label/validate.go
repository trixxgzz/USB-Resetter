package label

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"usb-resetter/internal/model"
)

const (
	fatMaxChars  = 11
	ntfsMaxChars = 32
)

// fatInvalid are characters Windows rejects on FAT, FAT32, and exFAT labels.
// Spaces are allowed; tabs are not.
const fatInvalid = "*?/\\.,;:+=[]<>|\"\t"

// ntfsInvalid are characters that break diskpart/format label arguments.
const ntfsInvalid = `*?/\:"<>|`

// Result is the live validation outcome for a volume label.
type Result struct {
	OK         bool   `json:"ok"`
	Sanitized  string `json:"sanitized"`
	Error      string `json:"error,omitempty"`
	MaxChars   int    `json:"maxChars"`
	Filesystem string `json:"filesystem"`
	Hint       string `json:"hint"`
}

// MaxChars returns the Windows volume-label limit for a filesystem.
func MaxChars(fs string) int {
	switch normalizeFS(fs) {
	case model.FSNTFS:
		return ntfsMaxChars
	default:
		return fatMaxChars
	}
}

// Hint describes the label rules for the selected filesystem.
func Hint(fs string) string {
	switch normalizeFS(fs) {
	case model.FSNTFS:
		return "NTFS labels can use up to 32 characters. Avoid \\ / : * ? \" < > |"
	case model.FSFAT32:
		return "FAT32 labels are up to 11 characters and are stored in uppercase."
	default:
		return "exFAT labels are up to 11 characters. Avoid punctuation such as . , ; : + ="
	}
}

// Validate checks a label against the selected filesystem rules.
func Validate(fs, raw string) Result {
	fs = normalizeFS(fs)
	max := MaxChars(fs)
	res := Result{
		Filesystem: fs,
		MaxChars:   max,
		Hint:       Hint(fs),
	}

	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		res.OK = true
		res.Sanitized = defaultLabel(fs)
		return res
	}

	if utf8.RuneCountInString(trimmed) > max {
		res.Error = fmt.Sprintf("label is longer than %d characters for %s", max, fs)
		res.Sanitized = clip(trimmed, max, fs)
		return res
	}

	for _, r := range trimmed {
		if r < 32 || r == 127 {
			res.Error = "label contains a control character"
			res.Sanitized = Sanitize(fs, trimmed)
			return res
		}
		if !validRune(fs, r) {
			res.Error = fmt.Sprintf("character %q is not allowed in a %s label", string(r), fs)
			res.Sanitized = Sanitize(fs, trimmed)
			return res
		}
	}

	res.OK = true
	res.Sanitized = canonicalize(fs, trimmed)
	return res
}

// Sanitize strips illegal characters, trims, and clips to the filesystem limit.
func Sanitize(fs, raw string) string {
	fs = normalizeFS(fs)
	var b strings.Builder
	for _, r := range strings.TrimSpace(raw) {
		if r < 32 || r == 127 {
			continue
		}
		if validRune(fs, r) {
			b.WriteRune(r)
		}
	}
	out := strings.TrimSpace(b.String())
	out = clip(out, MaxChars(fs), fs)
	if out == "" {
		return defaultLabel(fs)
	}
	return canonicalize(fs, out)
}

// MustValid returns a usable label or an error. Empty input becomes the default.
func MustValid(fs, raw string) (string, error) {
	res := Validate(fs, raw)
	if !res.OK {
		return "", fmt.Errorf("%s", res.Error)
	}
	return res.Sanitized, nil
}

func validRune(fs string, r rune) bool {
	if r == 0 {
		return false
	}
	invalid := fatInvalid
	if normalizeFS(fs) == model.FSNTFS {
		invalid = ntfsInvalid
	}
	return !strings.ContainsRune(invalid, r)
}

func canonicalize(fs, s string) string {
	if normalizeFS(fs) == model.FSFAT32 {
		return strings.ToUpper(s)
	}
	return s
}

func clip(s string, max int, fs string) string {
	if utf8.RuneCountInString(s) <= max {
		return canonicalize(fs, s)
	}
	runes := []rune(s)
	return canonicalize(fs, string(runes[:max]))
}

func defaultLabel(fs string) string {
	if normalizeFS(fs) == model.FSFAT32 {
		return "USB DRIVE"
	}
	return "USB Drive"
}

func normalizeFS(fs string) string {
	switch strings.ToUpper(strings.TrimSpace(fs)) {
	case "FAT32", "FAT":
		return model.FSFAT32
	case "NTFS":
		return model.FSNTFS
	default:
		return model.FSExFAT
	}
}

// IsPrintableASCII reports whether every rune is printable ASCII. Used by tests.
func IsPrintableASCII(s string) bool {
	for _, r := range s {
		if r > unicode.MaxASCII || !unicode.IsPrint(r) {
			return false
		}
	}
	return true
}
