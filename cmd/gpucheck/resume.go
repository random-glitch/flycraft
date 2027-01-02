package main

import (
	"bytes"
	"fmt"
	"path/filepath"
	"time"

	"github.com/random-glitch/flycraft/gpu"
)

var resumeSegments = []int{60, 120, 180}

type resumeMetrics struct {
	Neurons       int
	OrdinaryLinks int
	PlasticLinks  int
	TotalSpikes   uint64
	PerStep       int
	PerNeuron     int
	Hash          int
	Final         int
	Snapshot      int
	Weight        int
	Changed       int
	Checkpoints   int
	GPU           string
	Elapsed       time.Duration
}

func addResumeStep(m *resumeMetrics, got, want gpu.StepResult) {
	stepBad, neuronBad, hashBad := compareStep(got, want)
	m.PerStep += stepBad
	m.PerNeuron += neuronBad
	m.Hash += hashBad
}

func addResumeFinal(m *resumeMetrics, counts []uint32, stats gpu.Stats, want gpu.Final) {
	if len(counts) != len(want.Counts) {
		m.Final++
	} else {
		for i := range counts {
			if counts[i] != want.Counts[i] {
				m.Final++
			}
		}
	}
	if statsWithoutHash(stats) != statsWithoutHash(want.Stats) {
		m.Final++
	}
	if stats.Hash != want.Stats.Hash {
		m.Final++
	}
}

func addResumeWeights(m *resumeMetrics, got, want []int64) {
	if len(got) != len(want) {
		m.Weight++
		return
	}
	for i := range got {
		if got[i] != want[i] {
			m.Weight++
		}
	}
}

func runOrdinaryResume(g *gpu.Graph, c *gpu.CUDA, seed uint32, steps int) (resumeMetrics, error) {
	m := resumeMetrics{Neurons: g.N, OrdinaryLinks: len(g.Links)}
	start := time.Now()
	wholeReference, err := gpu.NewReference(g)
	if err != nil {
		return m, err
	}
	wholeResults := make([]gpu.StepResult, 0, steps)
	wholeFinal, err := c.Run(g, seed, steps, g.N, func(got gpu.StepResult) error {
		want, err := wholeReference.Step(seed)
		if err != nil {
			return err
		}
		addResumeStep(&m, got, want)
		wholeResults = append(wholeResults, want)
		return nil
	})
	if err != nil {
		m.Elapsed = time.Since(start)
		m.GPU = c.GPUName()
		return m, err
	}
	wholeBaseline := gpu.Final{Counts: wholeReference.Counts(), Stats: wholeReference.Stats()}
	addResumeFinal(&m, wholeFinal.Counts, wholeFinal.Stats, wholeBaseline)
	m.TotalSpikes = wholeBaseline.Stats.Spikes
	pausedReference, err := gpu.NewReference(g)
	if err != nil {
		return m, err
	}
	pausedResults := make([]gpu.StepResult, 0, steps)
	cudaResults := make([]gpu.StepResult, 0, steps)
	var referenceSnapshot []byte
	var cudaSnapshot []byte
	var pausedCUDAResult gpu.Final
	for segmentIndex, segmentSteps := range resumeSegments {
		if segmentIndex > 0 {
			if err := pausedReference.Restore(referenceSnapshot, seed); err != nil {
				return m, fmt.Errorf("restore ordinary reference at segment %d: %w", segmentIndex, err)
			}
		}
		for i := 0; i < segmentSteps; i++ {
			result, err := pausedReference.Step(seed)
			if err != nil {
				return m, err
			}
			pausedResults = append(pausedResults, result)
		}
		referenceSnapshot, err = pausedReference.Snapshot(seed)
		if err != nil {
			return m, err
		}
		pausedCUDAResult, cudaSnapshot, err = c.RunSnapshot(g, seed, segmentSteps, g.N, cudaSnapshot, func(got gpu.StepResult) error {
			cudaResults = append(cudaResults, got)
			return nil
		})
		if err != nil {
			m.Elapsed = time.Since(start)
			m.GPU = c.GPUName()
			return m, err
		}
		if !bytes.Equal(referenceSnapshot, cudaSnapshot) {
			m.Snapshot++
		}
	}
	if len(pausedResults) != steps || len(cudaResults) != steps || len(wholeResults) != steps {
		return m, fmt.Errorf("ordinary resume result count mismatch")
	}
	for i := 0; i < steps; i++ {
		addResumeStep(&m, pausedResults[i], wholeResults[i])
		addResumeStep(&m, cudaResults[i], wholeResults[i])
		addResumeStep(&m, pausedResults[i], cudaResults[i])
	}
	addResumeFinal(&m, pausedReference.Counts(), pausedReference.Stats(), wholeBaseline)
	addResumeFinal(&m, pausedCUDAResult.Counts, pausedCUDAResult.Stats, wholeBaseline)
	m.Elapsed = time.Since(start)
	m.GPU = c.GPUName()
	if m.PerStep != 0 || m.PerNeuron != 0 || m.Hash != 0 || m.Final != 0 || m.Snapshot != 0 {
		return m, fmt.Errorf("ordinary resume mismatches: step=%d neuron=%d hash=%d final=%d snapshot=%d", m.PerStep, m.PerNeuron, m.Hash, m.Final, m.Snapshot)
	}
	return m, nil
}

func runPlasticResume(g *gpu.Graph, c *gpu.CUDA, seed uint32, steps, checkpoint int, params gpu.LearnParams) (resumeMetrics, error) {
	m := resumeMetrics{Neurons: g.N, OrdinaryLinks: len(g.Links), PlasticLinks: len(g.Plastic), Checkpoints: steps / checkpoint}
	start := time.Now()
	wholeReference, err := gpu.NewReference(g)
	if err != nil {
		return m, err
	}
	wholeInitial := wholeReference.Weights()
	wholeCheckpoints := make([][]int64, 0, m.Checkpoints)
	wholeResults := make([]gpu.StepResult, 0, steps)
	wholeFinal, err := c.RunPlastic(g, seed, steps, g.N, checkpoint, params, func(got gpu.StepResult) error {
		want, err := wholeReference.Step(seed)
		if err != nil {
			return err
		}
		addResumeStep(&m, got, want)
		wholeResults = append(wholeResults, want)
		if (int(got.Step)+1)%checkpoint == 0 {
			if err := wholeReference.Learn(params); err != nil {
				return err
			}
			wholeCheckpoints = append(wholeCheckpoints, wholeReference.Weights())
		}
		return nil
	})
	if err != nil {
		m.Elapsed = time.Since(start)
		m.GPU = c.GPUName()
		return m, err
	}
	wholeBaseline := gpu.Final{Counts: wholeReference.Counts(), Stats: wholeReference.Stats()}
	addResumeFinal(&m, wholeFinal.Counts, wholeFinal.Stats, wholeBaseline)
	addResumeWeights(&m, wholeFinal.InitialWeights, wholeInitial)
	if len(wholeFinal.CheckpointWeights) != len(wholeCheckpoints) {
		m.Weight++
	} else {
		for i := range wholeCheckpoints {
			addResumeWeights(&m, wholeFinal.CheckpointWeights[i], wholeCheckpoints[i])
		}
	}
	m.TotalSpikes = wholeBaseline.Stats.Spikes
	pausedReference, err := gpu.NewReference(g)
	if err != nil {
		return m, err
	}
	pausedInitial := pausedReference.Weights()
	addResumeWeights(&m, pausedInitial, wholeInitial)
	pausedCheckpoints := make([][]int64, 0, m.Checkpoints)
	pausedResults := make([]gpu.StepResult, 0, steps)
	cudaResults := make([]gpu.StepResult, 0, steps)
	var referenceSnapshot []byte
	var cudaSnapshot []byte
	var pausedCUDAResult gpu.PlasticFinal
	segmentStart := 0
	for segmentIndex, segmentSteps := range resumeSegments {
		if segmentIndex > 0 {
			if err := pausedReference.Restore(referenceSnapshot, seed, params); err != nil {
				return m, fmt.Errorf("restore plastic reference at segment %d: %w", segmentIndex, err)
			}
		}
		segmentInitial := pausedReference.Weights()
		for i := 0; i < segmentSteps; i++ {
			result, err := pausedReference.Step(seed)
			if err != nil {
				return m, err
			}
			pausedResults = append(pausedResults, result)
			if (segmentStart+i+1)%checkpoint == 0 {
				if err := pausedReference.Learn(params); err != nil {
					return m, err
				}
				pausedCheckpoints = append(pausedCheckpoints, pausedReference.Weights())
			}
		}
		referenceSnapshot, err = pausedReference.Snapshot(seed, params)
		if err != nil {
			return m, err
		}
		pausedCUDAResult, cudaSnapshot, err = c.RunPlasticSnapshot(g, seed, segmentSteps, g.N, checkpoint, params, cudaSnapshot, func(got gpu.StepResult) error {
			cudaResults = append(cudaResults, got)
			return nil
		})
		if err != nil {
			m.Elapsed = time.Since(start)
			m.GPU = c.GPUName()
			return m, err
		}
		addResumeWeights(&m, pausedCUDAResult.InitialWeights, segmentInitial)
		for i, weights := range pausedCUDAResult.CheckpointWeights {
			checkpointIndex := segmentStart/checkpoint + i
			if checkpointIndex >= len(wholeCheckpoints) || checkpointIndex >= len(pausedCheckpoints) {
				m.Weight++
				continue
			}
			addResumeWeights(&m, weights, wholeCheckpoints[checkpointIndex])
			addResumeWeights(&m, weights, pausedCheckpoints[checkpointIndex])
		}
		if !bytes.Equal(referenceSnapshot, cudaSnapshot) {
			m.Snapshot++
		}
		segmentStart += segmentSteps
	}
	if len(pausedResults) != steps || len(cudaResults) != steps || len(wholeResults) != steps || len(pausedCheckpoints) != m.Checkpoints {
		return m, fmt.Errorf("plastic resume result count mismatch")
	}
	for i := 0; i < steps; i++ {
		addResumeStep(&m, pausedResults[i], wholeResults[i])
		addResumeStep(&m, cudaResults[i], wholeResults[i])
		addResumeStep(&m, pausedResults[i], cudaResults[i])
	}
	addResumeFinal(&m, pausedReference.Counts(), pausedReference.Stats(), wholeBaseline)
	addResumeFinal(&m, pausedCUDAResult.Counts, pausedCUDAResult.Stats, wholeBaseline)
	if len(pausedCheckpoints) == len(wholeCheckpoints) {
		for i := range wholeCheckpoints {
			addResumeWeights(&m, pausedCheckpoints[i], wholeCheckpoints[i])
		}
	} else {
		m.Weight++
	}
	for i, weight := range pausedReference.Weights() {
		if i < len(pausedInitial) && weight != pausedInitial[i] {
			m.Changed++
		}
	}
	m.Elapsed = time.Since(start)
	m.GPU = c.GPUName()
	if m.PerStep != 0 || m.PerNeuron != 0 || m.Hash != 0 || m.Final != 0 || m.Snapshot != 0 || m.Weight != 0 {
		return m, fmt.Errorf("plastic resume mismatches: step=%d neuron=%d hash=%d final=%d snapshot=%d weight=%d", m.PerStep, m.PerNeuron, m.Hash, m.Final, m.Snapshot, m.Weight)
	}
	if m.Changed == 0 {
		return m, fmt.Errorf("plastic resume learning did not change a weight")
	}
	return m, nil
}

func printResumeMetrics(name string, m resumeMetrics) {
	if name == "plastic" {
		fmt.Printf("resume plastic: neurons=%d ordinary_links=%d plastic_links=%d total_spikes=%d per_step_mismatches=%d per_neuron_mismatches=%d hash_mismatches=%d final_mismatches=%d snapshot_mismatches=%d weight_mismatches=%d changed_weights=%d checkpoints=%d gpu=%q elapsed=%s\n",
			m.Neurons, m.OrdinaryLinks, m.PlasticLinks, m.TotalSpikes, m.PerStep, m.PerNeuron, m.Hash, m.Final, m.Snapshot, m.Weight, m.Changed, m.Checkpoints, m.GPU, m.Elapsed)
		return
	}
	fmt.Printf("resume ordinary: neurons=%d ordinary_links=%d total_spikes=%d per_step_mismatches=%d per_neuron_mismatches=%d hash_mismatches=%d final_mismatches=%d snapshot_mismatches=%d gpu=%q elapsed=%s\n",
		m.Neurons, m.OrdinaryLinks, m.TotalSpikes, m.PerStep, m.PerNeuron, m.Hash, m.Final, m.Snapshot, m.GPU, m.Elapsed)
}

func runResumeCheck(steps int) error {
	if steps != 360 {
		return fmt.Errorf("resume-check mode requires exactly 360 steps")
	}
	fixture, err := readSmallFixture(filepath.Join("brain", "testdata", "small"))
	if err != nil {
		return err
	}
	catalogue, rates, err := makeCatalogue(fixture.n)
	if err != nil {
		return err
	}
	ordinary, err := fixture.ordinaryGraph(catalogue, rates)
	if err != nil {
		return err
	}
	plastic, err := fixture.plasticGraph(catalogue, rates)
	if err != nil {
		return err
	}
	if len(plastic.Plastic) != 600 {
		return fmt.Errorf("plastic fixture has %d links, want 600", len(plastic.Plastic))
	}
	cuda, err := gpu.NewCUDA()
	if err != nil {
		return err
	}
	defer cuda.Close()
	ordinaryMetrics, ordinaryErr := runOrdinaryResume(ordinary, cuda, fixedSeed, steps)
	printResumeMetrics("ordinary", ordinaryMetrics)
	plasticMetrics, plasticErr := runPlasticResume(plastic, cuda, fixedSeed, steps, plasticCheckpoint, plasticLearnParams)
	printResumeMetrics("plastic", plasticMetrics)
	if ordinaryErr != nil {
		return ordinaryErr
	}
	return plasticErr
}
