# Task 19: fallible arena controllers and explicit incomplete results

## What and why

The synthetic arena currently accepts only infallible `Next() body.Input` controllers. Real and shuffled brain adapters need to stop a match on brain/transport errors without retrying or presenting a partial run as a completed score. Extend the offline harness while preserving the Task 15 coin-flip API and synthetic selfcheck.

## Allowed files

Work only in `flyarena/`, `cmd/flyarena/`, `docs/flyarena.md`, and this spec. Read other packages but do not edit them. In particular, do not touch `mind/`, `motor/`, `cmd/wiretest/`, `player/`, `flybody/`, `cmd/flybody/`, `brain/`, `world/`, `body/`, `PLAN.md`, `README.md`, `go.mod`, `go.sum`, `go.sh`, or `.gitignore`.

## Required shape

- Keep the existing `Controller`, `ControllerFunc`, `CoinFlip`, `NewCoinFlipAdapter`, and parameterless coin-flip `Next() body.Input` APIs working. The coin-flip adapter must still receive no sensory, world, position, target, brain-response, or yaw input.
- Add a fallible controller boundary whose method returns `(body.Input, error)`, plus checked single-run and matched-run entry points. Existing infallible controllers must be adaptable without changing their behavior.
- A checked run calls the controller at most once per executed tick. On a controller error it returns immediately: no key execution, mover tick, scheduled-event observation, or retry for that tick. Identify the arm and tick in the error.
- Results must explicitly distinguish a completed run from one stopped by a controller error. A partial result must never look like a successful survival score. Preserve the executed inputs and observed events before the error for audit.
- Checked matched runs must preserve Task 15's identical seed/initial hash/schedule checks and identify the failing arm. Do not silently continue later arms after a failure; return the partial match and error for audit.
- The arena still only executes returned `body.Input`; it never chooses a target, direction, path, or unstick action.

## Done means

Pass marks fixed before implementation and test runs:

1. `go test -count=1 ./flyarena ./cmd/flyarena`, `go test -race -count=1 ./flyarena`, `go vet ./flyarena ./cmd/flyarena`, `gofmt -l flyarena cmd/flyarena` with no output, and `git diff --check` all pass.
2. Made-up controller tests prove first-tick and middle-tick errors stop immediately with exactly one call for the failed tick, no mover/event advancement on that tick, no retry, preserved prior audit data, explicit incomplete status, and arm/tick error identification. Successful checked runs retain exact Task 15 scores and event behavior.
3. Matched-run tests prove identical initial configurations, failing-arm identification, partial-match return, and no later arm execution after failure. Existing infallible and coin-flip adapters pass unchanged behavior tests.
4. Capture `go run ./cmd/flyarena selfcheck` before editing as the baseline. After editing, two runs must both exit 0 and be byte-identical to that baseline and to each other: 30 fixed synthetic worlds, 90 arms, `mismatches=0`, and `synthetic harness check; not a fly result`. Do not change fixed seeds, expectations, or output to make this pass.
5. `docs/flyarena.md` documents the new boundary and incomplete-result semantics and states plainly that no real wiring, real brain adapter, Minecraft, live reset, or scored survival comparison was tested.

## Rules

- Go only, existing modules only. No FlyWire data/cell IDs, recordings, private addresses, personal details, or machine paths in the repo.
- The brain decides and the body obeys. No pathfinder, planner, target picking, or authored unstick behavior.
- Do not edit `PLAN.md` or `README.md`; do not commit or publish.
- Run only targeted tests for the allowed packages. Leave no background processes. Record every intermediate failure in this spec.

## Verification log

- The pass marks above were fixed before implementation and test runs. No pass mark, fixed seed, expectation, or existing test case was changed or dropped.
- Before editing, `go run ./cmd/flyarena selfcheck` exited 0 and its 8,735-byte output was captured as the fixed baseline.
- After editing, two `go run ./cmd/flyarena selfcheck` runs both exited 0. Each output was 8,735 bytes; byte comparison with the baseline and between the two runs passed. Both contained 30 fixed synthetic worlds, 90 arms, `mismatches=0`, and `synthetic harness check; not a fly result`.
- `go test -count=1 ./flyarena ./cmd/flyarena`: passed for both packages.
- `go test -race -count=1 ./flyarena`: passed.
- `go vet ./flyarena ./cmd/flyarena`: passed with no output.
- `gofmt -l flyarena cmd/flyarena`: no output.
- `git diff --check`: passed with no output.
- Made-up tests passed for first-tick and middle-tick errors, exact call counts, no failed-tick mover/event advancement or retry, preserved prior inputs/events, incomplete results, arm/tick identification, partial matched results, stopped later arms, identical configurations, and exact Task 15 infallible/coin-flip behavior.
- No intermediate targeted test or check failures occurred.
- Not tested: real wiring, a real brain adapter, a real FlyWire bundle or real shuffled bundle, Minecraft, live reset, FPGA cards, and a real or scored 30-world survival comparison. No Stage 3 survival result is claimed.
- Lead review repeated the targeted normal/race/vet/format/diff checks successfully and added a public `RunChecked` regression test proving that a middle-tick error returns the partial result, not only the internal execution helper's result. Two lead selfchecks were each 8,735 bytes and byte-identical to each other and to the captured pre-edit baseline: 30 worlds, 90 arms, `mismatches=0`.
- Landing history: `b714ea2` was refused because its parent `9666ce7` lacked the then-uncommitted `mind/` dependency; the targeted Task 19 checks had passed. The Task 18 change was backed out in `c8859d2`, which retained these Task 19 changes and landed publicly. No failed check or run was discarded or retried to obtain a different result.
