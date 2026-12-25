package diskpart

import "testing"

const userCleanOutput = `Microsoft DiskPart version 10.0.26100.1150
Copyright (C) Microsoft Corporation.
On computer: SAAD-LAPTOP

Disk 1 is now the selected disk.

Virtual Disk Service error:
This disk is already online.

Disk attributes cleared successfully.

DiskPart succeeded in cleaning the disk.
`

func TestUserCleanOutputWithAlreadyOnlineIsSuccess(t *testing.T) {
	if err := Check(StepClean, userCleanOutput, errString("exit status 1")); err != nil {
		t.Fatalf("clean succeeded on the user's laptop but Check failed: %v", err)
	}
	if !Succeeded(StepClean, userCleanOutput) {
		t.Fatal("expected the SAAD-LAPTOP clean output to count as success")
	}
}

func TestBenignAlreadyOnlineDoesNotHideRealCleanFailure(t *testing.T) {
	out := `Disk 1 is now the selected disk.
Virtual Disk Service error:
This disk is already online.
DiskPart has encountered an error: The media is write protected.
`
	if err := Check(StepClean, out, nil); err == nil {
		t.Fatal("a real clean failure must still be reported")
	}
}

func TestEachStepAcceptsItsSuccessLineDespiteBenignNoise(t *testing.T) {
	cases := []struct {
		step Step
		out  string
	}{
		{StepClean, "Virtual Disk Service error:\nThis disk is already online.\nDiskPart succeeded in cleaning the disk."},
		{StepConvert, "Disk 1 is now the selected disk.\nDiskPart successfully converted the selected disk to MBR format."},
		{StepConvert, "The selected disk is already MBR."},
		{StepCreate, "DiskPart succeeded in creating the specified partition."},
		{StepFormat, "DiskPart successfully formatted the volume."},
		{StepAssign, "DiskPart successfully assigned the drive letter or mount point."},
	}
	for _, tc := range cases {
		if err := Check(tc.step, tc.out, errString("exit status 1")); err != nil {
			t.Errorf("%s should succeed for %q: %v", tc.step, tc.out, err)
		}
	}
}

func TestRealFailuresStillFail(t *testing.T) {
	cases := []struct {
		step Step
		out  string
	}{
		{StepClean, "DiskPart has encountered an error: Access is denied."},
		{StepConvert, "Virtual Disk Service error:\nThe specified disk is not convertible."},
		{StepCreate, "Virtual Disk Service error:\nThere is not enough usable space for this operation."},
		{StepFormat, "DiskPart has encountered an error: The media is write protected."},
		{StepAssign, "There is no volume selected."},
		{StepClean, "The arguments specified for this command are not valid."},
	}
	for _, tc := range cases {
		if err := Check(tc.step, tc.out, nil); err == nil {
			t.Errorf("%s should fail for %q", tc.step, tc.out)
		}
	}
}

func TestAlreadyOnlineAloneIsNotCleanSuccess(t *testing.T) {
	out := "Virtual Disk Service error:\nThis disk is already online.\n"
	if Succeeded(StepClean, out) {
		t.Fatal("already-online noise without a clean success line must not count as a completed wipe")
	}
}

type errString string

func (e errString) Error() string { return string(e) }
