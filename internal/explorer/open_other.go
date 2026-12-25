//go:build !windows

package explorer

import "fmt"

// Open is only meaningful on Windows. Preview/demo callers skip this path.
func Open(letter string) error {
	if _, err := RootPath(letter); err != nil {
		return err
	}
	return fmt.Errorf("opening File Explorer is only available on Windows")
}
