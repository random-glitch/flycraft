package evolve

import (
	"fmt"

	"github.com/random-glitch/flycraft/flyarena"
)

const (
	DefaultPopulation        = 20
	DefaultParentCount       = 4
	DefaultChildrenPerParent = 5
	DefaultLifeTicks         = 2400
	DefaultMaxGenerations    = 100
	MutationBudget           = 3
	FlatStopWindow           = 30
	Stage6NeuronCap          = 625
)

type WorldSpec struct {
	Name   string
	Seed   uint64
	Events []flyarena.WorldEvent
}

type Manifest struct {
	Population        int
	ParentCount       int
	ChildrenPerParent int
	LifeTicks         int
	PracticeWorlds    []WorldSpec
	UnseenWorlds      []WorldSpec
	MaxGenerations    int
	MutationEvents    int
	RandomSeed        int64
}

func DefaultManifest() Manifest {
	practice := make([]WorldSpec, 4)
	for i := range practice {
		practice[i] = WorldSpec{Name: fmt.Sprintf("demo-practice-%02d", i+1), Seed: uint64(1001 + i)}
	}
	unseen := make([]WorldSpec, 30)
	for i := range unseen {
		unseen[i] = WorldSpec{Name: fmt.Sprintf("demo-unseen-%02d", i+1), Seed: uint64(9001 + i)}
	}
	return Manifest{
		Population:        DefaultPopulation,
		ParentCount:       DefaultParentCount,
		ChildrenPerParent: DefaultChildrenPerParent,
		LifeTicks:         DefaultLifeTicks,
		PracticeWorlds:    practice,
		UnseenWorlds:      unseen,
		MaxGenerations:    DefaultMaxGenerations,
		MutationEvents:    MutationBudget,
		RandomSeed:        1,
	}
}

func (m Manifest) Clone() Manifest {
	out := m
	out.PracticeWorlds = cloneWorlds(m.PracticeWorlds)
	out.UnseenWorlds = cloneWorlds(m.UnseenWorlds)
	return out
}

func (m Manifest) Validate() error {
	if m.Population <= 0 || m.ParentCount <= 0 || m.ChildrenPerParent <= 0 {
		return fmt.Errorf("population, parent count, and children per parent must be positive")
	}
	if m.Population != m.ParentCount*m.ChildrenPerParent {
		return fmt.Errorf("population %d does not equal parents %d times children %d", m.Population, m.ParentCount, m.ChildrenPerParent)
	}
	if m.LifeTicks <= 0 || m.MaxGenerations <= 0 {
		return fmt.Errorf("life ticks and generation budget must be positive")
	}
	if m.MutationEvents != MutationBudget {
		return fmt.Errorf("mutation budget must be exactly %d, got %d", MutationBudget, m.MutationEvents)
	}
	if len(m.PracticeWorlds) == 0 || len(m.UnseenWorlds) == 0 {
		return fmt.Errorf("practice and unseen world lists must be nonempty")
	}
	names := make(map[string]struct{}, len(m.PracticeWorlds)+len(m.UnseenWorlds))
	seeds := make(map[uint64]struct{}, len(m.PracticeWorlds)+len(m.UnseenWorlds))
	for _, world := range append(cloneWorlds(m.PracticeWorlds), m.UnseenWorlds...) {
		if world.Name == "" {
			return fmt.Errorf("world name must not be empty")
		}
		if _, exists := names[world.Name]; exists {
			return fmt.Errorf("duplicate world name %q", world.Name)
		}
		if _, exists := seeds[world.Seed]; exists {
			return fmt.Errorf("duplicate world seed %d", world.Seed)
		}
		names[world.Name] = struct{}{}
		seeds[world.Seed] = struct{}{}
		if err := validateWorldEvents(world.Events); err != nil {
			return fmt.Errorf("world %q: %w", world.Name, err)
		}
	}
	return nil
}

func cloneWorlds(worlds []WorldSpec) []WorldSpec {
	if worlds == nil {
		return nil
	}
	out := make([]WorldSpec, len(worlds))
	for i, world := range worlds {
		out[i] = world
		out[i].Events = cloneSlice(world.Events)
	}
	return out
}

func validateWorldEvents(events []flyarena.WorldEvent) error {
	for i, event := range events {
		if event.Tick <= 0 {
			return fmt.Errorf("event %d has non-positive tick", i)
		}
		if event.Rung < 0 || event.Rung > 6 {
			return fmt.Errorf("event %d rung %d is outside 0 through 6", i, event.Rung)
		}
		switch event.Kind {
		case flyarena.EventDeath:
			if event.Rung != 0 {
				return fmt.Errorf("death event %d has a rung", i)
			}
		case flyarena.EventRung:
		default:
			return fmt.Errorf("event %d has unknown kind %d", i, event.Kind)
		}
	}
	return nil
}
