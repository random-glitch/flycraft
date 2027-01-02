package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/random-glitch/flycraft/brain"
	"github.com/random-glitch/flycraft/gpu"
)

const fixedSeed = uint32(1)

func main() {
	steps := flag.Int("steps", 360, "number of steps per comparison")
	plastic := flag.Bool("plastic", false, "run the tracked full-plastic fixture")
	resumeCheck := flag.Bool("resume-check", false, "compare uninterrupted and paused snapshot runs")
	flag.Parse()
	if *steps <= 0 {
		fmt.Fprintln(os.Stderr, "steps must be positive")
		os.Exit(2)
	}
	var err error
	if *resumeCheck && *plastic {
		err = fmt.Errorf("resume-check and plastic modes are mutually exclusive")
	} else if *resumeCheck {
		err = runResumeCheck(*steps)
	} else if *plastic {
		err = runPlastic(*steps)
	} else {
		err = run(*steps)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "FAIL: %v\n", err)
		os.Exit(1)
	}
}

func run(steps int) error {
	fixture, err := readSmallFixture(filepath.Join("brain", "testdata", "small"))
	if err != nil {
		return err
	}
	smallCatalogue, smallRates, err := makeCatalogue(fixture.n)
	if err != nil {
		return err
	}
	smallGraph, err := fixture.ordinaryGraph(smallCatalogue, smallRates)
	if err != nil {
		return err
	}
	fmt.Printf("seed=%d steps=%d\n", fixedSeed, steps)
	fmt.Printf("small fixture: neurons=%d ordinary_links=%d fixture_plastic_links=%d ordinary_projection=true\n", fixture.n, len(smallGraph.Links), fixture.plasticLinks)
	viewDir, err := os.MkdirTemp("", "flycraft-small-view-")
	if err != nil {
		return fmt.Errorf("create ordinary-view temporary directory: %w", err)
	}
	defer os.RemoveAll(viewDir)
	if err := fixture.writeOrdinaryView(viewDir); err != nil {
		return fmt.Errorf("write ordinary view: %w", err)
	}
	public, err := brain.Load(viewDir)
	if err != nil {
		return fmt.Errorf("load public ordinary view: %w", err)
	}
	if err := public.SetInputGroups(smallCatalogue); err != nil {
		return err
	}
	for group, rate := range smallRates {
		public.SetRate(group, rate)
	}
	public.Reset()
	reference, err := gpu.NewReference(smallGraph)
	if err != nil {
		return err
	}
	cuda, err := gpu.NewCUDA()
	if err != nil {
		return err
	}
	defer cuda.Close()
	smallMetrics, smallErr := compareWithCUDA(smallGraph, cuda, fixedSeed, steps, newPublicBrainSource(public), reference)
	printMetrics("small", smallMetrics)
	if smallErr != nil {
		return smallErr
	}
	largeGraph, err := generatedGraph(170000)
	if err != nil {
		return err
	}
	largeReference, err := gpu.NewReference(largeGraph)
	if err != nil {
		return err
	}
	largeMetrics, largeErr := compareWithCUDA(largeGraph, cuda, fixedSeed, steps, largeReference)
	printMetrics("large", largeMetrics)
	return largeErr
}

func printMetrics(name string, m comparisonMetrics) {
	fmt.Printf("%s: neurons=%d ordinary_links=%d total_spikes=%d per_step_mismatches=%d per_neuron_mismatches=%d hash_mismatches=%d gpu=%q elapsed=%s\n",
		name, m.Neurons, m.OrdinaryLinks, m.TotalSpikes, m.PerStep, m.PerNeuron, m.Hash, m.GPU, m.Elapsed)
}
