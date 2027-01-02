package evolve

import "github.com/random-glitch/flycraft/flyarena"

type RunOutcome struct {
	World        WorldSpec
	Arm          string
	Result       flyarena.Result
	Completed    bool
	Failed       bool
	Cut          bool
	Failure      string
	PrimaryScore int
	PartialRung  int
	RunnerCalled bool
}

type ScoreSummary struct {
	Mean             float64
	Denominator      int
	Completed        int
	Failed           int
	Cut              int
	PrimaryTotal     int
	PartialRungTotal int
}

func Summarize(runs []RunOutcome) ScoreSummary {
	summary := ScoreSummary{Denominator: len(runs)}
	for _, run := range runs {
		completed := run.Completed && !run.Failed
		if completed {
			summary.Completed++
			summary.PrimaryTotal += run.PrimaryScore
		} else {
			summary.Failed++
		}
		if run.Cut {
			summary.Cut++
		}
		summary.PartialRungTotal += run.PartialRung
	}
	if summary.Denominator != 0 {
		summary.Mean = float64(summary.PrimaryTotal) / float64(summary.Denominator)
	}
	return summary
}

func MeanScore(runs []RunOutcome) float64 {
	return Summarize(runs).Mean
}

func makeRunOutcome(world WorldSpec, arm string, result flyarena.Result, runErr error, runnerCalled bool) RunOutcome {
	outcome := RunOutcome{
		World:        world,
		Arm:          arm,
		Result:       cloneArenaResult(result),
		Completed:    result.Completed && runErr == nil,
		Failed:       !result.Completed || runErr != nil,
		Cut:          !result.Completed || runErr != nil,
		PartialRung:  result.Score.HighestRung,
		RunnerCalled: runnerCalled,
	}
	if runErr != nil {
		outcome.Failure = runErr.Error()
	}
	if outcome.Completed {
		outcome.PrimaryScore = result.Score.HighestRung
	}
	return outcome
}

func failedRunOutcome(scenario flyarena.Scenario, world WorldSpec, arm string, runErr error) RunOutcome {
	result := flyarena.Result{
		ScenarioSeed:    scenario.Seed,
		Arm:             arm,
		TickLimit:       scenario.TickLimit,
		ScheduledEvents: cloneSlice(scenario.Events),
		Completed:       false,
	}
	if hash, err := scenario.InitialHash(); err == nil {
		result.InitialHash = hash
	}
	if hash, err := scenario.ScheduleHash(); err == nil {
		result.ScheduleHash = hash
	}
	outcome := makeRunOutcome(world, arm, result, runErr, false)
	outcome.Cut = false
	return outcome
}

func cloneArenaResult(result flyarena.Result) flyarena.Result {
	out := result
	out.Inputs = cloneSlice(result.Inputs)
	out.ScheduledEvents = cloneSlice(result.ScheduledEvents)
	out.ObservedEvents = cloneSlice(result.ObservedEvents)
	return out
}

func cloneSlice[T any](values []T) []T {
	if values == nil {
		return nil
	}
	out := make([]T, len(values))
	copy(out, values)
	return out
}
