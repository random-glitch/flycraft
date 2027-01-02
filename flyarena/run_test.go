package flyarena

import (
	"reflect"
	"slices"
	"testing"

	"github.com/random-glitch/flycraft/body"
)

var _ interface {
	Next() body.Input
} = (*CoinFlipAdapter)(nil)

var _ func() body.Input = (&CoinFlipAdapter{}).Next

func TestCoinFlipAdapterMatchesCoinFlip(t *testing.T) {
	coin, err := NewCoinFlip(7, 3)
	if err != nil {
		t.Fatal(err)
	}
	adapter, err := NewCoinFlipAdapter(7, 3)
	if err != nil {
		t.Fatal(err)
	}
	for call := 0; call < 100; call++ {
		if got, want := adapter.Next(), coin.Next(); got != want {
			t.Fatalf("call %d: got %+v, want %+v", call, got, want)
		}
	}
}

func TestMatchedRunUsesFreshIdenticalConfigurations(t *testing.T) {
	scenario := NewSyntheticScenario(7)
	scenario.TickLimit = 6
	scenario.Events = []WorldEvent{
		{Tick: 1, Kind: EventRung, Rung: 2},
		{Tick: 2, Kind: EventRung, Rung: 1},
		{Tick: 4, Kind: EventDeath},
		{Tick: 5, Kind: EventRung, Rung: 9},
	}
	before := scenario.Clone()
	arms := []Arm{
		{Name: "still", Controller: ControllerFunc(func() body.Input { return body.Input{} })},
		{Name: "forward", Controller: ControllerFunc(func() body.Input {
			return body.Input{Forward: 1, Yaw: 90}
		})},
	}
	match, err := RunMatched(scenario, arms)
	if err != nil {
		t.Fatal(err)
	}
	initialHash, err := scenario.InitialHash()
	if err != nil {
		t.Fatal(err)
	}
	scheduleHash, err := scenario.ScheduleHash()
	if err != nil {
		t.Fatal(err)
	}
	if match.InitialHash != initialHash || match.ScheduleHash != scheduleHash || match.TickLimit != 6 {
		t.Fatalf("matched configuration: %+v", match)
	}
	if len(match.Results) != len(arms) {
		t.Fatalf("got %d results, want %d", len(match.Results), len(arms))
	}
	for i, result := range match.Results {
		if result.ScenarioSeed != scenario.Seed || result.Arm != arms[i].Name {
			t.Errorf("result identity: %+v", result)
		}
		if result.InitialHash != initialHash || result.ScheduleHash != scheduleHash || result.TickLimit != 6 {
			t.Errorf("arm %s started differently: %+v", result.Arm, result)
		}
		if !slices.Equal(result.ScheduledEvents, scenario.Events) {
			t.Errorf("arm %s schedule: got %+v, want %+v", result.Arm, result.ScheduledEvents, scenario.Events)
		}
		wantScore := Score{TicksSurvived: 4, DeathTick: 4, HighestRung: 2}
		if result.Score != wantScore {
			t.Errorf("arm %s score: got %+v, want %+v", result.Arm, result.Score, wantScore)
		}
		if len(result.Inputs) != 4 || len(result.ObservedEvents) != 3 {
			t.Errorf("arm %s observations: inputs=%d events=%+v", result.Arm, len(result.Inputs), result.ObservedEvents)
		}
	}
	if slices.Equal(match.Results[0].Inputs, match.Results[1].Inputs) {
		t.Fatal("the arena did not execute different controller inputs")
	}
	if !reflect.DeepEqual(scenario, before) {
		t.Fatal("a run mutated its scenario")
	}
	again, err := RunMatched(scenario, arms)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(match, again) {
		t.Fatal("identical fresh runs differ")
	}
}

func TestScoreUsesOnlyObservedDeathAndRungEvents(t *testing.T) {
	scenario := Scenario{
		Seed:      99,
		TickLimit: 5,
		Start: body.Mover{
			Pos: [3]float64{0, 100, 0},
		},
		Events: []WorldEvent{
			{Tick: 1, Kind: EventRung, Rung: 3},
			{Tick: 2, Kind: EventRung, Rung: 2},
			{Tick: 3, Kind: EventDeath},
			{Tick: 4, Kind: EventRung, Rung: 8},
		},
	}
	result, err := Run(scenario, "scripted", ControllerFunc(func() body.Input { return body.Input{} }))
	if err != nil {
		t.Fatal(err)
	}
	want := Score{TicksSurvived: 3, DeathTick: 3, HighestRung: 3}
	if result.Score != want {
		t.Fatalf("got %+v, want %+v", result.Score, want)
	}
	if len(result.ObservedEvents) != 3 || result.ObservedEvents[2].Kind != EventDeath {
		t.Fatalf("observed events: %+v", result.ObservedEvents)
	}

	surviving := Scenario{
		Seed:      100,
		TickLimit: 4,
		Events: []WorldEvent{
			{Tick: 2, Kind: EventRung, Rung: 4},
		},
	}
	result, err = Run(surviving, "scripted", ControllerFunc(func() body.Input { return body.Input{} }))
	if err != nil {
		t.Fatal(err)
	}
	want = Score{TicksSurvived: 4, DeathTick: 0, HighestRung: 4}
	if result.Score != want {
		t.Fatalf("survival got %+v, want %+v", result.Score, want)
	}

	noEvents := Scenario{
		Seed:      101,
		TickLimit: 2,
		Start: body.Mover{
			Pos: [3]float64{0, 100, 0},
		},
	}
	result, err = Run(noEvents, "scripted", ControllerFunc(func() body.Input { return body.Input{} }))
	if err != nil {
		t.Fatal(err)
	}
	want = Score{TicksSurvived: 2, DeathTick: 0, HighestRung: 0}
	if result.Score != want {
		t.Fatalf("position inferred a score: got %+v, want %+v", result.Score, want)
	}
}

func TestSyntheticWorldsAreIndependent(t *testing.T) {
	scenario := NewSyntheticScenario(3)
	first, err := NewSyntheticWorld(scenario)
	if err != nil {
		t.Fatal(err)
	}
	second, err := NewSyntheticWorld(scenario)
	if err != nil {
		t.Fatal(err)
	}
	key := [3]int{scenario.Blocks[0].X, scenario.Blocks[0].Y, scenario.Blocks[0].Z}
	original := second.At(key[0], key[1], key[2])
	first.blocks[key] = body.Block{}
	if got := second.At(key[0], key[1], key[2]); !reflect.DeepEqual(got, original) {
		t.Fatalf("worlds share block storage: got %+v, want %+v", got, original)
	}
}
