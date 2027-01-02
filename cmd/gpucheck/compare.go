package main

import (
	"fmt"
	"reflect"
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

type plasticSource interface {
	stepSource
	Learn(gpu.LearnParams) error
	Weights() []int64
}

type plasticMetrics struct {
	Neurons       int
	OrdinaryLinks int
	PlasticLinks  int
	TotalSpikes   uint64
	PerStep       int
	PerNeuron     int
	Hash          int
	Weight        int
	Changed       int
	Checkpoints   int
	GPU           string
	Elapsed       time.Duration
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

func comparePlasticWithCUDA(g *gpu.Graph, c *gpu.CUDA, seed uint32, steps, checkpoint int, params gpu.LearnParams, sources ...plasticSource) (plasticMetrics, error) {
	if len(sources) != 2 {
		return plasticMetrics{}, fmt.Errorf("plastic comparison requires public and reference sources")
	}
	if g == nil {
		return plasticMetrics{}, fmt.Errorf("plastic comparison requires a non-nil graph")
	}
	if c == nil {
		return plasticMetrics{}, fmt.Errorf("plastic comparison requires a non-nil CUDA engine")
	}
	for i, source := range sources {
		if source == nil || isNilPlasticSource(source) {
			return plasticMetrics{}, fmt.Errorf("plastic comparison source %d is nil", i)
		}
	}
	if steps <= 0 {
		return plasticMetrics{}, fmt.Errorf("plastic comparison steps must be positive")
	}
	if checkpoint <= 0 {
		return plasticMetrics{}, fmt.Errorf("plastic comparison checkpoint must be positive")
	}
	if steps%checkpoint != 0 {
		return plasticMetrics{}, fmt.Errorf("plastic comparison steps %d must be a multiple of checkpoint %d", steps, checkpoint)
	}
	if err := g.Validate(); err != nil {
		return plasticMetrics{}, fmt.Errorf("invalid plastic graph: %w", err)
	}
	m := plasticMetrics{Neurons: g.N, OrdinaryLinks: len(g.Links), PlasticLinks: len(g.Plastic), Checkpoints: steps / checkpoint}
	initial := make([][]int64, len(sources))
	for i, source := range sources {
		initial[i] = source.Weights()
		if len(initial[i]) != len(g.Plastic) {
			return m, fmt.Errorf("source %d initial weight length mismatch", i)
		}
	}
	saved := make([][][]int64, len(sources))
	for i := range saved {
		saved[i] = make([][]int64, 0, m.Checkpoints)
	}
	start := time.Now()
	var final gpu.PlasticFinal
	runErr := error(nil)
	final, runErr = c.RunPlastic(g, seed, steps, g.N, checkpoint, params, func(got gpu.StepResult) error {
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
		if (int(got.Step)+1)%checkpoint == 0 {
			for i, source := range sources {
				if err := source.Learn(params); err != nil {
					return err
				}
				weights := source.Weights()
				if len(weights) != len(g.Plastic) {
					return fmt.Errorf("source %d checkpoint weight length mismatch", i)
				}
				saved[i] = append(saved[i], weights)
			}
		}
		return nil
	})
	m.Elapsed = time.Since(start)
	m.GPU = c.GPUName()
	if runErr != nil {
		return m, runErr
	}
	if len(final.CheckpointWeights) != m.Checkpoints {
		return m, fmt.Errorf("CUDA checkpoint count mismatch")
	}
	for i := range sources {
		if len(saved[i]) != m.Checkpoints {
			return m, fmt.Errorf("source %d checkpoint count mismatch", i)
		}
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
	weightGroups := make([][][]int64, 0, 1+m.Checkpoints)
	weightGroups = append(weightGroups, [][]int64{final.InitialWeights, initial[0], initial[1]})
	for checkpointIndex := 0; checkpointIndex < m.Checkpoints; checkpointIndex++ {
		weightGroups = append(weightGroups, [][]int64{final.CheckpointWeights[checkpointIndex], saved[0][checkpointIndex], saved[1][checkpointIndex]})
	}
	for _, group := range weightGroups {
		differences, err := compareWeightGroup(group)
		if err != nil {
			return m, err
		}
		m.Weight += differences
	}
	last := len(saved[0]) - 1
	for i, weight := range saved[0][last] {
		if weight != initial[0][i] {
			m.Changed++
		}
	}
	m.TotalSpikes = finalStats[0].Spikes
	if m.PerStep != 0 || m.PerNeuron != 0 || m.Hash != 0 || m.Weight != 0 {
		return m, fmt.Errorf("plastic parity mismatches: per-step=%d per-neuron=%d hash=%d weight=%d", m.PerStep, m.PerNeuron, m.Hash, m.Weight)
	}
	if m.Changed == 0 {
		return m, fmt.Errorf("learning did not change any final weight")
	}
	return m, nil
}

func isNilPlasticSource(source plasticSource) bool {
	value := reflect.ValueOf(source)
	switch value.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return value.IsNil()
	default:
		return false
	}
}

func compareWeightGroup(weights [][]int64) (int, error) {
	if len(weights) != 3 {
		return 0, fmt.Errorf("weight comparison requires three sources")
	}
	for _, values := range weights {
		if len(values) != len(weights[0]) {
			return 0, fmt.Errorf("weight length mismatch")
		}
	}
	differences := 0
	for i := 1; i < len(weights); i++ {
		for neuron := range weights[0] {
			if weights[0][neuron] != weights[i][neuron] {
				differences++
			}
		}
	}
	return differences, nil
}
