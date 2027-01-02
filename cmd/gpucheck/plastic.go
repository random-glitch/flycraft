package main

import (
	"fmt"
	"path/filepath"

	"github.com/random-glitch/flycraft/brain"
	"github.com/random-glitch/flycraft/gpu"
)

const plasticSteps = 360

const plasticCheckpoint = 60

var plasticLearnParams = gpu.LearnParams{KDep: 200000, Lam: 655}

func runPlastic(steps int) error {
	if steps != plasticSteps {
		return fmt.Errorf("plastic mode requires exactly %d steps", plasticSteps)
	}
	fixtureDir := filepath.Join("brain", "testdata", "small")
	fixture, err := readSmallFixture(fixtureDir)
	if err != nil {
		return err
	}
	if fixture.plasticLinks != 600 {
		return fmt.Errorf("plastic fixture has %d links, want 600", fixture.plasticLinks)
	}
	catalogue, rates, err := makeCatalogue(fixture.n)
	if err != nil {
		return err
	}
	graph, err := fixture.plasticGraph(catalogue, rates)
	if err != nil {
		return err
	}
	public, err := brain.Load(fixtureDir)
	if err != nil {
		return fmt.Errorf("load public plastic fixture: %w", err)
	}
	if err := public.SetInputGroups(catalogue); err != nil {
		return err
	}
	for group, rate := range rates {
		public.SetRate(group, rate)
	}
	public.Reset()
	reference, err := gpu.NewReference(graph)
	if err != nil {
		return err
	}
	cuda, err := gpu.NewCUDA()
	if err != nil {
		return err
	}
	defer cuda.Close()
	metrics, err := comparePlasticWithCUDA(graph, cuda, fixedSeed, steps, plasticCheckpoint, plasticLearnParams, newPublicBrainSource(public), reference)
	printPlasticMetrics(metrics)
	return err
}

func printPlasticMetrics(m plasticMetrics) {
	fmt.Printf("plastic: neurons=%d ordinary_links=%d plastic_links=%d total_spikes=%d per_step_mismatches=%d per_neuron_mismatches=%d hash_mismatches=%d weight_mismatches=%d changed_weights=%d checkpoints=%d gpu=%q elapsed=%s\n",
		m.Neurons, m.OrdinaryLinks, m.PlasticLinks, m.TotalSpikes, m.PerStep, m.PerNeuron, m.Hash, m.Weight, m.Changed, m.Checkpoints, m.GPU, m.Elapsed)
}
