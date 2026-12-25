package label

import (
	"strings"
	"testing"
)

func TestFAT32LabelRules(t *testing.T) {
	ok := Validate("FAT32", "usb drive")
	if !ok.OK || ok.Sanitized != "USB DRIVE" {
		t.Fatalf("expected uppercase FAT32 label, got %+v", ok)
	}

	tooLong := Validate("FAT32", "THIS LABEL IS TOO LONG")
	if tooLong.OK {
		t.Fatal("FAT32 label longer than 11 characters must fail")
	}

	for _, bad := range []string{"USB.DRIVE", "USB,DRIVE", "USB:NAME", "USB*1", "USB?1", `USB"1`, "USB/1"} {
		res := Validate("FAT32", bad)
		if res.OK {
			t.Errorf("FAT32 label %q should be rejected", bad)
		}
	}
}

func TestExFATAndNTFSLimits(t *testing.T) {
	if MaxChars("exFAT") != 11 {
		t.Fatalf("exFAT max is 11, got %d", MaxChars("exFAT"))
	}
	if MaxChars("NTFS") != 32 {
		t.Fatalf("NTFS max is 32, got %d", MaxChars("NTFS"))
	}

	ex := Validate("exFAT", "MyStick")
	if !ex.OK || ex.Sanitized != "MyStick" {
		t.Fatalf("exFAT should keep case, got %+v", ex)
	}

	ntfs := Validate("NTFS", "Windows Installer Backup 01")
	if !ntfs.OK {
		t.Fatalf("NTFS 32-char-or-less label should pass: %+v", ntfs)
	}

	longNTFS := Validate("NTFS", strings.Repeat("A", 33))
	if longNTFS.OK {
		t.Fatal("NTFS label longer than 32 must fail")
	}

	punct := Validate("NTFS", "My.Backup")
	if !punct.OK {
		t.Fatalf("NTFS allows periods, got %+v", punct)
	}
}

func TestSanitizeStripsInvalidCharacters(t *testing.T) {
	got := Sanitize("FAT32", "usb.drive?!")
	if strings.ContainsAny(got, `.?*`) {
		t.Fatalf("sanitized FAT32 label still has invalid chars: %q", got)
	}
	if len(got) == 0 || len(got) > 11 {
		t.Fatalf("sanitized FAT32 label has bad length: %q", got)
	}

	empty := Validate("exFAT", "   ")
	if !empty.OK || empty.Sanitized == "" {
		t.Fatalf("blank label should fall back to a default, got %+v", empty)
	}
}

func TestMustValid(t *testing.T) {
	got, err := MustValid("FAT32", "kingston")
	if err != nil || got != "KINGSTON" {
		t.Fatalf("MustValid FAT32: %q %v", got, err)
	}
	if _, err := MustValid("FAT32", "bad:label"); err == nil {
		t.Fatal("expected error for invalid FAT32 label")
	}
}
