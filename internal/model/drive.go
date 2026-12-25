package model

// Partition describes one partition currently present on a disk.
type Partition struct {
	Number     int    `json:"number"`
	Letter     string `json:"letter"`
	FileSystem string `json:"fileSystem"`
	Label      string `json:"label"`
	SizeBytes  uint64 `json:"sizeBytes"`
	Type       string `json:"type"`
	IsHidden   bool   `json:"isHidden"`
	IsEFI      bool   `json:"isEFI"`
	IsBoot     bool   `json:"isBoot"`
	IsSystem   bool   `json:"isSystem"`
}

// Drive is a physical disk as seen by the picker and safety filter.
type Drive struct {
	Number         int         `json:"number"`
	FriendlyName   string      `json:"friendlyName"`
	SerialNumber   string      `json:"serialNumber"`
	SizeBytes      uint64      `json:"sizeBytes"`
	BusType        string      `json:"busType"`
	MediaType      string      `json:"mediaType"`
	PartitionStyle string      `json:"partitionStyle"`
	IsBoot         bool        `json:"isBoot"`
	IsSystem       bool        `json:"isSystem"`
	IsReadOnly     bool        `json:"isReadOnly"`
	IsOffline      bool        `json:"isOffline"`
	IsRemovable    bool        `json:"isRemovable"`
	HasPagefile    bool        `json:"hasPagefile"`
	DriveLetters   []string    `json:"driveLetters"`
	Partitions     []Partition `json:"partitions"`
	Safe           bool        `json:"safe"`
	UnsafeReason   string      `json:"unsafeReason,omitempty"`
}

// ResetRequest is the confirmed wipe/format request from the UI.
type ResetRequest struct {
	DiskNumber       int    `json:"diskNumber"`
	ConfirmName      string `json:"confirmName"`
	ConfirmSizeBytes uint64 `json:"confirmSizeBytes"`
	FileSystem       string `json:"fileSystem"`
	Label            string `json:"label"`
	Quick            bool   `json:"quick"`
}

// Progress is a snapshot of an in-flight or finished reset.
type Progress struct {
	Running     bool     `json:"running"`
	Done        bool     `json:"done"`
	Success     bool     `json:"success"`
	StepIndex   int      `json:"stepIndex"`
	Steps       []string `json:"steps"`
	Message     string   `json:"message"`
	Error       string   `json:"error,omitempty"`
	DriveLetter string   `json:"driveLetter,omitempty"`
	Log         []string `json:"log"`
}

const (
	FSExFAT = "exFAT"
	FSFAT32 = "FAT32"
	FSNTFS  = "NTFS"
)

// StepNames is the live tracker shown while a reset runs.
var StepNames = []string{
	"Safety check",
	"Wipe partition table",
	"Initialize partition style",
	"Create full-size partition",
	"Format volume",
	"Assign drive letter",
	"Verify factory reset",
}
