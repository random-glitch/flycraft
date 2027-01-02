package evolve

import (
	"fmt"
	"math/rand/v2"
	"sort"

	"github.com/random-glitch/flycraft/body"
	"github.com/random-glitch/flycraft/flyarena"
)

type ControllerFactory func(Settings, WorldSpec) (flyarena.FallibleController, error)

type ParentSelectionMode int

const (
	SelectByPractice ParentSelectionMode = iota
	SelectRandomParents
)

type Candidate struct {
	Genome       Genome
	ParentLabel  string
	MutationLog  []MutationEvent
	PracticeRuns []RunOutcome
	PracticeMean float64
	UnseenRuns   []RunOutcome
	UnseenMean   float64
}

type Generation struct {
	Number     int
	Candidates []Candidate
	Parents    []Candidate
	Best       Candidate
	UnseenMean float64
}

type ArmReport struct {
	Generations     []Generation
	Curve           []CurvePoint
	EvaluationCount int
	RunnerCalls     int
	StopReason      string
}

type Report struct {
	Manifest          Manifest
	Ancestor          Genome
	InheritGrownLinks bool
	Selection         ArmReport
	RandomParents     ArmReport
	StopGeneration    int
	StopReason        string
	StopArm           string
}

type Engine struct {
	manifest          Manifest
	factory           ControllerFactory
	inheritGrownLinks bool
	ancestor          Genome
	checkpointWriter  checkpointWriteFunc
}

func NewEngine(manifest Manifest, factory ControllerFactory, inheritGrownLinks bool) (*Engine, error) {
	return NewEngineWithAncestor(manifest, factory, inheritGrownLinks, DefaultAncestor())
}

func NewEngineWithAncestor(manifest Manifest, factory ControllerFactory, inheritGrownLinks bool, ancestor Genome) (*Engine, error) {
	if err := manifest.Validate(); err != nil {
		return nil, err
	}
	if factory == nil {
		return nil, fmt.Errorf("controller factory is nil")
	}
	return &Engine{
		manifest:          manifest.Clone(),
		factory:           factory,
		inheritGrownLinks: inheritGrownLinks,
		ancestor:          ancestor.Clone(),
	}, nil
}

func ChooseParents(candidates []Candidate, count int, mode ParentSelectionMode, rng *rand.Rand) ([]Candidate, error) {
	if count <= 0 || count > len(candidates) {
		return nil, fmt.Errorf("parent count %d is outside [1,%d]", count, len(candidates))
	}
	if mode == SelectRandomParents {
		if rng == nil {
			return nil, fmt.Errorf("random-parent source is nil")
		}
		permutation := rng.Perm(len(candidates))
		chosen := make([]Candidate, 0, count)
		for _, index := range permutation[:count] {
			chosen = append(chosen, cloneCandidate(candidates[index]))
		}
		return chosen, nil
	}
	if mode != SelectByPractice {
		return nil, fmt.Errorf("unknown parent selection mode %d", mode)
	}
	ordered := append([]Candidate(nil), candidates...)
	sort.SliceStable(ordered, func(i, j int) bool {
		if ordered[i].PracticeMean != ordered[j].PracticeMean {
			return ordered[i].PracticeMean > ordered[j].PracticeMean
		}
		return ordered[i].Genome.Label < ordered[j].Genome.Label
	})
	chosen := make([]Candidate, 0, count)
	for i := 0; i < count; i++ {
		chosen = append(chosen, cloneCandidate(ordered[i]))
	}
	return chosen, nil
}

func ChooseBest(candidates []Candidate) (Candidate, error) {
	chosen, err := ChooseParents(candidates, 1, SelectByPractice, nil)
	if err != nil {
		return Candidate{}, err
	}
	return chosen[0], nil
}

func InitialPopulation(ancestor Genome, manifest Manifest, inheritGrownLinks bool, rng *rand.Rand) ([]Candidate, error) {
	if err := manifest.Validate(); err != nil {
		return nil, err
	}
	if rng == nil {
		return nil, fmt.Errorf("initial random source is nil")
	}
	population := make([]Candidate, 0, manifest.Population)
	for i := 0; i < manifest.Population; i++ {
		base := baseForChild(ancestor, inheritGrownLinks)
		genome, log, err := Mutate(base, manifest.MutationEvents, rng)
		if err != nil {
			return nil, err
		}
		genome.Label = fmt.Sprintf("g001-c%03d", i+1)
		population = append(population, Candidate{
			Genome:      genome,
			ParentLabel: ancestor.Label,
			MutationLog: log,
		})
	}
	return population, nil
}

func Breed(parents []Candidate, population, childrenPerParent, mutationEvents, generation int, inheritGrownLinks bool, rng *rand.Rand) ([]Candidate, error) {
	if len(parents) == 0 || childrenPerParent <= 0 || population != len(parents)*childrenPerParent {
		return nil, fmt.Errorf("parent/child counts do not make the requested population")
	}
	if mutationEvents < 0 || generation <= 0 || rng == nil {
		return nil, fmt.Errorf("invalid breeding configuration")
	}
	children := make([]Candidate, 0, population)
	for _, parent := range parents {
		for range childrenPerParent {
			base := baseForChild(parent.Genome, inheritGrownLinks)
			genome, log, err := Mutate(base, mutationEvents, rng)
			if err != nil {
				return nil, err
			}
			genome.Label = fmt.Sprintf("g%03d-c%03d", generation, len(children)+1)
			children = append(children, Candidate{
				Genome:      genome,
				ParentLabel: parent.Genome.Label,
				MutationLog: log,
			})
		}
	}
	return children, nil
}

func (e *Engine) Run() (*Report, error) {
	return e.run("", nil, 0)
}

func (e *Engine) run(checkpointPath string, resumed *checkpointRunState, pauseAfter int) (*Report, error) {
	if e == nil || e.factory == nil {
		return nil, fmt.Errorf("engine or controller factory is nil")
	}
	manifest := e.manifest.Clone()
	if err := manifest.Validate(); err != nil {
		return nil, err
	}
	var state *checkpointRunState
	if resumed != nil {
		state = resumed
	} else {
		if checkpointPath != "" {
			if err := prepareCheckpoint(checkpointPath, e); err != nil {
				return nil, err
			}
		}
		initial, err := InitialPopulation(e.ancestor, manifest, e.inheritGrownLinks, newRandom(manifest.RandomSeed, 0))
		if err != nil {
			return nil, err
		}
		state = &checkpointRunState{
			selectionPopulation: cloneCandidates(initial),
			randomPopulation:    cloneCandidates(initial),
			selectionMutation:   newRandom(manifest.RandomSeed, 1),
			randomMutation:      newRandom(manifest.RandomSeed, 1),
			randomParentSource:  newRandom(manifest.RandomSeed, 2),
		}
	}
	if state.terminal {
		return e.reportFromState(manifest, state), nil
	}
	for generation := state.lastGeneration + 1; generation <= manifest.MaxGenerations; generation++ {
		state.lastGeneration = generation
		practiceEvaluations, practiceRunners := e.evaluatePopulation(state.selectionPopulation, manifest.PracticeWorlds, "selection")
		state.selectionReport.EvaluationCount += practiceEvaluations
		state.selectionReport.RunnerCalls += practiceRunners
		practiceEvaluations, practiceRunners = e.evaluatePopulation(state.randomPopulation, manifest.PracticeWorlds, "random-parents")
		state.randomReport.EvaluationCount += practiceEvaluations
		state.randomReport.RunnerCalls += practiceRunners

		selectionParents, err := ChooseParents(state.selectionPopulation, manifest.ParentCount, SelectByPractice, nil)
		if err != nil {
			return nil, err
		}
		randomParents, err := ChooseParents(state.randomPopulation, manifest.ParentCount, SelectRandomParents, state.randomParentSource)
		if err != nil {
			return nil, err
		}
		selectionBest, err := ChooseBest(state.selectionPopulation)
		if err != nil {
			return nil, err
		}
		randomBest, err := ChooseBest(state.randomPopulation)
		if err != nil {
			return nil, err
		}

		selectionBest.UnseenRuns, practiceRunners = e.evaluateWorlds(selectionBest.Genome, manifest.UnseenWorlds, "selection")
		state.selectionReport.EvaluationCount += len(selectionBest.UnseenRuns)
		state.selectionReport.RunnerCalls += practiceRunners
		selectionBest.UnseenMean = MeanScore(selectionBest.UnseenRuns)
		randomBest.UnseenRuns, practiceRunners = e.evaluateWorlds(randomBest.Genome, manifest.UnseenWorlds, "random-parents")
		state.randomReport.EvaluationCount += len(randomBest.UnseenRuns)
		state.randomReport.RunnerCalls += practiceRunners
		randomBest.UnseenMean = MeanScore(randomBest.UnseenRuns)

		state.selectionReport.Generations = append(state.selectionReport.Generations, Generation{
			Number:     generation,
			Candidates: cloneCandidates(state.selectionPopulation),
			Parents:    cloneCandidates(selectionParents),
			Best:       cloneCandidate(selectionBest),
			UnseenMean: selectionBest.UnseenMean,
		})
		state.randomReport.Generations = append(state.randomReport.Generations, Generation{
			Number:     generation,
			Candidates: cloneCandidates(state.randomPopulation),
			Parents:    cloneCandidates(randomParents),
			Best:       cloneCandidate(randomBest),
			UnseenMean: randomBest.UnseenMean,
		})
		state.selectionReport.Curve = append(state.selectionReport.Curve, CurvePoint{
			Generation:   generation,
			UnseenMean:   selectionBest.UnseenMean,
			PracticeMean: selectionBest.PracticeMean,
			BestLabel:    selectionBest.Genome.Label,
		})
		state.randomReport.Curve = append(state.randomReport.Curve, CurvePoint{
			Generation:   generation,
			UnseenMean:   randomBest.UnseenMean,
			PracticeMean: randomBest.PracticeMean,
			BestLabel:    randomBest.Genome.Label,
		})

		terminal := false
		selectionFlat := Flat30(state.selectionReport.Curve)
		randomFlat := Flat30(state.randomReport.Curve)
		if selectionFlat || randomFlat {
			state.stopReason = "flat-30"
			terminal = true
			switch {
			case selectionFlat && randomFlat:
				state.stopArm = "both"
			case selectionFlat:
				state.stopArm = "selection"
			default:
				state.stopArm = "random-parents"
			}
		} else if generation == manifest.MaxGenerations {
			state.stopReason = "generation-budget"
			terminal = true
		}
		if terminal {
			setArmStopReasons(&state.selectionReport, &state.randomReport, state.stopReason)
			state.terminal = true
		}
		var nextSelection, nextRandom []Candidate
		if !terminal {
			nextSelection, err = Breed(selectionParents, manifest.Population, manifest.ChildrenPerParent, manifest.MutationEvents, generation+1, e.inheritGrownLinks, state.selectionMutation)
			if err != nil {
				return nil, err
			}
			nextRandom, err = Breed(randomParents, manifest.Population, manifest.ChildrenPerParent, manifest.MutationEvents, generation+1, e.inheritGrownLinks, state.randomMutation)
			if err != nil {
				return nil, err
			}
		}
		if checkpointPath != "" {
			checkpoint := makeCheckpoint(manifest, e.ancestor, e.inheritGrownLinks, state, nextSelection, nextRandom)
			if err := e.writeCheckpoint(checkpointPath, checkpoint); err != nil {
				return nil, fmt.Errorf("checkpoint generation %d: %w", generation, err)
			}
		}
		if terminal {
			break
		}
		if pauseAfter > 0 && generation == pauseAfter {
			return e.reportFromState(manifest, state), nil
		}
		state.selectionPopulation = nextSelection
		state.randomPopulation = nextRandom
	}
	if state.stopReason == "" {
		state.stopReason = "generation-budget"
	}
	setArmStopReasons(&state.selectionReport, &state.randomReport, state.stopReason)
	state.terminal = true
	return e.reportFromState(manifest, state), nil
}

func (e *Engine) reportFromState(manifest Manifest, state *checkpointRunState) *Report {
	return &Report{
		Manifest:          manifest.Clone(),
		Ancestor:          e.ancestor.Clone(),
		InheritGrownLinks: e.inheritGrownLinks,
		Selection:         cloneArmReport(state.selectionReport),
		RandomParents:     cloneArmReport(state.randomReport),
		StopGeneration:    state.lastGeneration,
		StopReason:        state.stopReason,
		StopArm:           state.stopArm,
	}
}

func setArmStopReasons(selection, randomParents *ArmReport, stopReason string) {
	selection.StopReason = stopReason
	randomParents.StopReason = stopReason
	if stopReason == "flat-30" {
		if !Flat30(selection.Curve) {
			selection.StopReason = "matched-early-stop"
		}
		if !Flat30(randomParents.Curve) {
			randomParents.StopReason = "matched-early-stop"
		}
	}
}

func (e *Engine) evaluatePopulation(population []Candidate, worlds []WorldSpec, arm string) (int, int) {
	evaluations := 0
	runnerCalls := 0
	for i := range population {
		runs, calls := e.evaluateWorlds(population[i].Genome, worlds, arm)
		population[i].PracticeRuns = runs
		population[i].PracticeMean = MeanScore(runs)
		population[i].UnseenRuns = nil
		population[i].UnseenMean = 0
		evaluations += len(runs)
		runnerCalls += calls
	}
	return evaluations, runnerCalls
}

func (e *Engine) evaluateWorlds(genome Genome, worlds []WorldSpec, arm string) ([]RunOutcome, int) {
	runs := make([]RunOutcome, 0, len(worlds))
	runnerCalls := 0
	for _, world := range worlds {
		run, called := e.runOne(genome, world, arm)
		runs = append(runs, run)
		if called {
			runnerCalls++
		}
	}
	return runs, runnerCalls
}

func (e *Engine) runOne(genome Genome, world WorldSpec, arm string) (RunOutcome, bool) {
	scenario := scenarioForWorld(e.manifest, world)
	runArm := arm + "/" + genome.Label
	if err := validateWorldEvents(world.Events); err != nil {
		return failedRunOutcome(scenario, world, runArm, err), false
	}
	if !genome.Valid {
		reason := genome.InvalidReason
		if reason == "" {
			reason = "invalid child"
		}
		controller := flyarena.FallibleControllerFunc(func() (body.Input, error) {
			return body.Input{}, fmt.Errorf("%s", reason)
		})
		result, err := flyarena.RunChecked(scenario, runArm, controller)
		return makeRunOutcome(world, runArm, result, err, true), true
	}
	settings, err := MakeSettings(genome)
	if err != nil {
		return failedRunOutcome(scenario, world, runArm, err), false
	}
	worldCopy := world
	worldCopy.Events = cloneSlice(world.Events)
	controller, err := e.factory(settings, worldCopy)
	if err != nil {
		return failedRunOutcome(scenario, world, runArm, err), false
	}
	result, err := flyarena.RunChecked(scenario, runArm, controller)
	return makeRunOutcome(world, runArm, result, err, true), true
}

func scenarioForWorld(manifest Manifest, world WorldSpec) flyarena.Scenario {
	scenario := flyarena.NewSyntheticScenario(world.Seed)
	scenario.TickLimit = manifest.LifeTicks
	if world.Events != nil {
		scenario.Events = cloneSlice(world.Events)
	}
	return scenario
}

func baseForChild(parent Genome, inheritGrownLinks bool) Genome {
	base := parent.Clone()
	if !inheritGrownLinks && len(base.GrownLinks) != 0 {
		if err := ValidateGenome(parent); err != nil {
			base.Valid = false
			if base.InvalidReason == "" {
				base.InvalidReason = err.Error()
			}
		}
		base.GrownLinks = nil
		base.Boundary.PresentNewLinks = 0
	}
	return base
}

func Flat30(points []CurvePoint) bool {
	if len(points) < FlatStopWindow {
		return false
	}
	window := points[len(points)-FlatStopWindow:]
	first := window[0].UnseenMean
	for _, point := range window[1:] {
		if point.UnseenMean != first {
			return false
		}
	}
	return true
}

func newRandom(seed int64, stream uint64) *rand.Rand {
	return rand.New(rand.NewPCG(uint64(seed), stream))
}

func cloneCandidates(candidates []Candidate) []Candidate {
	if candidates == nil {
		return nil
	}
	out := make([]Candidate, len(candidates))
	for i, candidate := range candidates {
		out[i] = cloneCandidate(candidate)
	}
	return out
}

func cloneCandidate(candidate Candidate) Candidate {
	out := candidate
	out.Genome = candidate.Genome.Clone()
	out.MutationLog = cloneSlice(candidate.MutationLog)
	out.PracticeRuns = cloneRunOutcomes(candidate.PracticeRuns)
	out.UnseenRuns = cloneRunOutcomes(candidate.UnseenRuns)
	return out
}

func cloneRunOutcomes(runs []RunOutcome) []RunOutcome {
	if runs == nil {
		return nil
	}
	out := make([]RunOutcome, len(runs))
	for i, run := range runs {
		out[i] = run
		out[i].World.Events = cloneSlice(run.World.Events)
		out[i].Result = cloneArenaResult(run.Result)
	}
	return out
}
