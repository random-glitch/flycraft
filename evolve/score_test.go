package evolve

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/random-glitch/flycraft/body"
	"github.com/random-glitch/flycraft/flyarena"
)

func TestSummaryKeepsFailuresInDenominatorAndSeparatesPartialData(t *testing.T) {
	runs := []RunOutcome{
		{Completed: true, PrimaryScore: 4, PartialRung: 4},
		{Completed: false, Failed: true, Cut: true, PrimaryScore: 0, PartialRung: 5, Failure: "made-up cut"},
		{Completed: true, PrimaryScore: 2, PartialRung: 2},
	}
	summary := Summarize(runs)
	if summary.Denominator != 3 || summary.Completed != 2 || summary.Failed != 1 || summary.Cut != 1 {
		t.Fatalf("summary counts: %+v", summary)
	}
	if summary.PrimaryTotal != 6 || summary.PartialRungTotal != 11 || summary.Mean != 2 {
		t.Fatalf("summary scores: %+v", summary)
	}
}

func TestSummaryIgnoresInconsistentFailedPrimaryAndClonePreservesEmptySlices(t *testing.T) {
	summary := Summarize([]RunOutcome{{Completed: false, Failed: true, Cut: true, PrimaryScore: 6, PartialRung: 6}})
	if summary.Denominator != 1 || summary.PrimaryTotal != 0 || summary.Mean != 0 || summary.PartialRungTotal != 6 {
		t.Fatalf("failed primary was not forced to zero: %+v", summary)
	}
	result := flyarena.Result{Inputs: []body.Input{}, ScheduledEvents: []flyarena.WorldEvent{}, ObservedEvents: []flyarena.WorldEvent{}}
	cloned := cloneArenaResult(result)
	if cloned.Inputs == nil || cloned.ScheduledEvents == nil || cloned.ObservedEvents == nil {
		t.Fatal("cloning turned an empty readback slice into nil")
	}
	manifest := Manifest{PracticeWorlds: []WorldSpec{{Name: "empty-fixture", Events: []flyarena.WorldEvent{}}}}
	if manifest.Clone().PracticeWorlds[0].Events == nil {
		t.Fatal("cloning turned an empty world schedule into the synthetic default")
	}
	genome := fixtureGenome("empty-links")
	genome.GrownLinks = []GrownLink{}
	if genome.Clone().GrownLinks == nil {
		t.Fatal("cloning turned an empty grown-link set into nil")
	}
}

func TestTrackedPracticeRunnerExactTickScoreAndReadback(t *testing.T) {
	manifest := fixtureManifest()
	world := manifest.PracticeWorlds[0]
	genome := fixtureGenome("readback-fixture")
	engine := &Engine{manifest: manifest}
	engine.factory = func(settings Settings, gotWorld WorldSpec) (flyarena.FallibleController, error) {
		if settings.Genome.Label != genome.Label || gotWorld.Name != world.Name || gotWorld.Seed != world.Seed {
			t.Fatalf("factory received wrong settings/world: %+v %+v", settings, gotWorld)
		}
		return flyarena.FallibleControllerFunc(func() (body.Input, error) {
			return body.Input{Forward: 1, Yaw: 90}, nil
		}), nil
	}
	outcome, called := engine.runOne(genome, world, "fixture")
	if !called || !outcome.Completed || outcome.Failed || outcome.Cut || outcome.Failure != "" {
		t.Fatalf("run status: called=%v outcome=%+v", called, outcome)
	}
	if outcome.PrimaryScore != 2 || outcome.PartialRung != 2 || outcome.Result.Score.TicksSurvived != 4 || outcome.Result.Score.DeathTick != 4 || outcome.Result.Score.HighestRung != 2 {
		t.Fatalf("death/rung score: %+v", outcome)
	}
	if len(outcome.Result.Inputs) != 4 || len(outcome.Result.ObservedEvents) != 3 || len(outcome.Result.ScheduledEvents) != 4 {
		t.Fatalf("readback lengths: inputs=%d observed=%d scheduled=%d", len(outcome.Result.Inputs), len(outcome.Result.ObservedEvents), len(outcome.Result.ScheduledEvents))
	}
	scenario := scenarioForWorld(manifest, world)
	expected, err := flyarena.RunChecked(scenario, "fixture/readback-fixture", flyarena.FallibleControllerFunc(func() (body.Input, error) {
		return body.Input{Forward: 1, Yaw: 90}, nil
	}))
	requireNoError(t, err)
	if !reflect.DeepEqual(outcome.Result, expected) {
		t.Fatalf("tracked runner readback differs:\ngot  %+v\nwant %+v", outcome.Result, expected)
	}
}

func TestCutRunHasZeroPrimaryAndRetainedPartialRung(t *testing.T) {
	manifest := fixtureManifest()
	engine := &Engine{manifest: manifest}
	calls := 0
	engine.factory = func(Settings, WorldSpec) (flyarena.FallibleController, error) {
		return flyarena.FallibleControllerFunc(func() (body.Input, error) {
			calls++
			if calls == 3 {
				return body.Input{Forward: 1}, errors.New("made-up controller cut")
			}
			return body.Input{}, nil
		}), nil
	}
	outcome, called := engine.runOne(fixtureGenome("cut-fixture"), manifest.PracticeWorlds[0], "fixture")
	if !called || outcome.Completed || !outcome.Failed || !outcome.Cut || outcome.PrimaryScore != 0 || outcome.PartialRung != 2 {
		t.Fatalf("cut outcome: called=%v outcome=%+v", called, outcome)
	}
	if outcome.Result.Score.TicksSurvived != 2 || outcome.Result.Score.HighestRung != 2 || !strings.Contains(outcome.Failure, "made-up controller cut") {
		t.Fatalf("cut readback/failure: %+v", outcome)
	}
	summary := Summarize([]RunOutcome{outcome, {Completed: true, PrimaryScore: 4, PartialRung: 4}})
	if summary.Denominator != 2 || summary.Failed != 1 || summary.PrimaryTotal != 4 || summary.Mean != 2 {
		t.Fatalf("cut was dropped or scored as completed: %+v", summary)
	}
}

func TestEveryWorldRemainsInFailureDenominator(t *testing.T) {
	manifest := fixtureManifest()
	worlds := []WorldSpec{
		{Name: "fixture-bad", Seed: 1002, Events: fixtureEvents()},
		{Name: "fixture-good", Seed: 1003, Events: fixtureEvents()},
	}
	engine := &Engine{manifest: manifest}
	engine.factory = func(_ Settings, world WorldSpec) (flyarena.FallibleController, error) {
		if world.Name == "fixture-bad" {
			return nil, errors.New("made-up world setup failure")
		}
		return flyarena.FallibleControllerFunc(func() (body.Input, error) { return body.Input{}, nil }), nil
	}
	runs, calls := engine.evaluateWorlds(fixtureGenome("denominator-fixture"), worlds, "fixture")
	if len(runs) != 2 || calls != 1 {
		t.Fatalf("world evaluations: runs=%d runner calls=%d", len(runs), calls)
	}
	summary := Summarize(runs)
	if summary.Denominator != 2 || summary.Failed != 1 || summary.PrimaryTotal != 2 || summary.Mean != 1 {
		t.Fatalf("all-world denominator: %+v runs=%+v", summary, runs)
	}
	if runs[0].PrimaryScore != 0 || runs[0].Failure == "" || runs[0].Cut || runs[0].RunnerCalled || !runs[1].Completed || runs[1].PrimaryScore != 2 {
		t.Fatalf("failure/success outcomes: %+v", runs)
	}
}
