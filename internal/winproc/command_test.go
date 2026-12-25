package winproc

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCreateNoWindowFlag(t *testing.T) {
	if CREATE_NO_WINDOW != 0x08000000 {
		t.Fatalf("CREATE_NO_WINDOW = %#x, want 0x08000000", CREATE_NO_WINDOW)
	}
}

func TestWindowsSourcesDoNotSpawnVisibleConsoles(t *testing.T) {
	root := filepath.Join("..", "..")
	var offenders []string
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			base := info.Name()
			if base == ".git" || base == "bin" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		text := string(data)
		if strings.Contains(text, "exec.Command(") && !strings.Contains(path, string(filepath.Separator)+"winproc"+string(filepath.Separator)) {
			offenders = append(offenders, path)
		}
		if strings.Contains(text, "powershell.exe") {
			offenders = append(offenders, path+" uses powershell.exe")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(offenders) > 0 {
		t.Fatalf("child processes must go through winproc.Command and must not launch PowerShell: %v", offenders)
	}
}
