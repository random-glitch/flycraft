// Package brain is the software twin of the fly-brain-fpga card. It loads the same files as the card and must
// produce the same spikes, bit for bit. See docs/tasks/01-flysim.md for the exact rules.
package brain

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math/bits"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
)

// Groups is the number of stimulus group ids. A group is driven only when its
// rate is non-zero; with the default zero rates, group 0 is the unstimulated
// catch-all used by older bundles.
const Groups = 32

const (
	delaySteps      = 18
	refractorySteps = 21

	stateMin         = -8388608
	stateMax         = 8388607
	voltageThreshold = 104262
	voltageGain      = 327
	synapseDecay     = 64238

	hashInit = uint64(0xCBF29CE484222325)
	hashK    = uint64(0x9E3779B97F4A7C15)
)

// Stats covers everything since the last Reset.
type Stats struct {
	Spikes uint64 // every spike, stimulated cells included
	Hash   uint64 // fingerprint of which cells fired when
	GSat   uint64 // cells whose input hit the limit, counted once per cell per step
	VSat   uint64 // cells whose voltage hit the limit, counted once per cell per step
}

// LearnParams are the settings for one punishment-learning update.
type LearnParams struct {
	KDep, Lam int64
	Lesion    bool // no depression, recovery only
	Shuffle   bool // use the shuffled memory cell for each link
}

type edge struct {
	target uint32
	weight int32
}

type plasticLink struct {
	target   uint32
	memory   uint32
	shuffled uint32
	w0       int64
	sign     int64
	approach bool
}

type neuronState struct {
	v int32
	g int32
}

type arrivalInput struct {
	target uint32
	delta  int32
}

type wideArrivalInput struct {
	target uint32
	delta  int64
}

// Brain is one simulated fly brain. It is not safe for concurrent use.
type Brain struct {
	n int

	rowStart []int
	edges    []edge

	plasticStart []int
	plasticEnd   []int
	plastic      []plasticLink
	weights      []int64

	dan    []uint32
	groups []uint8
	rates  [Groups]uint32

	state  []neuronState
	rState []uint8
	gAcc   []int64
	counts []uint32

	stats Stats
	step  uint32
	hash  uint64

	delay         [delaySteps][]uint32
	activeMask    []uint16
	fireMask      []uint16
	stimMask      []uint16
	arrivalMask   []uint16
	arrivalBlocks []int
	arrivalCount  []int
	arrivalOffset []int
	arrivalCursor []int
	arrivalInputs []arrivalInput
	arrivalBucket []arrivalInput
	wideInputs    []wideArrivalInput
	wideBucket    []wideArrivalInput
	wideCount     []int
	wideOffset    []int
	wideCursor    []int
	wideActive    bool
	workerVSat    []uint64
	workerGSat    []uint64
	pool          *stepPool
}

type stepJob struct {
	seed   uint32
	step   uint32
	blocks int
	slot   int
}

type stepPool struct {
	brain         *Brain
	jobs          chan stepJob
	workers       int
	chunk         int
	nextBlock     int64
	wg            sync.WaitGroup
	stepWG        sync.WaitGroup
	arrivalOffset []int
	arrivalInputs []arrivalInput
	wideOffset    []int
	wideInputs    []wideArrivalInput
}

func newStepPool(b *Brain, workers int) *stepPool {
	p := &stepPool{
		brain:   b,
		jobs:    make(chan stepJob, workers),
		workers: workers,
		chunk:   64,
	}
	if len(b.workerVSat) != workers {
		b.workerVSat = make([]uint64, workers)
		b.workerGSat = make([]uint64, workers)
	}
	p.wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func() {
			defer p.wg.Done()
			for job := range p.jobs {
				var vsat, gsat uint64
				for {
					first := int(atomic.AddInt64(&p.nextBlock, int64(p.chunk)) - int64(p.chunk))
					if first >= job.blocks {
						break
					}
					last := min(first+p.chunk, job.blocks)
					v, g := b.updateBlocks(first, last, job.seed, job.step, p.arrivalOffset, p.arrivalInputs, p.wideOffset, p.wideInputs)
					vsat += v
					gsat += g
				}
				b.workerVSat[job.slot] = vsat
				b.workerGSat[job.slot] = gsat
				p.stepWG.Done()
			}
		}()
	}
	return p
}

func (p *stepPool) run(seed, step uint32, blocks int, offset []int, inputs []arrivalInput, wideOffset []int, wideInputs []wideArrivalInput) {
	p.arrivalOffset = offset
	p.arrivalInputs = inputs
	p.wideOffset = wideOffset
	p.wideInputs = wideInputs
	p.nextBlock = 0
	p.stepWG.Add(p.workers)
	for w := 0; w < p.workers; w++ {
		p.jobs <- stepJob{seed: seed, step: step, blocks: blocks, slot: w}
	}
	p.stepWG.Wait()
}

func (p *stepPool) close() {
	close(p.jobs)
	p.wg.Wait()
}

func (b *Brain) prepareArrivals(sources []uint32) ([]int, []arrivalInput) {
	b.arrivalInputs = b.arrivalInputs[:0]
	clear(b.arrivalCount)
	if b.wideActive {
		clear(b.wideCount)
	}
	b.wideActive = false
	b.wideInputs = b.wideInputs[:0]
	for _, source := range sources {
		for j := b.rowStart[source]; j < b.rowStart[source+1]; j++ {
			e := b.edges[j]
			delta := int64(e.weight)
			if delta == 0 && b.state[e.target].g == 0 {
				continue
			}
			b.arrivalInputs = append(b.arrivalInputs, arrivalInput{delta: int32(delta), target: e.target})
			b.arrivalCount[e.target>>4]++
		}
		for j := b.plasticStart[source]; j < b.plasticEnd[source]; j++ {
			link := &b.plastic[j]
			delta := b.weights[j]
			if link.sign < 0 {
				delta = -delta
			}
			if delta == 0 && b.state[link.target].g == 0 {
				continue
			}
			if delta < -1<<31 || delta > 1<<31-1 {
				b.addWideArrival(link.target, delta)
				continue
			}
			b.arrivalInputs = append(b.arrivalInputs, arrivalInput{delta: int32(delta), target: link.target})
			b.arrivalCount[link.target>>4]++
		}
	}
	total := 0
	for block, count := range b.arrivalCount {
		b.arrivalOffset[block] = total
		total += count
	}
	b.arrivalOffset[len(b.arrivalCount)] = total
	if cap(b.arrivalBucket) < total {
		b.arrivalBucket = make([]arrivalInput, total)
	} else {
		b.arrivalBucket = b.arrivalBucket[:total]
	}
	copy(b.arrivalCursor, b.arrivalOffset[:len(b.arrivalCount)])
	for _, input := range b.arrivalInputs {
		block := int(input.target >> 4)
		pos := b.arrivalCursor[block]
		b.arrivalBucket[pos] = input
		b.arrivalCursor[block] = pos + 1
	}
	if b.wideActive {
		total = 0
		for block, count := range b.wideCount {
			b.wideOffset[block] = total
			total += count
		}
		b.wideOffset[len(b.wideCount)] = total
		if cap(b.wideBucket) < total {
			b.wideBucket = make([]wideArrivalInput, total)
		} else {
			b.wideBucket = b.wideBucket[:total]
		}
		copy(b.wideCursor, b.wideOffset[:len(b.wideCount)])
		for _, input := range b.wideInputs {
			block := int(input.target >> 4)
			pos := b.wideCursor[block]
			b.wideBucket[pos] = input
			b.wideCursor[block] = pos + 1
		}
	}
	return b.arrivalOffset, b.arrivalBucket
}

func (b *Brain) addWideArrival(target uint32, delta int64) {
	if b.wideCount == nil {
		blocks := len(b.arrivalCount)
		b.wideCount = make([]int, blocks)
		b.wideOffset = make([]int, blocks+1)
		b.wideCursor = make([]int, blocks)
	}
	b.wideActive = true
	b.wideInputs = append(b.wideInputs, wideArrivalInput{target: target, delta: delta})
	b.wideCount[target>>4]++
}

// Load reads a bundle directory and returns a brain at rest with its starting weights.
func Load(dir string) (b *Brain, err error) {
	defer func() {
		if p := recover(); p != nil {
			b = nil
			err = fmt.Errorf("invalid bundle: %v", p)
		}
	}()
	return loadBundle(dir)
}

func readBundleFile(dir, name string) ([]byte, error) {
	raw, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", name, err)
	}
	return raw, nil
}

func loadBundle(dir string) (*Brain, error) {
	csrRaw, err := readBundleFile(dir, "csr_ptr.bin")
	if err != nil {
		return nil, err
	}
	ddrRaw, err := readBundleFile(dir, "ddr_edges.bin")
	if err != nil {
		return nil, err
	}
	stimRaw, err := readBundleFile(dir, "stim_rows.bin")
	if err != nil {
		return nil, err
	}
	// stim_rows_hi.bin is optional for old bundles.  When present it carries
	// bits 3..4 of every group id, two bits per neuron lane.
	stimHiRaw, hiErr := readBundleFile(dir, "stim_rows_hi.bin")
	haveStimHi := hiErr == nil
	if hiErr != nil && !errors.Is(hiErr, os.ErrNotExist) {
		return nil, hiErr
	}
	pptrRaw, err := readBundleFile(dir, "pptr.bin")
	if err != nil {
		return nil, err
	}
	pmetaRaw, err := readBundleFile(dir, "pmeta.bin")
	if err != nil {
		return nil, err
	}
	pw0Raw, err := readBundleFile(dir, "pw0.bin")
	if err != nil {
		return nil, err
	}
	danRaw, err := readBundleFile(dir, "dan.bin")
	if err != nil {
		return nil, err
	}

	if len(csrRaw) == 0 || len(csrRaw)%4 != 0 {
		return nil, fmt.Errorf("csr_ptr.bin: invalid size %d", len(csrRaw))
	}
	n := len(csrRaw) / 4
	if len(pptrRaw) != len(csrRaw) {
		return nil, fmt.Errorf("pptr.bin: size %d does not match csr_ptr.bin", len(pptrRaw))
	}
	if len(ddrRaw)%64 != 0 {
		return nil, fmt.Errorf("ddr_edges.bin: size %d is not a whole number of beats", len(ddrRaw))
	}
	if len(pmetaRaw)%8 != 0 {
		return nil, fmt.Errorf("pmeta.bin: size %d is not a whole number of links", len(pmetaRaw))
	}
	nPlastic := len(pmetaRaw) / 8
	if len(pw0Raw) != nPlastic*4 {
		return nil, fmt.Errorf("pw0.bin: size %d does not match pmeta.bin", len(pw0Raw))
	}
	if len(danRaw) != 12*4 {
		return nil, fmt.Errorf("dan.bin: got %d bytes, want 48", len(danRaw))
	}
	stimRows := n / 16
	if n%16 != 0 {
		stimRows++
	}
	if len(stimRaw) != stimRows*8 {
		return nil, fmt.Errorf("stim_rows.bin: size %d does not match neuron count", len(stimRaw))
	}
	if haveStimHi && len(stimHiRaw) != stimRows*4 {
		return nil, fmt.Errorf("stim_rows_hi.bin: size %d does not match neuron count", len(stimHiRaw))
	}

	nBeats := len(ddrRaw) / 64
	for off := 0; off < len(ddrRaw); off += 4 {
		word := binary.LittleEndian.Uint32(ddrRaw[off:])
		if word&(uint32(1)<<31) != 0 && uint64(word&0x3ffff) >= uint64(n) {
			return nil, fmt.Errorf("ddr_edges.bin: target %d is out of range", word&0x3ffff)
		}
	}

	rowCounts := make([]int, n)
	for i := 0; i < n; i++ {
		ptr := binary.LittleEndian.Uint32(csrRaw[i*4:])
		first := uint64(ptr & 0x3fffff)
		beats := uint64(ptr >> 22)
		if first+beats > uint64(nBeats) {
			return nil, fmt.Errorf("csr_ptr.bin: row %d beat range is out of range", i)
		}
		for beat := uint64(0); beat < beats; beat++ {
			base := int((first + beat) * 16)
			for lane := 0; lane < 16; lane++ {
				word := binary.LittleEndian.Uint32(ddrRaw[(base+lane)*4:])
				if word&(uint32(1)<<31) != 0 {
					rowCounts[i]++
				}
			}
		}
	}
	rowStart := make([]int, n+1)
	for i := 0; i < n; i++ {
		rowStart[i+1] = rowStart[i] + rowCounts[i]
	}
	edges := make([]edge, rowStart[n])
	for i := 0; i < n; i++ {
		ptr := binary.LittleEndian.Uint32(csrRaw[i*4:])
		first := uint64(ptr & 0x3fffff)
		beats := uint64(ptr >> 22)
		pos := rowStart[i]
		for beat := uint64(0); beat < beats; beat++ {
			base := int((first + beat) * 16)
			for lane := 0; lane < 16; lane++ {
				word := binary.LittleEndian.Uint32(ddrRaw[(base+lane)*4:])
				if word&(uint32(1)<<31) == 0 {
					continue
				}
				weight := int32((word >> 18) & 0x1fff)
				if weight >= 1<<12 {
					weight -= 1 << 13
				}
				edges[pos] = edge{target: word & 0x3ffff, weight: weight << 8}
				pos++
			}
		}
	}

	plasticStart := make([]int, n)
	plasticEnd := make([]int, n)
	for i := 0; i < n; i++ {
		ptr := binary.LittleEndian.Uint32(pptrRaw[i*4:])
		base := uint64(ptr & 0x7fff)
		count := uint64(ptr >> 15)
		if base+count > uint64(nPlastic) {
			return nil, fmt.Errorf("pptr.bin: row %d link range is out of range", i)
		}
		plasticStart[i] = int(base)
		plasticEnd[i] = int(base + count)
	}

	plastic := make([]plasticLink, nPlastic)
	weights := make([]int64, nPlastic)
	for i := 0; i < nPlastic; i++ {
		meta := binary.LittleEndian.Uint64(pmetaRaw[i*8:])
		target := uint32(meta & 0x3ffff)
		memory := uint32((meta >> 18) & 0x3ffff)
		shuffled := uint32((meta >> 36) & 0x3ffff)
		if uint64(target) >= uint64(n) || uint64(memory) >= uint64(n) || uint64(shuffled) >= uint64(n) {
			return nil, fmt.Errorf("pmeta.bin: link %d has an out-of-range neuron index", i)
		}
		w0 := binary.LittleEndian.Uint32(pw0Raw[i*4:])
		if w0 > 0x7fffffff {
			return nil, fmt.Errorf("pw0.bin: link %d weight does not fit int32", i)
		}
		sign := int64(1)
		if meta&(uint64(1)<<54) != 0 {
			sign = -1
		}
		plastic[i] = plasticLink{
			target:   target,
			memory:   memory,
			shuffled: shuffled,
			w0:       int64(w0),
			sign:     sign,
			approach: meta&(uint64(1)<<55) != 0,
		}
		weights[i] = int64(w0)
	}

	dan := make([]uint32, 12)
	for i := range dan {
		dan[i] = binary.LittleEndian.Uint32(danRaw[i*4:])
		if uint64(dan[i]) >= uint64(n) {
			return nil, fmt.Errorf("dan.bin: neuron %d is out of range", dan[i])
		}
	}

	groups := make([]uint8, (n+15)&^15)
	for i := 0; i < n; i++ {
		row := i / 16
		lane := i % 16
		word := binary.LittleEndian.Uint32(stimRaw[(row*2+lane/8)*4:])
		group := uint8((word >> uint((lane%8)*3)) & 7)
		if haveStimHi {
			hi := binary.LittleEndian.Uint32(stimHiRaw[row*4:])
			group |= uint8((hi>>uint(lane*2))&3) << 3
		}
		groups[i] = group
	}

	b := &Brain{
		n:            n,
		rowStart:     rowStart,
		edges:        edges,
		plasticStart: plasticStart,
		plasticEnd:   plasticEnd,
		plastic:      plastic,
		weights:      weights,
		dan:          dan,
		groups:       groups,
	}
	b.initState()
	return b, nil
}

func (b *Brain) initState() {
	stateN := (b.n + 15) &^ 15
	b.state = make([]neuronState, stateN)
	b.rState = make([]uint8, stateN)
	b.gAcc = make([]int64, stateN)
	b.counts = make([]uint32, stateN)
	blocks := (b.n + 15) / 16
	b.activeMask = make([]uint16, blocks)
	b.fireMask = make([]uint16, blocks)
	b.stimMask = make([]uint16, blocks)
	b.arrivalMask = make([]uint16, blocks)
	b.arrivalCount = make([]int, blocks)
	b.arrivalOffset = make([]int, blocks+1)
	b.arrivalCursor = make([]int, blocks)
	for i := range b.activeMask {
		b.activeMask[i] = 0xffff
	}
	b.hash = hashInit
	b.refreshStim()
}

func (b *Brain) refreshStim() {
	for block := range b.stimMask {
		var mask uint16
		start := block * 16
		end := min(start+16, b.n)
		for i := start; i < end; i++ {
			group := b.groups[i]
			if b.rates[group] != 0 {
				mask |= uint16(1) << uint(i-start)
			}
		}
		b.stimMask[block] = mask
	}
}

// Clone returns an independent brain at rest with b's current weights. Read-only tables are shared.
func (b *Brain) Clone() *Brain {
	c := &Brain{
		n:            b.n,
		rowStart:     b.rowStart,
		edges:        b.edges,
		plasticStart: b.plasticStart,
		plasticEnd:   b.plasticEnd,
		plastic:      b.plastic,
		weights:      make([]int64, len(b.weights)),
		dan:          b.dan,
		groups:       b.groups,
		rates:        b.rates,
	}
	copy(c.weights, b.weights)
	c.initState()
	return c
}

// N is the number of neurons.
func (b *Brain) N() int { return b.n }

// SetRate sets a group's chance of firing per step, out of 1<<24. Zero makes
// its cells ordinary again. Group zero is a real input when its rate is non-zero;
// older bundles simply leave that rate at zero.
func (b *Brain) SetRate(group int, prob uint32) {
	if group < 0 || group >= Groups {
		return
	}
	b.rates[group] = prob
	b.refreshStim()
	for i := range b.activeMask {
		b.activeMask[i] = 0xffff
	}
}

// SetInputGroups assigns cells to the 32 stimulus inputs. Cells omitted from
// every list remain in group zero, matching the bundle representation. A cell
// may occur in only one list. The new table is copied, so clones remain
// independent; rates and the living state are preserved.
func (b *Brain) SetInputGroups(inputGroups [][]uint32) error {
	if len(inputGroups) != Groups {
		return fmt.Errorf("got %d input groups, want %d", len(inputGroups), Groups)
	}
	// updateBlocks reads a full 16-cell block, including padding in the final
	// block when the wiring size is not a multiple of 16.
	next := make([]uint8, (b.n+15)&^15)
	assigned := make([]bool, b.n)
	for group, cells := range inputGroups {
		for _, id := range cells {
			if uint64(id) >= uint64(b.n) {
				return fmt.Errorf("input %d: cell %d is out of range", group, id)
			}
			if assigned[id] {
				return fmt.Errorf("cell %d occurs in more than one input", id)
			}
			assigned[id] = true
			next[id] = uint8(group)
		}
	}
	b.groups = next
	b.refreshStim()
	for i := range b.activeMask {
		b.activeMask[i] = 0xffff
	}
	return nil
}

// Reset puts every cell to rest and clears the step number, spikes in flight, counts and stats.
// It keeps the rates and the learned weights.
func (b *Brain) Reset() {
	clear(b.state)
	clear(b.rState)
	clear(b.gAcc)
	clear(b.counts)
	for i := range b.delay {
		b.delay[i] = b.delay[i][:0]
	}
	for i := range b.activeMask {
		b.activeMask[i] = 0xffff
	}
	clear(b.fireMask)
	clear(b.arrivalMask)
	if b.wideCount != nil {
		clear(b.wideCount)
	}
	b.wideActive = false
	b.wideInputs = b.wideInputs[:0]
	b.arrivalBlocks = b.arrivalBlocks[:0]
	b.stats = Stats{}
	b.step = 0
	b.hash = hashInit
}

func (b *Brain) workerCount() int {
	blocks := (b.n + 15) / 16
	if b.n < 16384 || blocks <= 1 {
		return 1
	}
	workers := runtime.NumCPU()
	if workers > 8 {
		workers = 8
	}
	if workers > blocks {
		workers = blocks
	}
	return workers
}

// Run advances the brain. It carries on from wherever the last Run stopped.
func (b *Brain) Run(seed uint32, steps int) {
	if steps <= 0 {
		return
	}
	workers := b.workerCount()
	if workers > 1 {
		pool := newStepPool(b, workers)
		b.pool = pool
		defer func() {
			pool.close()
			b.pool = nil
		}()
	}
	for ; steps > 0; steps-- {
		b.runStep(seed)
		b.step++
	}
}

// Step is the number of steps since the last Reset.
func (b *Brain) Step() uint32 { return b.step }

// Counts is the number of spikes per neuron since the last Reset or ClearCounts. Callers must not modify it.
func (b *Brain) Counts() []uint32 { return b.counts[:b.n] }

// ClearCounts zeroes Counts only. Nothing else changes.
func (b *Brain) ClearCounts() { clear(b.counts) }

// Stats returns the totals since the last Reset.
func (b *Brain) Stats() Stats {
	s := b.stats
	s.Hash = b.hash
	return s
}

// Learn applies one learning update using the current Counts.
func (b *Brain) Learn(p LearnParams) {
	b.learn(p, false)
}

// LearnWrapped is Learn with the card's 16-bit per-cell count semantics. The
// live service uses it so a long interval without LEARN has the same result on
// the card and in software; ordinary callers should keep using Learn.
func (b *Brain) LearnWrapped(p LearnParams) {
	b.learn(p, true)
}

func (b *Brain) learn(p LearnParams, wrapped bool) {
	count := func(id uint32) int64 {
		n := b.counts[id]
		if wrapped {
			n = uint32(uint16(n))
		}
		return int64(n)
	}
	var dans int64
	for _, id := range b.dan {
		dans += count(id)
	}
	for i, link := range b.plastic {
		w := b.weights[i]
		w0 := link.w0
		if !p.Lesion && dans > 0 && link.approach {
			cell := link.memory
			if p.Shuffle {
				cell = link.shuffled
			}
			w -= round(count(cell)*dans*w0*p.KDep, 30)
		}
		minimum := round(w0*6554, 16)
		if w < minimum {
			w = minimum
		}
		if w > w0 {
			w = w0
		}
		w += round((w0-w)*p.Lam, 16)
		b.weights[i] = w
	}
}

// Weights returns a copy of the learnable weights (unsigned, 8 fractional bits), in file order.
func (b *Brain) Weights() []int32 {
	out := make([]int32, len(b.weights))
	for i, w := range b.weights {
		out[i] = int32(w)
	}
	return out
}

// ResetWeights forgets everything learned.
func (b *Brain) ResetWeights() {
	for i, link := range b.plastic {
		b.weights[i] = link.w0
	}
}

// rng24 is the card's random number for one cell at one step: 24 bits.
func rng24(seed, step, id uint32) uint32 {
	h := seed + step*0x9E3779B1 + id*0x85EBCA77
	for i := 0; i < 2; i++ {
		h ^= h >> 16
		h *= 0x85EBCA6B
		h ^= h >> 13
		h *= 0xC2B2AE35
		h ^= h >> 16
	}
	return h >> 8
}

func round(x int64, shift int) int64 {
	return (x + (int64(1) << (shift - 1))) >> shift
}

func (b *Brain) addInput(target uint32, delta int64) {
	if delta == 0 && b.state[target].g == 0 {
		return
	}
	block := int(target >> 4)
	bit := uint16(1) << uint(target&15)
	b.activeMask[block] |= bit
	if b.arrivalMask[block] == 0 {
		b.arrivalBlocks = append(b.arrivalBlocks, block)
	}
	if b.arrivalMask[block]&bit == 0 {
		b.gAcc[target] = delta
		b.arrivalMask[block] |= bit
	} else {
		b.gAcc[target] += delta
	}
}

func (b *Brain) runStep(seed uint32) {
	slot := int(b.step % delaySteps)
	arriving := b.delay[slot]
	next := b.delay[slot][:0]

	var arrivalOffset []int
	var arrivalInputs []arrivalInput
	var wideOffset []int
	var wideInputs []wideArrivalInput
	if b.pool != nil && len(arriving) > 1 {
		arrivalOffset, arrivalInputs = b.prepareArrivals(arriving)
		if b.wideActive {
			wideOffset = b.wideOffset
			wideInputs = b.wideBucket
		}
	} else {
		for _, source := range arriving {
			for j := b.rowStart[source]; j < b.rowStart[source+1]; j++ {
				e := b.edges[j]
				b.addInput(e.target, int64(e.weight))
			}
			for j := b.plasticStart[source]; j < b.plasticEnd[source]; j++ {
				link := &b.plastic[j]
				weight := b.weights[j]
				if link.sign < 0 {
					weight = -weight
				}
				b.addInput(link.target, weight)
			}
		}
		for _, block := range b.arrivalBlocks {
			start := block * 16
			remaining := b.arrivalMask[block]
			for remaining != 0 {
				lane := bits.TrailingZeros16(remaining)
				remaining &^= uint16(1) << uint(lane)
				i := start + lane
				value := int64(b.state[i].g) + b.gAcc[i]
				if value < stateMin {
					value = stateMin
					b.stats.GSat++
				} else if value > stateMax {
					value = stateMax
					b.stats.GSat++
				}
				b.state[i].g = int32(value)
			}
			b.arrivalMask[block] = 0
		}
		b.arrivalBlocks = b.arrivalBlocks[:0]
	}
	blocks := (b.n + 15) / 16
	if b.pool != nil {
		b.pool.run(seed, b.step, blocks, arrivalOffset, arrivalInputs, wideOffset, wideInputs)
		for w := range b.workerVSat {
			b.stats.VSat += b.workerVSat[w]
			b.stats.GSat += b.workerGSat[w]
		}
	} else {
		vsat, gsat := b.updateBlocks(0, blocks, seed, b.step, nil, nil, nil, nil)
		b.stats.VSat += vsat
		b.stats.GSat += gsat
	}
	for block := 0; block < blocks; block++ {
		mask := b.fireMask[block]
		if mask == 0 {
			continue
		}
		b.fireMask[block] = 0
		word := uint64(b.step)<<32 | (uint64(block)&0x3fff)<<16 | uint64(mask)
		t := b.hash + (word ^ hashK)
		b.hash = (t<<13 | t>>51) ^ (t >> 17)
		remaining := mask
		for remaining != 0 {
			lane := bits.TrailingZeros16(remaining)
			remaining &^= uint16(1) << uint(lane)
			i := block*16 + lane
			if i < b.n {
				next = append(next, uint32(i))
				b.stats.Spikes++
			}
		}
	}
	b.delay[slot] = next
}

func (b *Brain) updateBlocks(first, last int, seed, step uint32, arrivalOffset []int, arrivalInputs []arrivalInput, wideOffset []int, wideInputs []wideArrivalInput) (vsat, gsat uint64) {
	state := b.state
	restState := b.rState
	counts := b.counts
	groups := b.groups
	rates := b.rates
	activeMask := b.activeMask
	fireMask := b.fireMask
	stimMask := b.stimMask
	for block := first; block < last; block++ {
		start := block * 16
		stimulatedMask := stimMask[block]
		remaining := activeMask[block]
		hasCompactArrival := arrivalOffset != nil && arrivalOffset[block+1] > arrivalOffset[block]
		hasWideArrival := wideOffset != nil && wideOffset[block+1] > wideOffset[block]
		hasArrival := hasCompactArrival || hasWideArrival
		if remaining == 0 && !hasArrival && stimulatedMask == 0 {
			continue
		}
		stateBlock := state[start : start+16]
		restBlock := restState[start : start+16]
		if hasArrival {
			var sums [16]int64
			var touched uint16
			if hasCompactArrival {
				for _, input := range arrivalInputs[arrivalOffset[block]:arrivalOffset[block+1]] {
					lane := int(input.target & 15)
					sums[lane] += int64(input.delta)
					touched |= uint16(1) << uint(lane)
				}
			}
			if hasWideArrival {
				for _, input := range wideInputs[wideOffset[block]:wideOffset[block+1]] {
					lane := int(input.target & 15)
					sums[lane] += input.delta
					touched |= uint16(1) << uint(lane)
				}
			}
			for touched != 0 {
				lane := bits.TrailingZeros16(touched)
				bit := uint16(1) << uint(lane)
				touched &^= bit
				st := &stateBlock[lane]
				value := int64(st.g) + sums[lane]
				if value < stateMin {
					value = stateMin
					gsat++
				} else if value > stateMax {
					value = stateMax
					gsat++
				}
				st.g = int32(value)
				activeMask[block] |= bit
			}
			remaining = activeMask[block]
		}
		countsBlock := counts[start : start+16]
		groupsBlock := groups[start : start+16]
		ordinary := remaining &^ stimulatedMask
		nextActive := remaining | stimulatedMask
		var firedMask uint16

		for ordinary != 0 {
			lane := bits.TrailingZeros16(ordinary)
			bit := uint16(1) << uint(lane)
			ordinary &^= bit
			v := stateBlock[lane].v
			g := stateBlock[lane].g
			r := restBlock[lane]
			if r == 0 && g != 0 && v != 0 {
				delta := round(((int64(g)<<4)-int64(v))*voltageGain, 16)
				nv := int64(v) + delta
				if nv < stateMin {
					nv = stateMin
					vsat++
				} else if nv > stateMax {
					nv = stateMax
					vsat++
				}
				v = int32(nv)
				g = int32(round(int64(g)*synapseDecay, 16))
				if v > voltageThreshold {
					v = 0
					g = 0
					r = refractorySteps
					restBlock[lane] = r
					countsBlock[lane]++
					firedMask |= bit
				}
			} else {
				awake := r == 0
				if awake && (g != 0 || v != 0) {
					delta := round(((int64(g)<<4)-int64(v))*voltageGain, 16)
					nv := int64(v) + delta
					if nv < stateMin {
						nv = stateMin
						vsat++
					} else if nv > stateMax {
						nv = stateMax
						vsat++
					}
					v = int32(nv)
				}
				if g != 0 {
					g = int32(round(int64(g)*synapseDecay, 16))
				}
				if awake && v > voltageThreshold {
					v = 0
					g = 0
					r = refractorySteps
					restBlock[lane] = r
					countsBlock[lane]++
					firedMask |= bit
				} else if r != 0 {
					r--
					restBlock[lane] = r
				}
			}
			stateBlock[lane].v = v
			stateBlock[lane].g = g
			if v == 0 && g == 0 && r == 0 {
				nextActive &^= bit
			}
		}

		for stimulatedMask != 0 {
			lane := bits.TrailingZeros16(stimulatedMask)
			bit := uint16(1) << uint(lane)
			stimulatedMask &^= bit
			v := stateBlock[lane].v
			g := stateBlock[lane].g
			r := restBlock[lane]
			awake := r == 0
			if awake && (g != 0 || v != 0) {
				delta := round(((int64(g)<<4)-int64(v))*voltageGain, 16)
				nv := int64(v) + delta
				if nv < stateMin {
					nv = stateMin
					vsat++
				} else if nv > stateMax {
					nv = stateMax
					vsat++
				}
				v = int32(nv)
			}
			if g != 0 {
				g = int32(round(int64(g)*synapseDecay, 16))
			}
			if rng24(seed, step, uint32(start+lane)) < rates[groupsBlock[lane]] {
				v = 0
				g = 0
				r = refractorySteps
				restBlock[lane] = r
				countsBlock[lane]++
				firedMask |= bit
			} else if r != 0 {
				r--
				restBlock[lane] = r
			}
			stateBlock[lane].v = v
			stateBlock[lane].g = g
		}
		activeMask[block] = nextActive
		if firedMask != 0 {
			fireMask[block] = firedMask
		}
	}
	return vsat, gsat
}
