# Task 12: an offline flybody tick loop

## What and why

Build the first `flybody` loop that joins an existing game world and frame, `senses`, an appetite table, a brain client,
motor-key translation, `body.Mover`, and `record.Writer`. This is an offline integration slice, not a playable Minecraft fly.
The live player currently exposes no world, yaw or entities to its key callback, and tasks 5 and 7 have not landed; do not
claim or imitate live brain control.

## Required shape

Work in a new root package `flybody/` and add `docs/flybody.md`. Do not edit existing packages. In particular, do not touch
`player/`, `mind/`, `cmd/handcheck/`, `cmd/wiretest/`, `tools/blockdata/`, `go.sh` or `.gitignore`.

Keep these boundaries:

- A `Brain` interface must match `flyclient.Client.Tick`, so the real client is used without a wrapper that changes ticks.
- A `Recorder` interface must match `record.Writer.WriteTick`.
- A game world interface must combine `senses.World` and `body.World`; the real `world.World` already satisfies both.
- One loop tick must call the real `senses.Sensor.Tick`, build a 32-entry `flyclient.Tick`, call the brain exactly once,
  translate its response to `body.Input`, advance the supplied `body.Mover` exactly once, and record that completed tick.
- The motor translator may receive only the brain response and current yaw. It must not receive the world, entities, sensor
  reading, display rows, appetite table or a target. It returns `body.Input` (and optionally an error); the loop does not
  choose a target, direction, path or unstick behaviour.
- Return the input, response, keys and resulting position for inspection. Do not return `Reading.Things` into the brain or
  motor path.

## Sensory input and appetites

- Configure independent channels by kind, left/right side, signal and input-group number. Support sight, looming and touch;
  do not add or use smell strength in this task.
- Each channel has a non-negative finite gain and is multiplied by the non-negative finite appetite for its kind. Sum
  independent contributions only: no nearest/best/target selection, comparison between kinds, or direction choice.
- Group 0 is reserved. Reject a channel assigned to group 0 and always send strength 0 there. Provide a connect helper that
  refuses a non-empty group-0 cell list before dialling, then delegates to `flyclient.Connect` unchanged.
- Validate group numbers, gains, appetites and all 32 strengths. Return errors rather than clipping NaN, infinity, negative
  or out-of-range values.
- A new-life tick must start with fresh sensor history while passing the new-life flag to the brain. Pass learn and forget
  flags through unchanged.

## Errors and recording

- If the brain returns an error, including `flyclient.ErrMayHaveRun`, do not translate keys, move, record or retry; return
  the error so the caller can stop and reconcile the service step.
- If recording fails after movement, return that error and do not retry the brain tick.
- Record through the real `record.Writer` with `position` and `keys` extras accepted by `flyview`. Preserve the exact brain
  input and response.

## Done means

Write these pass marks before running the checks; do not change them after seeing a result.

1. `go test -count=1 ./...`, `go test -race -count=1 ./flybody`, and `go vet ./...` pass; `gofmt -l flybody` prints nothing.
2. Unit tests using the real sensor and mover prove: independent left/right channel and appetite scaling; no use of smell or
   `Reading.Things`; identical strengths when only display rows differ; group-0 channel and non-empty group-0 connect
   refusal; strength 0 at group 0; invalid values are errors; exact motor keys are applied once; new life clears sensor
   history; and learn/forget/new-life flags pass through.
3. Error tests prove one brain call and no key translation, movement, recording or retry after a brain error, including an
   uncertain tick; a recorder error is returned after one move without another brain call.
4. An integration test builds and starts the real `flyd -brain sim` on `brain/testdata/small`, connects through the new
   helper with group 0 empty and at strength 0, and runs a fixed-seed 20-tick life through the real loop, sensor, mover,
   `flyclient.Client` and `record.Writer`. The motor translator and cell IDs are explicitly made-up test fixtures. Read the
   recording back and require 20 ticks, 0 lost ticks and 0 mismatches in every brain input/response and position/keys extra.
   Do not retry seeds or drop a failed tick.
5. `docs/flybody.md` states how to run the tests and the exact limits: offline synthetic game frames only; no live server
   adapter, real cell map, smell drive, feeding/hands, pathfinding or scored behavior. The report must say that real FlyWire
   wiring and live Minecraft control were not tested.

## Rules

- New code is Go, with no new dependencies. Tests may use only made-up cell IDs and the existing small test bundle; no
  FlyWire data, real cell numbers or recordings go in the repo.
- No personal details, private addresses, keys or machine paths in files. Don't commit. Don't weaken existing tests.
- This task must not produce a demo that appears to be brain-controlled live play. A scripted motor translator is test
  scaffolding only and must be labelled as such.

## Verification log

- Final lead runs passed uncached `go test -count=1 ./...`, `go test -race -count=1 ./flybody` (2.106 s), `go vet ./...`,
  the `gofmt` check and `git diff --check`. The fixed-seed integration assertions passed in both Go runs: 20 ticks, 0 lost
  ticks and 0 input/response/extras mismatches, followed by 0 non-timing replay mismatches.
- An additional external probe, not added to the repo, accepted two channels summing exactly to the input limit and refused
  two individually valid channels summing to 19999.998807907104 spikes/s against the 9999.999403953552 limit.
- Two intermediate failures were in the new fixtures, not production code: an over-range case initially had zero appetite,
  and a reference mover was copied after rather than before the loop tick. Only those new fixtures were corrected. No pass
  mark, seed, tick count, mismatch threshold or existing test changed.
- Real FlyWire wiring and live Minecraft control were not tested. The integration uses the small made-up bundle and a
  scripted motor translator.
