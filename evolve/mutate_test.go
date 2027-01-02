package evolve

import (
	"math"
	"reflect"
	"testing"
)

func TestMutationNumericRangesRoundingAndFixedBoundaries(t *testing.T) {
	tests := []struct {
		field    MutationField
		index    int
		maxDelta float64
		places   int
	}{
		{MutationAppetite, 0, 0.05, 2},
		{MutationLearning, 1, 0.01, 3},
		{MutationForgettingRecovery, 2, 0.01, 3},
		{MutationRewardMagnitude, 4, 0.01, 3},
		{MutationGrowthProbability, 5, 0.01, 3},
		{MutationGrowthRate, 6, 0.01, 3},
	}
	for _, test := range tests {
		t.Run(string(test.field), func(t *testing.T) {
			parent := fixtureGenome("numeric-parent")
			before := parent.Clone()
			rng := &scriptedMutationRandom{ints: []int{test.index}, floats: []float64{0.25}}
			child, events, err := Mutate(parent, 1, rng)
			requireNoError(t, err)
			if len(events) != 1 || events[0].Field != test.field {
				t.Fatalf("mutation events: %+v", events)
			}
			event := events[0]
			if math.Abs(event.Delta) > test.maxDelta+1e-12 {
				t.Fatalf("delta %g exceeds %g", event.Delta, test.maxDelta)
			}
			if event.After < 0 || event.After > 1 || event.After != clampRounded(event.Before+event.Delta, test.places) {
				t.Fatalf("rounded/clamped value: %+v", event)
			}
			factor := math.Pow10(test.places)
			if math.Abs(event.After*factor-math.Round(event.After*factor)) > 1e-9 {
				t.Fatalf("value was not rounded to %d places: %+v", test.places, event)
			}
			if child.Boundary != parent.Boundary || !reflect.DeepEqual(parent, before) {
				t.Fatal("mutation changed fixed boundaries or its parent")
			}
		})
	}
}

func TestMutationExactlyThreeEventsClampsAndLogsNonzeroLinkDelta(t *testing.T) {
	parent := fixtureGenome("clamp-parent")
	parent.Appetite = 0.99
	parent.Learning = 0
	parent = withFixtureLinks(parent, fixtureLink(42, 253))
	before := parent.Clone()
	rng := &scriptedMutationRandom{ints: []int{0, 1, 7, 0, 15}, floats: []float64{1, 0}}
	child, events, err := Mutate(parent, 3, rng)
	requireNoError(t, err)
	if len(events) != 3 {
		t.Fatalf("got %d events, want exactly 3", len(events))
	}
	if events[0].Field != MutationAppetite || events[0].After != 1 || events[0].Delta != 0.05 || math.Abs(events[0].AppliedDelta-0.01) > 1e-12 {
		t.Fatalf("upper clamp event: %+v", events[0])
	}
	if events[1].Field != MutationLearning || events[1].After != 0 || events[1].Delta != -0.01 || events[1].AppliedDelta != 0 {
		t.Fatalf("lower clamp event: %+v", events[1])
	}
	if events[2].Field != MutationGrownLink || events[2].LinkID != 42 || events[2].IntDelta != 8 || events[2].BeforeInt != 253 || events[2].AfterInt != 255 || events[2].AppliedIntDelta != 2 {
		t.Fatalf("integer link clamp event: %+v", events[2])
	}
	if child.GrownLinks[0].Strength != 255 || child.Appetite != 1 || child.Learning != 0 || !child.Valid {
		t.Fatalf("clamped child: %+v", child)
	}
	if child.Boundary != parent.Boundary || !reflect.DeepEqual(parent, before) {
		t.Fatal("fixed boundary or parent changed")
	}
}

func TestMutationNegativeNonzeroLinkDeltaAndRewardCategory(t *testing.T) {
	parent := fixtureGenome("negative-link-parent")
	parent = withFixtureLinks(parent, fixtureLink(7, 3))
	child, events, err := Mutate(parent, 1, &scriptedMutationRandom{ints: []int{7, 0, 0}})
	requireNoError(t, err)
	if len(events) != 1 || events[0].IntDelta != -8 || events[0].AfterInt != 0 || events[0].AppliedIntDelta != -3 || child.GrownLinks[0].Strength != 0 {
		t.Fatalf("negative integer mutation: child=%+v events=%+v", child, events)
	}
	parent = fixtureGenome("category-parent")
	child, events, err = Mutate(parent, 1, &scriptedMutationRandom{ints: []int{3, 1}})
	requireNoError(t, err)
	if len(events) != 1 || events[0].CategoryBefore != RewardB || events[0].CategoryAfter != RewardC || child.RewardCategory != RewardC {
		t.Fatalf("category mutation: child=%+v events=%+v", child, events)
	}
}

func TestEveryGrownLinkDeltaIsNonzeroAndInDocumentedRange(t *testing.T) {
	for raw := 0; raw < 16; raw++ {
		parent := fixtureGenome("all-link-deltas")
		parent = withFixtureLinks(parent, fixtureLink(99, 100))
		child, events, err := Mutate(parent, 1, &scriptedMutationRandom{ints: []int{7, 0, raw}})
		requireNoError(t, err)
		wantDelta := raw - 8
		if wantDelta >= 0 {
			wantDelta++
		}
		if len(events) != 1 || events[0].IntDelta != wantDelta || wantDelta == 0 || wantDelta < -8 || wantDelta > 8 || child.GrownLinks[0].Strength != 100+wantDelta {
			t.Fatalf("raw delta choice %d: child=%+v events=%+v want delta %d", raw, child, events, wantDelta)
		}
	}
}

func TestMultipleGrownLinksUseOneFieldAndUniformLinkChoice(t *testing.T) {
	parent := withFixtureLinks(fixtureGenome("multi-link-parent"),
		fixtureLink(11, 10), fixtureLink(12, 20), fixtureLink(13, 30))
	fields := mutationFields(parent)
	if len(fields) != 8 {
		t.Fatalf("multi-link mutation fields: got %d want 8", len(fields))
	}
	linkFields := 0
	for _, field := range fields {
		if field.field == MutationGrownLink {
			linkFields++
		}
	}
	if linkFields != 1 {
		t.Fatalf("grown links have %d mutation fields, want one", linkFields)
	}
	child, events, err := Mutate(parent, 1, &scriptedMutationRandom{ints: []int{7, 1, 0}})
	requireNoError(t, err)
	if len(events) != 1 || events[0].LinkID != 12 || events[0].IntDelta != -8 || events[0].AfterInt != 12 {
		t.Fatalf("multi-link mutation event: %+v", events)
	}
	if child.GrownLinks[0].Strength != 10 || child.GrownLinks[1].Strength != 12 || child.GrownLinks[2].Strength != 30 || !child.Valid {
		t.Fatalf("multi-link mutation child: %+v", child)
	}
}

func TestInvalidChildrenAreRetainedNotRepaired(t *testing.T) {
	parent := fixtureGenome("invalid-parent")
	parent.Valid = false
	parent.InvalidReason = "made-up invalid parent"
	children, err := Breed([]Candidate{{Genome: parent}}, 1, 1, 3, 2, true, newRandom(9, 1))
	requireNoError(t, err)
	if len(children) != 1 || children[0].Genome.Valid || children[0].Genome.InvalidReason != "made-up invalid parent" || len(children[0].MutationLog) != 3 {
		t.Fatalf("invalid child was not retained with its log: %+v", children)
	}
	parent = fixtureGenome("disabled-stop-parent")
	parent.Boundary.FiringStopDisabled = true
	child, events, err := Mutate(parent, 3, newRandom(10, 1))
	requireNoError(t, err)
	if len(events) != 3 || child.Valid || !child.Boundary.FiringStopDisabled || child.InvalidReason == "" {
		t.Fatalf("invalid Stage 6 boundary was silently repaired: %+v events=%d", child, len(events))
	}
}

func TestGrownLinkInheritanceModesAndParentCounts(t *testing.T) {
	parent := fixtureGenome("link-parent")
	parent = withFixtureLinks(parent, fixtureLink(11, 1), fixtureLink(12, 255))
	parentCandidate := Candidate{Genome: parent}
	for _, inherit := range []bool{true, false} {
		children, err := Breed([]Candidate{parentCandidate}, 1, 1, 0, 2, inherit, newRandom(11, 1))
		requireNoError(t, err)
		if len(children) != 1 {
			t.Fatalf("inherit=%v child count=%d", inherit, len(children))
		}
		if inherit && !reflect.DeepEqual(children[0].Genome.GrownLinks, parent.GrownLinks) {
			t.Fatalf("inherited links differ: %+v", children[0].Genome.GrownLinks)
		}
		if !inherit && len(children[0].Genome.GrownLinks) != 0 {
			t.Fatalf("links inherited while disabled: %+v", children[0].Genome.GrownLinks)
		}
		boundary := children[0].Genome.Boundary
		if boundary.OriginalWiring != parent.Boundary.OriginalWiring || boundary.BodyIdentity != parent.Boundary.BodyIdentity {
			t.Fatal("inheritance changed fixed original/body boundaries")
		}
		if inherit && boundary != parent.Boundary {
			t.Fatal("inherited boundaries differ")
		}
		if !inherit && boundary.PresentNewLinks != 0 {
			t.Fatal("disabled inheritance retained a present-link count")
		}
	}
	parents := make([]Candidate, 4)
	for i := range parents {
		parents[i] = Candidate{Genome: fixtureGenome(string(rune('a' + i)))}
	}
	children, err := Breed(parents, 20, 5, 3, 2, true, newRandom(12, 1))
	requireNoError(t, err)
	if len(children) != 20 {
		t.Fatalf("got %d children, want 20", len(children))
	}
	counts := make(map[string]int)
	labels := make(map[string]bool)
	for _, child := range children {
		counts[child.ParentLabel]++
		if len(child.MutationLog) != 3 || labels[child.Genome.Label] {
			t.Fatalf("child log/label: %+v", child)
		}
		labels[child.Genome.Label] = true
	}
	for _, parent := range parents {
		if counts[parent.Genome.Label] != 5 {
			t.Errorf("parent %s has %d children, want 5", parent.Genome.Label, counts[parent.Genome.Label])
		}
	}
}
