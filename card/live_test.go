package card

import (
	"os"
	"testing"
)

// TestLiveCardSmoke is opt-in because it resets the live brain and needs the
// card's BAR0 resource to be readable and writable. It never programs flash.
func TestLiveCardSmoke(t *testing.T) {
	if os.Getenv("FLYCRAFT_LIVE_CARD") == "" {
		t.Skip("set FLYCRAFT_LIVE_CARD=1 and FLYCRAFT_PCI_RESOURCE to run the live-card smoke test")
	}
	resource := os.Getenv("FLYCRAFT_PCI_RESOURCE")
	if resource == "" {
		t.Skip("set FLYCRAFT_PCI_RESOURCE to the fly-brain BAR0 resource0 path")
	}
	c, err := Open(resource)
	if err != nil {
		t.Fatalf("open live card: %v", err)
	}
	defer c.Close()
	if !c.Loaded() {
		t.Skip("card wiring tables are not loaded; load a bundle before the live smoke test")
	}
	var rates [Groups]uint32
	rates[1] = 0x00ffffff
	result, err := c.Run(9, 8, true, rates)
	if err != nil {
		t.Fatalf("run live card: %v", err)
	}
	if result.StepsDone != 8 {
		t.Fatalf("steps done = %d, want 8", result.StepsDone)
	}
	counts, err := c.ReadCounts([]uint32{0, 1})
	if err != nil {
		t.Fatalf("read live counts: %v", err)
	}
	if len(counts) != 2 {
		t.Fatalf("read %d counts, want 2", len(counts))
	}
}
