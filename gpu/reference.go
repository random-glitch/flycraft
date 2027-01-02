package gpu

import (
	"fmt"
	"math"
)

const (
	DelaySteps       = 18
	RefractorySteps  = 21
	StateMin         = int64(-8388608)
	StateMax         = int64(8388607)
	VoltageThreshold = int64(104262)
	voltageGain      = int64(327)
	synapseDecay     = int64(64238)
	hashInit         = uint64(0xCBF29CE484222325)
	hashK            = uint64(0x9E3779B97F4A7C15)
)

type Stats struct {
	Spikes uint64
	Hash   uint64
	GSat   uint64
	VSat   uint64
}

type StepResult struct {
	Step  uint32
	Fired []uint32
	Stats Stats
}

type Reference struct {
	graph         *Graph
	v             []int64
	g             []int64
	r             []uint8
	counts        []uint32
	acc           []int64
	touched       []bool
	fireMask      []uint32
	delay         [DelaySteps][]uint32
	stats         Stats
	step          uint32
	queueCapacity int
	failed        error
}

func NewReference(g *Graph) (*Reference, error) {
	if g == nil {
		return nil, fmt.Errorf("nil graph")
	}
	return NewReferenceWithQueue(g, g.N)
}

func NewReferenceWithQueue(g *Graph, queueCapacity int) (r *Reference, err error) {
	defer func() {
		if p := recover(); p != nil {
			r = nil
			err = fmt.Errorf("reference initialization failed: %v", p)
		}
	}()
	if err := g.Validate(); err != nil {
		return nil, err
	}
	if queueCapacity <= 0 {
		return nil, fmt.Errorf("queue capacity must be positive")
	}
	r = &Reference{
		graph:         g.Clone(),
		v:             make([]int64, g.N),
		g:             make([]int64, g.N),
		r:             make([]uint8, g.N),
		counts:        make([]uint32, g.N),
		acc:           make([]int64, g.N),
		touched:       make([]bool, g.N),
		fireMask:      make([]uint32, (g.N+15)/16),
		queueCapacity: queueCapacity,
	}
	r.Reset()
	return r, nil
}

func (r *Reference) Reset() {
	clear(r.v)
	clear(r.g)
	clear(r.r)
	clear(r.counts)
	clear(r.acc)
	clear(r.touched)
	clear(r.fireMask)
	for i := range r.delay {
		r.delay[i] = nil
	}
	r.stats = Stats{Hash: hashInit}
	r.step = 0
	r.failed = nil
}

func (r *Reference) Stats() Stats {
	return r.stats
}

func (r *Reference) Counts() []uint32 {
	return append([]uint32(nil), r.counts...)
}

func (r *Reference) Step(seed uint32) (StepResult, error) {
	if r.failed != nil {
		return StepResult{}, r.failed
	}
	if r.step == math.MaxUint32 {
		r.failed = fmt.Errorf("step counter overflow")
		return StepResult{}, r.failed
	}
	slot := int(r.step % DelaySteps)
	arriving := r.delay[slot]
	if len(arriving) > r.queueCapacity {
		r.failed = fmt.Errorf("arrival queue overflow at step %d: %d exceeds %d", r.step, len(arriving), r.queueCapacity)
		return StepResult{}, r.failed
	}
	r.delay[slot] = nil
	for _, source := range arriving {
		if uint64(source) >= uint64(r.graph.N) {
			r.failed = fmt.Errorf("invalid queued source %d", source)
			return StepResult{}, r.failed
		}
		for j := r.graph.CSR[source]; j < r.graph.CSR[source+1]; j++ {
			link := r.graph.Links[j]
			r.acc[link.Target] += int64(link.Weight) << 8
			r.touched[link.Target] = true
		}
	}
	for i, touched := range r.touched {
		if !touched {
			continue
		}
		value := r.g[i] + r.acc[i]
		if value < StateMin {
			value = StateMin
			r.stats.GSat++
		} else if value > StateMax {
			value = StateMax
			r.stats.GSat++
		}
		r.g[i] = value
		r.acc[i] = 0
		r.touched[i] = false
	}
	fired := make([]uint32, 0)
	for i := 0; i < r.graph.N; i++ {
		awake := r.r[i] == 0
		if awake {
			delta := round(((r.g[i]<<4)-r.v[i])*voltageGain, 16)
			value := r.v[i] + delta
			if value < StateMin {
				value = StateMin
				r.stats.VSat++
			} else if value > StateMax {
				value = StateMax
				r.stats.VSat++
			}
			r.v[i] = value
		}
		r.g[i] = round(r.g[i]*synapseDecay, 16)
		rate := r.graph.Rates[r.graph.Groups[i]]
		fire := false
		if rate != 0 {
			fire = rng24(seed, r.step, uint32(i)) < rate
		} else {
			fire = awake && r.v[i] > VoltageThreshold
		}
		if fire {
			r.v[i] = 0
			r.g[i] = 0
			r.r[i] = RefractorySteps
			r.counts[i]++
			r.stats.Spikes++
			fired = append(fired, uint32(i))
			r.fireMask[i/16] |= uint32(1) << uint(i%16)
		} else if r.r[i] != 0 {
			r.r[i]--
		}
	}
	if len(fired) > r.queueCapacity {
		r.failed = fmt.Errorf("firing queue overflow at step %d: %d exceeds %d", r.step, len(fired), r.queueCapacity)
		return StepResult{}, r.failed
	}
	for block, mask := range r.fireMask {
		if mask != 0 {
			word := uint64(r.step)<<32 | (uint64(block)&0x3FFF)<<16 | uint64(mask)
			t := r.stats.Hash + (word ^ hashK)
			r.stats.Hash = (t<<13 | t>>51) ^ (t >> 17)
		}
		r.fireMask[block] = 0
	}
	r.delay[slot] = append([]uint32(nil), fired...)
	r.step++
	return StepResult{Step: r.step - 1, Fired: fired, Stats: r.stats}, nil
}

func (r *Reference) Run(seed uint32, steps int) ([]StepResult, error) {
	if steps < 0 {
		return nil, fmt.Errorf("negative step count")
	}
	results := make([]StepResult, 0, steps)
	for i := 0; i < steps; i++ {
		result, err := r.Step(seed)
		if err != nil {
			return nil, err
		}
		results = append(results, result)
	}
	return results, nil
}

func (r *Reference) RunBatched(seed uint32, steps, batch int) ([]StepResult, error) {
	if steps < 0 || batch <= 0 {
		return nil, fmt.Errorf("invalid batch size")
	}
	results := make([]StepResult, 0, steps)
	for done := 0; done < steps; {
		next := min(done+batch, steps)
		for ; done < next; done++ {
			result, err := r.Step(seed)
			if err != nil {
				return nil, err
			}
			results = append(results, result)
		}
	}
	return results, nil
}

func round(x int64, shift int) int64 {
	return (x + (int64(1) << (shift - 1))) >> shift
}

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

func RNG24(seed, step, id uint32) uint32 {
	return rng24(seed, step, id)
}
