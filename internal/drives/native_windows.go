//go:build windows

package drives

import (
	"encoding/binary"
	"fmt"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"usb-resetter/internal/model"
)

const (
	ioctlStorageQueryProperty   = 0x002D1400
	ioctlStorageGetDeviceNumber = 0x002D1080
	ioctlDiskGetLengthInfo      = 0x0007405C
	ioctlDiskGetDriveLayoutEx   = 0x00070050
	ioctlDiskGetDriveGeometryEx = 0x000700A0
	ioctlDiskIsWritable         = 0x00070024
	ioctlVolumeGetDiskExtents   = 0x00560000
	storageDeviceProperty       = 0
	propertyStandardQuery       = 0
	partitionStyleMBR           = 0
	partitionStyleGPT           = 1
	maxPhysicalDrives           = 64
	driveLayoutHeaderSize       = 48
	partitionEntrySize          = 144
	gptEFISystemPartitionGUID   = "c12a7328-f81f-11d2-ba4b-00a0c93ec93b"
)

type deviceNumber struct {
	DeviceType      uint32
	DeviceNumber    uint32
	PartitionNumber uint32
}

type volumeInfo struct {
	DiskNumber      uint32
	PartitionNumber uint32
	StartingOffset  int64
	Letter          string
	FileSystem      string
	Label           string
}

func listNativeDisks() ([]model.Drive, error) {
	systemDisk, systemLetter := windowsSystemDisk()
	pageDisks := pagefileDisks()
	volumes := listVolumes()

	var drives []model.Drive
	for n := 0; n < maxPhysicalDrives; n++ {
		drive, ok := readPhysicalDrive(n, volumes, systemDisk, systemLetter, pageDisks)
		if ok {
			drives = append(drives, drive)
		}
	}
	return drives, nil
}

func readPhysicalDrive(index int, volumes []volumeInfo, systemDisk int, systemLetter string, pageDisks map[int]bool) (model.Drive, bool) {
	path := fmt.Sprintf(`\\.\PhysicalDrive%d`, index)
	handle, err := openDevice(path)
	if err != nil {
		return model.Drive{}, false
	}
	defer windows.CloseHandle(handle)

	desc, err := queryDeviceDescriptor(handle)
	if err != nil {
		return model.Drive{}, false
	}
	size := queryDiskSize(handle)
	layout, parts := queryDriveLayout(handle)
	writable := diskWritable(handle)

	drive := model.Drive{
		Number:         index,
		FriendlyName:   friendlyName(desc.vendor, desc.product, index),
		SerialNumber:   desc.serial,
		SizeBytes:      size,
		BusType:        busTypeName(desc.busType),
		MediaType:      mediaTypeName(desc.removable, desc.busType),
		PartitionStyle: layout,
		IsRemovable:    desc.removable || desc.busType == 7,
		IsReadOnly:     !writable,
		HasPagefile:    pageDisks[index],
		IsSystem:       index == systemDisk,
		IsBoot:         index == systemDisk,
	}

	letters := []string{}
	for _, part := range parts {
		p := part
		for _, vol := range volumes {
			if int(vol.DiskNumber) != index {
				continue
			}
			if vol.PartitionNumber != 0 && vol.PartitionNumber == uint32(part.Number) ||
				vol.StartingOffset != 0 && vol.StartingOffset == part.start {
				if vol.Letter != "" {
					p.Letter = vol.Letter
					letters = appendUnique(letters, vol.Letter)
				}
				if vol.FileSystem != "" {
					p.FileSystem = vol.FileSystem
				}
				if vol.Label != "" {
					p.Label = vol.Label
				}
				p.IsHidden = p.Letter == ""
			}
		}
		if p.Letter == "" {
			p.IsHidden = true
		}
		if strings.EqualFold(p.Letter, systemLetter) {
			p.IsBoot = true
			p.IsSystem = true
			drive.IsBoot = true
			drive.IsSystem = true
		}
		drive.Partitions = append(drive.Partitions, p.Partition)
	}
	drive.DriveLetters = letters
	if len(drive.Partitions) == 0 && layout == "RAW" {
		drive.PartitionStyle = "RAW"
	}
	return drive, true
}

type diskDescriptor struct {
	vendor    string
	product   string
	serial    string
	busType   uint32
	removable bool
}

type layoutPartition struct {
	model.Partition
	start int64
}

func queryDeviceDescriptor(handle windows.Handle) (diskDescriptor, error) {
	query := make([]byte, 12)
	binary.LittleEndian.PutUint32(query[0:], storageDeviceProperty)
	binary.LittleEndian.PutUint32(query[4:], propertyStandardQuery)
	out := make([]byte, 1024)
	if err := deviceIoControl(handle, ioctlStorageQueryProperty, query, out); err != nil {
		return diskDescriptor{}, err
	}
	if len(out) < 36 {
		return diskDescriptor{}, fmt.Errorf("short device descriptor")
	}
	desc := diskDescriptor{
		removable: out[10] != 0,
		busType:   binary.LittleEndian.Uint32(out[28:32]),
		vendor:    descriptorString(out, binary.LittleEndian.Uint32(out[12:16])),
		product:   descriptorString(out, binary.LittleEndian.Uint32(out[16:20])),
		serial:    descriptorString(out, binary.LittleEndian.Uint32(out[24:28])),
	}
	return desc, nil
}

func queryDiskLength(handle windows.Handle) (uint64, error) {
	out := make([]byte, 8)
	if err := deviceIoControl(handle, ioctlDiskGetLengthInfo, nil, out); err != nil {
		return 0, err
	}
	return binary.LittleEndian.Uint64(out), nil
}

func queryDiskSize(handle windows.Handle) uint64 {
	if size, err := queryDiskLength(handle); err == nil && size > 0 {
		return size
	}
	// RAW/just-cleaned disks sometimes reject GET_LENGTH_INFO; geometry still works.
	out := make([]byte, 32)
	if err := deviceIoControl(handle, ioctlDiskGetDriveGeometryEx, nil, out); err != nil {
		return 0
	}
	return binary.LittleEndian.Uint64(out[24:32])
}

func queryDriveLayout(handle windows.Handle) (string, []layoutPartition) {
	out := make([]byte, 64*1024)
	if err := deviceIoControl(handle, ioctlDiskGetDriveLayoutEx, nil, out); err != nil {
		return "RAW", nil
	}
	styleCode := binary.LittleEndian.Uint32(out[0:4])
	count := binary.LittleEndian.Uint32(out[4:8])
	style := "RAW"
	switch styleCode {
	case partitionStyleMBR:
		style = "MBR"
	case partitionStyleGPT:
		style = "GPT"
	}
	var parts []layoutPartition
	for i := uint32(0); i < count; i++ {
		off := driveLayoutHeaderSize + int(i)*partitionEntrySize
		if off+partitionEntrySize > len(out) {
			break
		}
		entry := out[off : off+partitionEntrySize]
		partStyle := binary.LittleEndian.Uint32(entry[0:4])
		start := int64(binary.LittleEndian.Uint64(entry[8:16]))
		length := uint64(binary.LittleEndian.Uint64(entry[16:24]))
		number := int(binary.LittleEndian.Uint32(entry[24:28]))
		if length == 0 || number == 0 {
			continue
		}
		p := layoutPartition{
			Partition: model.Partition{
				Number:    number,
				SizeBytes: length,
				Type:      "Primary",
				IsHidden:  true,
			},
			start: start,
		}
		if partStyle == partitionStyleGPT {
			guid := formatGUID(entry[32:48])
			if strings.EqualFold(guid, gptEFISystemPartitionGUID) {
				p.IsEFI = true
				p.Type = "System"
				p.FileSystem = "FAT32"
			}
		} else if partStyle == partitionStyleMBR {
			mbrType := entry[32]
			if mbrType == 0xEF {
				p.IsEFI = true
				p.Type = "System"
			}
			if entry[33] != 0 {
				p.IsBoot = true
			}
		}
		parts = append(parts, p)
	}
	return style, parts
}

func diskWritable(handle windows.Handle) bool {
	err := deviceIoControl(handle, ioctlDiskIsWritable, nil, nil)
	if err == nil {
		return true
	}
	// Only a real write-protect error should lock the drive. A just-cleaned RAW
	// USB can fail this IOCTL for other reasons and must stay resettable.
	return err != windows.ERROR_WRITE_PROTECT
}

func listVolumes() []volumeInfo {
	var out []volumeInfo
	name := make([]uint16, windows.MAX_PATH)
	handle, err := windows.FindFirstVolume(&name[0], uint32(len(name)))
	if err != nil {
		return out
	}
	defer windows.FindVolumeClose(handle)

	for {
		volPath := windows.UTF16ToString(name)
		if info, ok := readVolume(volPath); ok {
			out = append(out, info)
		}
		if err := windows.FindNextVolume(handle, &name[0], uint32(len(name))); err != nil {
			break
		}
	}
	return out
}

func readVolume(volPath string) (volumeInfo, bool) {
	trimmed := strings.TrimRight(volPath, `\`)
	handle, err := openDevice(trimmed)
	if err != nil {
		return volumeInfo{}, false
	}
	defer windows.CloseHandle(handle)

	extents := make([]byte, 256)
	if err := deviceIoControl(handle, ioctlVolumeGetDiskExtents, nil, extents); err != nil {
		return volumeInfo{}, false
	}
	count := binary.LittleEndian.Uint32(extents[0:4])
	if count == 0 {
		return volumeInfo{}, false
	}
	// First extent is enough for USB sticks, which are never spanned.
	disk := binary.LittleEndian.Uint32(extents[8:12])
	start := int64(binary.LittleEndian.Uint64(extents[16:24]))

	dev := deviceNumber{}
	_ = deviceIoControlStruct(handle, ioctlStorageGetDeviceNumber, &dev)

	letter := volumeLetter(volPath)
	fs, label := volumeLabel(volPath, letter)
	return volumeInfo{
		DiskNumber:      disk,
		PartitionNumber: dev.PartitionNumber,
		StartingOffset:  start,
		Letter:          letter,
		FileSystem:      fs,
		Label:           label,
	}, true
}

func volumeLetter(volPath string) string {
	mask, err := windows.GetLogicalDrives()
	if err != nil {
		return ""
	}
	target := strings.ToUpper(strings.TrimRight(volPath, `\`))
	for i := 0; i < 26; i++ {
		if mask&(1<<uint(i)) == 0 {
			continue
		}
		letter := string(rune('A' + i))
		mount := letter + `:\`
		name := make([]uint16, windows.MAX_PATH)
		ptr, _ := windows.UTF16PtrFromString(mount)
		if err := windows.GetVolumeNameForVolumeMountPoint(ptr, &name[0], uint32(len(name))); err != nil {
			continue
		}
		got := strings.ToUpper(strings.TrimRight(windows.UTF16ToString(name), `\`))
		if got == target {
			return letter
		}
	}
	return ""
}

func volumeLabel(volPath, letter string) (string, string) {
	root := volPath
	if letter != "" {
		root = letter + `:\`
	} else if !strings.HasSuffix(root, `\`) {
		root += `\`
	}
	rootPtr, err := windows.UTF16PtrFromString(root)
	if err != nil {
		return "", ""
	}
	labelBuf := make([]uint16, windows.MAX_PATH+1)
	fsBuf := make([]uint16, windows.MAX_PATH+1)
	var serial, maxComp, flags uint32
	err = windows.GetVolumeInformation(rootPtr, &labelBuf[0], uint32(len(labelBuf)), &serial, &maxComp, &flags, &fsBuf[0], uint32(len(fsBuf)))
	if err != nil {
		return "", ""
	}
	return windows.UTF16ToString(fsBuf), windows.UTF16ToString(labelBuf)
}

func windowsSystemDisk() (int, string) {
	dir, err := windows.GetSystemWindowsDirectory()
	if err != nil || dir == "" {
		return -1, "C"
	}
	letter := strings.ToUpper(dir[:1])
	handle, err := openDevice(`\\.\` + letter + `:`)
	if err != nil {
		return -1, letter
	}
	defer windows.CloseHandle(handle)
	dev := deviceNumber{}
	if err := deviceIoControlStruct(handle, ioctlStorageGetDeviceNumber, &dev); err != nil {
		return -1, letter
	}
	return int(dev.DeviceNumber), letter
}

func pagefileDisks() map[int]bool {
	out := map[int]bool{}
	key, err := registry.OpenKey(registry.LOCAL_MACHINE, `SYSTEM\CurrentControlSet\Control\Session Manager\Memory Management`, registry.QUERY_VALUE)
	if err != nil {
		return out
	}
	defer key.Close()
	for _, name := range []string{"ExistingPageFiles", "PagingFiles"} {
		vals, _, err := key.GetStringsValue(name)
		if err != nil {
			continue
		}
		for _, val := range vals {
			letter := pagefileLetter(val)
			if letter == "" {
				continue
			}
			handle, err := openDevice(`\\.\` + letter + `:`)
			if err != nil {
				continue
			}
			dev := deviceNumber{}
			err = deviceIoControlStruct(handle, ioctlStorageGetDeviceNumber, &dev)
			windows.CloseHandle(handle)
			if err == nil {
				out[int(dev.DeviceNumber)] = true
			}
		}
	}
	return out
}

func pagefileLetter(val string) string {
	val = strings.TrimSpace(val)
	val = strings.TrimPrefix(val, `\??\`)
	if len(val) >= 2 && val[1] == ':' {
		return strings.ToUpper(val[:1])
	}
	return ""
}

// PartitionLetter returns the drive letter currently assigned to a disk.
func PartitionLetter(disk int) (string, error) {
	for _, vol := range listVolumes() {
		if int(vol.DiskNumber) == disk && vol.Letter != "" {
			return vol.Letter, nil
		}
	}
	return "", fmt.Errorf("partition has no drive letter yet")
}

func openDevice(path string) (windows.Handle, error) {
	ptr, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return 0, err
	}
	return windows.CreateFile(
		ptr,
		windows.GENERIC_READ,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE,
		nil,
		windows.OPEN_EXISTING,
		0,
		0,
	)
}

func deviceIoControl(handle windows.Handle, code uint32, in []byte, out []byte) error {
	var inPtr *byte
	var inLen uint32
	if len(in) > 0 {
		inPtr = &in[0]
		inLen = uint32(len(in))
	}
	var outPtr *byte
	var outLen uint32
	if len(out) > 0 {
		outPtr = &out[0]
		outLen = uint32(len(out))
	}
	var returned uint32
	return windows.DeviceIoControl(handle, code, inPtr, inLen, outPtr, outLen, &returned, nil)
}

func deviceIoControlStruct(handle windows.Handle, code uint32, out *deviceNumber) error {
	var returned uint32
	return windows.DeviceIoControl(
		handle,
		code,
		nil,
		0,
		(*byte)(unsafe.Pointer(out)),
		uint32(unsafe.Sizeof(*out)),
		&returned,
		nil,
	)
}

func descriptorString(buf []byte, offset uint32) string {
	if offset == 0 || int(offset) >= len(buf) {
		return ""
	}
	end := int(offset)
	for end < len(buf) && buf[end] != 0 {
		end++
	}
	return strings.TrimSpace(string(buf[offset:end]))
}

func friendlyName(vendor, product string, index int) string {
	name := strings.TrimSpace(strings.TrimSpace(vendor) + " " + strings.TrimSpace(product))
	if name == "" {
		return fmt.Sprintf("Disk %d", index)
	}
	return name
}

func busTypeName(bus uint32) string {
	switch bus {
	case 1:
		return "SCSI"
	case 2, 3:
		return "SATA"
	case 7:
		return "USB"
	case 8:
		return "RAID"
	case 9:
		return "iSCSI"
	case 10:
		return "SAS"
	case 11:
		return "SATA"
	case 12:
		return "SD"
	case 14, 15:
		return "Virtual"
	case 16:
		return "Spaces"
	case 17:
		return "NVMe"
	default:
		return "Unknown"
	}
}

func mediaTypeName(removable bool, bus uint32) string {
	if removable || bus == 7 {
		return "Removable Media"
	}
	return "Fixed hard disk"
}

func formatGUID(b []byte) string {
	if len(b) < 16 {
		return ""
	}
	return fmt.Sprintf("%08x-%04x-%04x-%02x%02x-%02x%02x%02x%02x%02x%02x",
		binary.LittleEndian.Uint32(b[0:4]),
		binary.LittleEndian.Uint16(b[4:6]),
		binary.LittleEndian.Uint16(b[6:8]),
		b[8], b[9], b[10], b[11], b[12], b[13], b[14], b[15],
	)
}

func appendUnique(items []string, value string) []string {
	for _, item := range items {
		if item == value {
			return items
		}
	}
	return append(items, value)
}
