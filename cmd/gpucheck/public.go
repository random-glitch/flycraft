package main

import (
	"fmt"

	"github.com/random-glitch/flycraft/brain"
	"github.com/random-glitch/flycraft/gpu"
)

type stepSource interface {
	Step(uint32) (gpu.StepResult, error)
	Counts() []uint32
	Stats() gpu.Stats
}

type publicBrainSource struct {
	brain    *brain.Brain
	previous []uint32
	step     uint32
}

func newPublicBrainSource(b *brain.Brain) *publicBrainSource {
	return &publicBrainSource{brain: b, previous: make([]uint32, b.N())}
}

func (p *publicBrainSource) Step(seed uint32) (gpu.StepResult, error) {
	if p.brain.Step() != p.step {
		return gpu.StepResult{}, fmt.Errorf("public brain step mismatch")
	}
	p.brain.Run(seed, 1)
	counts := p.brain.Counts()
	fired := make([]uint32, 0)
	for i, count := range counts {
		delta := count - p.previous[i]
		if delta > 1 {
			return gpu.StepResult{}, fmt.Errorf("public brain count delta at neuron %d is %d", i, delta)
		}
		if delta == 1 {
			fired = append(fired, uint32(i))
		}
	}
	p.previous = append(p.previous[:0], counts...)
	p.step++
	stats := p.brain.Stats()
	return gpu.StepResult{
		Step:  p.step - 1,
		Fired: fired,
		Stats: gpu.Stats{Spikes: stats.Spikes, Hash: stats.Hash, GSat: stats.GSat, VSat: stats.VSat},
	}, nil
}

func (p *publicBrainSource) Counts() []uint32 {
	return p.brain.Counts()
}

func (p *publicBrainSource) Stats() gpu.Stats {
	stats := p.brain.Stats()
	return gpu.Stats{Spikes: stats.Spikes, Hash: stats.Hash, GSat: stats.GSat, VSat: stats.VSat}
}

func (p *publicBrainSource) Learn(params gpu.LearnParams) error {
	if params.Lesion || params.Shuffle {
		return fmt.Errorf("unsupported public learning mode")
	}
	if params.KDep < 0 || params.Lam < 0 {
		return fmt.Errorf("negative public learning parameter")
	}
	p.brain.Learn(brain.LearnParams{KDep: params.KDep, Lam: params.Lam})
	return nil
}

func (p *publicBrainSource) Weights() []int64 {
	weights := p.brain.Weights()
	out := make([]int64, len(weights))
	for i, weight := range weights {
		out[i] = int64(weight)
	}
	return out
}
