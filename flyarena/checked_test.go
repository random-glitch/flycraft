package flyarena

import (
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/random-glitch/flycraft/body"
)

func task19Scenario() Scenario {
	return Scenario{
		Seed:      42,
		TickLimit: 6,
		Start: body.Mover{
			Pos:      [3]float64{0.5, 100, 0.5},
			OnGround: true,
		},
		Events: []WorldEvent{
			{Tick: 1, Kind: EventRung, Rung: 1},
			{Tick: 2, Kind: EventRung, Rung: 2},
			{Tick: 3, Kind: EventRung, Rung: 3},
			{Tick: 4, Kind: EventRung, Rung: 4},
			{Tick: 5, Kind: EventRung, Rung: 5},
			{Tick: 6, Kind: EventRung, Rung: 6},
		},
	}
}

func TestCheckedRunControllerErrorsStopBeforeFailedTick(t *testing.T) {
	for _, test := range []struct {
		name     string
		failTick int
	}{
		{name: "first tick", failTick: 1},
		{name: "middle tick", failTick: 3},
	} {
		t.Run(test.name, func(t *testing.T) {
			scenario := task19Scenario()
			controllerError := errors.New("made-up controller failure")
			calls := 0
			controller := FallibleControllerFunc(func() (body.Input, error) {
				calls++
				if calls == test.failTick {
					return body.Input{Forward: -1, Jump: true}, controllerError
				}
				return body.Input{Forward: 1, Yaw: 90}, nil
			})
			result, mover, err := execute(scenario, "made-up", controller)
			if err == nil {
				t.Fatal("controller error was not returned")
			}
			if !errors.Is(err, controllerError) {
				t.Fatalf("error does not wrap controller failure: %v", err)
			}
			var identified *ControllerError
			if !errors.As(err, &identified) {
				t.Fatalf("error has no ControllerError: %v", err)
			}
			if identified.Arm != "made-up" || identified.Tick != test.failTick {
				t.Fatalf("error identity: got arm %q tick %d", identified.Arm, identified.Tick)
			}
			if calls != test.failTick {
				t.Fatalf("controller calls: got %d, want %d", calls, test.failTick)
			}
			if result.Completed {
				t.Fatal("controller-error result looks completed")
			}
			if got := len(result.Inputs); got != test.failTick-1 {
				t.Fatalf("executed inputs: got %d, want %d", got, test.failTick-1)
			}
			if got := len(result.ObservedEvents); got != test.failTick-1 {
				t.Fatalf("observed events: got %d, want %d", got, test.failTick-1)
			}
			if result.Score.TicksSurvived != test.failTick-1 || result.Score.HighestRung != test.failTick-1 || result.Score.DeathTick != 0 {
				t.Fatalf("partial score advanced on failed tick: %+v", result.Score)
			}
			for _, event := range result.ObservedEvents {
				if event.Tick >= test.failTick {
					t.Fatalf("failed tick event was observed: %+v", event)
				}
			}
			if !slices.Equal(result.ScheduledEvents, scenario.Events) {
				t.Fatalf("scheduled events changed: %+v", result.ScheduledEvents)
			}
			if test.failTick == 1 {
				if mover != scenario.Start {
					t.Fatalf("mover advanced on first-tick error: got %+v, want %+v", mover, scenario.Start)
				}
				return
			}
			prefix := scenario
			prefix.TickLimit = test.failTick - 1
			_, prefixMover, prefixErr := execute(prefix, "made-up", FallibleControllerFunc(func() (body.Input, error) {
				return body.Input{Forward: 1, Yaw: 90}, nil
			}))
			if prefixErr != nil {
				t.Fatal(prefixErr)
			}
			if mover != prefixMover {
				t.Fatalf("mover advanced on failed tick: got %+v, want prefix %+v", mover, prefixMover)
			}
		})
	}
}

func TestRunCheckedReturnsPartialResult(t *testing.T) {
	calls := 0
	controllerError := errors.New("made-up public API failure")
	result, err := RunChecked(task19Scenario(), "public", FallibleControllerFunc(func() (body.Input, error) {
		calls++
		if calls == 2 {
			return body.Input{Forward: 1}, controllerError
		}
		return body.Input{Forward: 1}, nil
	}))
	if !errors.Is(err, controllerError) {
		t.Fatalf("RunChecked error = %v, want controller failure", err)
	}
	if calls != 2 || result.Completed || len(result.Inputs) != 1 || len(result.ObservedEvents) != 1 || result.Score.TicksSurvived != 1 {
		t.Fatalf("RunChecked partial result: calls=%d result=%+v", calls, result)
	}
}

func TestCheckedRunMatchesInfallibleRun(t *testing.T) {
	scenario := NewSyntheticScenario(7)
	scenario.TickLimit = 6
	scenario.Events = []WorldEvent{
		{Tick: 1, Kind: EventRung, Rung: 2},
		{Tick: 2, Kind: EventRung, Rung: 1},
		{Tick: 4, Kind: EventDeath},
		{Tick: 5, Kind: EventRung, Rung: 9},
	}
	newController := func() Controller {
		return ControllerFunc(func() body.Input {
			return body.Input{Forward: 1, Yaw: 90}
		})
	}
	want, err := Run(scenario, "scripted", newController())
	if err != nil {
		t.Fatal(err)
	}
	got, err := RunChecked(scenario, "scripted", AdaptController(newController()))
	if err != nil {
		t.Fatal(err)
	}
	if !got.Completed || !want.Completed {
		t.Fatal("successful checked run is not marked completed")
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("checked result differs from Task 15 result:\ngot  %+v\nwant %+v", got, want)
	}
}

func TestCheckedCoinFlipAdapterMatchesInfallibleRun(t *testing.T) {
	scenario := NewSyntheticScenario(11)
	oldCoin, err := NewCoinFlipAdapter(1011, 2)
	if err != nil {
		t.Fatal(err)
	}
	want, err := Run(scenario, "coin", oldCoin)
	if err != nil {
		t.Fatal(err)
	}
	newCoin, err := NewCoinFlipAdapter(1011, 2)
	if err != nil {
		t.Fatal(err)
	}
	got, err := RunChecked(scenario, "coin", AdaptController(newCoin))
	if err != nil {
		t.Fatal(err)
	}
	if !got.Completed || !reflect.DeepEqual(got, want) {
		t.Fatalf("checked coin result differs:\ngot  %+v\nwant %+v", got, want)
	}
}

func TestCheckedMatchedRunMatchesInfallibleMatch(t *testing.T) {
	scenario := NewSyntheticScenario(7)
	scenario.TickLimit = 6
	scenario.Events = []WorldEvent{
		{Tick: 1, Kind: EventRung, Rung: 2},
		{Tick: 2, Kind: EventRung, Rung: 1},
		{Tick: 4, Kind: EventDeath},
		{Tick: 5, Kind: EventRung, Rung: 9},
	}
	arms := []Arm{
		{Name: "still", Controller: ControllerFunc(func() body.Input { return body.Input{} })},
		{Name: "forward", Controller: ControllerFunc(func() body.Input {
			return body.Input{Forward: 1, Yaw: 90}
		})},
	}
	want, err := RunMatched(scenario, arms)
	if err != nil {
		t.Fatal(err)
	}
	checkedArms := []CheckedArm{
		{Name: "still", Controller: AdaptController(arms[0].Controller)},
		{Name: "forward", Controller: AdaptController(arms[1].Controller)},
	}
	got, err := RunMatchedChecked(scenario, checkedArms)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Completed || !want.Completed {
		t.Fatal("successful checked match is not marked completed")
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("checked match differs from Task 15 match:\ngot  %+v\nwant %+v", got, want)
	}
}

func TestCheckedMatchedRunReturnsPartialMatchAndStops(t *testing.T) {
	scenario := NewSyntheticScenario(7)
	scenario.TickLimit = 6
	scenario.Events = []WorldEvent{
		{Tick: 1, Kind: EventRung, Rung: 1},
		{Tick: 2, Kind: EventRung, Rung: 2},
		{Tick: 3, Kind: EventDeath},
		{Tick: 4, Kind: EventRung, Rung: 9},
	}
	controllerError := errors.New("made-up matched controller failure")
	badCalls := 0
	laterCalls := 0
	arms := []CheckedArm{
		{Name: "good", Controller: FallibleControllerFunc(func() (body.Input, error) {
			return body.Input{}, nil
		})},
		{Name: "bad", Controller: FallibleControllerFunc(func() (body.Input, error) {
			badCalls++
			if badCalls == 2 {
				return body.Input{Forward: 1}, controllerError
			}
			return body.Input{Forward: 1}, nil
		})},
		{Name: "later", Controller: FallibleControllerFunc(func() (body.Input, error) {
			laterCalls++
			return body.Input{}, nil
		})},
	}
	match, err := RunMatchedChecked(scenario, arms)
	if err == nil {
		t.Fatal("matched controller error was not returned")
	}
	if !errors.Is(err, controllerError) {
		t.Fatalf("error does not wrap controller failure: %v", err)
	}
	var identified *ControllerError
	if !errors.As(err, &identified) || identified.Arm != "bad" || identified.Tick != 2 {
		t.Fatalf("failing arm/tick not identified: %v", err)
	}
	if match.Completed {
		t.Fatal("partial match looks completed")
	}
	if len(match.Results) != 2 {
		t.Fatalf("partial match results: got %d, want 2", len(match.Results))
	}
	if !match.Results[0].Completed || match.Results[0].Arm != "good" {
		t.Fatalf("prior arm result was not preserved: %+v", match.Results[0])
	}
	failed := match.Results[1]
	if failed.Completed || failed.Arm != "bad" {
		t.Fatalf("failed arm result is not explicitly incomplete: %+v", failed)
	}
	if len(failed.Inputs) != 1 || len(failed.ObservedEvents) != 1 || failed.Score.TicksSurvived != 1 {
		t.Fatalf("failed arm audit data advanced on error tick: %+v", failed)
	}
	if failed.Score.HighestRung != 1 || failed.Score.DeathTick != 0 {
		t.Fatalf("failed arm partial score: %+v", failed.Score)
	}
	if badCalls != 2 || laterCalls != 0 {
		t.Fatalf("controller calls after failure: bad=%d later=%d", badCalls, laterCalls)
	}
	for _, result := range match.Results {
		if result.InitialHash != match.InitialHash || result.ScheduleHash != match.ScheduleHash || result.ScenarioSeed != scenario.Seed {
			t.Fatalf("arm started with different configuration: %+v", result)
		}
		if !slices.Equal(result.ScheduledEvents, scenario.Events) {
			t.Fatalf("arm schedule differs: %+v", result.ScheduledEvents)
		}
	}
}
