package flyarena

import (
	"math"
	"reflect"
	"sort"
	"testing"
)

func TestShuffleInvariantsForFixedSeeds(t *testing.T) {
	links := []Link{
		{Source: 10, Destination: 100, Strength: 0.5},
		{Source: 10, Destination: 200, Strength: 1.5},
		{Source: 10, Destination: 300, Strength: 1.5},
		{Source: 20, Destination: 100, Strength: 2},
		{Source: 20, Destination: 400, Strength: 3},
		{Source: 30, Destination: 500, Strength: 4},
		{Source: 30, Destination: 600, Strength: 5},
	}
	original := append([]Link(nil), links...)
	if len(FixedShuffleSeeds) != 10 {
		t.Fatalf("got %d fixed shuffle seeds", len(FixedShuffleSeeds))
	}
	for index, seed := range FixedShuffleSeeds {
		if seed != uint64(index) {
			t.Fatalf("fixed seed %d is %d", index, seed)
		}
		shuffled, err := ShuffleLinks(links, seed)
		if err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
		again, err := ShuffleLinks(links, seed)
		if err != nil {
			t.Fatalf("seed %d repeat: %v", seed, err)
		}
		if !reflect.DeepEqual(shuffled, again) {
			t.Fatalf("seed %d is not deterministic", seed)
		}
		if !reflect.DeepEqual(links, original) {
			t.Fatalf("seed %d mutated its input", seed)
		}
		if len(shuffled) != len(links) {
			t.Fatalf("seed %d changed link count", seed)
		}
		beforeCounts := make(map[int]int)
		afterCounts := make(map[int]int)
		beforeStrengths := make(map[int][]float64)
		afterStrengths := make(map[int][]float64)
		for _, link := range links {
			beforeCounts[link.Source]++
			beforeStrengths[link.Source] = append(beforeStrengths[link.Source], link.Strength)
		}
		changed := false
		for i, link := range shuffled {
			afterCounts[link.Source]++
			afterStrengths[link.Source] = append(afterStrengths[link.Source], link.Strength)
			if link.Source != links[i].Source || link.Strength != links[i].Strength {
				t.Fatalf("seed %d changed source or strength at link %d", seed, i)
			}
			if link.Destination != links[i].Destination {
				changed = true
			}
		}
		if !reflect.DeepEqual(beforeCounts, afterCounts) {
			t.Fatalf("seed %d changed outgoing counts: %v != %v", seed, beforeCounts, afterCounts)
		}
		for source := range beforeStrengths {
			sort.Float64s(beforeStrengths[source])
			sort.Float64s(afterStrengths[source])
			if !reflect.DeepEqual(beforeStrengths[source], afterStrengths[source]) {
				t.Fatalf("seed %d source %d strengths: %v != %v", seed, source, beforeStrengths[source], afterStrengths[source])
			}
		}
		if !changed {
			t.Fatalf("seed %d did not change any destination", seed)
		}
	}
}

func TestShuffleRejectsNonFiniteStrength(t *testing.T) {
	links := []Link{{Source: 1, Destination: 2, Strength: math.Inf(1)}}
	if _, err := ShuffleLinks(links, 0); err == nil {
		t.Fatal("accepted a non-finite strength")
	}
}
