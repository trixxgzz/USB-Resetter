package drives

import (
	"testing"

	"usb-resetter/internal/safety"
)

func TestDemoInventoryHidesInternalDisks(t *testing.T) {
	visible := DemoDrives()
	store := NewDemoStore()
	listed, err := store.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != 3 {
		t.Fatalf("demo store should list 3 USB sticks, got %d", len(listed))
	}
	if len(visible) != 3 {
		t.Fatalf("demo picker should show 3 USB sticks, got %d", len(visible))
	}
	for _, d := range visible {
		if d.BusType != "USB" {
			t.Fatalf("non-USB drive leaked into picker: %+v", d)
		}
		if err := safety.AssertSafeTarget(d); err != nil {
			t.Fatalf("demo USB should be safe: %v", err)
		}
	}

	for _, d := range safety.USBCandidates(DemoRawInventory()) {
		if d.BusType != "USB" {
			t.Fatalf("internal disk survived USBCandidates: %+v", d)
		}
	}
	for _, d := range DemoRawInventory() {
		if d.BusType != "USB" {
			if safety.Evaluate(d).Allowed {
				t.Fatalf("internal disk passed safety: %+v", d)
			}
		}
	}
}
