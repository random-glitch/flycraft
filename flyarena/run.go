package flyarena

import (
	"fmt"
	"slices"

	"github.com/random-glitch/flycraft/body"
)

type Controller interface {
	Next() body.Input
}

type ControllerFunc func() body.Input

func (f ControllerFunc) Next() body.Input {
	return f()
}

type CoinFlipAdapter struct {
	coin *CoinFlip
}

func NewCoinFlipAdapter(seed uint64, holdTicks int) (*CoinFlipAdapter, error) {
	coin, err := NewCoinFlip(seed, holdTicks)
	if err != nil {
		return nil, err
	}
	return &CoinFlipAdapter{coin: coin}, nil
}

func (a *CoinFlipAdapter) Next() body.Input {
	return a.coin.Next()
}

type Score struct {
	TicksSurvived int
	DeathTick     int
	HighestRung   int
}

type Result struct {
	ScenarioSeed    uint64
	Arm             string
	InitialHash     uint64
	ScheduleHash    uint64
	TickLimit       int
	Score           Score
	Inputs          []body.Input
	ScheduledEvents []WorldEvent
	ObservedEvents  []WorldEvent
	Completed       bool
}

type Arm struct {
	Name       string
	Controller Controller
}

type Match struct {
	ScenarioSeed uint64
	InitialHash  uint64
	ScheduleHash uint64
	TickLimit    int
	Results      []Result
	Completed    bool
}

func Run(scenario Scenario, arm string, controller Controller) (Result, error) {
	result, _, err := execute(scenario, arm, AdaptController(controller))
	if err != nil {
		return Result{}, err
	}
	return result, nil
}

func RunMatched(scenario Scenario, arms []Arm) (Match, error) {
	if len(arms) == 0 {
		return Match{}, fmt.Errorf("a match needs at least one arm")
	}
	initialHash, err := scenario.InitialHash()
	if err != nil {
		return Match{}, err
	}
	scheduleHash, err := scenario.ScheduleHash()
	if err != nil {
		return Match{}, err
	}
	match := Match{
		ScenarioSeed: scenario.Seed,
		InitialHash:  initialHash,
		ScheduleHash: scheduleHash,
		TickLimit:    scenario.TickLimit,
		Results:      make([]Result, 0, len(arms)),
	}
	for _, arm := range arms {
		result, err := Run(scenario.Clone(), arm.Name, arm.Controller)
		if err != nil {
			return Match{}, fmt.Errorf("arm %q: %w", arm.Name, err)
		}
		if result.InitialHash != initialHash || result.ScheduleHash != scheduleHash || result.TickLimit != scenario.TickLimit {
			return Match{}, fmt.Errorf("arm %q did not start with the matched configuration", arm.Name)
		}
		if len(match.Results) != 0 {
			first := match.Results[0]
			if result.InitialHash != first.InitialHash || result.ScheduleHash != first.ScheduleHash ||
				result.TickLimit != first.TickLimit || !slices.Equal(result.ScheduledEvents, first.ScheduledEvents) {
				return Match{}, fmt.Errorf("arm %q started with a different world or event schedule", arm.Name)
			}
		}
		match.Results = append(match.Results, result)
	}
	match.Completed = true
	return match, nil
}

func cloneEvents(events []WorldEvent) []WorldEvent {
	if events == nil {
		return nil
	}
	out := make([]WorldEvent, len(events))
	copy(out, events)
	return out
}
