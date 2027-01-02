package main

import (
	"fmt"
	"time"

	"github.com/random-glitch/flycraft/gpu"
)

type comparisonMetrics struct {
	Neurons       int
	OrdinaryLinks int
	TotalSpikes   uint64
	PerStep       int
	PerNeuron     int
	Hash          int
	GPU           string
	Elapsed       time.Duration
}

func compareStep(a, b gpu.StepResult) (stepBad, neuronBad, hashBad int) {
	if a.Step != b.Step || !sameFired(a.Fired, b.Fired) || statsWithoutHash(a.Stats) != statsWithoutHash(b.Stats) {
		stepBad = 1
	}
	neuronBad = firedDifference(a.Fired, b.Fired)
	if a.Stats.Hash != b.Stats.Hash {
		hashBad = 1
	}
	return
}

func statsWithoutHash(s gpu.Stats) gpu.Stats {
	s.Hash = 0
	return s
}

func sameFired(a, b []uint32) bool {
	return firedDifference(a, b) == 0
}

func firedDifference(a, b []uint32) int {
	difference := 0
	for i, j := 0, 0; i < len(a) || j < len(b); {
		switch {
		case i >= len(a):
			difference++
			j++
		case j >= len(b):
			difference++
			i++
		case a[i] == b[j]:
			i++
			j++
		case a[i] < b[j]:
			difference++
			i++
		default:
			difference++
			j++
		}
	}
	return difference
}

func compareWithCUDA(g *gpu.Graph, c *gpu.CUDA, seed uint32, steps int, sources ...stepSource) (comparisonMetrics, error) {
	if len(sources) == 0 {
		return comparisonMetrics{}, fmt.Errorf("no comparison sources")
	}
	m := comparisonMetrics{Neurons: g.N, OrdinaryLinks: len(g.Links)}
	start := time.Now()
	var final gpu.Final
	runErr := error(nil)
	final, runErr = c.Run(g, seed, steps, g.N, func(got gpu.StepResult) error {
		want := make([]gpu.StepResult, len(sources))
		for i, source := range sources {
			result, err := source.Step(seed)
			if err != nil {
				return err
			}
			want[i] = result
		}
		for _, sourceWant := range want {
			stepBad, neuronBad, hashBad := compareStep(got, sourceWant)
			m.PerStep += stepBad
			m.PerNeuron += neuronBad
			m.Hash += hashBad
		}
		for i := 1; i < len(want); i++ {
			stepBad, neuronBad, hashBad := compareStep(want[0], want[i])
			m.PerStep += stepBad
			m.PerNeuron += neuronBad
			m.Hash += hashBad
		}
		return nil
	})
	m.Elapsed = time.Since(start)
	m.GPU = c.GPUName()
	if runErr != nil {
		return m, runErr
	}
	finalCounts := make([][]uint32, len(sources))
	finalStats := make([]gpu.Stats, len(sources))
	for i, source := range sources {
		finalCounts[i] = source.Counts()
		finalStats[i] = source.Stats()
		if len(finalCounts[i]) != g.N || len(final.Counts) != g.N {
			return m, fmt.Errorf("source count length mismatch")
		}
		for neuron := 0; neuron < g.N; neuron++ {
			if final.Counts[neuron] != finalCounts[i][neuron] {
				m.PerNeuron++
			}
		}
		if statsWithoutHash(final.Stats) != statsWithoutHash(finalStats[i]) {
			m.PerStep++
		}
		if final.Stats.Hash != finalStats[i].Hash {
			m.Hash++
		}
	}
	for i := 1; i < len(sources); i++ {
		for neuron := 0; neuron < g.N; neuron++ {
			if finalCounts[0][neuron] != finalCounts[i][neuron] {
				m.PerNeuron++
			}
		}
		if statsWithoutHash(finalStats[0]) != statsWithoutHash(finalStats[i]) {
			m.PerStep++
		}
		if finalStats[0].Hash != finalStats[i].Hash {
			m.Hash++
		}
	}
	m.TotalSpikes = finalStats[0].Spikes
	if m.PerStep != 0 || m.PerNeuron != 0 || m.Hash != 0 {
		return m, fmt.Errorf("parity mismatches: per-step=%d per-neuron=%d hash=%d", m.PerStep, m.PerNeuron, m.Hash)
	}
	return m, nil
}
