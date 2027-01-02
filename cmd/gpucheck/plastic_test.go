package main

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/random-glitch/flycraft/brain"
	"github.com/random-glitch/flycraft/gpu"
)

func TestComparePlasticRejectsZeroCheckpoint(t *testing.T) {
	g, err := gpu.NewPlasticGraph(1, []uint32{0, 0}, nil, []uint32{0}, []uint32{0}, []gpu.PlasticLink{{
		Target: 0, Memory: 0, Shuffled: 0, InitialWeight: 1, Weight: 1,
	}}, make([]uint32, gpu.DANCount), []uint8{0}, [gpu.Groups]uint32{})
	if err != nil {
		t.Fatal(err)
	}
	reference, err := gpu.NewReference(g)
	if err != nil {
		t.Fatal(err)
	}
	_, err = comparePlasticWithCUDA(g, new(gpu.CUDA), 1, 60, 0, gpu.LearnParams{}, reference, reference)
	if err == nil || !strings.Contains(err.Error(), "checkpoint") {
		t.Fatalf("zero checkpoint error = %v", err)
	}
}

func TestComparePlasticValidatesInputs(t *testing.T) {
	g, err := gpu.NewPlasticGraph(1, []uint32{0, 0}, nil, []uint32{0}, []uint32{0}, []gpu.PlasticLink{{
		Target: 0, Memory: 0, Shuffled: 0, InitialWeight: 1, Weight: 1,
	}}, make([]uint32, gpu.DANCount), []uint8{0}, [gpu.Groups]uint32{})
	if err != nil {
		t.Fatal(err)
	}
	reference, err := gpu.NewReference(g)
	if err != nil {
		t.Fatal(err)
	}
	badGraph := g.Clone()
	badGraph.CSR = nil
	var nilReference *gpu.Reference
	tests := []struct {
		name       string
		graph      *gpu.Graph
		cuda       *gpu.CUDA
		steps      int
		checkpoint int
		sources    []plasticSource
		want       string
	}{
		{name: "source count", graph: g, cuda: new(gpu.CUDA), steps: 60, checkpoint: 60, want: "requires public and reference sources"},
		{name: "nil graph", cuda: new(gpu.CUDA), steps: 60, checkpoint: 60, sources: []plasticSource{reference, reference}, want: "non-nil graph"},
		{name: "nil CUDA", graph: g, steps: 60, checkpoint: 60, sources: []plasticSource{reference, reference}, want: "non-nil CUDA engine"},
		{name: "nil source", graph: g, cuda: new(gpu.CUDA), steps: 60, checkpoint: 60, sources: []plasticSource{nil, reference}, want: "source 0 is nil"},
		{name: "typed nil source", graph: g, cuda: new(gpu.CUDA), steps: 60, checkpoint: 60, sources: []plasticSource{nilReference, reference}, want: "source 0 is nil"},
		{name: "zero steps", graph: g, cuda: new(gpu.CUDA), steps: 0, checkpoint: 60, sources: []plasticSource{reference, reference}, want: "steps must be positive"},
		{name: "negative steps", graph: g, cuda: new(gpu.CUDA), steps: -60, checkpoint: 60, sources: []plasticSource{reference, reference}, want: "steps must be positive"},
		{name: "zero checkpoint", graph: g, cuda: new(gpu.CUDA), steps: 60, checkpoint: 0, sources: []plasticSource{reference, reference}, want: "checkpoint must be positive"},
		{name: "negative checkpoint", graph: g, cuda: new(gpu.CUDA), steps: 60, checkpoint: -60, sources: []plasticSource{reference, reference}, want: "checkpoint must be positive"},
		{name: "indivisible schedule", graph: g, cuda: new(gpu.CUDA), steps: 61, checkpoint: 60, sources: []plasticSource{reference, reference}, want: "multiple of checkpoint"},
		{name: "invalid graph", graph: badGraph, cuda: new(gpu.CUDA), steps: 60, checkpoint: 60, sources: []plasticSource{reference, reference}, want: "invalid plastic graph"},
	}
	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			defer func() {
				if recovered := recover(); recovered != nil {
					t.Fatalf("comparePlasticWithCUDA panicked: %v", recovered)
				}
			}()
			_, err := comparePlasticWithCUDA(test.graph, test.cuda, 1, test.steps, test.checkpoint, gpu.LearnParams{}, test.sources...)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("error = %v, want substring %q", err, test.want)
			}
		})
	}
}

func TestTrackedPlasticPublicReferenceParity(t *testing.T) {
	fixtureDir := filepath.Join("..", "..", "brain", "testdata", "small")
	fixture, err := readSmallFixture(fixtureDir)
	if err != nil {
		t.Fatal(err)
	}
	if fixture.plasticLinks != 600 {
		t.Fatalf("plastic links = %d, want 600", fixture.plasticLinks)
	}
	catalogue, rates, err := makeCatalogue(fixture.n)
	if err != nil {
		t.Fatal(err)
	}
	graph, err := fixture.plasticGraph(catalogue, rates)
	if err != nil {
		t.Fatal(err)
	}
	public, err := brain.Load(fixtureDir)
	if err != nil {
		t.Fatal(err)
	}
	if err := public.SetInputGroups(catalogue); err != nil {
		t.Fatal(err)
	}
	for group, rate := range rates {
		public.SetRate(group, rate)
	}
	public.Reset()
	publicSource := newPublicBrainSource(public)
	reference, err := gpu.NewReference(graph)
	if err != nil {
		t.Fatal(err)
	}
	initialPublic := publicSource.Weights()
	initialReference := reference.Weights()
	if !reflect.DeepEqual(initialPublic, initialReference) {
		t.Fatal("initial public and reference weights differ")
	}
	for i, link := range graph.Plastic {
		if link.Weight != initialPublic[i] {
			t.Fatalf("initial graph weight %d = %d, want %d", i, link.Weight, initialPublic[i])
		}
	}
	for step := 0; step < plasticSteps; step++ {
		got, err := publicSource.Step(fixedSeed)
		if err != nil {
			t.Fatal(err)
		}
		want, err := reference.Step(fixedSeed)
		if err != nil {
			t.Fatal(err)
		}
		stepBad, neuronBad, hashBad := compareStep(got, want)
		if stepBad != 0 || neuronBad != 0 || hashBad != 0 {
			t.Fatalf("step %d differs: step=%d neuron=%d hash=%d", step, stepBad, neuronBad, hashBad)
		}
		if (step+1)%plasticCheckpoint == 0 {
			if err := publicSource.Learn(plasticLearnParams); err != nil {
				t.Fatal(err)
			}
			if err := reference.Learn(plasticLearnParams); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(publicSource.Weights(), reference.Weights()) {
				t.Fatalf("weights differ after step %d", step+1)
			}
		}
	}
	if !reflect.DeepEqual(publicSource.Counts(), reference.Counts()) || publicSource.Stats() != reference.Stats() {
		t.Fatal("final public and reference state differs")
	}
	changed := 0
	for i, weight := range reference.Weights() {
		if weight != initialReference[i] {
			changed++
		}
	}
	if changed == 0 {
		t.Fatal("learning did not change any final weight")
	}
}
