package evolve

import (
	"fmt"
	"math"
)

type ExternalGrownLink struct {
	LinkID      int
	Source      string
	Destination string
	RawWeight   int32
}

type ExternalSettings struct {
	AppetiteMilli    int
	LearningKDep     int
	RecoveryLam      int
	RewardMilli      int
	GrowthMillionths int
	GrowthRate24Bit  int
	RewardCategoryID int
	GrownLinks       []ExternalGrownLink
}

type Settings struct {
	Genome   Genome
	External ExternalSettings
}

func MapAppetite(x float64) int {
	return roundedClamped(x, 1000, 0, 1000)
}

func MapLearning(x float64) int {
	return roundedClamped(x, 4971, 1, 4971)
}

func MapForgettingRecovery(x float64) int {
	return roundedClamped(x, 655, 1, 655)
}

func MapRewardMagnitude(x float64) int {
	return roundedClamped(x, 1000, 0, 1000)
}

func MapGrowthProbability(x float64) int {
	return roundedClamped(x, 1000000, 0, 1000000)
}

func MapGrowthRate(x float64) int {
	return roundedClamped(x, 16777215, 0, 16777215)
}

func MapRewardCategory(category string) (int, error) {
	switch category {
	case RewardA:
		return 1, nil
	case RewardB:
		return 2, nil
	case RewardC:
		return 3, nil
	default:
		return 0, fmt.Errorf("unknown reward category %q", category)
	}
}

func ExternalSettingsFor(g Genome) (ExternalSettings, error) {
	category, err := MapRewardCategory(g.RewardCategory)
	if err != nil {
		return ExternalSettings{}, err
	}
	out := ExternalSettings{
		AppetiteMilli:    MapAppetite(g.Appetite),
		LearningKDep:     MapLearning(g.Learning),
		RecoveryLam:      MapForgettingRecovery(g.ForgettingRecovery),
		RewardMilli:      MapRewardMagnitude(g.RewardMagnitude),
		GrowthMillionths: MapGrowthProbability(g.GrowthProbability),
		GrowthRate24Bit:  MapGrowthRate(g.GrowthRate),
		RewardCategoryID: category,
	}
	for _, link := range g.GrownLinks {
		if link.Strength < 0 || link.Strength > 255 {
			return ExternalSettings{}, fmt.Errorf("grown link %d strength %d is outside [0,255]", link.LinkID, link.Strength)
		}
		out.GrownLinks = append(out.GrownLinks, ExternalGrownLink{
			LinkID:      link.LinkID,
			Source:      link.Source,
			Destination: link.Destination,
			RawWeight:   int32(link.Strength),
		})
	}
	return out, nil
}

func MakeSettings(g Genome) (Settings, error) {
	if !g.Valid {
		reason := g.InvalidReason
		if reason == "" {
			reason = "invalid genome"
		}
		return Settings{}, fmt.Errorf("genome is marked invalid: %s", reason)
	}
	if err := ValidateGenome(g); err != nil {
		return Settings{}, err
	}
	external, err := ExternalSettingsFor(g)
	if err != nil {
		return Settings{}, err
	}
	return Settings{Genome: g.Clone(), External: external}, nil
}

func roundedClamped(x, scale float64, minimum, maximum int) int {
	if math.IsNaN(x) {
		return minimum
	}
	if math.IsInf(x, -1) {
		return minimum
	}
	if math.IsInf(x, 1) {
		return maximum
	}
	rounded := math.Floor(x*scale + 0.5)
	if rounded <= float64(minimum) {
		return minimum
	}
	if rounded >= float64(maximum) {
		return maximum
	}
	return int(rounded)
}
