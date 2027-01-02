package card

import (
	"strings"
	"sync"
	"testing"
	"time"
)

type fakeBAR struct {
	mu                sync.Mutex
	regs              map[uint32]uint32
	counts            map[uint32]uint32
	statusScript      []uint32
	statusScripts     [][]uint32
	statusScriptIndex int
	statusReads       int
	commandBusy       bool
}

func (f *fakeBAR) Read32(offset uint32) uint32 {
	f.mu.Lock()
	defer f.mu.Unlock()
	if offset == regStatus {
		f.statusReads++
		if len(f.statusScript) != 0 {
			i := f.statusReads - 1
			if i >= len(f.statusScript) {
				i = len(f.statusScript) - 1
			}
			return f.statusScript[i]
		}
		if f.commandBusy {
			if f.statusReads <= 3 {
				return 1
			}
			f.commandBusy = false
			return 0
		}
	}
	if offset == regCountData {
		return f.counts[f.regs[regCountAddr]]
	}
	return f.regs[offset]
}

func (f *fakeBAR) Write32(offset, value uint32) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.regs == nil {
		f.regs = make(map[uint32]uint32)
	}
	f.regs[offset] = value
	if offset == regCtrl {
		f.commandBusy = true
		if len(f.statusScripts) != 0 {
			i := f.statusScriptIndex
			if i >= len(f.statusScripts) {
				i = len(f.statusScripts) - 1
			}
			f.statusScript = f.statusScripts[i]
			f.statusScriptIndex++
		}
		f.statusReads = 0
		if value&ctrlRun != 0 {
			f.regs[regStepDone] = f.regs[regNSteps]
		}
	}
}

func newFakeCard() (*Card, *fakeBAR) {
	f := &fakeBAR{
		regs:   map[uint32]uint32{regNeurons: 16, regNPlastic: 1},
		counts: make(map[uint32]uint32),
	}
	c := New(f)
	c.sleep = func(time.Duration) {}
	return c, f
}

func TestWaitIdleAcceptsShortDone(t *testing.T) {
	f := &fakeBAR{regs: make(map[uint32]uint32), statusScript: []uint32{0, 2}}
	c := newCard(f, nil)
	c.sleep = func(time.Duration) {}
	if err := c.waitIdleLocked(time.Second); err != nil {
		t.Fatal(err)
	}
}

func TestWaitIdleObservesBusyBeforeDone(t *testing.T) {
	f := &fakeBAR{regs: make(map[uint32]uint32), statusScript: []uint32{0, 0, 1, 1, 0}}
	c := newCard(f, nil)
	c.sleep = func(time.Duration) {}
	if err := c.waitIdleLocked(time.Second); err != nil {
		t.Fatal(err)
	}
}

func TestWaitIdleRejectsStaleDone(t *testing.T) {
	// The first three reads are the previous command's done indication.  The
	// new command must still show busy before its completion is accepted.
	f := &fakeBAR{regs: make(map[uint32]uint32), statusScript: []uint32{2, 2, 2, 1, 1, 2}}
	c := newCard(f, nil)
	c.sleep = func(time.Duration) {}
	if err := c.waitIdleLocked(time.Second); err != nil {
		t.Fatal(err)
	}
	if f.statusReads < 6 {
		t.Fatalf("accepted stale done after %d status reads", f.statusReads)
	}
}

func TestClearCountsRetriesAfterTimeout(t *testing.T) {
	// The first command never shows a fresh busy/done transition.  The second
	// command is a normal short clear and must be attempted after that timeout.
	f := &fakeBAR{regs: make(map[uint32]uint32), statusScripts: [][]uint32{{2}, {0, 2}}}
	c := newCard(f, nil)
	clock := time.Unix(0, 0)
	c.now = func() time.Time { return clock }
	c.sleep = func(time.Duration) { clock = clock.Add(time.Second) }
	if err := c.ClearCounts(); err != nil {
		t.Fatal(err)
	}
	if f.statusScriptIndex != 2 {
		t.Fatalf("clear-count commands = %d, want 2", f.statusScriptIndex)
	}
}

func TestRunWritesContinuousFlagsAndAllRateBanks(t *testing.T) {
	c, f := newFakeCard()
	var rates [Groups]uint32
	rates[0], rates[7], rates[8], rates[31] = 11, 22, 33, 44
	result, err := c.Run(42, 500, false, rates)
	if err != nil {
		t.Fatal(err)
	}
	if result.StepsDone != 500 {
		t.Fatalf("steps done = %d", result.StepsDone)
	}
	for offset, want := range map[uint32]uint32{
		regNSteps: 500, regSeed: 42, regFlags: flagsContinuous,
		0x0160: 11, 0x0038: 22, 0x0100: 33, 0x015c: 44,
	} {
		if got := f.regs[offset]; got != want {
			t.Errorf("register 0x%x = 0x%x, want 0x%x", offset, got, want)
		}
	}
	if _, err := c.Run(42, 10, true, rates); err != nil {
		t.Fatal(err)
	}
	if got := f.regs[regFlags]; got != flagsContinuous|flagsResetLife {
		t.Fatalf("reset flags = 0x%x", got)
	}
}

func TestSelectedCountsUsePairsAndHighHalf(t *testing.T) {
	c, f := newFakeCard()
	f.counts[0] = 0x00020001
	f.counts[1] = 0x00040003
	f.counts[7] = 0x00050006
	got, err := c.ReadCounts([]uint32{0, 1, 2, 3, 15})
	if err != nil {
		t.Fatal(err)
	}
	want := []uint16{1, 2, 3, 4, 5}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("count %d = %d, want %d", i, got[i], want[i])
		}
	}
}

func TestSetInputGroupsPacksHighBits(t *testing.T) {
	c, f := newFakeCard()
	groups := make([][]uint32, Groups)
	for i := 0; i < 16; i++ {
		groups[1] = append(groups[1], uint32(i))
	}
	groups[0] = []uint32{1}
	// Cell 0 goes to group 31 and cell 1 to group 0; leave the rest in group 1.
	groups[1] = groups[1][2:]
	groups[31] = []uint32{0}
	if err := c.SetInputGroups(groups); err != nil {
		t.Fatal(err)
	}
	if got := f.regs[regStimMode]; got != 1 {
		t.Fatalf("stimulus mode = %d, want 32-group mode", got)
	}
	if got := f.regs[regStimHi2]; got&3 != 3 {
		t.Fatalf("high row does not contain group 31 in lane zero: 0x%x", got)
	}
}

func TestBundleReportsMissingFiles(t *testing.T) {
	_, err := readBundle(t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "csr_ptr.bin") {
		t.Fatalf("missing bundle error = %v", err)
	}
}
