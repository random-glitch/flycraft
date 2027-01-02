// Package card drives the fly-brain PCIe card directly from Go.  It uses the
// card's BAR0 register interface; it does not use cgo, a C helper, or flash
// programming.
package card

import (
	"fmt"
	"sync"
	"time"
)

// Groups is the number of stimulus inputs implemented by the card.
const Groups = 32

const (
	regSysID       = 0x0000
	regStatus      = 0x0004
	regCtrl        = 0x0008
	regNeurons     = 0x000c
	regNSteps      = 0x0010
	regSeed        = 0x0014
	regUniform     = 0x0018
	regFlags       = 0x001c
	regCyclesLo    = 0x0040
	regCyclesHi    = 0x0044
	regSpikesLo    = 0x0048
	regSpikesHi    = 0x004c
	regHashLo      = 0x0050
	regHashHi      = 0x0054
	regGSat        = 0x0058
	regVSat        = 0x005c
	regStepDone    = 0x0060
	regKDep        = 0x0074
	regLam         = 0x0078
	regLearnFlags  = 0x007c
	regCSRAddr     = 0x0080
	regCSRData     = 0x0084
	regStimAddr    = 0x0088
	regStimLo      = 0x008c
	regStimHi      = 0x0090
	regCountAddr   = 0x0094
	regCountData   = 0x0098
	regDDRPtr      = 0x00a0
	regStimHi2     = 0x00a4
	regStimMode    = 0x00a8
	regNPlastic    = 0x00b4
	regWeightLo    = 0x00b8
	regWeightHi    = 0x00bc
	regPPTRAddr    = 0x00c0
	regPPTRData    = 0x00c4
	regPMetaAddr   = 0x00c8
	regPMetaLo     = 0x00cc
	regPMetaHi     = 0x00d0
	regPW0Addr     = 0x00d4
	regPW0Data     = 0x00d8
	regDANAddr     = 0x00dc
	regDANData     = 0x00e0
	regDDRWriteBuf = 0x3800
)

const (
	statusBusyOrDDR = 0x5 // engine busy or host DDR request; done is bit 1
	statusDone      = 0x2
	statusDDRBusy   = 0x4

	ctrlRun         = 0x01
	ctrlClearCounts = 0x04
	ctrlLearn       = 0x80
	ctrlForget      = 0x100

	flagsContinuous = 0x10
	flagsResetLife  = 0x03

	defaultKDep = 4971
	defaultLam  = 655
)

// BAR is the register-level interface used by Card.  Offsets are byte offsets
// into BAR0.  The Linux implementation memory-maps the PCIe resource; tests can
// provide a register file instead.
type BAR interface {
	Read32(offset uint32) uint32
	Write32(offset, value uint32)
}

// Stats is the card's cumulative telemetry for the current life.
type Stats struct {
	Spikes uint64
	Hash   uint64
	GSat   uint32
	VSat   uint32
}

// RunResult describes one completed run command.
type RunResult struct {
	StepsDone uint32
	Stats     Stats
}

// LearnParams are the fixed-point settings for one learning update.
type LearnParams struct {
	KDep, Lam       int64
	Lesion, Shuffle bool
}

// Card is one directly accessed PCIe brain.  Its methods serialize accesses so
// a caller cannot accidentally interleave register transactions.
type Card struct {
	mu       sync.Mutex
	bar      BAR
	closeBar func() error

	n        int
	nPlastic int
	stim32   bool
	loaded   bool
	kDep     int64
	lam      int64

	now   func() time.Time
	sleep func(time.Duration)
	poll  time.Duration
}

// New makes a Card over an arbitrary BAR implementation.  It is useful for
// tests and for other pure-Go PCIe transports.
func New(bar BAR) *Card {
	c := newCard(bar, nil)
	c.refreshConfig()
	return c
}

func newCard(bar BAR, closeBar func() error) *Card {
	return &Card{
		bar: bar, closeBar: closeBar,
		kDep: defaultKDep, lam: defaultLam,
		now: time.Now, sleep: time.Sleep, poll: time.Millisecond,
	}
}

func (c *Card) refreshConfig() {
	if n := c.bar.Read32(regNeurons); n != 0 {
		c.n = int(n)
	}
	c.nPlastic = int(c.bar.Read32(regNPlastic) & 0x7fff)
	c.stim32 = c.bar.Read32(regStimMode)&1 != 0
	// A loaded Phase-4 table has a non-zero plastic count.  LoadBundle also
	// supports valid bundles with no plastic links and sets loaded explicitly.
	c.loaded = c.n != 0 && c.nPlastic != 0
}

// Open opens a PCIe BAR0 resource, or discovers the fly-brain BAR when resource
// is empty.  It never programs the card's flash.
func Open(resource string) (*Card, error) {
	return openResource(resource)
}

// Close releases the BAR mapping.  It does not reset or reprogram the card.
func (c *Card) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closeBar == nil {
		return nil
	}
	err := c.closeBar()
	c.closeBar = nil
	return err
}

// N is the number of neurons in the loaded wiring, or zero if it is unknown.
func (c *Card) N() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.n
}

// Loaded reports whether flyd can run without loading another bundle.
func (c *Card) Loaded() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.loaded
}

// SetLearnParams sets the fixed-point learning constants and writes them to the
// card.  Values must fit the hardware registers.
func (c *Card) SetLearnParams(kDep, lam int64) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if kDep <= 0 || uint64(kDep) > uint64(^uint32(0)) {
		return fmt.Errorf("learning depression constant %d does not fit uint32", kDep)
	}
	if lam <= 0 || uint64(lam) > uint64(^uint16(0)) {
		return fmt.Errorf("learning recovery constant %d does not fit uint16", lam)
	}
	c.kDep, c.lam = kDep, lam
	c.bar.Write32(regKDep, uint32(kDep))
	c.bar.Write32(regLam, uint32(lam))
	return nil
}

func (c *Card) read64(lo, hi uint32) uint64 {
	return uint64(c.bar.Read32(lo)) | uint64(c.bar.Read32(hi))<<32
}

func (c *Card) statsLocked() Stats {
	return Stats{
		Spikes: c.read64(regSpikesLo, regSpikesHi),
		Hash:   c.read64(regHashLo, regHashHi),
		GSat:   c.bar.Read32(regGSat),
		VSat:   c.bar.Read32(regVSat),
	}
}

// Stats returns cumulative spikes, fingerprint and saturation counters.
func (c *Card) Stats() Stats {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.statsLocked()
}

// WeightHash returns the card's current plastic-weight fingerprint.
func (c *Card) WeightHash() uint64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.read64(regWeightLo, regWeightHi)
}

// waitIdleLocked implements the reference driver's two-stage read flush and
// short-command grace period.  In particular, bit 1 (done) is not part of the
// busy mask: done remains asserted after a command completes.  A done bit that
// was already set before the command must not be mistaken for its completion;
// the command must first show busy or clear done.
func (c *Card) waitIdleLocked(timeout time.Duration) error {
	deadline := c.now().Add(timeout)
	flush := c.bar.Read32(regStatus) // flush the host read pipeline
	initial := c.bar.Read32(regStatus)
	sawBusy := flush&statusBusyOrDDR != 0 || initial&statusBusyOrDDR != 0
	active := sawBusy || flush&statusDone == 0 || initial&statusDone == 0
	if initial&statusBusyOrDDR == 0 {
		c.sleep(time.Millisecond)
		initial = c.bar.Read32(regStatus)
		sawBusy = sawBusy || initial&statusBusyOrDDR != 0
		active = active || sawBusy || initial&statusDone == 0
		if active && !sawBusy && initial&statusBusyOrDDR == 0 && initial&statusDone != 0 {
			return nil // a short command finished before the first busy sample
		}
	}
	for {
		status := c.bar.Read32(regStatus)
		sawBusy = sawBusy || status&statusBusyOrDDR != 0
		active = active || sawBusy || status&statusDone == 0
		if sawBusy && status&statusBusyOrDDR == 0 {
			return nil
		}
		if active && !sawBusy && status&statusBusyOrDDR == 0 && status&statusDone != 0 {
			return nil
		}
		if c.now().After(deadline) {
			return fmt.Errorf("card command did not complete: status=0x%08x step_done=%d", status, c.bar.Read32(regStepDone))
		}
		c.sleep(c.poll)
	}
}

// waitDDRLocked handles host PIO operations, which do not set the engine done
// bit.  A short operation may finish before its first busy sample.
func (c *Card) waitDDRLocked(timeout time.Duration) error {
	deadline := c.now().Add(timeout)
	_ = c.bar.Read32(regStatus)
	c.sleep(time.Millisecond)
	grace := c.now().Add(2 * time.Millisecond)
	for c.bar.Read32(regStatus)&statusDDRBusy == 0 {
		if !c.now().Before(grace) {
			return nil
		}
		c.sleep(100 * time.Microsecond)
	}
	for {
		if c.now().After(deadline) {
			return fmt.Errorf("card DDR operation did not finish: status=0x%08x", c.bar.Read32(regStatus))
		}
		if c.bar.Read32(regStatus)&statusDDRBusy == 0 {
			return nil
		}
		c.sleep(100 * time.Microsecond)
	}
}

func (c *Card) commandLocked(ctrl uint32, timeout time.Duration) error {
	c.bar.Write32(regCtrl, ctrl)
	return c.waitIdleLocked(timeout)
}

// SetRates writes all 32 probabilities.  A probability is in units of 1/2^24
// per brain step; zero disables that input.
func (c *Card) SetRates(rates [Groups]uint32) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.setRatesLocked(rates)
}

func (c *Card) setRatesLocked(rates [Groups]uint32) {
	c.bar.Write32(regUniform, 0)
	for group, rate := range rates {
		var offset uint32
		switch {
		case group == 0:
			offset = 0x0160
		case group <= 7:
			offset = 0x0020 + uint32(group-1)*4
		default:
			offset = 0x0100 + uint32(group-8)*4
		}
		c.bar.Write32(offset, rate&0x00ffffff)
	}
}

// Run advances a continuous life.  reset starts a new living state and clears
// counts and telemetry, but deliberately leaves the learned weights alone.
func (c *Card) Run(seed uint32, steps int, reset bool, rates [Groups]uint32) (RunResult, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if steps < 0 || uint64(steps) > uint64(^uint32(0)) {
		return RunResult{}, fmt.Errorf("invalid step count %d", steps)
	}
	if c.n == 0 {
		return RunResult{}, fmt.Errorf("card wiring tables are not loaded")
	}
	c.bar.Write32(regNSteps, uint32(steps))
	c.bar.Write32(regSeed, seed)
	c.setRatesLocked(rates)
	flags := uint32(flagsContinuous)
	if reset {
		flags |= flagsResetLife
	}
	c.bar.Write32(regFlags, flags)
	if err := c.commandLocked(ctrlRun, 600*time.Second); err != nil {
		return RunResult{}, err
	}
	return RunResult{StepsDone: c.bar.Read32(regStepDone), Stats: c.statsLocked()}, nil
}

// ReadCounts reads at most 64 selected cells.  The returned values are the
// card's raw 16-bit counters; flyd takes before/after deltas to handle wrap.
func (c *Card) ReadCounts(ids []uint32) ([]uint16, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(ids) > 64 {
		return nil, fmt.Errorf("got %d readout cells, want at most 64", len(ids))
	}
	if c.n == 0 && len(ids) != 0 {
		return nil, fmt.Errorf("card wiring tables are not loaded")
	}
	out := make([]uint16, len(ids))
	cachedPair := ^uint32(0)
	var cachedWord uint32
	for i, id := range ids {
		if c.n != 0 && uint64(id) >= uint64(c.n) {
			return nil, fmt.Errorf("readout cell %d is out of range", id)
		}
		pair := id >> 1
		if pair != cachedPair {
			c.bar.Write32(regCountAddr, pair)
			cachedWord = c.bar.Read32(regCountData)
			cachedPair = pair
		}
		if id&1 == 0 {
			out[i] = uint16(cachedWord)
		} else {
			out[i] = uint16(cachedWord >> 16)
		}
	}
	return out, nil
}

// Learn applies one fixed-point plastic update using the card's current
// 16-bit counts, then the caller can clear those counts without resetting life.
func (c *Card) Learn(p LearnParams) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if p.KDep <= 0 || uint64(p.KDep) > uint64(^uint32(0)) {
		return fmt.Errorf("invalid learning depression constant %d", p.KDep)
	}
	if p.Lam <= 0 || uint64(p.Lam) > uint64(^uint16(0)) {
		return fmt.Errorf("invalid learning recovery constant %d", p.Lam)
	}
	c.kDep, c.lam = p.KDep, p.Lam
	c.bar.Write32(regKDep, uint32(p.KDep))
	c.bar.Write32(regLam, uint32(p.Lam))
	var flags uint32
	if p.Lesion {
		flags |= 1
	}
	if p.Shuffle {
		flags |= 2
	}
	c.bar.Write32(regLearnFlags, flags)
	c.bar.Write32(regNPlastic, uint32(c.nPlastic))
	return c.commandLocked(ctrlLearn, 60*time.Second)
}

// Forget restores the initial plastic weights without resetting living state.
func (c *Card) Forget() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.bar.Write32(regNPlastic, uint32(c.nPlastic))
	return c.commandLocked(ctrlForget, 60*time.Second)
}

// ClearCounts clears only the 16-bit learning/readout counters.  The operation
// is idempotent, so a timed-out wait can be retried without clearing a newer
// learning window: no run can overlap this serialized card access.
func (c *Card) ClearCounts() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	var err error
	for attempt := 0; attempt < 2; attempt++ {
		if err = c.commandLocked(ctrlClearCounts, 60*time.Second); err == nil {
			return nil
		}
	}
	return err
}

// Reset starts a new living state without changing learned weights.
func (c *Card) Reset() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.bar.Write32(regNSteps, 0)
	c.bar.Write32(regFlags, flagsContinuous|flagsResetLife)
	return c.commandLocked(ctrlRun, 60*time.Second)
}

// SetInputGroups replaces only the stimulus-group tables.  It does not reset
// the brain, its absolute step, or its learned weights.  Omitted cells remain
// in group zero, and a cell may occur in only one input list.
func (c *Card) SetInputGroups(inputGroups [][]uint32) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(inputGroups) != Groups {
		return fmt.Errorf("got %d input groups, want %d", len(inputGroups), Groups)
	}
	if c.n == 0 {
		return fmt.Errorf("card wiring tables are not loaded")
	}
	groups := make([]uint8, c.n)
	assigned := make([]bool, c.n)
	for group, cells := range inputGroups {
		for _, id := range cells {
			if uint64(id) >= uint64(c.n) {
				return fmt.Errorf("input %d: cell %d is out of range", group, id)
			}
			if assigned[id] {
				return fmt.Errorf("cell %d occurs in more than one input", id)
			}
			assigned[id] = true
			groups[id] = uint8(group)
		}
	}
	rows := (c.n + 15) / 16
	low := make([]uint32, rows*2)
	hi := make([]uint32, rows)
	mode := uint32(0)
	for id, group := range groups {
		if group >= 8 {
			mode = 1
		}
		row, lane := id/16, id%16
		shift := uint(lane % 8 * 3)
		low[row*2+lane/8] |= uint32(group&7) << shift
		hi[row] |= uint32((group>>3)&3) << uint(lane*2)
	}
	c.bar.Write32(regStimMode, mode)
	c.stim32 = mode != 0
	c.bar.Write32(regStimAddr, 0)
	for row := 0; row < rows; row++ {
		c.bar.Write32(regStimLo, low[row*2])
		c.bar.Write32(regStimHi, low[row*2+1])
		if mode != 0 {
			c.bar.Write32(regStimHi2, hi[row])
		}
	}
	return nil
}
