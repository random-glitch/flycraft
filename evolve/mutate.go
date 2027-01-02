package evolve

import (
	"fmt"
	"math"
)

type MutationField string

const (
	MutationAppetite           MutationField = "appetite"
	MutationLearning           MutationField = "learning"
	MutationForgettingRecovery MutationField = "forgetting_recovery"
	MutationRewardCategory     MutationField = "reward_category"
	MutationRewardMagnitude    MutationField = "reward_magnitude"
	MutationGrowthProbability  MutationField = "growth_probability"
	MutationGrowthRate         MutationField = "growth_rate"
	MutationGrownLink          MutationField = "grown_link"
)

type MutationEvent struct {
	Field           MutationField
	LinkID          int
	Before          float64
	After           float64
	Delta           float64
	AppliedDelta    float64
	CategoryBefore  string
	CategoryAfter   string
	BeforeInt       int
	AfterInt        int
	IntDelta        int
	AppliedIntDelta int
}

type mutationField struct {
	field MutationField
}

type MutationRandom interface {
	IntN(int) int
	Float64() float64
}

func Mutate(parent Genome, eventCount int, rng MutationRandom) (Genome, []MutationEvent, error) {
	if eventCount < 0 {
		return Genome{}, nil, fmt.Errorf("negative mutation event count %d", eventCount)
	}
	if rng == nil {
		return Genome{}, nil, fmt.Errorf("mutation random source is nil")
	}
	child := parent.Clone()
	parentErr := ValidateGenome(parent)
	preserveInvalid := !parent.Valid || parentErr != nil
	fields := mutationFields(child)
	events := make([]MutationEvent, 0, eventCount)
	for i := 0; i < eventCount; i++ {
		selected := fields[rng.IntN(len(fields))]
		event := MutationEvent{Field: selected.field}
		switch selected.field {
		case MutationAppetite:
			before := child.Appetite
			delta := (rng.Float64()*2 - 1) * 0.05
			after := clampRounded(before+delta, 2)
			child.Appetite = after
			event.Before, event.After, event.Delta, event.AppliedDelta = before, after, delta, after-before
		case MutationLearning:
			before := child.Learning
			delta := (rng.Float64()*2 - 1) * 0.01
			after := clampRounded(before+delta, 3)
			child.Learning = after
			event.Before, event.After, event.Delta, event.AppliedDelta = before, after, delta, after-before
		case MutationForgettingRecovery:
			before := child.ForgettingRecovery
			delta := (rng.Float64()*2 - 1) * 0.01
			after := clampRounded(before+delta, 3)
			child.ForgettingRecovery = after
			event.Before, event.After, event.Delta, event.AppliedDelta = before, after, delta, after-before
		case MutationRewardCategory:
			before := child.RewardCategory
			choices := RewardCategoryChoices()
			different := make([]string, 0, len(choices)-1)
			for _, choice := range choices {
				if choice != before {
					different = append(different, choice)
				}
			}
			after := different[rng.IntN(len(different))]
			child.RewardCategory = after
			event.CategoryBefore, event.CategoryAfter = before, after
		case MutationRewardMagnitude:
			before := child.RewardMagnitude
			delta := (rng.Float64()*2 - 1) * 0.01
			after := clampRounded(before+delta, 3)
			child.RewardMagnitude = after
			event.Before, event.After, event.Delta, event.AppliedDelta = before, after, delta, after-before
		case MutationGrowthProbability:
			before := child.GrowthProbability
			delta := (rng.Float64()*2 - 1) * 0.01
			after := clampRounded(before+delta, 3)
			child.GrowthProbability = after
			event.Before, event.After, event.Delta, event.AppliedDelta = before, after, delta, after-before
		case MutationGrowthRate:
			before := child.GrowthRate
			delta := (rng.Float64()*2 - 1) * 0.01
			after := clampRounded(before+delta, 3)
			child.GrowthRate = after
			event.Before, event.After, event.Delta, event.AppliedDelta = before, after, delta, after-before
		case MutationGrownLink:
			linkIndex := rng.IntN(len(child.GrownLinks))
			link := &child.GrownLinks[linkIndex]
			before := link.Strength
			delta := rng.IntN(16) - 8
			if delta >= 0 {
				delta++
			}
			after := before + delta
			if after < 0 {
				after = 0
			}
			if after > 255 {
				after = 255
			}
			link.Strength = after
			event.LinkID = link.LinkID
			event.BeforeInt, event.AfterInt = before, after
			event.IntDelta, event.AppliedIntDelta = delta, after-before
		default:
			return Genome{}, nil, fmt.Errorf("unknown mutation field %q", selected.field)
		}
		events = append(events, event)
	}
	if preserveInvalid {
		child.Valid = false
		child.InvalidReason = parent.InvalidReason
		if parentErr != nil {
			child.InvalidReason = parentErr.Error()
		}
		if child.InvalidReason == "" {
			child.InvalidReason = "invalid parent genome"
		}
	} else {
		child.InvalidReason = ""
		if err := ValidateGenome(child); err != nil {
			child.Valid = false
			child.InvalidReason = err.Error()
		} else {
			child.Valid = true
		}
	}
	return child, events, nil
}

func mutationFields(g Genome) []mutationField {
	fields := []mutationField{
		{field: MutationAppetite},
		{field: MutationLearning},
		{field: MutationForgettingRecovery},
		{field: MutationRewardCategory},
		{field: MutationRewardMagnitude},
		{field: MutationGrowthProbability},
		{field: MutationGrowthRate},
	}
	if len(g.GrownLinks) != 0 {
		fields = append(fields, mutationField{field: MutationGrownLink})
	}
	return fields
}

func clampRounded(value float64, places int) float64 {
	factor := math.Pow10(places)
	value = math.Round(value*factor) / factor
	if value < 0 {
		return 0
	}
	if value > 1 {
		return 1
	}
	return value
}
