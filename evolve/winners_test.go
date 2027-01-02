package evolve

import (
	"bytes"
	"encoding/json"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func winnerGeneric(t *testing.T, data []byte) map[string]any {
	t.Helper()
	var value map[string]any
	if err := json.Unmarshal(data, &value); err != nil {
		t.Fatal(err)
	}
	return value
}

func winnerGenericJSON(t *testing.T, value map[string]any) []byte {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func winnerGenericGeneration(root map[string]any, arm, generation int) map[string]any {
	arms := root["arms"].([]any)
	generations := arms[arm].(map[string]any)["generations"].([]any)
	return generations[generation-1].(map[string]any)
}

func winnerGenericBest(root map[string]any, arm, generation int) map[string]any {
	return winnerGenericGeneration(root, arm, generation)["best"].(map[string]any)
}

func winnerMutationEvents(best WinnerBest) []MutationEvent {
	events := make([]MutationEvent, len(best.MutationLog))
	for index, event := range best.MutationLog {
		events[index] = MutationEvent{
			Field: MutationField(event.Field), LinkID: event.LinkID, Before: event.Before, After: event.After,
			Delta: event.Delta, AppliedDelta: event.AppliedDelta, CategoryBefore: event.CategoryBefore,
			CategoryAfter: event.CategoryAfter, BeforeInt: event.BeforeInt, AfterInt: event.AfterInt,
			IntDelta: event.IntDelta, AppliedIntDelta: event.AppliedIntDelta,
		}
	}
	return events
}

func TestWinnerExportExactGenerationsOneAndThree(t *testing.T) {
	report := MadeUpWinnerReport()
	data, err := MarshalWinnerJSON(report)
	requireNoError(t, err)
	parsed, err := ParseWinnerJSON(data)
	requireNoError(t, err)
	if len(parsed.Arms) != 2 || len(parsed.Arms[0].Generations) != 3 || len(parsed.Arms[1].Generations) != 3 {
		t.Fatalf("unexpected winner shape: %+v", parsed)
	}
	for armIndex, source := range []ArmReport{report.Selection, report.RandomParents} {
		for _, generationNumber := range []int{1, 3} {
			want := source.Generations[generationNumber-1]
			got := parsed.Arms[armIndex].Generations[generationNumber-1]
			if got.Generation != generationNumber || got.Best.ParentLabel != want.Best.ParentLabel {
				t.Fatalf("generation/parent mismatch at arm %d generation %d: %+v", armIndex, generationNumber, got)
			}
			if !reflect.DeepEqual(got.Best.Genome.goGenome(), want.Best.Genome) {
				t.Fatalf("genome mismatch at arm %d generation %d:\ngot  %+v\nwant %+v", armIndex, generationNumber, got.Best.Genome.goGenome(), want.Best.Genome)
			}
			if !reflect.DeepEqual(winnerMutationEvents(got.Best), want.Best.MutationLog) {
				t.Fatalf("mutation mismatch at arm %d generation %d", armIndex, generationNumber)
			}
			if got.Best.PracticeMean != want.Best.PracticeMean || got.Best.UnseenMean != want.Best.UnseenMean {
				t.Fatalf("mean mismatch at arm %d generation %d", armIndex, generationNumber)
			}
			practice := Summarize(want.Best.PracticeRuns)
			unseen := Summarize(want.Best.UnseenRuns)
			if got.Best.PracticeOutcomes.Total != practice.Denominator || got.Best.PracticeOutcomes.Completed != practice.Completed || got.Best.PracticeOutcomes.Failed != practice.Failed || got.Best.PracticeOutcomes.Cut != practice.Cut ||
				got.Best.UnseenOutcomes.Total != unseen.Denominator || got.Best.UnseenOutcomes.Completed != unseen.Completed || got.Best.UnseenOutcomes.Failed != unseen.Failed || got.Best.UnseenOutcomes.Cut != unseen.Cut {
				t.Fatalf("outcome counts mismatch at arm %d generation %d: %+v", armIndex, generationNumber, got.Best)
			}
		}
	}
}

func TestWinnerExportPreservesAlignedGenerationGaps(t *testing.T) {
	report := MadeUpWinnerReport()
	report.Selection.Generations = []Generation{report.Selection.Generations[0], report.Selection.Generations[2]}
	report.RandomParents.Generations = []Generation{report.RandomParents.Generations[0], report.RandomParents.Generations[2]}
	data, err := MarshalWinnerJSON(report)
	requireNoError(t, err)
	parsed, err := ParseWinnerJSON(data)
	requireNoError(t, err)
	for _, arm := range parsed.Arms {
		if len(arm.Generations) != 2 || arm.Generations[0].Generation != 1 || arm.Generations[1].Generation != 3 {
			t.Fatalf("generation numbers were not preserved for arm %s: %+v", arm.Arm, arm.Generations)
		}
	}
}

func TestWinnerJSONCheckpointRoundTrip(t *testing.T) {
	manifest := fixtureManifest()
	manifest.MaxGenerations = 3
	path := t.TempDir() + "/winner-checkpoint.json"
	engine, err := NewEngine(manifest, checkpointTestFactory(nil), true)
	requireNoError(t, err)
	report, err := engine.RunWithCheckpoint(path)
	requireNoError(t, err)
	before, err := MarshalWinnerJSON(report)
	requireNoError(t, err)
	checkpoint, err := LoadCheckpoint(path)
	requireNoError(t, err)
	after, err := MarshalWinnerJSON(checkpoint.Report())
	requireNoError(t, err)
	if !bytes.Equal(before, after) {
		t.Fatal("checkpoint save/load changed winner JSON")
	}
	want, err := ParseWinnerJSON(after)
	requireNoError(t, err)
	got := readWinnerJSONWithJavaScript(t, after)
	if !reflect.DeepEqual(got, want) {
		t.Fatal("checkpoint winner JSON differs after JavaScript reading")
	}
}

func TestWinnerJSONGoReaderRejectsMalformedInputAtomically(t *testing.T) {
	valid, err := MadeUpWinnerJSON()
	requireNoError(t, err)
	unknown := winnerGeneric(t, valid)
	unknown["unexpected"] = true
	missing := winnerGeneric(t, valid)
	delete(missing, "arms")
	duplicate := winnerGeneric(t, valid)
	winnerGenericGeneration(duplicate, 0, 2)["generation"] = 1
	misaligned := winnerGeneric(t, valid)
	winnerGenericGeneration(misaligned, 1, 2)["generation"] = 3
	invalidGenome := winnerGeneric(t, valid)
	winnerGenericBest(invalidGenome, 0, 1)["genome"].(map[string]any)["appetite"] = 2
	invalidMutation := winnerGeneric(t, valid)
	winnerGenericBest(invalidMutation, 0, 1)["mutation_log"].([]any)[0].(map[string]any)["field"] = "not-a-field"
	badCounts := winnerGeneric(t, valid)
	outcomes := winnerGenericBest(badCounts, 0, 1)["practice_outcomes"].(map[string]any)
	outcomes["completed"] = outcomes["total"].(float64) + 1
	unknownNested := winnerGeneric(t, valid)
	winnerGenericBest(unknownNested, 0, 1)["genome"].(map[string]any)["unexpected"] = true
	missingNested := winnerGeneric(t, valid)
	delete(winnerGenericBest(missingNested, 0, 1)["genome"].(map[string]any), "learning")
	longLabel := winnerGeneric(t, valid)
	winnerGenericBest(longLabel, 0, 1)["genome"].(map[string]any)["label"] = strings.Repeat("x", MaxWinnerLabelBytes+1)
	overEvents := winnerGeneric(t, valid)
	best := winnerGenericBest(overEvents, 0, 1)
	events := best["mutation_log"].([]any)
	for len(events) <= MaxWinnerMutationEvents {
		events = append(events, events[0])
	}
	best["mutation_log"] = events
	trailing := append(append([]byte(nil), valid...), []byte(`{}`)...)
	trailingWhitespace := append(append([]byte(nil), valid...), '\n')
	nonFinite := bytes.Replace(valid, []byte(`"appetite":0.1`), []byte(`"appetite":1e400`), 1)
	overflow := bytes.Replace(valid, []byte(`"generation":1`), []byte(`"generation":9007199254740992`), 1)
	duplicateField := bytes.Replace(valid, []byte(`"version":1`), []byte(`"version":1,"version":1`), 1)
	unsafeFraction := bytes.Replace(valid, []byte(`"appetite":0.1`), []byte(`"appetite":9007199254740991.1`), 1)
	nullWithWhitespace := bytes.Replace(valid, []byte(`"learning":0.1`), []byte(`"learning": null `), 1)
	inputs := map[string][]byte{
		"unknown":               winnerGenericJSON(t, unknown),
		"missing":               winnerGenericJSON(t, missing),
		"trailing":              trailing,
		"trailing whitespace":   trailingWhitespace,
		"non-finite":            nonFinite,
		"overflow":              overflow,
		"duplicate field":       duplicateField,
		"unsafe fraction":       unsafeFraction,
		"null with whitespace":  nullWithWhitespace,
		"duplicate generation":  winnerGenericJSON(t, duplicate),
		"misaligned generation": winnerGenericJSON(t, misaligned),
		"invalid genome":        winnerGenericJSON(t, invalidGenome),
		"invalid mutation":      winnerGenericJSON(t, invalidMutation),
		"malformed counts":      winnerGenericJSON(t, badCounts),
		"unknown nested":        winnerGenericJSON(t, unknownNested),
		"missing nested":        winnerGenericJSON(t, missingNested),
		"long label":            winnerGenericJSON(t, longLabel),
		"over events":           winnerGenericJSON(t, overEvents),
		"over bytes":            bytes.Repeat([]byte("x"), MaxWinnerJSONBytes+1),
	}
	for name, input := range inputs {
		t.Run(name, func(t *testing.T) {
			parsed, err := ParseWinnerJSON(input)
			if err == nil {
				t.Fatal("accepted malformed winner JSON")
			}
			if parsed != nil {
				t.Fatal("rejected input returned a partial export")
			}
		})
	}
}

func TestWinnerExportRejectsExcessiveJSONBytes(t *testing.T) {
	links := make([]GrownLink, MaxWinnerLinks)
	for index := range links {
		links[index] = GrownLink{LinkID: index + 1, Source: "bounded-source-" + strconv.Itoa(index), Destination: "bounded-destination-" + strconv.Itoa(index), Strength: 1}
	}
	genome := fixtureGenome("bounded-winner")
	genome.GrownLinks = links
	genome.Boundary.LifetimeNewLinks = len(links)
	genome.Boundary.PresentNewLinks = len(links)
	candidate := Candidate{Genome: genome, ParentLabel: "bounded-parent"}
	report := &Report{}
	report.Selection.Generations = make([]Generation, 16)
	report.RandomParents.Generations = make([]Generation, 16)
	for index := range report.Selection.Generations {
		report.Selection.Generations[index] = Generation{Number: index + 1, Best: candidate}
		report.RandomParents.Generations[index] = Generation{Number: index + 1, Best: candidate}
	}
	_, err := MarshalWinnerJSON(report)
	if err == nil {
		t.Fatal("accepted winner JSON above the byte bound")
	}
	if !strings.Contains(err.Error(), "winner JSON exceeds") {
		t.Fatalf("expected byte-bound rejection, got %v", err)
	}
}

func TestWinnerExportRowAndLinkBounds(t *testing.T) {
	export, err := makeWinnerExport(MadeUpWinnerReport())
	requireNoError(t, err)
	best := export.Arms[0].Generations[0].Best
	generations := make([]WinnerGeneration, MaxWinnerRows+1)
	for index := range generations {
		generations[index] = WinnerGeneration{Generation: index + 1, Best: best}
	}
	export.Arms[0].Generations = generations
	export.Arms[1].Generations = append([]WinnerGeneration(nil), generations...)
	if err := validateWinnerExport(export); err == nil {
		t.Fatal("accepted too many generation rows")
	}
	if err := validateWinnerGenome(syntheticTotalGenome(MaxWinnerLinks + 1)); err == nil {
		t.Fatal("accepted too many grown links")
	}
}

func TestGoExporterJSONReadByJavaScript(t *testing.T) {
	data, err := MadeUpWinnerJSON()
	requireNoError(t, err)
	readerPath, err := filepath.Abs("../flyview/winners.js")
	requireNoError(t, err)
	script := "const fs=require('node:fs');const api=require(" + strconv.Quote(readerPath) + ");process.stdout.write(JSON.stringify(api.parseWinnerJSON(fs.readFileSync(0,'utf8'))));"
	command := exec.Command("node", "-e", script)
	command.Stdin = bytes.NewReader(data)
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("JavaScript reader failed: %v: %s", err, output)
	}
	var fromJavaScript WinnerExport
	requireNoError(t, json.Unmarshal(output, &fromJavaScript))
	want, err := ParseWinnerJSON(data)
	requireNoError(t, err)
	if !reflect.DeepEqual(&fromJavaScript, want) {
		t.Fatal("Go exporter and JavaScript reader disagree")
	}
}

func readWinnerJSONWithJavaScript(t *testing.T, data []byte) *WinnerExport {
	t.Helper()
	readerPath, err := filepath.Abs("../flyview/winners.js")
	requireNoError(t, err)
	script := "const fs=require('node:fs');const api=require(" + strconv.Quote(readerPath) + ");process.stdout.write(JSON.stringify(api.parseWinnerJSON(fs.readFileSync(0,'utf8'))));"
	command := exec.Command("node", "-e", script)
	command.Stdin = bytes.NewReader(data)
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("JavaScript reader failed: %v: %s", err, output)
	}
	var parsed WinnerExport
	requireNoError(t, json.Unmarshal(output, &parsed))
	return &parsed
}

func TestGoExporterInvalidSavedBestReadByJavaScript(t *testing.T) {
	report := MadeUpWinnerReport()
	best := &report.Selection.Generations[0].Best
	best.Genome.Valid = false
	best.Genome.InvalidReason = "retained invalid saved genome"
	best.Genome.Appetite = 2
	best.Genome.RewardCategory = "invalid-saved-category"
	best.Genome.Boundary.AddedNeurons = -2
	best.Genome.Boundary.PresentNeurons = -3
	best.Genome.Boundary.MaxAddedNeurons = -4
	best.Genome.Boundary.LifetimeNewLinks = -5
	best.Genome.Boundary.PresentNewLinks = -6
	best.Genome.GrownLinks[0].LinkID = -7
	best.Genome.GrownLinks[0].Strength = -3
	data, err := MarshalWinnerJSON(report)
	requireNoError(t, err)
	want, err := ParseWinnerJSON(data)
	requireNoError(t, err)
	got := readWinnerJSONWithJavaScript(t, data)
	if !reflect.DeepEqual(got, want) {
		t.Fatal("Go invalid saved best and JavaScript reader disagree")
	}
}

func TestWinnerJSONRejectsUnpairedSurrogate(t *testing.T) {
	valid, err := MadeUpWinnerJSON()
	requireNoError(t, err)
	malformed := bytes.Replace(valid, []byte(`"label":"made-up-g001-selection"`), []byte(`"label":"\ud800"`), 1)
	if bytes.Equal(malformed, valid) {
		t.Fatal("Unicode regression fixture did not change")
	}
	parsed, err := ParseWinnerJSON(malformed)
	if err == nil {
		t.Fatal("accepted an unpaired UTF-16 surrogate")
	}
	if parsed != nil {
		t.Fatal("rejected Unicode input returned a partial export")
	}
}

func TestWinnerOutcomeCutCannotExceedFailed(t *testing.T) {
	valid, err := MadeUpWinnerJSON()
	requireNoError(t, err)
	bad := winnerGeneric(t, valid)
	outcomes := winnerGenericBest(bad, 0, 1)["practice_outcomes"].(map[string]any)
	outcomes["total"] = 1
	outcomes["completed"] = 1
	outcomes["failed"] = 0
	outcomes["cut"] = 1
	parsed, err := ParseWinnerJSON(winnerGenericJSON(t, bad))
	if err == nil {
		t.Fatal("accepted cut outcomes exceeding failed outcomes")
	}
	if parsed != nil {
		t.Fatal("rejected outcome counts returned a partial export")
	}
}

func TestWinnerJSONNumberSafety(t *testing.T) {
	valid, err := MadeUpWinnerJSON()
	requireNoError(t, err)
	tests := []struct {
		raw   string
		valid bool
	}{
		{raw: "9007199254740991", valid: true},
		{raw: "9007199254740991.0", valid: true},
		{raw: "9007199254740990.9", valid: true},
		{raw: "1e-320", valid: true},
		{raw: "9007199254740991.1", valid: false},
		{raw: "9007199254740991.0000000000000001", valid: false},
		{raw: "9007199254740992", valid: false},
		{raw: "1e-4000", valid: false},
		{raw: "1e400", valid: false},
	}
	for _, test := range tests {
		t.Run(test.raw, func(t *testing.T) {
			input := bytes.Replace(valid, []byte(`"practice_mean":0.5`), []byte(`"practice_mean":`+test.raw), 1)
			if bytes.Equal(input, valid) {
				t.Fatal("number regression fixture did not change")
			}
			parsed, err := ParseWinnerJSON(input)
			if test.valid && err != nil {
				t.Fatalf("rejected safe number %s: %v", test.raw, err)
			}
			if !test.valid && err == nil {
				t.Fatalf("accepted unsafe number %s", test.raw)
			}
			if !test.valid && parsed != nil {
				t.Fatal("rejected number returned a partial export")
			}
		})
	}
}

func winnerMutationReport(candidate Candidate) *Report {
	report := &Report{}
	report.Selection.Generations = []Generation{{Number: 1, Best: candidate}}
	report.RandomParents.Generations = []Generation{{Number: 1, Best: candidate}}
	return report
}

func TestWinnerJSONInvalidEngineGenomeCheckpointRoundTrip(t *testing.T) {
	manifest := fixtureManifest()
	manifest.MaxGenerations = 1
	ancestor := withFixtureLinks(fixtureGenome("invalid-engine-ancestor"), fixtureLink(-7, -3))
	ancestor.Valid = false
	ancestor.InvalidReason = "made-up invalid engine ancestor"
	ancestor.Appetite = 2
	ancestor.Learning = 2
	ancestor.ForgettingRecovery = 2
	ancestor.RewardCategory = "invalid-engine-category"
	ancestor.RewardMagnitude = 2
	ancestor.GrowthProbability = 2
	ancestor.GrowthRate = 2
	ancestor.Boundary.AddedNeurons = -2
	ancestor.Boundary.PresentNeurons = -3
	ancestor.Boundary.MaxAddedNeurons = -4
	ancestor.Boundary.LifetimeNewLinks = -5
	ancestor.Boundary.PresentNewLinks = -6
	path := filepath.Join(t.TempDir(), "invalid-winner-checkpoint.json")
	engine, err := NewEngineWithAncestor(manifest, checkpointTestFactory(nil), true, ancestor)
	requireNoError(t, err)
	_, err = engine.RunWithCheckpoint(path)
	requireNoError(t, err)
	checkpoint, err := LoadCheckpoint(path)
	requireNoError(t, err)
	report := checkpoint.Report()
	best := report.Selection.Generations[0].Best
	if best.Genome.Valid {
		t.Fatal("invalid engine ancestor produced a valid saved best")
	}
	if best.Genome.Boundary.AddedNeurons != -2 || best.Genome.Boundary.PresentNeurons != -3 || best.Genome.Boundary.MaxAddedNeurons != -4 || best.Genome.Boundary.LifetimeNewLinks != -5 || best.Genome.Boundary.PresentNewLinks != -6 {
		t.Fatalf("engine did not preserve invalid boundaries: %+v", best.Genome.Boundary)
	}
	invalidScalar := false
	for _, value := range []float64{best.Genome.Appetite, best.Genome.Learning, best.Genome.ForgettingRecovery, best.Genome.RewardMagnitude, best.Genome.GrowthProbability, best.Genome.GrowthRate} {
		if value < 0 || value > 1 {
			invalidScalar = true
		}
	}
	if !invalidScalar {
		t.Fatal("engine best did not retain an out-of-range invalid scalar")
	}
	if len(best.Genome.GrownLinks) != 1 || best.Genome.GrownLinks[0].LinkID != -7 {
		t.Fatalf("engine did not preserve the invalid grown link: %+v", best.Genome.GrownLinks)
	}
	data, err := MarshalWinnerJSON(report)
	requireNoError(t, err)
	want, err := ParseWinnerJSON(data)
	requireNoError(t, err)
	got := readWinnerJSONWithJavaScript(t, data)
	if !reflect.DeepEqual(got, want) {
		t.Fatal("invalid engine checkpoint winner JSON differs after JavaScript reading")
	}
}

func TestWinnerMutationLogsFromValidAndInvalidParents(t *testing.T) {
	invalidScalarParent := fixtureGenome("invalid-scalar-parent")
	invalidScalarParent.Valid = false
	invalidScalarParent.InvalidReason = "made-up invalid scalar parent"
	invalidScalarParent.Appetite = 2
	invalidScalarParent.Boundary.AddedNeurons = -1
	invalidCategoryParent := fixtureGenome("invalid-category-parent")
	invalidCategoryParent.Valid = false
	invalidCategoryParent.InvalidReason = "made-up invalid category parent"
	invalidCategoryParent.RewardCategory = "invalid-category"
	invalidLinkParent := withFixtureLinks(fixtureGenome("invalid-link-parent"), fixtureLink(-7, -3))
	invalidLinkParent.Valid = false
	invalidLinkParent.InvalidReason = "made-up invalid link parent"
	invalidLinkParent.Appetite = 2
	invalidLinkParent.Boundary.AddedNeurons = -1
	tests := []struct {
		name   string
		parent Genome
		rng    *scriptedMutationRandom
		field  MutationField
		valid  bool
	}{
		{name: "valid scalar", parent: fixtureGenome("valid-scalar-parent"), rng: &scriptedMutationRandom{ints: []int{0}, floats: []float64{1}}, field: MutationAppetite, valid: true},
		{name: "invalid scalar", parent: invalidScalarParent, rng: &scriptedMutationRandom{ints: []int{0}, floats: []float64{1}}, field: MutationAppetite, valid: false},
		{name: "valid category", parent: fixtureGenome("valid-category-parent"), rng: &scriptedMutationRandom{ints: []int{3, 1}}, field: MutationRewardCategory, valid: true},
		{name: "invalid category", parent: invalidCategoryParent, rng: &scriptedMutationRandom{ints: []int{3, 0}}, field: MutationRewardCategory, valid: false},
		{name: "valid negative link ID", parent: withFixtureLinks(fixtureGenome("valid-negative-link-parent"), fixtureLink(-7, 100)), rng: &scriptedMutationRandom{ints: []int{7, 0, 0}}, field: MutationGrownLink, valid: true},
		{name: "invalid link values", parent: invalidLinkParent, rng: &scriptedMutationRandom{ints: []int{7, 0, 0}}, field: MutationGrownLink, valid: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			child, events, err := Mutate(test.parent, 1, test.rng)
			requireNoError(t, err)
			if len(events) != 1 || events[0].Field != test.field {
				t.Fatalf("unexpected mutation events: %+v", events)
			}
			if child.Valid != test.valid {
				t.Fatalf("child validity = %v, want %v: %+v", child.Valid, test.valid, child)
			}
			candidate := Candidate{Genome: child, ParentLabel: test.parent.Label, MutationLog: events}
			data, err := MarshalWinnerJSON(winnerMutationReport(candidate))
			requireNoError(t, err)
			want, err := ParseWinnerJSON(data)
			requireNoError(t, err)
			got := readWinnerJSONWithJavaScript(t, data)
			if !reflect.DeepEqual(got, want) {
				t.Fatal("Mutate log differs after JavaScript reading")
			}
		})
	}
}

func winnerScalarMutationInput(t *testing.T, field MutationField, delta float64) []byte {
	t.Helper()
	data, err := MadeUpWinnerJSON()
	requireNoError(t, err)
	root := winnerGeneric(t, data)
	event := winnerGenericBest(root, 0, 1)["mutation_log"].([]any)[0].(map[string]any)
	event["field"] = string(field)
	event["before"] = 0.5
	event["after"] = 0.5
	event["delta"] = delta
	event["applied_delta"] = 0
	return winnerGenericJSON(t, root)
}

func TestWinnerMutationRequestedScalarDeltaBounds(t *testing.T) {
	tests := []struct {
		field MutationField
		limit float64
	}{
		{field: MutationAppetite, limit: 0.05},
		{field: MutationLearning, limit: 0.01},
		{field: MutationForgettingRecovery, limit: 0.01},
		{field: MutationRewardMagnitude, limit: 0.01},
		{field: MutationGrowthProbability, limit: 0.01},
		{field: MutationGrowthRate, limit: 0.01},
	}
	for _, test := range tests {
		t.Run(string(test.field), func(t *testing.T) {
			for _, delta := range []float64{-test.limit, test.limit} {
				parsed, err := ParseWinnerJSON(winnerScalarMutationInput(t, test.field, delta))
				if err != nil {
					t.Fatalf("rejected boundary delta %g: %v", delta, err)
				}
				if parsed == nil {
					t.Fatalf("accepted boundary delta %g returned no export", delta)
				}
			}
			for _, delta := range []float64{-test.limit - 0.001, test.limit + 0.001} {
				parsed, err := ParseWinnerJSON(winnerScalarMutationInput(t, test.field, delta))
				if err == nil {
					t.Fatalf("accepted out-of-range delta %g", delta)
				}
				if parsed != nil {
					t.Fatalf("rejected delta %g returned a partial export", delta)
				}
			}
		})
	}
}

func TestWinnerMutationConsistencyAndClamping(t *testing.T) {
	valid, err := MadeUpWinnerJSON()
	requireNoError(t, err)
	clamped := winnerGeneric(t, valid)
	event := winnerGenericBest(clamped, 0, 1)["mutation_log"].([]any)[2].(map[string]any)
	event["before_int"] = 253
	event["after_int"] = 255
	event["int_delta"] = 8
	event["applied_int_delta"] = 2
	if _, err := ParseWinnerJSON(winnerGenericJSON(t, clamped)); err != nil {
		t.Fatalf("rejected legitimate clamped mutation: %v", err)
	}
	badScalar := winnerGeneric(t, valid)
	winnerGenericBest(badScalar, 0, 1)["mutation_log"].([]any)[0].(map[string]any)["applied_delta"] = 0.01
	badZeroRequested := winnerGeneric(t, valid)
	winnerGenericBest(badZeroRequested, 0, 1)["mutation_log"].([]any)[2].(map[string]any)["int_delta"] = 0
	badLargeRequested := winnerGeneric(t, valid)
	winnerGenericBest(badLargeRequested, 0, 1)["mutation_log"].([]any)[2].(map[string]any)["int_delta"] = 9
	badApplied := winnerGeneric(t, valid)
	winnerGenericBest(badApplied, 0, 1)["mutation_log"].([]any)[2].(map[string]any)["applied_int_delta"] = 0
	for name, input := range map[string][]byte{
		"scalar applied delta":         winnerGenericJSON(t, badScalar),
		"zero requested delta":         winnerGenericJSON(t, badZeroRequested),
		"out-of-range requested delta": winnerGenericJSON(t, badLargeRequested),
		"applied delta mismatch":       winnerGenericJSON(t, badApplied),
	} {
		t.Run(name, func(t *testing.T) {
			parsed, err := ParseWinnerJSON(input)
			if err == nil {
				t.Fatal("accepted inconsistent mutation event")
			}
			if parsed != nil {
				t.Fatal("rejected mutation event returned a partial export")
			}
		})
	}
}
