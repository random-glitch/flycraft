# Task 20: offline live-recording structural validation

## What and why

Task 16 records pre/post server state alongside exact brain requests and responses. Stage 2 needs an offline check that rejects incomplete or misaligned recordings before an expensive card replay. Add a `flyreplay livecheck` command without changing the recording format or any active Task 16 files.

## Allowed files

Work only in `cmd/flyreplay/`, `docs/record.md`, and this spec. Read `record/`, `flyclient/`, `flybody/live.go`, and tests, but do not edit them. Do not touch `flybody/`, `cmd/flybody/`, `flyarena/`, `mind/`, `motor/`, `player/`, `cmd/wiretest/`, `record/`, `PLAN.md`, `README.md`, `NEEDS.md`, `go.mod`, `go.sum`, `go.sh`, or `.gitignore`.

## Required command and checks

- Add `flyreplay livecheck FILE [-ticks N]`. It is offline: no listener, Minecraft server, card, bundle, or network access. `-ticks` is optional and positive; when supplied, the recording must contain exactly N ticks. Without it, any positive tick count is accepted. Existing `info`, `check`, and `pace` behavior remains unchanged.
- Reject a cut recording, any lost tick, an empty recording, a header with other than 32 input groups, a nonempty group 0, nonpositive header steps, or a readout-count/header-readout mismatch.
- For every tick require: exactly 32 finite nonnegative input strengths with group 0 at zero; positive input steps equal to the header steps; `flyclient.NewRequest(input)` exactly equal to the stored request; a decodable successful response with empty error; `StepsDone` exactly equal to input steps (zero is not an unspecified fallback); response cell IDs exactly equal to header readout order; and exactly one count per cell ID.
- Require the current Task 16 extras contract: post-tick `position` (three finite numbers), `health`, `hunger`, and `keys`; pre-tick `pre_tick` with `position` (three finite numbers), `health`, `hunger`, and `yaw`. Keys must contain finite `forward`, `left`, `yaw`, and `pitch` numbers plus boolean `jump` and `sprint`; forward and left must be within [-1,1]. Missing or wrongly typed fields are mismatches. Do not infer targets, corrections, death, or behavior from positions.
- On success exit 0 and print at least `live recording ticks: N` and `mismatches: 0`. On validation mismatches exit 1, print the failing tick/field and `mismatches: N`; count each failed tick once and each header/recording-level failure once. Malformed files, bad arguments, and read/decode failures may exit 2 as existing commands do. Never retry or rewrite a recording.

## Done means

Pass marks fixed before implementation and test runs:

1. `go test -count=1 ./cmd/flyreplay`, `go test -race -count=1 ./cmd/flyreplay`, `go vet ./cmd/flyreplay`, `gofmt -l cmd/flyreplay` with no output, and `git diff --check` all pass. Existing info/check/pace tests remain unchanged and pass.
2. Made-up recordings prove a valid three-tick file exits 0 with exact tick/mismatch output, `-ticks 3` accepts it, and `-ticks 4` rejects it. No real cell IDs or recordings are used.
3. Table-driven tests independently prove rejection of cut, lost, empty, wrong group count, nonempty group 0, bad header steps/readout count, wrong expected tick count, wrong strength count/value/group 0, wrong input steps, stored-request mismatch, unsuccessful/error response, zero/short/wrong StepsDone, missing/reordered/different response cell IDs, wrong count length, and every required pre/post/keys field or type/range violation. Each case identifies the expected tick/field and exits 1 rather than panicking or silently accepting.
4. Tests prove one failed tick is counted once even if it has several defects, multiple failed ticks are counted separately, and header/recording-level failures are counted once. No case is dropped or retried after a failure.
5. `docs/record.md` documents the command, output/exit codes, and exact external contract. It states plainly that structural validation does not prove real-game origin, an error-free adapter exit, absence of server corrections, real wiring, or Stage 2 timing/correctness; those still require the adapter result and the separate replay/card runs.

## Rules

- Go only, existing modules only. No FlyWire data/cell IDs, real recordings, private addresses, personal details, or machine paths in the repo.
- This is validation only. No planner, pathfinder, target picking, motor policy, or authored unstick behavior.
- Do not edit `PLAN.md` or `README.md`; do not commit or publish. Run only targeted tests and leave no background processes. Record every intermediate failure in this spec.

## Verification log

- The pass marks above were fixed before implementation; no rejection cases were weakened or dropped.
- `go test -count=1 ./cmd/flyreplay` — PASS. The made-up three-tick recording, optional `-ticks 3`, rejecting `-ticks 4`, and the independent rejection tables passed.
- `go test -race -count=1 ./cmd/flyreplay` — PASS.
- `go vet ./cmd/flyreplay` — PASS with no output.
- `gofmt -l cmd/flyreplay` — PASS with no output.
- `git diff --check` — PASS with no output.
- The `livecheck` path uses no listener, Minecraft server, card, bundle, or network access. The required package tests include their pre-existing local `flyd` fixtures, which were started and stopped; no real Minecraft server, card, real recording, or FlyWire data was used. No intermediate test or check failures occurred.
- Lead review repeated the uncached normal/race tests, vet, gofmt and diff checks successfully. A separately compiled CLI accepted a temporary made-up one-tick recording with `-ticks 1` (`live recording ticks: 1`, `mismatches: 0`), rejected `-ticks 2` with exit 1 and `mismatches: 1`, and returned exit 2 for a missing file. These were structural checks only, not a real-game or Stage 2 result.
