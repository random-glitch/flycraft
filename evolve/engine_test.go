package evolve

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"reflect"
	"testing"

	"github.com/random-glitch/flycraft/body"
	"github.com/random-glitch/flycraft/flyarena"
)

func zeroInputController() flyarena.FallibleController {
	return flyarena.FallibleControllerFunc(func() (body.Input, error) { return body.Input{}, nil })
}

func candidateLabels(candidates []Candidate) []string {
	labels := make([]string, len(candidates))
	for i, candidate := range candidates {
		labels[i] = candidate.Genome.Label
	}
	return labels
}

func TestParentSelectionUsesPracticeTiesAndRandomChoiceIsDeterministic(t *testing.T) {
	candidates := []Candidate{
		{Genome: fixtureGenome("candidate-b"), PracticeMean: 2, UnseenMean: 6},
		{Genome: fixtureGenome("candidate-a"), PracticeMean: 2, UnseenMean: 0},
		{Genome: fixtureGenome("candidate-c"), PracticeMean: 1, UnseenMean: 6},
		{Genome: fixtureGenome("candidate-d"), PracticeMean: 3, UnseenMean: 0},
	}
	originalOrder := candidateLabels(candidates)
	chosen, err := ChooseParents(candidates, 2, SelectByPractice, nil)
	requireNoError(t, err)
	if got, want := candidateLabels(chosen), []string{"candidate-d", "candidate-a"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("practice/label selection: got %v want %v", got, want)
	}
	if got := candidateLabels(candidates); !reflect.DeepEqual(got, originalOrder) {
		t.Fatalf("selection reordered input: got %v want %v", got, originalOrder)
	}
	first, err := ChooseParents(candidates, 2, SelectRandomParents, newRandom(44, 2))
	requireNoError(t, err)
	second, err := ChooseParents(candidates, 2, SelectRandomParents, newRandom(44, 2))
	requireNoError(t, err)
	if !reflect.DeepEqual(candidateLabels(first), candidateLabels(second)) {
		t.Fatalf("random choice is not deterministic: %v versus %v", candidateLabels(first), candidateLabels(second))
	}
	seen := make(map[string]bool)
	for _, candidate := range first {
		if seen[candidate.Genome.Label] {
			t.Fatalf("random parents are not distinct: %v", candidateLabels(first))
		}
		seen[candidate.Genome.Label] = true
	}
	for i := range candidates {
		candidates[i].PracticeMean = float64(10 - i)
		candidates[i].UnseenMean = float64(i)
	}
	independentOfScores, err := ChooseParents(candidates, 2, SelectRandomParents, newRandom(44, 2))
	requireNoError(t, err)
	if !reflect.DeepEqual(candidateLabels(first), candidateLabels(independentOfScores)) {
		t.Fatal("random-parent choice depended on practice or unseen scores")
	}
}

func TestEngineSavesMatchedGenerationsWinnersParentsAndLogs(t *testing.T) {
	manifest := fixtureManifest()
	engine, err := NewEngine(manifest, func(Settings, WorldSpec) (flyarena.FallibleController, error) {
		return zeroInputController(), nil
	}, true)
	requireNoError(t, err)
	report, err := engine.Run()
	requireNoError(t, err)
	if report.StopGeneration != 3 || report.StopReason != "generation-budget" {
		t.Fatalf("generation budget stop: %+v", report)
	}
	if !reflect.DeepEqual(report.Ancestor, DefaultAncestor()) {
		t.Fatalf("saved common ancestor differs: %+v", report.Ancestor)
	}
	arms := []struct {
		name string
		arm  ArmReport
	}{
		{"selection", report.Selection},
		{"random-parents", report.RandomParents},
	}
	for _, arm := range arms {
		if len(arm.arm.Generations) != 3 || len(arm.arm.Curve) != 3 || arm.arm.EvaluationCount != 15 || arm.arm.RunnerCalls != 15 {
			t.Errorf("%s report counts: %+v", arm.name, arm.arm)
		}
		for i, generation := range arm.arm.Generations {
			if generation.Number != i+1 || len(generation.Candidates) != 4 || len(generation.Parents) != 2 {
				t.Errorf("%s generation %d counts: %+v", arm.name, i+1, generation)
			}
			parentLabels := candidateLabels(generation.Parents)
			if parentLabels[0] == parentLabels[1] {
				t.Errorf("%s generation %d has duplicate parents: %v", arm.name, i+1, parentLabels)
			}
			currentLabels := make(map[string]bool)
			for _, candidate := range generation.Candidates {
				currentLabels[candidate.Genome.Label] = true
			}
			for _, parent := range generation.Parents {
				if !currentLabels[parent.Genome.Label] {
					t.Errorf("%s generation %d selected parent is not in its population: %s", arm.name, i+1, parent.Genome.Label)
				}
			}
			wantBest := fmt.Sprintf("g%03d-c001", i+1)
			if generation.Best.Genome.Label != wantBest || generation.Best.PracticeMean != 2 || generation.Best.UnseenMean != 2 || generation.UnseenMean != 2 {
				t.Errorf("%s generation %d best/tie: %+v", arm.name, i+1, generation.Best)
			}
			if len(generation.Best.MutationLog) != 3 || generation.Best.ParentLabel == "" || len(generation.Best.PracticeRuns) != 1 || len(generation.Best.UnseenRuns) != 1 {
				t.Errorf("%s generation %d incomplete saved winner: %+v", arm.name, i+1, generation.Best)
			}
			var saved Candidate
			found := false
			for _, candidate := range generation.Candidates {
				if candidate.Genome.Label == generation.Best.Genome.Label {
					saved = candidate
					found = true
				}
			}
			if !found || !reflect.DeepEqual(saved.Genome, generation.Best.Genome) || !reflect.DeepEqual(saved.MutationLog, generation.Best.MutationLog) || saved.ParentLabel != generation.Best.ParentLabel {
				t.Errorf("%s generation %d saved settings/log differ from population", arm.name, i+1)
			}
			if i > 0 {
				counts := make(map[string]int)
				for _, candidate := range generation.Candidates {
					counts[candidate.ParentLabel]++
					if len(candidate.MutationLog) != 3 {
						t.Errorf("%s generation %d child has %d mutations", arm.name, i+1, len(candidate.MutationLog))
					}
				}
				for _, parent := range arm.arm.Generations[i-1].Parents {
					if counts[parent.Genome.Label] != 2 {
						t.Errorf("%s generation %d parent %s has %d children", arm.name, i+1, parent.Genome.Label, counts[parent.Genome.Label])
					}
				}
			}
		}
		if arm.name == "selection" {
			for i, generation := range arm.arm.Generations {
				want := []string{fmt.Sprintf("g%03d-c001", i+1), fmt.Sprintf("g%03d-c002", i+1)}
				if got := candidateLabels(generation.Parents); !reflect.DeepEqual(got, want) {
					t.Errorf("selection generation %d parents: got %v want %v", i+1, got, want)
				}
			}
		}
	}
}

func TestFlat30StopsBothArmsAndWritesCompleteCSV(t *testing.T) {
	manifest := fixtureManifest()
	manifest.Population = 1
	manifest.ParentCount = 1
	manifest.ChildrenPerParent = 1
	manifest.MaxGenerations = 100
	engine, err := NewEngine(manifest, func(Settings, WorldSpec) (flyarena.FallibleController, error) {
		return zeroInputController(), nil
	}, true)
	requireNoError(t, err)
	report, err := engine.Run()
	requireNoError(t, err)
	if report.StopGeneration != 30 || report.StopReason != "flat-30" || report.StopArm != "both" {
		t.Fatalf("flat stop: generation=%d reason=%q arm=%q", report.StopGeneration, report.StopReason, report.StopArm)
	}
	if len(report.Selection.Curve) != 30 || len(report.RandomParents.Curve) != 30 || report.Selection.EvaluationCount != 60 || report.RandomParents.EvaluationCount != 60 || report.Selection.RunnerCalls != 60 || report.RandomParents.RunnerCalls != 60 {
		t.Fatalf("matched flat-stop counts: selection=%+v random=%+v", report.Selection, report.RandomParents)
	}
	for i := 0; i < 30; i++ {
		if report.Selection.Curve[i].Generation != i+1 || report.RandomParents.Curve[i].Generation != i+1 || report.Selection.Curve[i].UnseenMean != 2 || report.RandomParents.Curve[i].UnseenMean != 2 {
			t.Fatalf("curve point %d: selection=%+v random=%+v", i, report.Selection.Curve[i], report.RandomParents.Curve[i])
		}
	}
	var output bytes.Buffer
	requireNoError(t, report.WriteCSV(&output))
	rows, err := csv.NewReader(&output).ReadAll()
	requireNoError(t, err)
	if len(rows) != 31 || rows[0][0] != "generation" || rows[1][0] != "1" || rows[30][0] != "30" {
		t.Fatalf("CSV does not contain header plus every generation: %d rows", len(rows))
	}
	for i := 1; i < len(rows); i++ {
		if rows[i][1] != "2" || rows[i][2] != "2" {
			t.Fatalf("CSV curve row %d: %v", i, rows[i])
		}
	}
}

func TestMatchedEarlyStopKeepsRegressionAndEqualEvaluationCounts(t *testing.T) {
	manifest := fixtureManifest()
	manifest.Population = 1
	manifest.ParentCount = 1
	manifest.ChildrenPerParent = 1
	manifest.MaxGenerations = 100
	calls := 0
	engine, err := NewEngine(manifest, func(Settings, WorldSpec) (flyarena.FallibleController, error) {
		calls++
		if calls == 8 {
			return flyarena.FallibleControllerFunc(func() (body.Input, error) {
				return body.Input{}, errors.New("made-up random-unseen cut")
			}), nil
		}
		return zeroInputController(), nil
	}, true)
	requireNoError(t, err)
	report, err := engine.Run()
	requireNoError(t, err)
	if report.StopGeneration != 30 || report.StopReason != "flat-30" || report.StopArm != "selection" {
		t.Fatalf("matched early stop: %+v", report)
	}
	if report.Selection.StopReason != "flat-30" || report.RandomParents.StopReason != "matched-early-stop" {
		t.Fatalf("arm stop reasons: selection=%q random=%q", report.Selection.StopReason, report.RandomParents.StopReason)
	}
	if len(report.Selection.Curve) != 30 || len(report.RandomParents.Curve) != 30 || report.Selection.EvaluationCount != report.RandomParents.EvaluationCount || report.Selection.RunnerCalls != report.RandomParents.RunnerCalls {
		t.Fatalf("arms were not matched: selection=%+v random=%+v", report.Selection, report.RandomParents)
	}
	if report.RandomParents.Curve[0].UnseenMean != 2 || report.RandomParents.Curve[1].UnseenMean != 0 || report.RandomParents.Curve[2].UnseenMean != 2 {
		t.Fatalf("regression was not preserved: %+v", report.RandomParents.Curve[:3])
	}
}

func TestFlat30IsStrictAndUsesOnlyLatestThirty(t *testing.T) {
	points := make([]CurvePoint, 30)
	for i := range points {
		points[i].UnseenMean = 2
	}
	if Flat30(points[:29]) {
		t.Fatal("29 identical scores triggered flat-30")
	}
	if !Flat30(points) {
		t.Fatal("30 identical scores did not trigger flat-30")
	}
	points[14].UnseenMean = 1
	if Flat30(points) {
		t.Fatal("a regression inside the window was ignored")
	}
	points[14].UnseenMean = 2 + 1e-12
	if Flat30(points) {
		t.Fatal("approximately equal scores were treated as strictly identical")
	}
	points[14].UnseenMean = 2
	points = append([]CurvePoint{{UnseenMean: 0}}, points...)
	points[15].UnseenMean = 2
	if !Flat30(points) {
		t.Fatal("latest 30 identical scores did not trigger after an older regression")
	}
}

func TestInvalidCandidateIsAFailedEvaluation(t *testing.T) {
	manifest := fixtureManifest()
	engine := &Engine{manifest: manifest}
	engine.factory = func(Settings, WorldSpec) (flyarena.FallibleController, error) {
		t.Fatal("invalid candidate called the external factory")
		return nil, nil
	}
	genome := fixtureGenome("invalid-evaluation")
	genome.Valid = false
	genome.InvalidReason = "made-up invalid child"
	outcome, called := engine.runOne(genome, manifest.PracticeWorlds[0], "fixture")
	if !called || !outcome.Failed || outcome.Completed || outcome.PrimaryScore != 0 || outcome.Failure == "" {
		t.Fatalf("invalid candidate outcome: called=%v outcome=%+v", called, outcome)
	}
	if summary := Summarize([]RunOutcome{outcome}); summary.Denominator != 1 || summary.Mean != 0 || summary.Failed != 1 {
		t.Fatalf("invalid candidate denominator: %+v", summary)
	}
}

func TestValidMarkedInvalidCandidateFailsBeforeFactory(t *testing.T) {
	manifest := fixtureManifest()
	engine := &Engine{manifest: manifest}
	engine.factory = func(Settings, WorldSpec) (flyarena.FallibleController, error) {
		t.Fatal("valid-marked invalid candidate called the external factory")
		return nil, nil
	}
	genome := syntheticDegreeGenome(5, 4)
	genome.Label = "valid-marked-invalid-evaluation"
	outcome, called := engine.runOne(genome, manifest.PracticeWorlds[0], "fixture")
	if called || outcome.RunnerCalled || !outcome.Failed || outcome.Completed || outcome.PrimaryScore != 0 || outcome.Failure == "" {
		t.Fatalf("valid-marked invalid outcome: called=%v outcome=%+v", called, outcome)
	}
	if summary := Summarize([]RunOutcome{outcome}); summary.Denominator != 1 || summary.Mean != 0 || summary.Failed != 1 {
		t.Fatalf("valid-marked invalid denominator: %+v", summary)
	}
}
