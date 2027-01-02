package evolve

import (
	"math"
	"testing"
)

func TestExternalIntegerMappingsRoundHalfUpAndClamp(t *testing.T) {
	if got := MapAppetite(0.0005); got != 1 {
		t.Fatalf("appetite half-up: got %d want 1", got)
	}
	if got := MapLearning(0.5); got != 2486 {
		t.Fatalf("learning half-up: got %d want 2486", got)
	}
	if got := MapForgettingRecovery(0.5); got != 328 {
		t.Fatalf("recovery half-up: got %d want 328", got)
	}
	if got := MapRewardMagnitude(0.0015); got != 2 {
		t.Fatalf("reward half-up: got %d want 2", got)
	}
	if got := MapGrowthProbability(0.0000005); got != 1 {
		t.Fatalf("growth probability half-up: got %d want 1", got)
	}
	if got := MapGrowthRate(0.5); got != 8388608 {
		t.Fatalf("growth rate half-up: got %d want 8388608", got)
	}
	for _, test := range []struct {
		name string
		got  int
		want int
	}{
		{"appetite low", MapAppetite(-2), 0},
		{"appetite high", MapAppetite(2), 1000},
		{"learning zero", MapLearning(0), 1},
		{"learning low", MapLearning(-1), 1},
		{"learning high", MapLearning(2), 4971},
		{"recovery zero", MapForgettingRecovery(0), 1},
		{"recovery high", MapForgettingRecovery(2), 655},
		{"reward low", MapRewardMagnitude(-1), 0},
		{"reward high", MapRewardMagnitude(2), 1000},
		{"growth probability low", MapGrowthProbability(-1), 0},
		{"growth probability high", MapGrowthProbability(2), 1000000},
		{"growth rate low", MapGrowthRate(-1), 0},
		{"growth rate high", MapGrowthRate(2), 16777215},
	} {
		if test.got != test.want {
			t.Errorf("%s: got %d want %d", test.name, test.got, test.want)
		}
	}
	if got := MapAppetite(math.NaN()); got != 0 {
		t.Fatalf("NaN mapping: got %d want clamp minimum", got)
	}
}

func TestExternalSettingsNameDestinationsAndUseRawLinkUnits(t *testing.T) {
	genome := fixtureGenome("external-fixture")
	genome.Appetite = 0.25
	genome.Learning = 0
	genome.ForgettingRecovery = 1
	genome.RewardCategory = RewardC
	genome.RewardMagnitude = 0.75
	genome.GrowthProbability = 0.000001
	genome.GrowthRate = 1
	genome = withFixtureLinks(genome, fixtureLink(42, 1), fixtureLink(43, 255))
	settings, err := MakeSettings(genome)
	requireNoError(t, err)
	external := settings.External
	if external.AppetiteMilli != 250 || external.LearningKDep != 1 || external.RecoveryLam != 655 || external.RewardMilli != 750 {
		t.Fatalf("normalized external mappings: %+v", external)
	}
	if external.GrowthMillionths != 1 || external.GrowthRate24Bit != 16777215 || external.RewardCategoryID != 3 {
		t.Fatalf("growth/category external mappings: %+v", external)
	}
	if len(external.GrownLinks) != 2 || external.GrownLinks[0].RawWeight != 1 || external.GrownLinks[1].RawWeight != 255 {
		t.Fatalf("grown links must use direct integer units: %+v", external.GrownLinks)
	}
	if external.GrownLinks[0].Source != genome.GrownLinks[0].Source || external.GrownLinks[0].Destination != genome.GrownLinks[0].Destination || external.GrownLinks[1].Source != genome.GrownLinks[1].Source || external.GrownLinks[1].Destination != genome.GrownLinks[1].Destination {
		t.Fatalf("external grown-link endpoints differ: %+v", external.GrownLinks)
	}
	settings.Genome.Appetite = 1
	if genome.Appetite != 0.25 {
		t.Fatal("factory settings alias the source genome")
	}
	for category, want := range map[string]int{RewardA: 1, RewardB: 2, RewardC: 3} {
		got, err := MapRewardCategory(category)
		requireNoError(t, err)
		if got != want {
			t.Errorf("category %s: got %d want %d", category, got, want)
		}
	}
	if _, err := MapRewardCategory("not-a-fixture-category"); err == nil {
		t.Fatal("unknown reward category was accepted")
	}
}

func TestMakeSettingsRejectsValidMarkedInvalidGenomeBeforeMapping(t *testing.T) {
	genome := fixtureGenome("valid-marked-invalid")
	genome.Appetite = 2
	if _, err := MakeSettings(genome); err == nil {
		t.Fatal("valid-marked out-of-range genome was silently clamped")
	}
	genome = fixtureGenome("valid-marked-bad-boundary")
	genome.Boundary.FiringStopDisabled = true
	if _, err := MakeSettings(genome); err == nil {
		t.Fatal("valid-marked invalid boundary was accepted")
	}
}
