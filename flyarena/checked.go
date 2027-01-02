package flyarena

import (
	"errors"
	"fmt"
	"slices"

	"github.com/random-glitch/flycraft/body"
)

type FallibleController interface {
	Next() (body.Input, error)
}

type FallibleControllerFunc func() (body.Input, error)

func (f FallibleControllerFunc) Next() (body.Input, error) {
	if f == nil {
		return body.Input{}, errors.New("nil fallible controller")
	}
	return f()
}

type infallibleControllerAdapter struct {
	controller Controller
}

func (a infallibleControllerAdapter) Next() (body.Input, error) {
	return a.controller.Next(), nil
}

func AdaptController(controller Controller) FallibleController {
	if controller == nil {
		return nil
	}
	return infallibleControllerAdapter{controller: controller}
}

type ControllerError struct {
	Arm  string
	Tick int
	Err  error
}

func (e *ControllerError) Error() string {
	if e == nil {
		return "controller error"
	}
	return fmt.Sprintf("arm %q tick %d: %v", e.Arm, e.Tick, e.Err)
}

func (e *ControllerError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

type CheckedArm struct {
	Name       string
	Controller FallibleController
}

func RunChecked(scenario Scenario, arm string, controller FallibleController) (Result, error) {
	result, _, err := execute(scenario, arm, controller)
	return result, err
}

func RunMatchedChecked(scenario Scenario, arms []CheckedArm) (Match, error) {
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
		result, err := RunChecked(scenario.Clone(), arm.Name, arm.Controller)
		if err != nil {
			var controllerError *ControllerError
			if errors.As(err, &controllerError) {
				match.Results = append(match.Results, result)
				return match, err
			}
			return match, fmt.Errorf("arm %q: %w", arm.Name, err)
		}
		if result.ScenarioSeed != scenario.Seed || result.InitialHash != initialHash || result.ScheduleHash != scheduleHash || result.TickLimit != scenario.TickLimit {
			return match, fmt.Errorf("arm %q did not start with the matched configuration", arm.Name)
		}
		if len(match.Results) != 0 {
			first := match.Results[0]
			if result.InitialHash != first.InitialHash || result.ScheduleHash != first.ScheduleHash ||
				result.TickLimit != first.TickLimit || !slices.Equal(result.ScheduledEvents, first.ScheduledEvents) {
				return match, fmt.Errorf("arm %q started with a different world or event schedule", arm.Name)
			}
		}
		match.Results = append(match.Results, result)
	}
	match.Completed = true
	return match, nil
}

func execute(scenario Scenario, arm string, controller FallibleController) (Result, body.Mover, error) {
	if controller == nil {
		return Result{}, body.Mover{}, fmt.Errorf("arm %q has no controller", arm)
	}
	if err := scenario.Validate(); err != nil {
		return Result{}, body.Mover{}, err
	}
	scenario = scenario.Clone()
	world, err := NewSyntheticWorld(scenario)
	if err != nil {
		return Result{}, body.Mover{}, err
	}
	initialHash, err := scenario.InitialHash()
	if err != nil {
		return Result{}, body.Mover{}, err
	}
	scheduleHash, err := scenario.ScheduleHash()
	if err != nil {
		return Result{}, body.Mover{}, err
	}
	result := Result{
		ScenarioSeed:    scenario.Seed,
		Arm:             arm,
		InitialHash:     initialHash,
		ScheduleHash:    scheduleHash,
		TickLimit:       scenario.TickLimit,
		ScheduledEvents: cloneEvents(scenario.Events),
		Completed:       true,
	}
	mover := scenario.Start
	died := false
	for tick := 1; tick <= scenario.TickLimit; tick++ {
		input, err := controller.Next()
		if err != nil {
			result.Completed = false
			return result, mover, &ControllerError{Arm: arm, Tick: tick, Err: err}
		}
		mover.Tick(world, input)
		result.Inputs = append(result.Inputs, input)
		result.Score.TicksSurvived = tick
		for _, event := range scenario.Events {
			if event.Tick != tick {
				continue
			}
			result.ObservedEvents = append(result.ObservedEvents, event)
			switch event.Kind {
			case EventRung:
				if event.Rung > result.Score.HighestRung {
					result.Score.HighestRung = event.Rung
				}
			case EventDeath:
				if !died {
					result.Score.DeathTick = event.Tick
					died = true
				}
			}
		}
		if died {
			break
		}
	}
	return result, mover, nil
}
