package main

import (
	"fmt"
	"io"
	"os"

	"github.com/random-glitch/flycraft/body"
	"github.com/random-glitch/flycraft/flyarena"
)

var syntheticExpectations = [30]flyarena.Score{
	{TicksSurvived: 9, DeathTick: 9, HighestRung: 2},
	{TicksSurvived: 10, DeathTick: 10, HighestRung: 3},
	{TicksSurvived: 11, DeathTick: 11, HighestRung: 2},
	{TicksSurvived: 16, DeathTick: 0, HighestRung: 2},
	{TicksSurvived: 8, DeathTick: 8, HighestRung: 3},
	{TicksSurvived: 9, DeathTick: 9, HighestRung: 3},
	{TicksSurvived: 10, DeathTick: 10, HighestRung: 3},
	{TicksSurvived: 16, DeathTick: 0, HighestRung: 3},
	{TicksSurvived: 12, DeathTick: 12, HighestRung: 1},
	{TicksSurvived: 8, DeathTick: 8, HighestRung: 2},
	{TicksSurvived: 9, DeathTick: 9, HighestRung: 3},
	{TicksSurvived: 16, DeathTick: 0, HighestRung: 2},
	{TicksSurvived: 11, DeathTick: 11, HighestRung: 2},
	{TicksSurvived: 12, DeathTick: 12, HighestRung: 3},
	{TicksSurvived: 8, DeathTick: 8, HighestRung: 3},
	{TicksSurvived: 16, DeathTick: 0, HighestRung: 3},
	{TicksSurvived: 10, DeathTick: 10, HighestRung: 3},
	{TicksSurvived: 11, DeathTick: 11, HighestRung: 1},
	{TicksSurvived: 12, DeathTick: 12, HighestRung: 2},
	{TicksSurvived: 16, DeathTick: 0, HighestRung: 3},
	{TicksSurvived: 9, DeathTick: 9, HighestRung: 2},
	{TicksSurvived: 10, DeathTick: 10, HighestRung: 2},
	{TicksSurvived: 11, DeathTick: 11, HighestRung: 3},
	{TicksSurvived: 16, DeathTick: 0, HighestRung: 3},
	{TicksSurvived: 8, DeathTick: 8, HighestRung: 3},
	{TicksSurvived: 9, DeathTick: 9, HighestRung: 3},
	{TicksSurvived: 10, DeathTick: 10, HighestRung: 1},
	{TicksSurvived: 16, DeathTick: 0, HighestRung: 2},
	{TicksSurvived: 12, DeathTick: 12, HighestRung: 3},
	{TicksSurvived: 8, DeathTick: 8, HighestRung: 2},
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) != 1 || args[0] != "selfcheck" {
		fmt.Fprintln(stderr, "usage: flyarena selfcheck")
		return 2
	}
	return selfcheck(stdout, stderr)
}

func selfcheck(stdout, stderr io.Writer) int {
	return selfcheckWithExpectations(stdout, stderr, syntheticExpectations)
}

func selfcheckWithExpectations(stdout, stderr io.Writer, expectations [30]flyarena.Score) int {
	fmt.Fprintln(stdout, "synthetic harness check; not a fly result")
	mismatches := 0
	total := 0
	for seed := 1; seed <= 30; seed++ {
		scenario := flyarena.NewSyntheticScenario(uint64(seed))
		coin, err := flyarena.NewCoinFlipAdapter(uint64(seed)+1000, 2)
		if err != nil {
			fmt.Fprintf(stderr, "seed %d: %v\n", seed, err)
			return 1
		}
		arms := []flyarena.Arm{
			{Name: "still", Controller: flyarena.ControllerFunc(func() body.Input {
				return body.Input{}
			})},
			{Name: "forward", Controller: flyarena.ControllerFunc(func() body.Input {
				return body.Input{Forward: 1, Sprint: true, Yaw: 90}
			})},
			{Name: "coin", Controller: coin},
		}
		match, err := flyarena.RunMatched(scenario, arms)
		if err != nil {
			fmt.Fprintf(stderr, "seed %d: %v\n", seed, err)
			return 1
		}
		for _, result := range match.Results {
			total++
			if result.Score != expectations[seed-1] {
				fmt.Fprintf(stderr, "seed %d arm %s: got score %+v, want %+v\n", seed, result.Arm, result.Score, expectations[seed-1])
				mismatches++
			}
			fmt.Fprintf(stdout, "seed=%d arm=%s initial=%016x schedule=%016x survived=%d death=%d rung=%d\n",
				seed, result.Arm, result.InitialHash, result.ScheduleHash,
				result.Score.TicksSurvived, result.Score.DeathTick, result.Score.HighestRung)
		}
	}
	fmt.Fprintf(stdout, "selfcheck worlds=30 arms=%d mismatches=%d\n", total, mismatches)
	if mismatches != 0 {
		return 1
	}
	return 0
}
