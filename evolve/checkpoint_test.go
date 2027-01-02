package evolve

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"testing"

	"github.com/random-glitch/flycraft/body"
	"github.com/random-glitch/flycraft/flyarena"
)

func checkpointTestFactory(calls map[string]int) ControllerFactory {
	return func(settings Settings, world WorldSpec) (flyarena.FallibleController, error) {
		if calls != nil {
			calls[settings.Genome.Label+"|"+world.Name]++
		}
		return zeroInputController(), nil
	}
}

func checkpointCallGeneration(label string) int {
	if len(label) < 4 || label[0] != 'g' {
		return 0
	}
	generation, err := strconv.Atoi(label[1:4])
	if err != nil {
		return 0
	}
	return generation
}

func checkpointCallsAfter(calls map[string]int, generation int) map[string]int {
	out := make(map[string]int)
	for key, count := range calls {
		label := key
		for i := 0; i < len(key); i++ {
			if key[i] == '|' {
				label = key[:i]
				break
			}
		}
		if checkpointCallGeneration(label) > generation {
			out[key] = count
		}
	}
	return out
}

func requireCheckpointReportsEqual(t *testing.T, got, want *Report) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatal("checkpoint report differs from uninterrupted report")
	}
}

func TestCheckpointedRunsResumeExactlyWithoutRepeatedEvaluations(t *testing.T) {
	budget := fixtureManifest()
	budget.MaxGenerations = 4
	budget.RandomSeed = 23
	linked := fixtureManifest()
	linked.MaxGenerations = 4
	linked.RandomSeed = 41
	linkedAncestor := withFixtureLinks(fixtureGenome("checkpoint-linked-ancestor"), fixtureLink(11, 100), fixtureLink(12, 120))
	flat := fixtureManifest()
	flat.Population = 1
	flat.ParentCount = 1
	flat.ChildrenPerParent = 1
	flat.MaxGenerations = 100
	flat.RandomSeed = 59
	tests := []struct {
		name     string
		manifest Manifest
		ancestor Genome
		inherit  bool
		pause    int
	}{
		{name: "generation budget", manifest: budget, ancestor: DefaultAncestor(), inherit: true, pause: 2},
		{name: "linked ancestor", manifest: linked, ancestor: linkedAncestor, inherit: false, pause: 1},
		{name: "flat stop", manifest: flat, ancestor: DefaultAncestor(), inherit: true, pause: 2},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			baselineCalls := make(map[string]int)
			baselineEngine, err := NewEngineWithAncestor(test.manifest, checkpointTestFactory(baselineCalls), test.inherit, test.ancestor)
			requireNoError(t, err)
			baseline, err := baselineEngine.Run()
			requireNoError(t, err)

			fullPath := filepath.Join(dir, "full.json")
			checkpointCalls := make(map[string]int)
			checkpointEngine, err := NewEngineWithAncestor(test.manifest, checkpointTestFactory(checkpointCalls), test.inherit, test.ancestor)
			requireNoError(t, err)
			var savedGenerations []int
			checkpointEngine.checkpointWriter = func(path string, checkpoint *Checkpoint) error {
				savedGenerations = append(savedGenerations, checkpoint.StopGeneration)
				return SaveCheckpoint(path, checkpoint)
			}
			checkpointed, err := checkpointEngine.RunWithCheckpoint(fullPath)
			requireNoError(t, err)
			requireCheckpointReportsEqual(t, checkpointed, baseline)
			if !reflect.DeepEqual(checkpointCalls, baselineCalls) {
				t.Fatal("checkpointing changed factory calls")
			}
			if len(savedGenerations) != baseline.StopGeneration {
				t.Fatalf("saved %d generations, want %d", len(savedGenerations), baseline.StopGeneration)
			}
			for i, generation := range savedGenerations {
				if generation != i+1 {
					t.Fatalf("checkpoint generation sequence %v", savedGenerations)
				}
			}
			info, err := os.Stat(fullPath)
			requireNoError(t, err)
			if info.Mode().Perm() != 0600 {
				t.Fatalf("checkpoint permissions are %o", info.Mode().Perm())
			}
			finalCheckpoint, err := LoadCheckpoint(fullPath)
			requireNoError(t, err)
			requireCheckpointReportsEqual(t, finalCheckpoint.Report(), baseline)

			terminalCalls := make(map[string]int)
			terminalReport, err := ResumeFromCheckpointFor(fullPath, test.manifest, checkpointTestFactory(terminalCalls), test.inherit, test.ancestor)
			requireNoError(t, err)
			requireCheckpointReportsEqual(t, terminalReport, baseline)
			if len(terminalCalls) != 0 {
				t.Fatalf("terminal resume repeated factory calls: %v", terminalCalls)
			}

			pausePath := filepath.Join(dir, "pause.json")
			pauseEngine, err := NewEngineWithAncestor(test.manifest, checkpointTestFactory(nil), test.inherit, test.ancestor)
			requireNoError(t, err)
			partial, err := pauseEngine.RunWithCheckpointUntil(pausePath, test.pause)
			requireNoError(t, err)
			if partial.StopGeneration != test.pause || partial.StopReason != "" || partial.StopArm != "" {
				t.Fatalf("partial stop state: %+v", partial)
			}
			pausedCheckpoint, err := LoadCheckpoint(pausePath)
			requireNoError(t, err)
			if pausedCheckpoint.StopGeneration != test.pause || len(pausedCheckpoint.NextSelection) != test.manifest.Population || len(pausedCheckpoint.NextRandomParents) != test.manifest.Population {
				t.Fatalf("paused checkpoint is incomplete: %+v", pausedCheckpoint)
			}
			if !reflect.DeepEqual(pausedCheckpoint.Selection.Generations, baseline.Selection.Generations[:test.pause]) || !reflect.DeepEqual(pausedCheckpoint.RandomParents.Generations, baseline.RandomParents.Generations[:test.pause]) {
				t.Fatal("paused generations differ from uninterrupted generations")
			}
			if !reflect.DeepEqual(pausedCheckpoint.Selection.Curve, baseline.Selection.Curve[:test.pause]) || !reflect.DeepEqual(pausedCheckpoint.RandomParents.Curve, baseline.RandomParents.Curve[:test.pause]) {
				t.Fatal("paused curves differ from uninterrupted curves")
			}

			resumedCalls := make(map[string]int)
			resumed, err := ResumeFromCheckpointFor(pausePath, test.manifest, checkpointTestFactory(resumedCalls), test.inherit, test.ancestor)
			requireNoError(t, err)
			requireCheckpointReportsEqual(t, resumed, baseline)
			wantLaterCalls := checkpointCallsAfter(baselineCalls, test.pause)
			if !reflect.DeepEqual(resumedCalls, wantLaterCalls) {
				t.Fatalf("resume calls differ:\ngot  %v\nwant %v", resumedCalls, wantLaterCalls)
			}
		})
	}
}

func TestCheckpointResumePreservesVariedScoresAndMatchedEarlyStop(t *testing.T) {
	manifest := fixtureManifest()
	manifest.Population = 1
	manifest.ParentCount = 1
	manifest.ChildrenPerParent = 1
	manifest.MaxGenerations = 100
	manifest.RandomSeed = 83
	factory := func(settings Settings, world WorldSpec) (flyarena.FallibleController, error) {
		if settings.Genome.Appetite > 0.5 && world.Name == "fixture-unseen" {
			return flyarena.FallibleControllerFunc(func() (body.Input, error) {
				return body.Input{}, errors.New("made-up varied-score cut")
			}), nil
		}
		return zeroInputController(), nil
	}
	baselineEngine, err := NewEngine(manifest, factory, true)
	requireNoError(t, err)
	baseline, err := baselineEngine.Run()
	requireNoError(t, err)
	if baseline.StopReason != "flat-30" || baseline.StopArm == "" {
		t.Fatalf("varied fixture did not exercise a flat stop: %+v", baseline)
	}
	dir := t.TempDir()
	fullPath := filepath.Join(dir, "full.json")
	checkpointEngine, err := NewEngine(manifest, factory, true)
	requireNoError(t, err)
	checkpointed, err := checkpointEngine.RunWithCheckpoint(fullPath)
	requireNoError(t, err)
	requireCheckpointReportsEqual(t, checkpointed, baseline)
	pausePath := filepath.Join(dir, "pause.json")
	pauseEngine, err := NewEngine(manifest, factory, true)
	requireNoError(t, err)
	_, err = pauseEngine.RunWithCheckpointUntil(pausePath, 2)
	requireNoError(t, err)
	resumedCalls := make(map[string]int)
	resumedFactory := func(settings Settings, world WorldSpec) (flyarena.FallibleController, error) {
		resumedCalls[settings.Genome.Label+"|"+world.Name]++
		return factory(settings, world)
	}
	resumed, err := ResumeFromCheckpointFor(pausePath, manifest, resumedFactory, true, DefaultAncestor())
	requireNoError(t, err)
	requireCheckpointReportsEqual(t, resumed, baseline)
	for key := range resumedCalls {
		if checkpointCallGeneration(key) <= 2 {
			t.Fatalf("resume repeated a completed generation: %v", resumedCalls)
		}
	}
}

func TestCheckpointRejectsCorruptionWithoutReplacingGoodState(t *testing.T) {
	manifest := fixtureManifest()
	manifest.MaxGenerations = 3
	manifest.RandomSeed = 77
	ancestor := DefaultAncestor()
	dir := t.TempDir()
	goodPath := filepath.Join(dir, "good.json")
	engine, err := NewEngineWithAncestor(manifest, checkpointTestFactory(nil), true, ancestor)
	requireNoError(t, err)
	_, err = engine.RunWithCheckpointUntil(goodPath, 1)
	requireNoError(t, err)
	goodBytes, err := os.ReadFile(goodPath)
	requireNoError(t, err)
	valid, err := LoadCheckpoint(goodPath)
	requireNoError(t, err)
	validJSON, err := json.Marshal(valid)
	requireNoError(t, err)

	clone := func() *Checkpoint {
		var copied Checkpoint
		requireNoError(t, json.Unmarshal(validJSON, &copied))
		return &copied
	}
	wrongVersion := clone()
	wrongVersion.Version++
	wrongManifest := clone()
	wrongManifest.Manifest.LifeTicks++
	wrongSeed := clone()
	wrongSeed.Manifest.RandomSeed++
	invalidGenome := clone()
	invalidGenome.Selection.Generations[0].Candidates[0].Genome.Appetite = 2
	inconsistentGeneration := clone()
	inconsistentGeneration.Selection.Generations[0].Number = 2
	mismatchedArm := clone()
	mismatchedArm.RandomParents.EvaluationCount++

	tests := []struct {
		name       string
		data       []byte
		checkpoint *Checkpoint
	}{
		{name: "corrupt", data: []byte("{not-json")},
		{name: "truncated", data: validJSON[:len(validJSON)/2]},
		{name: "trailing", data: append(append([]byte(nil), validJSON...), []byte(`{}`)...)},
		{name: "trailing whitespace", data: append(append([]byte(nil), validJSON...), '\n')},
		{name: "wrong version", checkpoint: wrongVersion},
		{name: "wrong manifest", checkpoint: wrongManifest},
		{name: "wrong seed", checkpoint: wrongSeed},
		{name: "invalid genome", checkpoint: invalidGenome},
		{name: "inconsistent generation", checkpoint: inconsistentGeneration},
		{name: "mismatched arm", checkpoint: mismatchedArm},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			data := test.data
			if test.checkpoint != nil {
				var err error
				data, err = json.Marshal(test.checkpoint)
				requireNoError(t, err)
				if err := SaveCheckpoint(goodPath, test.checkpoint); err == nil {
					t.Fatal("invalid checkpoint replaced the good checkpoint")
				}
				gotGood, err := os.ReadFile(goodPath)
				requireNoError(t, err)
				if !bytes.Equal(gotGood, goodBytes) {
					t.Fatal("invalid save changed the last good checkpoint")
				}
			}
			candidatePath := filepath.Join(dir, "candidate.json")
			requireNoError(t, os.WriteFile(candidatePath, data, 0600))
			if _, err := LoadCheckpoint(candidatePath); err == nil {
				t.Fatal("corrupt checkpoint was accepted by LoadCheckpoint")
			}
			calls := make(map[string]int)
			if _, err := ResumeFromCheckpointFor(candidatePath, manifest, checkpointTestFactory(calls), true, ancestor); err == nil {
				t.Fatal("corrupt checkpoint was accepted")
			}
			if len(calls) != 0 {
				t.Fatal("corrupt checkpoint started evaluations")
			}
			gotCandidate, err := os.ReadFile(candidatePath)
			requireNoError(t, err)
			if !bytes.Equal(gotCandidate, data) {
				t.Fatal("failed resume rewrote the corrupt checkpoint")
			}
			gotGood, err := os.ReadFile(goodPath)
			requireNoError(t, err)
			if !bytes.Equal(gotGood, goodBytes) {
				t.Fatal("failed resume changed the last good checkpoint")
			}
		})
	}
}

func TestCheckpointDeepCopyOwnership(t *testing.T) {
	manifest := fixtureManifest()
	manifest.MaxGenerations = 2
	path := filepath.Join(t.TempDir(), "ownership.json")
	engine, err := NewEngine(manifest, checkpointTestFactory(nil), true)
	requireNoError(t, err)
	_, err = engine.RunWithCheckpointUntil(path, 1)
	requireNoError(t, err)
	checkpoint, err := LoadCheckpoint(path)
	requireNoError(t, err)
	report := checkpoint.Report()
	report.Manifest.PracticeWorlds[0].Events[0].Tick = 99
	report.Selection.Generations[0].Candidates[0].Genome.Label = "changed"
	report.Selection.Generations[0].Candidates[0].MutationLog[0].After = 99
	report.Selection.Generations[0].Candidates[0].PracticeRuns[0].World.Name = "changed"
	if checkpoint.Manifest.PracticeWorlds[0].Events[0].Tick == 99 || checkpoint.Selection.Generations[0].Candidates[0].Genome.Label == "changed" || checkpoint.Selection.Generations[0].Candidates[0].MutationLog[0].After == 99 || checkpoint.Selection.Generations[0].Candidates[0].PracticeRuns[0].World.Name == "changed" {
		t.Fatal("checkpoint report aliases saved state")
	}
	before, err := LoadCheckpoint(path)
	requireNoError(t, err)
	checkpoint.NextSelection[0].Genome.Label = "changed-next"
	checkpoint.NextSelection[0].MutationLog[0].After = 99
	checkpoint.NextSelection[0].Genome.GrownLinks = append(checkpoint.NextSelection[0].Genome.GrownLinks, fixtureLink(999, 1))
	reloaded, err := LoadCheckpoint(path)
	requireNoError(t, err)
	if !reflect.DeepEqual(reloaded, before) {
		t.Fatal("mutating a loaded checkpoint changed the file")
	}
}

func TestCheckpointPreservesInvalidGenomeOutcomes(t *testing.T) {
	manifest := fixtureManifest()
	manifest.MaxGenerations = 2
	ancestor := DefaultAncestor()
	ancestor.Valid = false
	ancestor.InvalidReason = "made-up invalid ancestor"
	factory := func(Settings, WorldSpec) (flyarena.FallibleController, error) {
		return nil, errors.New("invalid genomes must not reach the factory")
	}
	baselineEngine, err := NewEngineWithAncestor(manifest, factory, true, ancestor)
	requireNoError(t, err)
	baseline, err := baselineEngine.Run()
	requireNoError(t, err)
	path := filepath.Join(t.TempDir(), "invalid-genome.json")
	checkpointEngine, err := NewEngineWithAncestor(manifest, factory, true, ancestor)
	requireNoError(t, err)
	checkpointed, err := checkpointEngine.RunWithCheckpoint(path)
	requireNoError(t, err)
	requireCheckpointReportsEqual(t, checkpointed, baseline)
	resumed, err := ResumeFromCheckpoint(path, factory)
	requireNoError(t, err)
	requireCheckpointReportsEqual(t, resumed, baseline)
}

func TestCheckpointPreservesFailedControllerConstruction(t *testing.T) {
	manifest := fixtureManifest()
	manifest.MaxGenerations = 2
	factory := func(settings Settings, world WorldSpec) (flyarena.FallibleController, error) {
		if settings.Genome.Label == "g001-c001" && world.Name == "fixture-practice" {
			return nil, nil
		}
		return zeroInputController(), nil
	}
	baselineEngine, err := NewEngine(manifest, factory, true)
	requireNoError(t, err)
	baseline, err := baselineEngine.Run()
	requireNoError(t, err)
	path := filepath.Join(t.TempDir(), "failed-controller.json")
	checkpointEngine, err := NewEngine(manifest, factory, true)
	requireNoError(t, err)
	checkpointed, err := checkpointEngine.RunWithCheckpoint(path)
	requireNoError(t, err)
	requireCheckpointReportsEqual(t, checkpointed, baseline)
	resumed, err := ResumeFromCheckpoint(path, factory)
	requireNoError(t, err)
	requireCheckpointReportsEqual(t, resumed, baseline)
}

type fakeCheckpointTemp struct {
	name     string
	data     bytes.Buffer
	chmodErr error
	writeErr error
	syncErr  error
	closeErr error
}

func (f *fakeCheckpointTemp) Chmod(os.FileMode) error { return f.chmodErr }
func (f *fakeCheckpointTemp) Write(data []byte) (int, error) {
	if f.writeErr != nil {
		return 0, f.writeErr
	}
	return f.data.Write(data)
}
func (f *fakeCheckpointTemp) Sync() error  { return f.syncErr }
func (f *fakeCheckpointTemp) Close() error { return f.closeErr }
func (f *fakeCheckpointTemp) Name() string { return f.name }

func TestCheckpointAtomicFailuresPreserveLastGood(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "atomic.json")
	good := []byte("last-good-checkpoint")
	requireNoError(t, os.WriteFile(path, good, 0600))
	failure := errors.New("made-up atomic failure")
	tests := []struct {
		name string
		ops  checkpointAtomicOps
	}{
		{name: "create", ops: checkpointAtomicOps{
			createTemp: func(string, string) (checkpointTempFile, error) { return nil, failure },
			rename:     os.Rename,
			remove:     os.Remove,
		}},
		{name: "chmod", ops: checkpointAtomicOps{
			createTemp: func(string, string) (checkpointTempFile, error) {
				return &fakeCheckpointTemp{name: filepath.Join(dir, "chmod.tmp"), chmodErr: failure}, nil
			},
			rename: os.Rename,
			remove: func(string) error { return nil },
		}},
		{name: "write", ops: checkpointAtomicOps{
			createTemp: func(string, string) (checkpointTempFile, error) {
				return &fakeCheckpointTemp{name: filepath.Join(dir, "write.tmp"), writeErr: failure}, nil
			},
			rename: os.Rename,
			remove: func(string) error { return nil },
		}},
		{name: "sync", ops: checkpointAtomicOps{
			createTemp: func(string, string) (checkpointTempFile, error) {
				return &fakeCheckpointTemp{name: filepath.Join(dir, "sync.tmp"), syncErr: failure}, nil
			},
			rename: os.Rename,
			remove: func(string) error { return nil },
		}},
		{name: "close", ops: checkpointAtomicOps{
			createTemp: func(string, string) (checkpointTempFile, error) {
				return &fakeCheckpointTemp{name: filepath.Join(dir, "close.tmp"), closeErr: failure}, nil
			},
			rename: os.Rename,
			remove: func(string) error { return nil },
		}},
		{name: "rename", ops: checkpointAtomicOps{
			createTemp: func(string, string) (checkpointTempFile, error) {
				return &fakeCheckpointTemp{name: filepath.Join(dir, "rename.tmp")}, nil
			},
			rename: func(string, string) error { return failure },
			remove: func(string) error { return nil },
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := writeCheckpointAtomicWithOps(path, []byte("replacement"), test.ops); err == nil {
				t.Fatal("atomic write failure was ignored")
			}
			got, err := os.ReadFile(path)
			requireNoError(t, err)
			if !bytes.Equal(got, good) {
				t.Fatal("atomic failure replaced the last good file")
			}
		})
	}
	t.Run("rename cleanup", func(t *testing.T) {
		ops := defaultCheckpointAtomicOps
		ops.rename = func(string, string) error { return failure }
		if err := writeCheckpointAtomicWithOps(path, []byte("replacement"), ops); err == nil {
			t.Fatal("rename failure was ignored")
		}
		entries, err := os.ReadDir(dir)
		requireNoError(t, err)
		if len(entries) != 1 || entries[0].Name() != filepath.Base(path) {
			t.Fatalf("temporary files remained after rename failure: %v", entries)
		}
	})
}

func TestCheckpointWriteFailureStopsRunExplicitly(t *testing.T) {
	manifest := fixtureManifest()
	manifest.MaxGenerations = 3
	path := filepath.Join(t.TempDir(), "failure.json")
	calls := make(map[string]int)
	engine, err := NewEngine(manifest, checkpointTestFactory(calls), true)
	requireNoError(t, err)
	writes := 0
	engine.checkpointWriter = func(path string, checkpoint *Checkpoint) error {
		writes++
		if writes == 1 {
			return SaveCheckpoint(path, checkpoint)
		}
		return errors.New("made-up checkpoint write failure")
	}
	if _, err := engine.RunWithCheckpoint(path); err == nil {
		t.Fatal("checkpoint write failure did not stop the run")
	}
	if writes != 2 {
		t.Fatalf("got %d checkpoint writes, want 2", writes)
	}
	for key := range calls {
		if checkpointCallGeneration(key) > 2 {
			t.Fatalf("run continued after failed checkpoint write: %v", calls)
		}
	}
	checkpoint, err := LoadCheckpoint(path)
	requireNoError(t, err)
	if checkpoint.StopGeneration != 1 {
		t.Fatalf("last good checkpoint generation is %d", checkpoint.StopGeneration)
	}
}

func TestCheckpointRejectsOversizedJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "oversized.json")
	file, err := os.Create(path)
	requireNoError(t, err)
	requireNoError(t, file.Truncate(MaxCheckpointBytes+1))
	requireNoError(t, file.Close())
	if _, err := LoadCheckpoint(path); err == nil {
		t.Fatal("oversized checkpoint was accepted")
	}
}

func TestCheckpointJSONHasNoUnknownFields(t *testing.T) {
	manifest := fixtureManifest()
	manifest.MaxGenerations = 1
	path := filepath.Join(t.TempDir(), "unknown.json")
	engine, err := NewEngine(manifest, checkpointTestFactory(nil), true)
	requireNoError(t, err)
	_, err = engine.RunWithCheckpoint(path)
	requireNoError(t, err)
	data, err := os.ReadFile(path)
	requireNoError(t, err)
	var object map[string]any
	requireNoError(t, json.Unmarshal(data, &object))
	object["unexpected"] = true
	data, err = json.Marshal(object)
	requireNoError(t, err)
	requireNoError(t, os.WriteFile(path, data, 0600))
	if _, err := LoadCheckpoint(path); err == nil {
		t.Fatal("unknown checkpoint field was accepted")
	}
}

func TestCheckpointFailureMessagesAreExplicit(t *testing.T) {
	manifest := fixtureManifest()
	manifest.MaxGenerations = 1
	path := filepath.Join(t.TempDir(), "missing", "checkpoint.json")
	engine, err := NewEngine(manifest, checkpointTestFactory(nil), true)
	requireNoError(t, err)
	_, err = engine.RunWithCheckpoint(path)
	if err == nil || !bytes.Contains([]byte(fmt.Sprint(err)), []byte("checkpoint generation 1")) {
		t.Fatalf("write failure was not explicit: %v", err)
	}
}
