package fat32

import (
	"encoding/binary"
	"fmt"
	"io"
	"strings"
	"time"
	"unicode/utf16"
)

const (
	bytesPerSector   = 512
	reservedSectors  = 32
	numFATs          = 2
	fsInfoSector     = 1
	backupBootSector = 6
	mediaDescriptor  = 0xF8
	nativeLimitBytes = 32 * 1024 * 1024 * 1024
)

// Options controls a FAT32 volume write.
type Options struct {
	Label      string
	Quick      bool
	HiddenLBA  uint32
	VolumeSize int64
	Progress   func(written, total int64)
}

// NativeLimitBytes is the size above which Windows tools often refuse FAT32.
func NativeLimitBytes() int64 { return nativeLimitBytes }

// Format writes a FAT32 filesystem into a volume of VolumeSize bytes.
// The writer is addressed from the start of the volume (LBA 0 = first sector).
func Format(w io.WriterAt, opts Options) error {
	if opts.VolumeSize < 33*1024*1024 {
		return fmt.Errorf("volume is too small for FAT32")
	}
	totalSectors := uint32(opts.VolumeSize / bytesPerSector)
	if totalSectors < 65525 {
		return fmt.Errorf("volume does not have enough sectors for FAT32")
	}

	secPerClus := sectorsPerCluster(opts.VolumeSize)
	fatSectors, clusterCount, err := layout(totalSectors, secPerClus)
	if err != nil {
		return err
	}
	if clusterCount < 65525 {
		// Drop to a smaller cluster size so the volume still qualifies as FAT32.
		for secPerClus > 1 && clusterCount < 65525 {
			secPerClus /= 2
			fatSectors, clusterCount, err = layout(totalSectors, secPerClus)
			if err != nil {
				return err
			}
		}
	}
	if clusterCount < 65525 {
		return fmt.Errorf("computed cluster count %d is below the FAT32 minimum", clusterCount)
	}

	label := normalizeLabel(opts.Label)
	serial := uint32(time.Now().Unix())
	boot := buildBootSector(totalSectors, secPerClus, fatSectors, opts.HiddenLBA, serial, label)
	fsinfo := buildFSInfo(clusterCount)

	zero := make([]byte, bytesPerSector)
	writeSector := func(lba uint32, data []byte) error {
		_, err := w.WriteAt(data, int64(lba)*bytesPerSector)
		return err
	}

	// Reserved region.
	for i := uint32(0); i < reservedSectors; i++ {
		if err := writeSector(i, zero); err != nil {
			return err
		}
	}
	if err := writeSector(0, boot); err != nil {
		return err
	}
	if err := writeSector(fsInfoSector, fsinfo); err != nil {
		return err
	}
	if err := writeSector(backupBootSector, boot); err != nil {
		return err
	}
	if err := writeSector(backupBootSector+1, fsinfo); err != nil {
		return err
	}

	fat := make([]byte, int(fatSectors)*bytesPerSector)
	binary.LittleEndian.PutUint32(fat[0:], 0x0FFFFFF8)
	binary.LittleEndian.PutUint32(fat[4:], 0x0FFFFFFF)
	binary.LittleEndian.PutUint32(fat[8:], 0x0FFFFFFF) // root cluster EOC

	fatStart := uint32(reservedSectors)
	for n := uint32(0); n < numFATs; n++ {
		off := int64(fatStart+n*fatSectors) * bytesPerSector
		if _, err := w.WriteAt(fat, off); err != nil {
			return err
		}
	}

	dataStart := reservedSectors + numFATs*fatSectors
	root := make([]byte, int(secPerClus)*bytesPerSector)
	writeVolumeLabelEntry(root, label)
	if _, err := w.WriteAt(root, int64(dataStart)*bytesPerSector); err != nil {
		return err
	}

	if !opts.Quick {
		if err := zeroRemainder(w, opts, dataStart, secPerClus, totalSectors); err != nil {
			return err
		}
	}
	return nil
}

func layout(totalSectors uint32, secPerClus uint8) (fatSectors uint32, clusters uint32, err error) {
	fatSectors = 1
	for i := 0; i < 32; i++ {
		overhead := uint32(reservedSectors) + uint32(numFATs)*fatSectors
		if totalSectors <= overhead {
			return 0, 0, fmt.Errorf("volume is too small for FAT32 metadata")
		}
		dataSectors := totalSectors - overhead
		clusters = dataSectors / uint32(secPerClus)
		needed := ((clusters + 2) * 4) + (bytesPerSector - 1)
		needed /= bytesPerSector
		// A FAT may be larger than the minimum; accept the first size that fits.
		if needed <= fatSectors {
			return fatSectors, clusters, nil
		}
		fatSectors = needed
	}
	return 0, 0, fmt.Errorf("could not converge on a FAT size")
}

func sectorsPerCluster(volumeSize int64) uint8 {
	switch {
	case volumeSize <= 64*1024*1024:
		return 1
	case volumeSize <= 128*1024*1024:
		return 2
	case volumeSize <= 256*1024*1024:
		return 4
	case volumeSize <= 8*1024*1024*1024:
		return 8
	case volumeSize <= 16*1024*1024*1024:
		return 16
	case volumeSize <= 32*1024*1024*1024:
		return 32
	default:
		return 64
	}
}

func buildBootSector(totalSectors uint32, secPerClus uint8, fatSectors, hidden, serial uint32, label string) []byte {
	b := make([]byte, bytesPerSector)
	b[0], b[1], b[2] = 0xEB, 0x58, 0x90
	copy(b[3:11], []byte("MSWIN4.1"))
	binary.LittleEndian.PutUint16(b[11:], bytesPerSector)
	b[13] = secPerClus
	binary.LittleEndian.PutUint16(b[14:], reservedSectors)
	b[16] = numFATs
	binary.LittleEndian.PutUint16(b[17:], 0) // root entries
	binary.LittleEndian.PutUint16(b[19:], 0) // total sectors 16
	b[21] = mediaDescriptor
	binary.LittleEndian.PutUint16(b[22:], 0) // FAT size 16
	binary.LittleEndian.PutUint16(b[24:], 63)
	binary.LittleEndian.PutUint16(b[26:], 255)
	binary.LittleEndian.PutUint32(b[28:], hidden)
	binary.LittleEndian.PutUint32(b[32:], totalSectors)
	binary.LittleEndian.PutUint32(b[36:], fatSectors)
	binary.LittleEndian.PutUint16(b[40:], 0)
	binary.LittleEndian.PutUint16(b[42:], 0)
	binary.LittleEndian.PutUint32(b[44:], 2) // root cluster
	binary.LittleEndian.PutUint16(b[48:], fsInfoSector)
	binary.LittleEndian.PutUint16(b[50:], backupBootSector)
	b[64] = 0x80
	b[66] = 0x29
	binary.LittleEndian.PutUint32(b[67:], serial)
	copy(b[71:82], padLabel(label))
	copy(b[82:90], []byte("FAT32   "))
	b[510], b[511] = 0x55, 0xAA
	return b
}

func buildFSInfo(clusterCount uint32) []byte {
	b := make([]byte, bytesPerSector)
	binary.LittleEndian.PutUint32(b[0:], 0x41615252)
	binary.LittleEndian.PutUint32(b[484:], 0x61417272)
	free := clusterCount - 1 // root cluster is used
	binary.LittleEndian.PutUint32(b[488:], free)
	binary.LittleEndian.PutUint32(b[492:], 3)
	binary.LittleEndian.PutUint32(b[508:], 0xAA550000)
	return b
}

func writeVolumeLabelEntry(cluster []byte, label string) {
	entry := cluster[0:32]
	copy(entry[0:11], padLabel(label))
	entry[11] = 0x08 // volume label attribute
}

func padLabel(label string) []byte {
	out := []byte("           ")
	raw := []byte(label)
	if len(raw) > 11 {
		raw = raw[:11]
	}
	copy(out, raw)
	return out
}

func normalizeLabel(label string) string {
	label = strings.TrimSpace(strings.ToUpper(label))
	if label == "" {
		return "USB DRIVE"
	}
	if len(label) > 11 {
		label = label[:11]
	}
	return label
}

func zeroRemainder(w io.WriterAt, opts Options, dataStart uint32, secPerClus uint8, totalSectors uint32) error {
	// Root cluster was written; zero the rest of the data area in 1 MiB chunks.
	start := int64(dataStart+uint32(secPerClus)) * bytesPerSector
	end := int64(totalSectors) * bytesPerSector
	if end > opts.VolumeSize {
		end = opts.VolumeSize
	}
	chunk := make([]byte, 1024*1024)
	var written int64
	total := end - start
	for off := start; off < end; {
		n := int64(len(chunk))
		if off+n > end {
			n = end - off
		}
		if _, err := w.WriteAt(chunk[:n], off); err != nil {
			return err
		}
		off += n
		written += n
		if opts.Progress != nil {
			opts.Progress(written, total)
		}
	}
	return nil
}

// UTF16Label is unused by the on-disk FAT32 label, kept for callers that log Unicode.
func UTF16Label(label string) []uint16 {
	return utf16.Encode([]rune(label))
}
