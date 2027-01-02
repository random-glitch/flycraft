package evolve

import (
	"fmt"
	"math"
)

const (
	RewardA             = "demo-reward-a"
	RewardB             = "demo-reward-b"
	RewardC             = "demo-reward-c"
	Stage6LinksPerCell  = 8
	Stage6TotalNewLinks = 4096
)

type GrownLink struct {
	LinkID      int
	Source      string
	Destination string
	Strength    int
}

type FixedBoundary struct {
	OriginalWiring     string
	BodyIdentity       string
	AddedNeurons       int
	PresentNeurons     int
	MaxAddedNeurons    int
	LifetimeNewLinks   int
	PresentNewLinks    int
	FiringStopDisabled bool
}

type Genome struct {
	Label              string
	Appetite           float64
	Learning           float64
	ForgettingRecovery float64
	RewardCategory     string
	RewardMagnitude    float64
	GrowthProbability  float64
	GrowthRate         float64
	GrownLinks         []GrownLink
	Boundary           FixedBoundary
	Valid              bool
	InvalidReason      string
}

func RewardCategoryChoices() []string {
	return []string{RewardA, RewardB, RewardC}
}

func DefaultAncestor() Genome {
	return Genome{
		Label:          "ancestor",
		RewardCategory: RewardA,
		Boundary: FixedBoundary{
			OriginalWiring:  "made-up-original-wiring",
			BodyIdentity:    "made-up-body-identity",
			MaxAddedNeurons: Stage6NeuronCap,
		},
		Valid: true,
	}
}

func (g Genome) Clone() Genome {
	out := g
	out.GrownLinks = cloneSlice(g.GrownLinks)
	return out
}

func ValidateGenome(g Genome) error {
	values := []struct {
		name  string
		value float64
	}{
		{"appetite", g.Appetite},
		{"learning", g.Learning},
		{"forgetting/recovery", g.ForgettingRecovery},
		{"reward magnitude", g.RewardMagnitude},
		{"growth probability", g.GrowthProbability},
		{"growth rate", g.GrowthRate},
	}
	for _, value := range values {
		if math.IsNaN(value.value) || math.IsInf(value.value, 0) || value.value < 0 || value.value > 1 {
			return fmt.Errorf("%s is outside normalized [0,1]", value.name)
		}
	}
	categoryValid := false
	for _, category := range RewardCategoryChoices() {
		if g.RewardCategory == category {
			categoryValid = true
			break
		}
	}
	if !categoryValid {
		return fmt.Errorf("unknown reward category %q", g.RewardCategory)
	}
	if g.Boundary.AddedNeurons < 0 || g.Boundary.AddedNeurons > Stage6NeuronCap {
		return fmt.Errorf("lifetime added neurons %d violate the Stage 6 cap", g.Boundary.AddedNeurons)
	}
	if g.Boundary.PresentNeurons < 0 || g.Boundary.PresentNeurons > Stage6NeuronCap {
		return fmt.Errorf("present grown neurons %d violate the Stage 6 cap", g.Boundary.PresentNeurons)
	}
	if g.Boundary.PresentNeurons > g.Boundary.AddedNeurons {
		return fmt.Errorf("present grown neurons %d exceed lifetime additions %d", g.Boundary.PresentNeurons, g.Boundary.AddedNeurons)
	}
	if g.Boundary.MaxAddedNeurons < 0 || g.Boundary.MaxAddedNeurons > Stage6NeuronCap {
		return fmt.Errorf("maximum added neurons %d violates the Stage 6 cap", g.Boundary.MaxAddedNeurons)
	}
	if g.Boundary.AddedNeurons > g.Boundary.MaxAddedNeurons {
		return fmt.Errorf("added neurons %d exceed fixed limit %d", g.Boundary.AddedNeurons, g.Boundary.MaxAddedNeurons)
	}
	if g.Boundary.LifetimeNewLinks < 0 || g.Boundary.LifetimeNewLinks > Stage6TotalNewLinks {
		return fmt.Errorf("lifetime new links %d violate the Stage 6 cap", g.Boundary.LifetimeNewLinks)
	}
	if g.Boundary.PresentNewLinks < 0 || g.Boundary.PresentNewLinks > Stage6TotalNewLinks {
		return fmt.Errorf("present new links %d violate the Stage 6 cap", g.Boundary.PresentNewLinks)
	}
	if g.Boundary.PresentNewLinks > g.Boundary.LifetimeNewLinks {
		return fmt.Errorf("present new links %d exceed lifetime additions %d", g.Boundary.PresentNewLinks, g.Boundary.LifetimeNewLinks)
	}
	if g.Boundary.PresentNewLinks != len(g.GrownLinks) {
		return fmt.Errorf("present new-link count %d does not match %d synthetic links", g.Boundary.PresentNewLinks, len(g.GrownLinks))
	}
	if len(g.GrownLinks) > Stage6TotalNewLinks {
		return fmt.Errorf("synthetic link set exceeds the Stage 6 total cap")
	}
	seen := make(map[int]struct{}, len(g.GrownLinks))
	seenPairs := make(map[[2]string]struct{}, len(g.GrownLinks))
	degree := make(map[string]int)
	for i, link := range g.GrownLinks {
		if link.Source == "" || link.Destination == "" {
			return fmt.Errorf("grown link %d has an empty synthetic endpoint", i)
		}
		if link.Strength < 0 || link.Strength > 255 {
			return fmt.Errorf("grown link %d strength %d is outside [0,255]", i, link.Strength)
		}
		if _, exists := seen[link.LinkID]; exists {
			return fmt.Errorf("duplicate grown link ID %d", link.LinkID)
		}
		seen[link.LinkID] = struct{}{}
		pair := [2]string{link.Source, link.Destination}
		if _, exists := seenPairs[pair]; exists {
			return fmt.Errorf("duplicate grown link endpoint pair %q -> %q", link.Source, link.Destination)
		}
		seenPairs[pair] = struct{}{}
		degree[link.Source]++
		if degree[link.Source] > Stage6LinksPerCell {
			return fmt.Errorf("synthetic endpoint %q exceeds %d incoming+outgoing new links", link.Source, Stage6LinksPerCell)
		}
		degree[link.Destination]++
		if degree[link.Destination] > Stage6LinksPerCell {
			return fmt.Errorf("synthetic endpoint %q exceeds %d incoming+outgoing new links", link.Destination, Stage6LinksPerCell)
		}
	}
	if g.Boundary.FiringStopDisabled {
		return fmt.Errorf("Stage 6 firing stop is disabled")
	}
	return nil
}
