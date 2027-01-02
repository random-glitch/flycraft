package gpu

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
)

const (
	snapshotVersion     = uint32(1)
	snapshotHeaderBytes = 72
	maxSnapshotBytes    = 256 << 20
)

var snapshotMagic = [4]byte{'G', 'P', 'S', '1'}

type snapshotState struct {
	step           uint32
	queueCapacity  uint64
	v              []int64
	g              []int64
	r              []uint8
	counts         []uint32
	acc            []int64
	touched        []uint8
	fireMask       []uint32
	delay          [DelaySteps][]uint32
	stats          Stats
	initialWeights []int64
	currentWeights []int64
}

func snapshotParameters(params []LearnParams) (LearnParams, error) {
	if len(params) > 1 {
		return LearnParams{}, fmt.Errorf("snapshot accepts at most one learning configuration")
	}
	var p LearnParams
	if len(params) == 1 {
		p = params[0]
	}
	if err := validateLearnParams(p); err != nil {
		return LearnParams{}, err
	}
	return p, nil
}

func validateOrdinarySnapshotLearning(g *Graph, params ...LearnParams) error {
	if g == nil || g.HasPlastic() {
		return nil
	}
	for _, p := range params {
		if p != (LearnParams{}) {
			return fmt.Errorf("ordinary snapshot does not accept a learning configuration")
		}
	}
	return nil
}

func snapshotIdentity(g *Graph, seed uint32, params LearnParams, queueCapacity uint64) ([32]byte, error) {
	var identity [32]byte
	if g == nil {
		return identity, fmt.Errorf("nil graph")
	}
	if err := g.Validate(); err != nil {
		return identity, err
	}
	if err := validateOrdinarySnapshotLearning(g, params); err != nil {
		return identity, err
	}
	if queueCapacity == 0 {
		return identity, fmt.Errorf("queue capacity must be positive")
	}
	if uint64(len(g.Plastic)) > uint64(math.MaxUint32) {
		return identity, fmt.Errorf("plastic graph is too large")
	}
	h := sha256.New()
	var writeErr error
	write := func(value any) {
		if writeErr == nil {
			writeErr = binary.Write(h, binary.LittleEndian, value)
		}
	}
	write([8]byte{'G', 'P', 'S', 'I', 'D', '1', 0, 0})
	write(snapshotVersion)
	write(seed)
	write(queueCapacity)
	write(params.KDep)
	write(params.Lam)
	var learnFlags uint8
	if params.Lesion {
		learnFlags |= 1
	}
	if params.Shuffle {
		learnFlags |= 2
	}
	write(learnFlags)
	write(uint32(g.N))
	write(uint32(len(g.Links)))
	write(g.CSR)
	for _, link := range g.Links {
		write(link.Target)
		write(link.Weight)
	}
	write(g.Groups)
	write(g.Rates)
	if g.HasPlastic() {
		write(uint32(1))
		write(uint32(len(g.Plastic)))
		write(g.PlasticStart)
		write(g.PlasticEnd)
		write(g.DAN)
		for _, link := range g.Plastic {
			write(link.Target)
			write(link.Memory)
			write(link.Shuffled)
			write(link.InitialWeight)
			var flags uint8
			if link.Negative {
				flags |= 1
			}
			if link.Approach {
				flags |= 2
			}
			write(flags)
		}
	} else {
		write(uint32(0))
	}
	if writeErr != nil {
		return identity, fmt.Errorf("hash graph identity: %w", writeErr)
	}
	copy(identity[:], h.Sum(nil))
	return identity, nil
}

func snapshotBlocks(n int) int {
	return int((uint64(n) + 15) / 16)
}

func snapshotFireMaskValidWord(n, block int) uint32 {
	remaining := n - block*16
	if remaining >= 16 {
		return 0xFFFF
	}
	if remaining <= 0 {
		return 0
	}
	return (uint32(1) << uint(remaining)) - 1
}

func validateSnapshotState(g *Graph, state snapshotState, queueCapacity uint64) error {
	if g == nil {
		return fmt.Errorf("nil graph")
	}
	if queueCapacity == 0 || state.queueCapacity != queueCapacity {
		return fmt.Errorf("snapshot queue capacity mismatch")
	}
	n := g.N
	if len(state.v) != n || len(state.g) != n || len(state.r) != n || len(state.counts) != n || len(state.acc) != n || len(state.touched) != n {
		return fmt.Errorf("snapshot neuron state length mismatch")
	}
	if len(state.fireMask) != snapshotBlocks(n) {
		return fmt.Errorf("snapshot fire mask length mismatch")
	}
	for i := 0; i < n; i++ {
		if state.v[i] < StateMin || state.v[i] > StateMax || state.g[i] < StateMin || state.g[i] > StateMax || state.acc[i] < StateMin || state.acc[i] > StateMax {
			return fmt.Errorf("snapshot neuron %d state is out of range", i)
		}
		if state.r[i] > RefractorySteps {
			return fmt.Errorf("snapshot neuron %d refractory value is out of range", i)
		}
		if state.touched[i] > 1 {
			return fmt.Errorf("snapshot neuron %d touched value is invalid", i)
		}
	}
	for block, word := range state.fireMask {
		if word&^snapshotFireMaskValidWord(n, block) != 0 {
			return fmt.Errorf("snapshot fire mask has padding bit in word %d", block)
		}
	}
	for slot := 0; slot < DelaySteps; slot++ {
		queued := state.delay[slot]
		if uint64(len(queued)) > queueCapacity || len(queued) > n {
			return fmt.Errorf("snapshot delay slot %d exceeds bounds", slot)
		}
		for i, source := range queued {
			if uint64(source) >= uint64(n) || i > 0 && source <= queued[i-1] {
				return fmt.Errorf("snapshot delay slot %d has an invalid source", slot)
			}
		}
	}
	if g.HasPlastic() {
		if len(state.initialWeights) != len(g.Plastic) || len(state.currentWeights) != len(g.Plastic) {
			return fmt.Errorf("snapshot plastic weight length mismatch")
		}
		for i := range g.Plastic {
			if state.initialWeights[i] < 0 || state.initialWeights[i] > math.MaxInt32 || state.currentWeights[i] < 0 || state.currentWeights[i] > math.MaxInt32 {
				return fmt.Errorf("snapshot plastic weight %d is out of range", i)
			}
			if state.initialWeights[i] != g.Plastic[i].InitialWeight {
				return fmt.Errorf("snapshot plastic initial weight %d does not match graph", i)
			}
		}
	} else if len(state.initialWeights) != 0 || len(state.currentWeights) != 0 {
		return fmt.Errorf("ordinary snapshot contains plastic weights")
	}
	return nil
}

func snapshotEncodedSize(g *Graph, state snapshotState) (uint64, error) {
	if err := validateSnapshotState(g, state, state.queueCapacity); err != nil {
		return 0, err
	}
	size := uint64(snapshotHeaderBytes)
	add := func(amount uint64) error {
		if amount > maxSnapshotBytes || size > maxSnapshotBytes-amount {
			return fmt.Errorf("snapshot exceeds %d bytes", maxSnapshotBytes)
		}
		size += amount
		return nil
	}
	if err := add(uint64(g.N) * 30); err != nil {
		return 0, err
	}
	if err := add(uint64(snapshotBlocks(g.N)) * 4); err != nil {
		return 0, err
	}
	if err := add(32); err != nil {
		return 0, err
	}
	for slot := 0; slot < DelaySteps; slot++ {
		if err := add(4 + uint64(len(state.delay[slot]))*4); err != nil {
			return 0, err
		}
	}
	if g.HasPlastic() {
		if err := add(uint64(len(g.Plastic)) * 16); err != nil {
			return 0, err
		}
	}
	return size, nil
}

func encodeSnapshot(g *Graph, seed uint32, params LearnParams, queueCapacity uint64, state snapshotState) ([]byte, error) {
	if g == nil {
		return nil, fmt.Errorf("nil graph")
	}
	if err := g.Validate(); err != nil {
		return nil, err
	}
	if err := validateOrdinarySnapshotLearning(g, params); err != nil {
		return nil, err
	}
	state.queueCapacity = queueCapacity
	size, err := snapshotEncodedSize(g, state)
	if err != nil {
		return nil, err
	}
	identity, err := snapshotIdentity(g, seed, params, queueCapacity)
	if err != nil {
		return nil, err
	}
	var buffer bytes.Buffer
	buffer.Grow(int(size))
	write := func(value any) error {
		return binary.Write(&buffer, binary.LittleEndian, value)
	}
	buffer.Write(snapshotMagic[:])
	if err := write(snapshotVersion); err != nil {
		return nil, err
	}
	var flags uint32
	if g.HasPlastic() {
		flags = 1
	}
	if err := write(flags); err != nil {
		return nil, err
	}
	buffer.Write(identity[:])
	for _, value := range []any{state.step, state.queueCapacity, uint32(g.N), uint32(len(g.Plastic)), uint32(snapshotBlocks(g.N)), uint32(0)} {
		if err := write(value); err != nil {
			return nil, err
		}
	}
	for _, values := range [][]int64{state.v, state.g} {
		if err := write(values); err != nil {
			return nil, err
		}
	}
	if err := write(state.r); err != nil {
		return nil, err
	}
	if err := write(state.counts); err != nil {
		return nil, err
	}
	if err := write(state.acc); err != nil {
		return nil, err
	}
	if err := write(state.touched); err != nil {
		return nil, err
	}
	if err := write(state.fireMask); err != nil {
		return nil, err
	}
	for _, value := range []any{state.stats.Spikes, state.stats.Hash, state.stats.GSat, state.stats.VSat} {
		if err := write(value); err != nil {
			return nil, err
		}
	}
	for slot := 0; slot < DelaySteps; slot++ {
		if err := write(uint32(len(state.delay[slot]))); err != nil {
			return nil, err
		}
		if err := write(state.delay[slot]); err != nil {
			return nil, err
		}
	}
	if g.HasPlastic() {
		if err := write(state.initialWeights); err != nil {
			return nil, err
		}
		if err := write(state.currentWeights); err != nil {
			return nil, err
		}
	}
	if uint64(buffer.Len()) != size {
		return nil, fmt.Errorf("snapshot size mismatch: got %d want %d", buffer.Len(), size)
	}
	return buffer.Bytes(), nil
}

func decodeSnapshot(data []byte, g *Graph, seed uint32, params LearnParams, queueCapacity uint64) (snapshotState, error) {
	var state snapshotState
	if g == nil {
		return state, fmt.Errorf("nil graph")
	}
	if err := g.Validate(); err != nil {
		return state, err
	}
	if err := validateOrdinarySnapshotLearning(g, params); err != nil {
		return state, err
	}
	if queueCapacity == 0 {
		return state, fmt.Errorf("queue capacity must be positive")
	}
	if len(data) < snapshotHeaderBytes {
		return state, fmt.Errorf("truncated snapshot header")
	}
	if len(data) > maxSnapshotBytes {
		return state, fmt.Errorf("snapshot exceeds %d bytes", maxSnapshotBytes)
	}
	reader := bytes.NewReader(data)
	read := func(value any) error {
		return binary.Read(reader, binary.LittleEndian, value)
	}
	var magic [4]byte
	if err := read(&magic); err != nil {
		return state, fmt.Errorf("truncated snapshot magic: %w", err)
	}
	if magic != snapshotMagic {
		return state, fmt.Errorf("bad snapshot magic")
	}
	var version, flags uint32
	if err := read(&version); err != nil {
		return state, fmt.Errorf("truncated snapshot version: %w", err)
	}
	if version != snapshotVersion {
		return state, fmt.Errorf("unsupported snapshot version %d", version)
	}
	if err := read(&flags); err != nil {
		return state, fmt.Errorf("truncated snapshot flags: %w", err)
	}
	if flags > 1 || (flags == 1) != g.HasPlastic() {
		return state, fmt.Errorf("snapshot graph mode mismatch")
	}
	var identity [32]byte
	if err := read(&identity); err != nil {
		return state, fmt.Errorf("truncated snapshot identity: %w", err)
	}
	if err := read(&state.step); err != nil {
		return state, fmt.Errorf("truncated snapshot step: %w", err)
	}
	if err := read(&state.queueCapacity); err != nil {
		return state, fmt.Errorf("truncated snapshot queue capacity: %w", err)
	}
	var n, plasticCount, blocks, reserved uint32
	for _, value := range []*uint32{&n, &plasticCount, &blocks, &reserved} {
		if err := read(value); err != nil {
			return state, fmt.Errorf("truncated snapshot dimensions: %w", err)
		}
	}
	if reserved != 0 {
		return state, fmt.Errorf("snapshot reserved field is nonzero")
	}
	if uint64(n) != uint64(g.N) || uint64(plasticCount) != uint64(len(g.Plastic)) || uint64(blocks) != uint64(snapshotBlocks(g.N)) {
		return state, fmt.Errorf("snapshot dimensions do not match graph")
	}
	if state.queueCapacity != queueCapacity {
		return state, fmt.Errorf("snapshot queue capacity mismatch")
	}
	expectedIdentity, err := snapshotIdentity(g, seed, params, queueCapacity)
	if err != nil {
		return state, err
	}
	if identity != expectedIdentity {
		return state, fmt.Errorf("snapshot identity mismatch")
	}
	fixedSize := uint64(snapshotHeaderBytes) + uint64(g.N)*30 + uint64(snapshotBlocks(g.N))*4 + 32 + DelaySteps*4
	if g.HasPlastic() {
		fixedSize += uint64(len(g.Plastic)) * 16
	}
	if fixedSize > maxSnapshotBytes {
		return state, fmt.Errorf("snapshot exceeds %d bytes", maxSnapshotBytes)
	}
	if fixedSize > uint64(len(data)) {
		return state, fmt.Errorf("truncated snapshot state")
	}
	state.v = make([]int64, g.N)
	state.g = make([]int64, g.N)
	state.r = make([]uint8, g.N)
	state.counts = make([]uint32, g.N)
	state.acc = make([]int64, g.N)
	state.touched = make([]uint8, g.N)
	state.fireMask = make([]uint32, snapshotBlocks(g.N))
	for _, values := range []any{state.v, state.g, state.r, state.counts, state.acc, state.touched, state.fireMask} {
		if err := read(values); err != nil {
			return snapshotState{}, fmt.Errorf("truncated snapshot neuron state: %w", err)
		}
	}
	for _, value := range []any{&state.stats.Spikes, &state.stats.Hash, &state.stats.GSat, &state.stats.VSat} {
		if err := read(value); err != nil {
			return snapshotState{}, fmt.Errorf("truncated snapshot stats: %w", err)
		}
	}
	for slot := 0; slot < DelaySteps; slot++ {
		var count uint32
		if err := read(&count); err != nil {
			return snapshotState{}, fmt.Errorf("truncated snapshot delay slot %d: %w", slot, err)
		}
		if uint64(count) > queueCapacity || uint64(count) > uint64(g.N) {
			return snapshotState{}, fmt.Errorf("snapshot delay slot %d is out of range", slot)
		}
		if uint64(count)*4 > uint64(reader.Len()) {
			return snapshotState{}, fmt.Errorf("truncated snapshot delay slot %d", slot)
		}
		state.delay[slot] = make([]uint32, int(count))
		if err := read(state.delay[slot]); err != nil {
			return snapshotState{}, fmt.Errorf("truncated snapshot delay slot %d: %w", slot, err)
		}
	}
	if g.HasPlastic() {
		state.initialWeights = make([]int64, len(g.Plastic))
		state.currentWeights = make([]int64, len(g.Plastic))
		if err := read(state.initialWeights); err != nil {
			return snapshotState{}, fmt.Errorf("truncated snapshot initial weights: %w", err)
		}
		if err := read(state.currentWeights); err != nil {
			return snapshotState{}, fmt.Errorf("truncated snapshot current weights: %w", err)
		}
	}
	if reader.Len() != 0 {
		return snapshotState{}, fmt.Errorf("trailing snapshot data")
	}
	if err := validateSnapshotState(g, state, queueCapacity); err != nil {
		return snapshotState{}, err
	}
	return state, nil
}

func (r *Reference) snapshotState() snapshotState {
	state := snapshotState{
		step:          r.step,
		queueCapacity: uint64(r.queueCapacity),
		v:             append([]int64(nil), r.v...),
		g:             append([]int64(nil), r.g...),
		r:             append([]uint8(nil), r.r...),
		counts:        append([]uint32(nil), r.counts...),
		acc:           append([]int64(nil), r.acc...),
		touched:       make([]uint8, len(r.touched)),
		fireMask:      append([]uint32(nil), r.fireMask...),
		stats:         r.stats,
	}
	for i, touched := range r.touched {
		if touched {
			state.touched[i] = 1
		}
	}
	for slot := 0; slot < DelaySteps; slot++ {
		state.delay[slot] = append([]uint32(nil), r.delay[slot]...)
	}
	if r.graph.HasPlastic() {
		state.initialWeights = make([]int64, len(r.graph.Plastic))
		state.currentWeights = make([]int64, len(r.graph.Plastic))
		for i, link := range r.graph.Plastic {
			state.initialWeights[i] = link.InitialWeight
			state.currentWeights[i] = link.Weight
		}
	}
	return state
}

func (r *Reference) Snapshot(seed uint32, params ...LearnParams) ([]byte, error) {
	if r == nil || r.graph == nil {
		return nil, fmt.Errorf("nil reference")
	}
	if r.failed != nil {
		return nil, r.failed
	}
	if err := validateOrdinarySnapshotLearning(r.graph, params...); err != nil {
		return nil, err
	}
	p, err := snapshotParameters(params)
	if err != nil {
		return nil, err
	}
	return encodeSnapshot(r.graph, seed, p, uint64(r.queueCapacity), r.snapshotState())
}

func (r *Reference) Restore(data []byte, seed uint32, params ...LearnParams) error {
	if r == nil || r.graph == nil {
		return fmt.Errorf("nil reference")
	}
	if err := validateOrdinarySnapshotLearning(r.graph, params...); err != nil {
		return err
	}
	p, err := snapshotParameters(params)
	if err != nil {
		return err
	}
	state, err := decodeSnapshot(data, r.graph, seed, p, uint64(r.queueCapacity))
	if err != nil {
		return err
	}
	r.v = state.v
	r.g = state.g
	r.r = state.r
	r.counts = state.counts
	r.acc = state.acc
	r.touched = make([]bool, len(state.touched))
	for i, touched := range state.touched {
		r.touched[i] = touched != 0
	}
	r.fireMask = state.fireMask
	r.delay = state.delay
	r.stats = state.stats
	r.step = state.step
	if r.graph.HasPlastic() {
		for i := range r.graph.Plastic {
			r.graph.Plastic[i].InitialWeight = state.initialWeights[i]
			r.graph.Plastic[i].Weight = state.currentWeights[i]
		}
	}
	r.failed = nil
	return nil
}

func RestoreReference(g *Graph, seed uint32, queueCapacity int, data []byte, params ...LearnParams) (*Reference, error) {
	r, err := NewReferenceWithQueue(g, queueCapacity)
	if err != nil {
		return nil, err
	}
	if err := r.Restore(data, seed, params...); err != nil {
		return nil, err
	}
	return r, nil
}
