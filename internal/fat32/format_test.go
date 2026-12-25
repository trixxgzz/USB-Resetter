package fat32

import (
	"bytes"
	"encoding/binary"
	"os"
	"testing"
)

type memVolume struct {
	buf []byte
}

func (m *memVolume) WriteAt(p []byte, off int64) (int, error) {
	end := int(off) + len(p)
	if end > len(m.buf) {
		return 0, bytes.ErrTooLarge
	}
	copy(m.buf[off:], p)
	return len(p), nil
}

func TestFormatWritesFAT32SignatureAndLabel(t *testing.T) {
	size := int64(64 * 1024 * 1024)
	vol := &memVolume{buf: make([]byte, size)}
	if err := Format(vol, Options{Label: "usb drive", Quick: true, VolumeSize: size}); err != nil {
		t.Fatal(err)
	}
	if vol.buf[510] != 0x55 || vol.buf[511] != 0xAA {
		t.Fatal("missing boot signature")
	}
	if string(vol.buf[82:90]) != "FAT32   " {
		t.Fatalf("FS type = %q", vol.buf[82:90])
	}
	if string(bytes.TrimSpace(vol.buf[71:82])) != "USB DRIVE" {
		t.Fatalf("label = %q", vol.buf[71:82])
	}
	if binary.LittleEndian.Uint32(vol.buf[0x200:]) != 0x41615252 {
		t.Fatal("missing FSInfo lead signature")
	}
	if binary.LittleEndian.Uint16(vol.buf[11:]) != 512 {
		t.Fatal("expected 512-byte sectors")
	}
}

func TestFormatFileBackedVolume(t *testing.T) {
	f, err := os.CreateTemp(t.TempDir(), "fat32-*.img")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	size := int64(64 * 1024 * 1024)
	if err := f.Truncate(size); err != nil {
		t.Fatal(err)
	}
	if err := Format(f, Options{Label: "KINGSTON", Quick: true, VolumeSize: size}); err != nil {
		t.Fatal(err)
	}
	boot := make([]byte, 512)
	if _, err := f.ReadAt(boot, 0); err != nil {
		t.Fatal(err)
	}
	if string(boot[82:90]) != "FAT32   " {
		t.Fatal("file-backed volume is not FAT32")
	}
}
