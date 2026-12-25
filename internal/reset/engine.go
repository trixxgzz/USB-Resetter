package reset

import (
	"fmt"
	"sync"
	"time"

	"usb-resetter/internal/diskpart"
	"usb-resetter/internal/drives"
	"usb-resetter/internal/label"
	"usb-resetter/internal/model"
	"usb-resetter/internal/safety"
)

// Engine runs one reset at a time and exposes live progress.
type Engine struct {
	Demo   bool
	Lister drives.Lister

	mu       sync.Mutex
	progress model.Progress
}

func New(demo bool, lister drives.Lister) *Engine {
	return &Engine{
		Demo:   demo,
		Lister: lister,
		progress: model.Progress{
			Steps: append([]string{}, model.StepNames...),
			Log:   []string{},
		},
	}
}

func (e *Engine) Progress() model.Progress {
	e.mu.Lock()
	defer e.mu.Unlock()
	cp := e.progress
	cp.Steps = append([]string{}, e.progress.Steps...)
	cp.Log = append([]string{}, e.progress.Log...)
	return cp
}

func (e *Engine) Start(req model.ResetRequest) error {
	e.mu.Lock()
	if e.progress.Running {
		e.mu.Unlock()
		return fmt.Errorf("a reset is already running")
	}
	e.progress = model.Progress{
		Running:   true,
		Steps:     append([]string{}, model.StepNames...),
		Message:   "Starting factory reset",
		Log:       []string{stamp("Reset requested")},
		StepIndex: 0,
	}
	e.mu.Unlock()

	go e.run(req)
	return nil
}

func (e *Engine) run(req model.ResetRequest) {
	letter, err := e.execute(req)
	e.mu.Lock()
	defer e.mu.Unlock()
	e.progress.Running = false
	e.progress.Done = true
	if err != nil {
		e.progress.Success = false
		e.progress.Error = err.Error()
		e.progress.Message = "Reset failed"
		e.progress.Log = append(e.progress.Log, stamp("ERROR: "+err.Error()))
		return
	}
	e.progress.Success = true
	e.progress.DriveLetter = letter
	e.progress.StepIndex = len(model.StepNames) - 1
	e.progress.Message = "Drive restored to a single factory volume"
	e.progress.Log = append(e.progress.Log, stamp("Reset complete"))
}

func (e *Engine) execute(req model.ResetRequest) (string, error) {
	e.setStep(0, "Checking that the selected disk is a removable USB drive")

	fs, err := diskpart.NormalizeFS(req.FileSystem)
	if err != nil {
		return "", err
	}
	cleanLabel, err := label.MustValid(fs, req.Label)
	if err != nil {
		return "", err
	}

	drive, err := e.lookupSafe(req)
	if err != nil {
		return "", err
	}
	e.log(fmt.Sprintf("Target disk %d: %s (%d bytes)", drive.Number, drive.FriendlyName, drive.SizeBytes))

	plan, err := diskpart.BuildPlan(diskpart.Options{
		DiskNumber: drive.Number,
		FileSystem: fs,
		Label:      cleanLabel,
		Quick:      req.Quick,
		SizeBytes:  drive.SizeBytes,
	})
	if err != nil {
		return "", err
	}
	e.log(fmt.Sprintf("Filesystem %s, label %q, quick=%v, style=%s", fs, cleanLabel, req.Quick, plan.PartitionStyle))
	if plan.NeedsLargeFAT32 {
		e.log("Drive is larger than 32 GB; native Windows FAT32 tools may refuse, fallback formatter is armed")
	}

	// Re-enumerate immediately before wiping.
	drive, err = e.lookupSafe(req)
	if err != nil {
		return "", err
	}
	if err := safety.AssertSafeTarget(drive); err != nil {
		return "", err
	}

	if e.Demo {
		return e.runDemo(drive, plan)
	}
	return e.runLive(drive, plan)
}

func (e *Engine) lookupSafe(req model.ResetRequest) (model.Drive, error) {
	list, err := e.inventory()
	if err != nil {
		return model.Drive{}, err
	}
	drive, ok := safety.FindByNumber(list, req.DiskNumber)
	if !ok {
		return model.Drive{}, fmt.Errorf("disk %d is no longer connected", req.DiskNumber)
	}
	if req.ConfirmName != "" && req.ConfirmName != drive.FriendlyName {
		return model.Drive{}, fmt.Errorf("drive name changed since confirmation (%q vs %q)", req.ConfirmName, drive.FriendlyName)
	}
	if req.ConfirmSizeBytes != 0 && req.ConfirmSizeBytes != drive.SizeBytes {
		return model.Drive{}, fmt.Errorf("drive size changed since confirmation")
	}
	if err := safety.AssertSafeTarget(drive); err != nil {
		return model.Drive{}, err
	}
	return drive, nil
}

func (e *Engine) inventory() ([]model.Drive, error) {
	if e.Demo {
		return e.Lister.List()
	}
	return liveInventory()
}

func (e *Engine) runDemo(drive model.Drive, plan diskpart.Plan) (string, error) {
	steps := []struct {
		idx int
		msg string
		log string
	}{
		{1, "Wiping partition table and hidden boot layouts", plan.Clean},
		{2, "Initializing " + plan.PartitionStyle, plan.Convert},
		{3, "Creating one primary partition across the full drive", plan.CreatePartition},
		{4, "Formatting " + plan.Options.FileSystem, plan.Format},
		{5, "Assigning a drive letter", plan.Assign},
		{6, "Verifying the new factory volume", "verify filesystem, label, and single partition"},
	}
	for _, step := range steps {
		e.setStep(step.idx, step.msg)
		e.log(step.log)
		time.Sleep(450 * time.Millisecond)
	}
	letter := "G"
	if store, ok := e.Lister.(interface {
		ApplyReset(disk int, fs, label string) string
	}); ok {
		letter = store.ApplyReset(drive.Number, plan.Options.FileSystem, plan.Options.Label)
	} else if len(drive.DriveLetters) > 0 && drive.DriveLetters[0] != "" {
		letter = drive.DriveLetters[0]
	}
	e.log(fmt.Sprintf("Demo volume ready on %s:", letter))
	return letter, nil
}

func (e *Engine) setStep(idx int, msg string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.progress.StepIndex = idx
	e.progress.Message = msg
	e.progress.Log = append(e.progress.Log, stamp(msg))
}

func (e *Engine) log(line string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.progress.Log = append(e.progress.Log, stamp(line))
}

func stamp(msg string) string {
	return time.Now().Format("15:04:05") + "  " + msg
}
