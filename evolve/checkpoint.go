package evolve

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"reflect"

	"github.com/random-glitch/flycraft/flyarena"
)

const (
	CheckpointVersion  = 1
	MaxCheckpointBytes = 64 << 20
)

type Checkpoint struct {
	Version           int         `json:"version"`
	Manifest          Manifest    `json:"manifest"`
	Ancestor          Genome      `json:"ancestor"`
	InheritGrownLinks bool        `json:"inherit_grown_links"`
	Selection         ArmReport   `json:"selection"`
	RandomParents     ArmReport   `json:"random_parents"`
	StopGeneration    int         `json:"stop_generation"`
	StopReason        string      `json:"stop_reason"`
	StopArm           string      `json:"stop_arm"`
	NextSelection     []Candidate `json:"next_selection"`
	NextRandomParents []Candidate `json:"next_random_parents"`
}

type checkpointRunState struct {
	selectionPopulation []Candidate
	randomPopulation    []Candidate
	selectionReport     ArmReport
	randomReport        ArmReport
	selectionMutation   *rand.Rand
	randomMutation      *rand.Rand
	randomParentSource  *rand.Rand
	lastGeneration      int
	stopReason          string
	stopArm             string
	terminal            bool
}

type checkpointWriteFunc func(string, *Checkpoint) error

func (c *Checkpoint) Report() *Report {
	if c == nil {
		return nil
	}
	return &Report{
		Manifest:          c.Manifest.Clone(),
		Ancestor:          c.Ancestor.Clone(),
		InheritGrownLinks: c.InheritGrownLinks,
		Selection:         cloneArmReport(c.Selection),
		RandomParents:     cloneArmReport(c.RandomParents),
		StopGeneration:    c.StopGeneration,
		StopReason:        c.StopReason,
		StopArm:           c.StopArm,
	}
}

func LoadCheckpoint(path string) (*Checkpoint, error) {
	checkpoint, _, err := loadCheckpointWithState(path)
	return checkpoint, err
}

func SaveCheckpoint(path string, checkpoint *Checkpoint) error {
	data, err := marshalCheckpoint(checkpoint)
	if err != nil {
		return err
	}
	return writeCheckpointAtomic(path, data)
}

func ResumeFromCheckpoint(path string, factory ControllerFactory) (*Report, error) {
	checkpoint, state, err := loadCheckpointWithState(path)
	if err != nil {
		return nil, err
	}
	engine, err := NewEngineWithAncestor(checkpoint.Manifest, factory, checkpoint.InheritGrownLinks, checkpoint.Ancestor)
	if err != nil {
		return nil, err
	}
	if state.terminal {
		return checkpoint.Report(), nil
	}
	return engine.run(path, state, 0)
}

func ResumeFromCheckpointFor(path string, manifest Manifest, factory ControllerFactory, inheritGrownLinks bool, ancestor Genome) (*Report, error) {
	engine, err := NewEngineWithAncestor(manifest, factory, inheritGrownLinks, ancestor)
	if err != nil {
		return nil, err
	}
	return engine.Resume(path)
}

func ResumeCheckpoint(path string, factory ControllerFactory) (*Report, error) {
	return ResumeFromCheckpoint(path, factory)
}

func (e *Engine) Resume(path string) (*Report, error) {
	if e == nil || e.factory == nil {
		return nil, fmt.Errorf("engine or controller factory is nil")
	}
	if err := e.manifest.Validate(); err != nil {
		return nil, err
	}
	checkpoint, state, err := loadCheckpointWithState(path)
	if err != nil {
		return nil, err
	}
	if err := checkpointMatchesEngine(checkpoint, e.manifest, e.ancestor, e.inheritGrownLinks); err != nil {
		return nil, err
	}
	if state.terminal {
		return checkpoint.Report(), nil
	}
	return e.run(path, state, 0)
}

func (e *Engine) RunWithCheckpoint(path string) (*Report, error) {
	return e.run(path, nil, 0)
}

func (e *Engine) RunWithCheckpointUntil(path string, generation int) (*Report, error) {
	if generation <= 0 {
		return nil, fmt.Errorf("checkpoint pause generation must be positive")
	}
	return e.run(path, nil, generation)
}

func checkpointMatchesEngine(checkpoint *Checkpoint, manifest Manifest, ancestor Genome, inheritGrownLinks bool) error {
	if !reflect.DeepEqual(checkpoint.Manifest, manifest.Clone()) {
		return fmt.Errorf("checkpoint manifest or seed does not match the requested run")
	}
	if !reflect.DeepEqual(checkpoint.Ancestor, ancestor.Clone()) {
		return fmt.Errorf("checkpoint ancestor does not match the requested run")
	}
	if checkpoint.InheritGrownLinks != inheritGrownLinks {
		return fmt.Errorf("checkpoint inheritance identity does not match the requested run")
	}
	return nil
}

func prepareCheckpoint(path string, engine *Engine) error {
	if path == "" {
		return fmt.Errorf("checkpoint path is empty")
	}
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("inspect existing checkpoint: %w", err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("existing checkpoint is not a regular file")
	}
	checkpoint, _, err := loadCheckpointWithState(path)
	if err != nil {
		return fmt.Errorf("existing checkpoint is invalid: %w", err)
	}
	return checkpointMatchesEngine(checkpoint, engine.manifest, engine.ancestor, engine.inheritGrownLinks)
}

func (e *Engine) writeCheckpoint(path string, checkpoint *Checkpoint) error {
	if e.checkpointWriter != nil {
		return e.checkpointWriter(path, checkpoint)
	}
	return SaveCheckpoint(path, checkpoint)
}

func makeCheckpoint(manifest Manifest, ancestor Genome, inheritGrownLinks bool, state *checkpointRunState, nextSelection, nextRandom []Candidate) *Checkpoint {
	return &Checkpoint{
		Version:           CheckpointVersion,
		Manifest:          manifest.Clone(),
		Ancestor:          ancestor.Clone(),
		InheritGrownLinks: inheritGrownLinks,
		Selection:         cloneArmReport(state.selectionReport),
		RandomParents:     cloneArmReport(state.randomReport),
		StopGeneration:    state.lastGeneration,
		StopReason:        state.stopReason,
		StopArm:           state.stopArm,
		NextSelection:     cloneCandidates(nextSelection),
		NextRandomParents: cloneCandidates(nextRandom),
	}
}

func cloneArmReport(report ArmReport) ArmReport {
	out := report
	if report.Generations != nil {
		out.Generations = make([]Generation, len(report.Generations))
	}
	for i, generation := range report.Generations {
		out.Generations[i] = Generation{
			Number:     generation.Number,
			Candidates: cloneCandidates(generation.Candidates),
			Parents:    cloneCandidates(generation.Parents),
			Best:       cloneCandidate(generation.Best),
			UnseenMean: generation.UnseenMean,
		}
	}
	out.Curve = cloneSlice(report.Curve)
	return out
}

func loadCheckpointWithState(path string) (*Checkpoint, *checkpointRunState, error) {
	checkpoint, err := readCheckpoint(path)
	if err != nil {
		return nil, nil, err
	}
	state, err := reconstructCheckpointState(checkpoint)
	if err != nil {
		return nil, nil, fmt.Errorf("checkpoint trajectory is invalid: %w", err)
	}
	return checkpoint, state, nil
}

func readCheckpoint(path string) (*Checkpoint, error) {
	if path == "" {
		return nil, fmt.Errorf("checkpoint path is empty")
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if info.Size() > MaxCheckpointBytes {
		return nil, fmt.Errorf("checkpoint exceeds %d bytes", MaxCheckpointBytes)
	}
	data, err := io.ReadAll(io.LimitReader(file, MaxCheckpointBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > MaxCheckpointBytes {
		return nil, fmt.Errorf("checkpoint exceeds %d bytes", MaxCheckpointBytes)
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var checkpoint Checkpoint
	if err := decoder.Decode(&checkpoint); err != nil {
		return nil, fmt.Errorf("invalid checkpoint JSON: %w", err)
	}
	if decoder.InputOffset() != int64(len(data)) {
		return nil, fmt.Errorf("checkpoint has trailing data")
	}
	if err := validateCheckpoint(&checkpoint); err != nil {
		return nil, err
	}
	return &checkpoint, nil
}

type checkpointBoundedBuffer struct {
	bytes.Buffer
}

func (b *checkpointBoundedBuffer) Write(data []byte) (int, error) {
	if b.Len()+len(data) > MaxCheckpointBytes+1 {
		return 0, fmt.Errorf("checkpoint exceeds %d bytes", MaxCheckpointBytes)
	}
	return b.Buffer.Write(data)
}

func marshalCheckpoint(checkpoint *Checkpoint) ([]byte, error) {
	if checkpoint == nil {
		return nil, fmt.Errorf("checkpoint is nil")
	}
	if err := validateCheckpoint(checkpoint); err != nil {
		return nil, err
	}
	if _, err := reconstructCheckpointState(checkpoint); err != nil {
		return nil, fmt.Errorf("checkpoint trajectory is invalid: %w", err)
	}
	var buffer checkpointBoundedBuffer
	encoder := json.NewEncoder(&buffer)
	if err := encoder.Encode(checkpoint); err != nil {
		return nil, fmt.Errorf("encode checkpoint: %w", err)
	}
	data := buffer.Bytes()
	if len(data) != 0 && data[len(data)-1] == '\n' {
		data = data[:len(data)-1]
	}
	if len(data) > MaxCheckpointBytes {
		return nil, fmt.Errorf("checkpoint exceeds %d bytes", MaxCheckpointBytes)
	}
	return data, nil
}

func validateCheckpoint(checkpoint *Checkpoint) error {
	if checkpoint == nil {
		return fmt.Errorf("checkpoint is nil")
	}
	if checkpoint.Version != CheckpointVersion {
		return fmt.Errorf("checkpoint version %d is unsupported", checkpoint.Version)
	}
	if err := checkpoint.Manifest.Validate(); err != nil {
		return fmt.Errorf("invalid checkpoint manifest: %w", err)
	}
	if err := validateCheckpointGenome(checkpoint.Ancestor); err != nil {
		return fmt.Errorf("invalid checkpoint ancestor: %w", err)
	}
	manifest := checkpoint.Manifest
	if checkpoint.StopGeneration <= 0 || checkpoint.StopGeneration > manifest.MaxGenerations {
		return fmt.Errorf("inconsistent checkpoint generation %d", checkpoint.StopGeneration)
	}
	if len(checkpoint.Selection.Generations) != checkpoint.StopGeneration || len(checkpoint.RandomParents.Generations) != checkpoint.StopGeneration {
		return fmt.Errorf("mismatched-arm generation counts")
	}
	if len(checkpoint.Selection.Curve) != checkpoint.StopGeneration || len(checkpoint.RandomParents.Curve) != checkpoint.StopGeneration {
		return fmt.Errorf("mismatched-arm curve counts")
	}
	if checkpoint.StopReason != "" && checkpoint.StopReason != "flat-30" && checkpoint.StopReason != "generation-budget" {
		return fmt.Errorf("unknown checkpoint stop reason %q", checkpoint.StopReason)
	}
	if checkpoint.StopReason == "" {
		if checkpoint.StopArm != "" {
			return fmt.Errorf("nonterminal checkpoint has a stop arm")
		}
		if checkpoint.StopGeneration >= manifest.MaxGenerations {
			return fmt.Errorf("nonterminal checkpoint reached the generation budget")
		}
		if Flat30(checkpoint.Selection.Curve) || Flat30(checkpoint.RandomParents.Curve) {
			return fmt.Errorf("nonterminal checkpoint has a flat stop curve")
		}
	} else {
		if checkpoint.StopReason == "generation-budget" && checkpoint.StopGeneration != manifest.MaxGenerations {
			return fmt.Errorf("generation-budget checkpoint stopped at the wrong generation")
		}
		if checkpoint.StopReason == "flat-30" && !Flat30(checkpoint.Selection.Curve) && !Flat30(checkpoint.RandomParents.Curve) {
			return fmt.Errorf("flat checkpoint has no flat arm")
		}
		if checkpoint.StopReason == "generation-budget" && (Flat30(checkpoint.Selection.Curve) || Flat30(checkpoint.RandomParents.Curve)) {
			return fmt.Errorf("generation-budget checkpoint ignored a flat stop")
		}
		wantArm := ""
		if checkpoint.StopReason == "flat-30" {
			selectionFlat := Flat30(checkpoint.Selection.Curve)
			randomFlat := Flat30(checkpoint.RandomParents.Curve)
			switch {
			case selectionFlat && randomFlat:
				wantArm = "both"
			case selectionFlat:
				wantArm = "selection"
			default:
				wantArm = "random-parents"
			}
		}
		if checkpoint.StopArm != wantArm {
			return fmt.Errorf("inconsistent checkpoint stop arm %q", checkpoint.StopArm)
		}
	}
	if err := validateCheckpointArm(checkpoint, checkpoint.Selection, "selection"); err != nil {
		return err
	}
	if err := validateCheckpointArm(checkpoint, checkpoint.RandomParents, "random-parents"); err != nil {
		return err
	}
	if checkpoint.Selection.EvaluationCount != checkpoint.RandomParents.EvaluationCount {
		return fmt.Errorf("mismatched-arm evaluation counts")
	}
	for i := 0; i < checkpoint.StopGeneration; i++ {
		selection := checkpoint.Selection.Generations[i]
		random := checkpoint.RandomParents.Generations[i]
		if len(selection.Candidates) != len(random.Candidates) || len(selection.Parents) != len(random.Parents) {
			return fmt.Errorf("mismatched-arm generation %d populations", i+1)
		}
		for j := range selection.Candidates {
			if selection.Candidates[j].Genome.Label != random.Candidates[j].Genome.Label {
				return fmt.Errorf("mismatched-arm candidate labels at generation %d", i+1)
			}
		}
	}
	if checkpoint.StopReason == "" {
		if len(checkpoint.NextSelection) != manifest.Population || len(checkpoint.NextRandomParents) != manifest.Population {
			return fmt.Errorf("nonterminal checkpoint is missing next populations")
		}
		if err := validateNextPopulation(checkpoint.NextSelection, checkpoint.Selection.Generations[checkpoint.StopGeneration-1].Parents, checkpoint.StopGeneration+1, manifest, "selection"); err != nil {
			return err
		}
		if err := validateNextPopulation(checkpoint.NextRandomParents, checkpoint.RandomParents.Generations[checkpoint.StopGeneration-1].Parents, checkpoint.StopGeneration+1, manifest, "random-parents"); err != nil {
			return err
		}
	} else if len(checkpoint.NextSelection) != 0 || len(checkpoint.NextRandomParents) != 0 {
		return fmt.Errorf("terminal checkpoint contains next populations")
	}
	return nil
}

func validateCheckpointArm(checkpoint *Checkpoint, report ArmReport, arm string) error {
	manifest := checkpoint.Manifest
	expectedEvaluations := int64(checkpoint.StopGeneration) * (int64(manifest.Population)*int64(len(manifest.PracticeWorlds)) + int64(len(manifest.UnseenWorlds)))
	if report.EvaluationCount < 0 || int64(report.EvaluationCount) != expectedEvaluations {
		return fmt.Errorf("%s arm has inconsistent evaluation count %d", arm, report.EvaluationCount)
	}
	if report.RunnerCalls < 0 || report.RunnerCalls > report.EvaluationCount {
		return fmt.Errorf("%s arm has inconsistent runner count", arm)
	}
	runnerCalls := 0
	for i, generation := range report.Generations {
		if generation.Number != i+1 {
			return fmt.Errorf("%s arm has inconsistent generation number %d", arm, generation.Number)
		}
		if len(generation.Candidates) != manifest.Population || len(generation.Parents) != manifest.ParentCount {
			return fmt.Errorf("%s arm generation %d has wrong population or parent count", arm, i+1)
		}
		for j, candidate := range generation.Candidates {
			if err := validateCheckpointCandidate(candidate, manifest, arm, true); err != nil {
				return fmt.Errorf("%s arm generation %d candidate %d: %w", arm, i+1, j, err)
			}
			if len(candidate.UnseenRuns) != 0 || candidate.UnseenMean != 0 {
				return fmt.Errorf("%s arm generation %d candidate has unexpected unseen outcomes", arm, i+1)
			}
			wantLabel := fmt.Sprintf("g%03d-c%03d", i+1, j+1)
			if candidate.Genome.Label != wantLabel {
				return fmt.Errorf("%s arm generation %d candidate label %q, want %q", arm, i+1, candidate.Genome.Label, wantLabel)
			}
			if i == 0 {
				if candidate.ParentLabel != checkpoint.Ancestor.Label {
					return fmt.Errorf("%s arm initial candidate has wrong parent", arm)
				}
			} else {
				previous := report.Generations[i-1]
				expectedParent := previous.Parents[j/manifest.ChildrenPerParent]
				if candidate.ParentLabel != expectedParent.Genome.Label {
					return fmt.Errorf("%s arm generation %d child has wrong parent", arm, i+1)
				}
			}
			for _, run := range candidate.PracticeRuns {
				if run.RunnerCalled {
					runnerCalls++
				}
			}
		}
		for _, parent := range generation.Parents {
			found := false
			for _, candidate := range generation.Candidates {
				if reflect.DeepEqual(parent, candidate) {
					found = true
					break
				}
			}
			if !found {
				return fmt.Errorf("%s arm generation %d parent is not a saved candidate", arm, i+1)
			}
		}
		if arm == "selection" {
			expected, err := ChooseParents(generation.Candidates, manifest.ParentCount, SelectByPractice, nil)
			if err != nil || !reflect.DeepEqual(expected, generation.Parents) {
				return fmt.Errorf("selection arm generation %d has inconsistent parents", i+1)
			}
		} else {
			seen := make(map[string]struct{}, len(generation.Parents))
			for _, parent := range generation.Parents {
				if _, exists := seen[parent.Genome.Label]; exists {
					return fmt.Errorf("random arm generation %d has duplicate parents", i+1)
				}
				seen[parent.Genome.Label] = struct{}{}
			}
		}
		expectedBest, err := ChooseBest(generation.Candidates)
		if err != nil {
			return err
		}
		bestBase := cloneCandidate(generation.Best)
		bestBase.UnseenRuns = nil
		bestBase.UnseenMean = 0
		if !reflect.DeepEqual(bestBase, expectedBest) {
			return fmt.Errorf("%s arm generation %d has inconsistent best candidate", arm, i+1)
		}
		if err := validateCheckpointCandidate(generation.Best, manifest, arm, true); err != nil {
			return fmt.Errorf("%s arm generation %d best: %w", arm, i+1, err)
		}
		if len(generation.Best.UnseenRuns) != len(manifest.UnseenWorlds) {
			return fmt.Errorf("%s arm generation %d has incomplete unseen outcomes", arm, i+1)
		}
		if err := validateCheckpointRuns(generation.Best.UnseenRuns, manifest.UnseenWorlds, arm, generation.Best.Genome.Label, manifest); err != nil {
			return fmt.Errorf("%s arm generation %d unseen outcomes: %w", arm, i+1, err)
		}
		if generation.Best.UnseenMean != MeanScore(generation.Best.UnseenRuns) || generation.UnseenMean != generation.Best.UnseenMean {
			return fmt.Errorf("%s arm generation %d has inconsistent unseen mean", arm, i+1)
		}
		for _, run := range generation.Best.UnseenRuns {
			if run.RunnerCalled {
				runnerCalls++
			}
		}
		wantCurve := CurvePoint{
			Generation:   i + 1,
			UnseenMean:   generation.Best.UnseenMean,
			PracticeMean: generation.Best.PracticeMean,
			BestLabel:    generation.Best.Genome.Label,
		}
		if report.Curve[i] != wantCurve {
			return fmt.Errorf("%s arm generation %d has inconsistent curve", arm, i+1)
		}
	}
	if report.RunnerCalls != runnerCalls {
		return fmt.Errorf("%s arm has inconsistent runner calls %d, want %d", arm, report.RunnerCalls, runnerCalls)
	}
	wantStop := ""
	if checkpoint.StopReason != "" {
		wantStop = checkpoint.StopReason
		if checkpoint.StopReason == "flat-30" && !Flat30(report.Curve) {
			wantStop = "matched-early-stop"
		}
	}
	if report.StopReason != wantStop {
		return fmt.Errorf("%s arm has inconsistent stop reason %q", arm, report.StopReason)
	}
	return nil
}

func validateCheckpointCandidate(candidate Candidate, manifest Manifest, arm string, evaluated bool) error {
	if err := validateCheckpointGenome(candidate.Genome); err != nil {
		return err
	}
	if len(candidate.MutationLog) != manifest.MutationEvents {
		return fmt.Errorf("candidate has wrong mutation log length")
	}
	for _, event := range candidate.MutationLog {
		if err := validateCheckpointMutation(event); err != nil {
			return err
		}
	}
	if evaluated {
		if len(candidate.PracticeRuns) != len(manifest.PracticeWorlds) {
			return fmt.Errorf("candidate has incomplete practice outcomes")
		}
		if err := validateCheckpointRuns(candidate.PracticeRuns, manifest.PracticeWorlds, arm, candidate.Genome.Label, manifest); err != nil {
			return err
		}
		if candidate.PracticeMean != MeanScore(candidate.PracticeRuns) {
			return fmt.Errorf("candidate has inconsistent practice mean")
		}
	} else {
		if len(candidate.PracticeRuns) != 0 || candidate.PracticeMean != 0 || len(candidate.UnseenRuns) != 0 || candidate.UnseenMean != 0 {
			return fmt.Errorf("next candidate already has evaluation outcomes")
		}
	}
	return nil
}

func validateNextPopulation(population, parents []Candidate, generation int, manifest Manifest, arm string) error {
	if len(parents) != manifest.ParentCount {
		return fmt.Errorf("%s next population has wrong parent count", arm)
	}
	for i, candidate := range population {
		if err := validateCheckpointCandidate(candidate, manifest, arm, false); err != nil {
			return fmt.Errorf("%s next population candidate %d: %w", arm, i, err)
		}
		wantLabel := fmt.Sprintf("g%03d-c%03d", generation, i+1)
		if candidate.Genome.Label != wantLabel {
			return fmt.Errorf("%s next population has wrong candidate label", arm)
		}
		expectedParent := parents[i/manifest.ChildrenPerParent]
		if candidate.ParentLabel != expectedParent.Genome.Label {
			return fmt.Errorf("%s next population has wrong parent", arm)
		}
	}
	return nil
}

func validateCheckpointGenome(genome Genome) error {
	values := []float64{
		genome.Appetite,
		genome.Learning,
		genome.ForgettingRecovery,
		genome.RewardMagnitude,
		genome.GrowthProbability,
		genome.GrowthRate,
	}
	for _, value := range values {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return fmt.Errorf("genome contains a non-finite setting")
		}
	}
	if genome.Valid {
		if err := ValidateGenome(genome); err != nil {
			return err
		}
	} else if genome.InvalidReason == "" {
		return fmt.Errorf("invalid genome has no reason")
	}
	return nil
}

func validateCheckpointMutation(event MutationEvent) error {
	switch event.Field {
	case MutationAppetite, MutationLearning, MutationForgettingRecovery, MutationRewardCategory, MutationRewardMagnitude, MutationGrowthProbability, MutationGrowthRate, MutationGrownLink:
	default:
		return fmt.Errorf("unknown mutation field %q", event.Field)
	}
	for _, value := range []float64{event.Before, event.After, event.Delta, event.AppliedDelta} {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return fmt.Errorf("mutation log contains a non-finite value")
		}
	}
	return nil
}

func validateCheckpointRuns(runs []RunOutcome, worlds []WorldSpec, arm, label string, manifest Manifest) error {
	if len(runs) != len(worlds) {
		return fmt.Errorf("outcome count does not match worlds")
	}
	for i, run := range runs {
		world := worlds[i]
		if !reflect.DeepEqual(run.World, world) {
			return fmt.Errorf("outcome %d has the wrong world", i)
		}
		if run.Arm != arm+"/"+label {
			return fmt.Errorf("outcome %d has the wrong arm", i)
		}
		if run.Failed == run.Completed {
			return fmt.Errorf("outcome %d has inconsistent failed/completed flags", i)
		}
		if !run.Completed && run.Result.TickLimit == 0 && run.Result.Arm == "" {
			if !run.Failed || !reflect.DeepEqual(run.Result, flyarena.Result{}) || run.PartialRung != 0 || run.PrimaryScore != 0 {
				return fmt.Errorf("outcome %d has an inconsistent setup failure", i)
			}
			continue
		}
		scenario := scenarioForWorld(manifest, world)
		if run.Result.ScenarioSeed != scenario.Seed || run.Result.TickLimit != scenario.TickLimit || run.Result.Arm != arm+"/"+label {
			return fmt.Errorf("outcome %d has inconsistent result identity", i)
		}
		if !reflect.DeepEqual(run.Result.ScheduledEvents, scenario.Events) {
			return fmt.Errorf("outcome %d has inconsistent scheduled events", i)
		}
		initialHash, initialErr := scenario.InitialHash()
		scheduleHash, scheduleErr := scenario.ScheduleHash()
		if initialErr == nil && run.Result.InitialHash != initialHash || scheduleErr == nil && run.Result.ScheduleHash != scheduleHash {
			return fmt.Errorf("outcome %d has inconsistent scenario hashes", i)
		}
		if run.PartialRung != run.Result.Score.HighestRung {
			return fmt.Errorf("outcome %d has inconsistent partial rung", i)
		}
		if run.Completed {
			if run.Failed || !run.Result.Completed || run.PrimaryScore != run.Result.Score.HighestRung {
				return fmt.Errorf("outcome %d has inconsistent completion", i)
			}
		} else if run.PrimaryScore != 0 {
			return fmt.Errorf("outcome %d has a primary score without completion", i)
		}
	}
	return nil
}

func reconstructCheckpointState(checkpoint *Checkpoint) (*checkpointRunState, error) {
	if err := validateCheckpoint(checkpoint); err != nil {
		return nil, err
	}
	manifest := checkpoint.Manifest.Clone()
	initial, err := InitialPopulation(checkpoint.Ancestor, manifest, checkpoint.InheritGrownLinks, newRandom(manifest.RandomSeed, 0))
	if err != nil {
		return nil, err
	}
	selectionMutation := newRandom(manifest.RandomSeed, 1)
	randomMutation := newRandom(manifest.RandomSeed, 1)
	randomParentSource := newRandom(manifest.RandomSeed, 2)
	currentSelection := initial
	currentRandom := cloneCandidates(initial)
	var nextSelection, nextRandom []Candidate
	for generation := 1; generation <= checkpoint.StopGeneration; generation++ {
		selectionGeneration := checkpoint.Selection.Generations[generation-1]
		randomGeneration := checkpoint.RandomParents.Generations[generation-1]
		if !sameCandidateIdentity(currentSelection, selectionGeneration.Candidates) || !sameCandidateIdentity(currentRandom, randomGeneration.Candidates) {
			return nil, fmt.Errorf("generation %d candidates do not match deterministic reconstruction", generation)
		}
		selectionParents, err := ChooseParents(selectionGeneration.Candidates, manifest.ParentCount, SelectByPractice, nil)
		if err != nil || !reflect.DeepEqual(selectionParents, selectionGeneration.Parents) {
			return nil, fmt.Errorf("generation %d selection parents do not match", generation)
		}
		randomParents, err := ChooseParents(randomGeneration.Candidates, manifest.ParentCount, SelectRandomParents, randomParentSource)
		if err != nil || !reflect.DeepEqual(randomParents, randomGeneration.Parents) {
			return nil, fmt.Errorf("generation %d random parents do not match deterministic reconstruction", generation)
		}
		breedAfter := generation < checkpoint.StopGeneration || checkpoint.StopReason == ""
		nextSelection = nil
		nextRandom = nil
		if breedAfter {
			nextSelection, err = Breed(selectionGeneration.Parents, manifest.Population, manifest.ChildrenPerParent, manifest.MutationEvents, generation+1, checkpoint.InheritGrownLinks, selectionMutation)
			if err != nil {
				return nil, err
			}
			nextRandom, err = Breed(randomGeneration.Parents, manifest.Population, manifest.ChildrenPerParent, manifest.MutationEvents, generation+1, checkpoint.InheritGrownLinks, randomMutation)
			if err != nil {
				return nil, err
			}
			if generation == checkpoint.StopGeneration && !sameCandidateIdentity(nextSelection, checkpoint.NextSelection) {
				return nil, fmt.Errorf("next selection population does not match deterministic reconstruction")
			}
			if generation == checkpoint.StopGeneration && !sameCandidateIdentity(nextRandom, checkpoint.NextRandomParents) {
				return nil, fmt.Errorf("next random population does not match deterministic reconstruction")
			}
		}
		currentSelection = nextSelection
		currentRandom = nextRandom
	}
	return &checkpointRunState{
		selectionPopulation: cloneCandidates(nextSelection),
		randomPopulation:    cloneCandidates(nextRandom),
		selectionReport:     cloneArmReport(checkpoint.Selection),
		randomReport:        cloneArmReport(checkpoint.RandomParents),
		selectionMutation:   selectionMutation,
		randomMutation:      randomMutation,
		randomParentSource:  randomParentSource,
		lastGeneration:      checkpoint.StopGeneration,
		stopReason:          checkpoint.StopReason,
		stopArm:             checkpoint.StopArm,
		terminal:            checkpoint.StopReason != "",
	}, nil
}

func sameCandidateIdentity(left, right []Candidate) bool {
	if len(left) != len(right) {
		return false
	}
	for i := range left {
		if !reflect.DeepEqual(left[i].Genome, right[i].Genome) || left[i].ParentLabel != right[i].ParentLabel || !reflect.DeepEqual(left[i].MutationLog, right[i].MutationLog) {
			return false
		}
	}
	return true
}

type checkpointTempFile interface {
	Chmod(os.FileMode) error
	Write([]byte) (int, error)
	Sync() error
	Close() error
	Name() string
}

type checkpointAtomicOps struct {
	createTemp func(string, string) (checkpointTempFile, error)
	rename     func(string, string) error
	remove     func(string) error
}

var defaultCheckpointAtomicOps = checkpointAtomicOps{
	createTemp: func(dir, pattern string) (checkpointTempFile, error) {
		return os.CreateTemp(dir, pattern)
	},
	rename: os.Rename,
	remove: os.Remove,
}

func writeCheckpointAtomic(path string, data []byte) error {
	return writeCheckpointAtomicWithOps(path, data, defaultCheckpointAtomicOps)
}

func writeCheckpointAtomicWithOps(path string, data []byte, ops checkpointAtomicOps) error {
	if path == "" {
		return fmt.Errorf("checkpoint path is empty")
	}
	dir := filepath.Dir(path)
	temp, err := ops.createTemp(dir, "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return fmt.Errorf("create checkpoint temporary file: %w", err)
	}
	tempName := temp.Name()
	closed := false
	published := false
	defer func() {
		if !closed {
			_ = temp.Close()
		}
		if !published {
			_ = ops.remove(tempName)
		}
	}()
	if err := temp.Chmod(0600); err != nil {
		return fmt.Errorf("restrict checkpoint temporary permissions: %w", err)
	}
	if err := writeCheckpointBytes(temp, data); err != nil {
		return fmt.Errorf("write checkpoint temporary file: %w", err)
	}
	if err := temp.Sync(); err != nil {
		return fmt.Errorf("sync checkpoint temporary file: %w", err)
	}
	closeErr := temp.Close()
	closed = true
	if closeErr != nil {
		return fmt.Errorf("close checkpoint temporary file: %w", closeErr)
	}
	if err := ops.rename(tempName, path); err != nil {
		return fmt.Errorf("publish checkpoint: %w", err)
	}
	published = true
	return nil
}

func writeCheckpointBytes(file checkpointTempFile, data []byte) error {
	for len(data) != 0 {
		written, err := file.Write(data)
		if err != nil {
			return err
		}
		if written <= 0 || written > len(data) {
			return fmt.Errorf("short temporary-file write")
		}
		data = data[written:]
	}
	return nil
}
