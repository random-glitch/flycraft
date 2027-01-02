# Task 44: add live acknowledgement regression coverage

## What and why

Task 42 found no production blocker but identified optional coverage gaps. Add focused made-up regressions for the real player's ready/no-packet execution and standalone movement-packet write failure, and make the existing manual/runner confirmed-recording assertion explicit for the no-packet semantics. Do not change production behavior unless a test exposes a real contract violation; if that happens, stop and report it rather than weakening the test.

## Allowed files

Edit only:
- `player/live_run_test.go`
- `flybody/live_test.go`
- `docs/tasks/44-live-ack-tests.md`

Read Task 42 and the existing player/flybody test fixtures. Do not edit production source, other tests/specs, Task 7 packages, Task 18/16 documents, PLAN/README/NEEDS, module files, or active-worker files. Do not commit.

## Required tests

1. In the real player fixture, establish a ready standing state with nothing left unsent, invoke `TickLive` with unchanged keys, and assert `(true, nil)`, a body-tick increment, and no movement packet on the selected no-packet tick. Account for the existing periodic position send rather than assuming every standing tick is packet-free.
2. With sprint unchanged and a movement packet required, inject a made-up movement-write failure and assert `(false, err)`. Keep the existing sprint-write and sprint-success/movement-failure cases intact.
3. In `flybody/live_test.go`, make the confirmed manual and runner cases explicitly assert exactly one recording for confirmed body execution, including the semantics that a ready body tick need not emit a packet. Use the existing fake only for LiveLoop recording behavior; do not claim it tests real player packet suppression. The real player regression above owns that layer.
4. Optionally add the Task 42 pending-exit-with-nil-runner-error case only if it can be added without broadening scope. Duplicate/no-pending acknowledgement hardening is not required.

## Done means

1. The new tests fail if the relevant acknowledgement/recording behavior regresses and use only made-up fixtures.
2. Run and report exactly:
   - `env -u FLYCRAFT_BUNDLE go test -count=1 ./player ./flybody`
   - `env -u FLYCRAFT_BUNDLE go test -race -count=1 ./player ./flybody`
   - `env -u FLYCRAFT_BUNDLE go vet ./player ./flybody`
3. Run gofmt on edited Go files and scoped tracked/untracked whitespace checks; report every failure exactly.
4. Append results and limits to this spec. State that player packet suppression and LiveLoop recording are separate layers, no real server/card/result was tested, and Task 7/Stage 2 remain open.
5. No bundle/cell data, current latch output, external system, real server/card, or background process may be used or left running.

## Results and limits

- `gofmt -w player/live_run_test.go flybody/live_test.go` — passed with no output.
- `env -u FLYCRAFT_BUNDLE go test -count=1 ./player ./flybody` — passed: `ok github.com/random-glitch/flycraft/player 0.492s` and `ok github.com/random-glitch/flycraft/flybody 0.931s`.
- `env -u FLYCRAFT_BUNDLE go test -race -count=1 ./player ./flybody` — passed: `ok github.com/random-glitch/flycraft/player 3.292s` and `ok github.com/random-glitch/flycraft/flybody 3.865s`.
- `env -u FLYCRAFT_BUNDLE go vet ./player ./flybody` — passed with no output.
- `git diff --check -- player/live_run_test.go flybody/live_test.go docs/tasks/44-live-ack-tests.md` — passed with no output.
- `git diff --no-index --check /dev/null player/live_run_test.go`, `git diff --no-index --check /dev/null flybody/live_test.go`, and `git diff --no-index --check /dev/null docs/tasks/44-live-ack-tests.md` — each passed with no output.
- No test, vet, formatting, or whitespace failures were observed.

Player packet suppression and LiveLoop recording are separate layers. The real-player regression covers acknowledgement, body-tick advancement, and packet behavior; the flybody fake covers only LiveLoop recording given a confirmed execution. A ready body tick need not emit a packet. The flybody fake does not test real player packet suppression.

Only made-up fixtures were used. No real server, card, bundle/cell data, current latch output, external system, or background process was used, and no real-server/card/result was tested. Task 7 and Stage 2 remain open. No commit was made.

## Lead verification

- The lead inspected the new real-player no-packet/periodic-position and movement-only failure regressions, plus the explicit manual/runner confirmed-recording branches. Player packet suppression and LiveLoop recording remain separate test layers.
- `env -u FLYCRAFT_BUNDLE go test -count=1 ./player ./flybody ./cmd/flybody ./cmd/flyreplay` — passed for all four packages.
- `env -u FLYCRAFT_BUNDLE go test -race -count=1 ./player ./flybody ./cmd/flybody ./cmd/flyreplay` — passed for all four packages.
- `env -u FLYCRAFT_BUNDLE go vet ./player ./flybody ./cmd/flybody ./cmd/flyreplay` — passed with no output.
- `gofmt -l player/live_run_test.go flybody/live_test.go` — no output. These remain offline made-up-fixture checks, not a real-server/card/result pass.
