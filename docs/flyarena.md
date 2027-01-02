# flyarena

`flyarena` is an offline synthetic matched-world harness. It executes controller-produced `body.Input` values with the existing `body.Mover`; it does not choose a target, direction, path, or unstick action. The original `CoinFlip` API is unchanged: `NewCoinFlip(seed, holdTicks)` and parameterless `Next() body.Input`. `CoinFlip` and its adapter are not safe for concurrent use.

## Control boundary

- `Controller` is the existing infallible boundary for synthetic controllers with `Next() body.Input`; real adapters use the checked boundary below so errors cannot be swallowed.
- `ControllerFunc` adapts a parameterless Go function for scripted synthetic controllers.
- `FallibleController` is the checked boundary with `Next() (body.Input, error)`. `FallibleControllerFunc` adapts a parameterless Go function for made-up checked controllers.
- `AdaptController` adapts an existing infallible `Controller` without changing its inputs or behavior. `CheckedArm` pairs an arm name with a `FallibleController` for checked matched runs.
- `NewCoinFlipAdapter(seed, holdTicks)` wraps a fresh `CoinFlip`. `CoinFlipAdapter.Next` remains parameterless and takes no sensory, world, position, target, brain-response, or yaw input.
- The arena calls `Next` once per attempted tick and passes only the returned `body.Input` to `body.Mover.Tick`. A checked controller error stops before that tick's mover or event work.

## Scenarios and matched runs

`Scenario` contains a `Seed`, positive `TickLimit`, initial `body.Mover`, made-up `BlockState` values, and scheduled `WorldEvent` values. `EventDeath` explicitly reports death; `EventRung` explicitly reports a tool-ladder rung. `NewSyntheticScenario(seed)` constructs a made-up floor, marker block, rung events, and an optional death event. `Clone` deep-copies block and event storage. `Validate` rejects malformed configurations. `NewSyntheticWorld` returns an independent `SyntheticWorld`, whose `At` method implements `body.World`.

`Run(scenario, arm, controller)` creates a fresh world and returns a `Result`. `RunMatched(scenario, arms)` clones the scenario for every `Arm` and checks that all results have the same scenario seed, tick limit, initial hash, schedule hash, and exact scheduled-event slice. `RunChecked` and `RunMatchedChecked` provide the fallible equivalents using `FallibleController` and `CheckedArm`. `Result` records the arm, scenario seed, initial hash, schedule hash, tick limit, score, executed inputs, scheduled events, observed events, and `Completed`. `Match` records the shared configuration, ordered per-arm results, and `Completed`.

`InitialHash` is a deterministic 64-bit FNV-1a hash of the seed, exported initial body state, and canonically sorted blocks. `ScheduleHash` covers the seed, tick limit, and ordered events. These are audit hashes, not FlyWire identifiers or recordings.

Ticks are 1-based. Each tick executes the controller input and mover first, then observes all events scheduled for that tick. A death stops the run after that tick's events. `TicksSurvived` counts executed ticks, including a death tick. `DeathTick` is the explicit death event tick, or 0 if no death was observed. `HighestRung` is the maximum explicitly observed `EventRung`, or 0 if none was observed. Events after death are not observed. Position and movement never infer a rung or death.

## Checked runs and incomplete results

A successful checked run has `Completed=true`, including a run that ends on an observed death. On a controller error, `RunChecked` returns immediately with `Completed=false` and a `ControllerError` identifying the arm and 1-based tick. The failed tick's input is not executed, its mover is not ticked, its scheduled events are not observed, and the controller is not retried. Inputs and observed events from earlier ticks remain available for audit. Any score on an incomplete result describes only those earlier ticks and is not a completed survival score.

`RunMatchedChecked` preserves the identical seed, initial hash, schedule hash, tick limit, and scheduled-event checks. If an arm fails, it returns the partial `Match` with `Completed=false`, including results through the failed arm and its incomplete result; later arms are not executed. The returned error identifies the failing arm and tick. Existing `Run` and `RunMatched` remain available for infallible controllers, and `AdaptController` connects them to the checked API.

## Made-up link shuffling

`Link` contains synthetic integer `Source`, `Destination`, and `Strength` labels. `ShuffleLinks(links, seed)` returns a new slice and leaves the input unchanged. It deterministically permutes the destination labels across the made-up link set using the supplied seed. Source and strength stay in their original slots, preserving every source's outgoing-link count and strength multiset; the global destination multiset is also preserved. If a random permutation leaves every destination unchanged and at least two distinct destinations exist, a one-place rotation guarantees a destination change. A one-link or single-destination input cannot be changed by permuting its existing destinations.

`FixedShuffleSeeds` contains exactly 0 through 9. Tests use only made-up links and check determinism, unchanged input, per-source counts and strength multisets, and destination changes for every fixed seed. This is not a real FlyWire bundle shuffle or brain adapter.

## Synthetic selfcheck

Run from the repository root:

```sh
go run ./cmd/flyarena selfcheck
```

The command uses fixed scenario seeds 1 through 30 and three fresh arms per world: `still`, `forward`, and `coin`. The coin arm uses a fresh adapter with hold duration 2 and seed `1000 + scenario seed`. A literal expectation table in `cmd/flyarena` fixes every score. The command prints `synthetic harness check; not a fly result`, then one auditable line per arm with scenario seed, arm, initial hash, schedule hash, survived ticks, death tick, and highest rung. It exits 0 only when all 30 worlds and all 90 arm scores match; a score mismatch exits nonzero. Repetition produces byte-identical output. Unknown or malformed commands exit 2.

## Targeted checks

```sh
go test -count=1 ./flyarena ./cmd/flyarena
go test -race -count=1 ./flyarena
go vet ./flyarena ./cmd/flyarena
gofmt -l flyarena cmd/flyarena
git diff --check
```

The tests cover fresh identical configurations, exact event schedules, execution of different inputs, death/rung/survival scoring, independence of synthetic worlds, all ten shuffle seeds, the parameterless coin-flip adapter boundary, deterministic selfcheck output, and nonzero selfcheck exit on an injected mismatch. Checked-run tests also cover first- and middle-tick controller errors, no failed-tick mover/event advancement or retry, preserved audit data, explicit incomplete results, partial matched returns, failing-arm identification, stopped later arms, and exact Task 15 equivalence through the infallible and coin-flip adapters.

## Not tested

No real wiring or real brain adapter was tested. No real FlyWire bundle or real shuffled bundle was loaded or shuffled. No Minecraft server, live world/reset adapter, FPGA card, or live fly was used. No real 30-world or scored survival comparison was tested, and no Stage 3 survival result is claimed. The scores and hashes here are synthetic harness checks only. The `mind` package is neither imported nor depended on.

## Intermediate failures

None in the targeted tests or checks. No pass mark, fixed seed, expectation, or test case was changed.
