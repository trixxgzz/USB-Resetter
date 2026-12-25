package explorer

import (
	"fmt"
	"strings"
	"unicode"
)

// NormalizeLetter turns values like "e", "E:", or `E:\` into a single drive letter.
func NormalizeLetter(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	s = strings.Trim(s, `"'`)
	s = strings.ReplaceAll(s, "/", `\`)
	s = strings.TrimRight(s, `\`)
	s = strings.TrimSuffix(s, ":")
	s = strings.TrimSpace(s)
	if s == "" {
		return "", fmt.Errorf("no drive letter to open")
	}
	if len(s) != 1 {
		return "", fmt.Errorf("invalid drive letter %q", raw)
	}
	r := unicode.ToUpper(rune(s[0]))
	if r < 'A' || r > 'Z' {
		return "", fmt.Errorf("invalid drive letter %q", raw)
	}
	return string(r), nil
}

// RootPath returns the Explorer path for a drive letter, for example `E:\`.
func RootPath(letter string) (string, error) {
	normalized, err := NormalizeLetter(letter)
	if err != nil {
		return "", err
	}
	return normalized + `:\`, nil
}
