package evolve

import (
	"fmt"
	"testing"

	"github.com/random-glitch/flycraft/flyarena"
)

func fixtureEvents() []flyarena.WorldEvent {
	return []flyarena.WorldEvent{
		{Tick: 1, Kind: flyarena.EventRung, Rung: 2},
		{Tick: 2, Kind: flyarena.EventRung, Rung: 1},
		{Tick: 4, Kind: flyarena.EventDeath},
		{Tick: 5, Kind: flyarena.EventRung, Rung: 6},
	}
}

func fixtureManifest() Manifest {
	manifest := DefaultManifest()
	manifest.Population = 4
	manifest.ParentCount = 2
	manifest.ChildrenPerParent = 2
	manifest.LifeTicks = 6
	manifest.MaxGenerations = 3
	manifest.PracticeWorlds = []WorldSpec{{Name: "fixture-practice", Seed: 1001, Events: fixtureEvents()}}
	manifest.UnseenWorlds = []WorldSpec{{Name: "fixture-unseen", Seed: 9001, Events: fixtureEvents()}}
	return manifest
}

func fixtureGenome(label string) Genome {
	genome := DefaultAncestor()
	genome.Label = label
	genome.Appetite = 0.5
	genome.Learning = 0.5
	genome.ForgettingRecovery = 0.5
	genome.RewardCategory = RewardB
	genome.RewardMagnitude = 0.5
	genome.GrowthProbability = 0.5
	genome.GrowthRate = 0.5
	return genome
}

func fixtureLink(id, strength int) GrownLink {
	return GrownLink{
		LinkID:      id,
		Source:      fmt.Sprintf("demo-memory-fixture-%d", id),
		Destination: fmt.Sprintf("demo-output-fixture-%d", id),
		Strength:    strength,
	}
}

func withFixtureLinks(genome Genome, links ...GrownLink) Genome {
	genome.GrownLinks = cloneSlice(links)
	genome.Boundary.PresentNewLinks = len(links)
	if genome.Boundary.LifetimeNewLinks < len(links) {
		genome.Boundary.LifetimeNewLinks = len(links)
	}
	return genome
}

func syntheticDegreeGenome(outgoing, incoming int) Genome {
	links := make([]GrownLink, 0, outgoing+incoming)
	id := 1
	for i := 0; i < outgoing; i++ {
		links = append(links, GrownLink{LinkID: id, Source: "cell", Destination: fmt.Sprintf("out-%d", i), Strength: 1})
		id++
	}
	for i := 0; i < incoming; i++ {
		links = append(links, GrownLink{LinkID: id, Source: fmt.Sprintf("in-%d", i), Destination: "cell", Strength: 1})
		id++
	}
	return withFixtureLinks(fixtureGenome("degree-fixture"), links...)
}

func syntheticTotalGenome(count int) Genome {
	links := make([]GrownLink, count)
	for i := range links {
		links[i] = GrownLink{
			LinkID:      i + 1,
			Source:      fmt.Sprintf("source-%d", i),
			Destination: fmt.Sprintf("destination-%d", i),
			Strength:    1,
		}
	}
	return withFixtureLinks(fixtureGenome("total-links-fixture"), links...)
}

type scriptedMutationRandom struct {
	ints       []int
	floats     []float64
	intIndex   int
	floatIndex int
}

func (r *scriptedMutationRandom) IntN(n int) int {
	if r.intIndex >= len(r.ints) {
		panic("unexpected IntN call")
	}
	value := r.ints[r.intIndex]
	r.intIndex++
	if value < 0 || value >= n {
		panic("scripted IntN value outside requested range")
	}
	return value
}

func (r *scriptedMutationRandom) Float64() float64 {
	if r.floatIndex >= len(r.floats) {
		panic("unexpected Float64 call")
	}
	value := r.floats[r.floatIndex]
	r.floatIndex++
	if value < 0 || value > 1 {
		panic("scripted Float64 value outside [0,1]")
	}
	return value
}

func requireNoError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestStage6EndpointAndTotalLinkBoundaries(t *testing.T) {
	if err := ValidateGenome(syntheticDegreeGenome(4, 4)); err != nil {
		t.Fatalf("exact eight incoming+outgoing links were rejected: %v", err)
	}
	if err := ValidateGenome(syntheticDegreeGenome(5, 4)); err == nil {
		t.Fatal("nine incoming+outgoing links at one endpoint were accepted")
	}
	if err := ValidateGenome(syntheticTotalGenome(Stage6TotalNewLinks)); err != nil {
		t.Fatalf("exact total-link cap was rejected: %v", err)
	}
	if err := ValidateGenome(syntheticTotalGenome(Stage6TotalNewLinks + 1)); err == nil {
		t.Fatal("total-link cap was exceeded without an error")
	}
	genome := withFixtureLinks(fixtureGenome("empty-endpoint"), GrownLink{LinkID: 1, Destination: "destination", Strength: 1})
	if err := ValidateGenome(genome); err == nil {
		t.Fatal("empty synthetic endpoint was accepted")
	}
}

func TestStage6NeuronAndLinkAccountingBoundaries(t *testing.T) {
	valid := fixtureGenome("neuron-cap")
	valid.Boundary.AddedNeurons = Stage6NeuronCap
	valid.Boundary.PresentNeurons = Stage6NeuronCap
	if err := ValidateGenome(valid); err != nil {
		t.Fatalf("exact neuron cap was rejected: %v", err)
	}
	overLifetime := valid.Clone()
	overLifetime.Boundary.AddedNeurons++
	if err := ValidateGenome(overLifetime); err == nil {
		t.Fatal("lifetime neuron cap was exceeded without an error")
	}
	overPresent := valid.Clone()
	overPresent.Boundary.PresentNeurons++
	if err := ValidateGenome(overPresent); err == nil {
		t.Fatal("present neuron cap was exceeded without an error")
	}
	inconsistent := fixtureGenome("neuron-accounting")
	inconsistent.Boundary.AddedNeurons = 1
	inconsistent.Boundary.PresentNeurons = 2
	if err := ValidateGenome(inconsistent); err == nil {
		t.Fatal("present neurons exceeded lifetime additions without an error")
	}

	links := withFixtureLinks(fixtureGenome("link-accounting"), fixtureLink(1, 1), fixtureLink(2, 2))
	links.Boundary.LifetimeNewLinks = 10
	if err := ValidateGenome(links); err != nil {
		t.Fatalf("lifetime/present link accounting was rejected: %v", err)
	}
	overLinkLifetime := links.Clone()
	overLinkLifetime.Boundary.LifetimeNewLinks = Stage6TotalNewLinks + 1
	if err := ValidateGenome(overLinkLifetime); err == nil {
		t.Fatal("lifetime link cap was exceeded without an error")
	}
	presentOverLifetime := links.Clone()
	presentOverLifetime.Boundary.LifetimeNewLinks = 1
	if err := ValidateGenome(presentOverLifetime); err == nil {
		t.Fatal("present links exceeded lifetime additions without an error")
	}
	mismatchedCount := links.Clone()
	mismatchedCount.Boundary.PresentNewLinks = 1
	if err := ValidateGenome(mismatchedCount); err == nil {
		t.Fatal("present-link count mismatch was accepted")
	}
}

func TestFixedAddedNeuronLimitBoundaries(t *testing.T) {
	tests := []struct {
		name    string
		maximum int
		added   int
		present int
		valid   bool
	}{
		{name: "zero limit allows zero additions", maximum: 0, added: 0, present: 0, valid: true},
		{name: "zero limit rejects additions", maximum: 0, added: 1, present: 1, valid: false},
		{name: "exact positive limit", maximum: 2, added: 2, present: 2, valid: true},
		{name: "over positive limit", maximum: 2, added: 3, present: 1, valid: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			genome := fixtureGenome("fixed-neuron-limit")
			genome.Boundary.MaxAddedNeurons = test.maximum
			genome.Boundary.AddedNeurons = test.added
			genome.Boundary.PresentNeurons = test.present
			err := ValidateGenome(genome)
			if test.valid && err != nil {
				t.Fatalf("valid boundary was rejected: %v", err)
			}
			if !test.valid && err == nil {
				t.Fatal("invalid fixed neuron boundary was accepted")
			}
		})
	}
}

func TestStage6DuplicateDirectedEndpointPairs(t *testing.T) {
	forward := GrownLink{LinkID: 1, Source: "source-a", Destination: "destination-b", Strength: 1}
	duplicate := forward
	duplicate.LinkID = 2
	duplicateGenome := withFixtureLinks(fixtureGenome("duplicate-directed-pair"), forward, duplicate)
	if err := ValidateGenome(duplicateGenome); err == nil {
		t.Fatal("duplicate directed endpoint pair with different link IDs was accepted")
	}

	reversed := forward
	reversed.LinkID = 2
	reversed.Source, reversed.Destination = forward.Destination, forward.Source
	reversedGenome := withFixtureLinks(fixtureGenome("distinct-reversed-pairs"), forward, reversed)
	requireNoError(t, ValidateGenome(reversedGenome))

	duplicateID := forward
	duplicateID.Source = "other-source"
	duplicateID.Destination = "other-destination"
	duplicateIDGenome := withFixtureLinks(fixtureGenome("duplicate-link-id"), forward, duplicateID)
	if err := ValidateGenome(duplicateIDGenome); err == nil {
		t.Fatal("duplicate grown link ID was accepted")
	}
}

func TestStage6FiringStopAndInvalidParentsAreNeverRepaired(t *testing.T) {
	stopped := fixtureGenome("firing-stop")
	stopped.Boundary.FiringStopDisabled = true
	if err := ValidateGenome(stopped); err == nil {
		t.Fatal("disabled firing stop was accepted")
	}
	parent := syntheticDegreeGenome(5, 4)
	if err := ValidateGenome(parent); err == nil {
		t.Fatal("invalid degree fixture was unexpectedly valid")
	}
	for _, inherit := range []bool{true, false} {
		children, err := Breed([]Candidate{{Genome: parent}}, 1, 1, 3, 2, inherit, newRandom(99, 1))
		requireNoError(t, err)
		if len(children) != 1 || children[0].Genome.Valid || children[0].Genome.InvalidReason == "" || len(children[0].MutationLog) != 3 {
			t.Fatalf("invalid Stage 6 parent was repaired (inherit=%v): %+v", inherit, children)
		}
	}
}
