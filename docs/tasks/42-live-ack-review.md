# Task 42: review live tick acknowledgement semantics

## What and why

Task 30 and Task 32 require that not-ready and failed game ticks are never recorded as confirmed executions. In the current draft, `player.Session.TickLive` returns `true, nil` in its default switch branch when a ready body tick needs no movement packet. Determine whether that is correct confirmed body execution or an acknowledgement bug; do not assume either answer. Also check the adjacent sprint-write and runner-pending paths for untested acknowledgement gaps.

## Allowed files

Edit only `docs/tasks/42-live-ack-review.md`. Read `player/player.go`, `player/live_run.go`, `player/live_run_test.go`, `player/live_yaw_test.go`, `flybody/live.go`, `flybody/live_test.go`, and Tasks 30, 32, and 35. Do not edit source, tests, other specs, PLAN/README/NEEDS, module files, Task 7 packages, or any active-worker file. Do not commit.

## Required review

1. Build a case table for not-ready, ready with a successful packet write, ready with no packet required, sprint command success followed by movement-packet failure, movement-packet write failure, and runner exit with a pending tick.
2. For each case, state the current `(executed, error)` behavior, whether `flybody.LiveLoop` calls `finish` or writes a recording tick, and whether that matches the exact Task 30/32 contract.
3. Distinguish a ready body tick that intentionally needs no server packet from a not-ready no-op. Do not broaden the contract or change pass marks.
4. Identify exact existing test coverage and any missing made-up regression case. Classify each finding as a blocker or optional hardening, with file/line evidence and the smallest appropriate correction if needed.
5. Recheck that acknowledgement cannot record twice and that callback/tick/runner/final-status errors remain visible. Do not invent a real-server result.

## Done means

1. The report gives an explicit semantics verdict for every required case and cites exact source/tests.
2. Any blocker is reproducible from the code and has a minimal proposed test/fix; optional coverage gaps are labeled separately.
3. Scoped whitespace and manual privacy checks pass. No bundle/cell data, current latch output, external system, real server/card, or background process is used.
4. No source or test is changed, no experiment or test suite is run, and no behavioral/live/Stage 2 claim is made.

## Static acknowledgement review result

Static made-up-code review only. No tests or experiments were run, and no real-server, real-card, or live-result claim is made.

### Verdict

**No blocker was found in the required acknowledgement paths.** The default `return true, nil` at `player/player.go:242-243` is reached only after readiness has passed and the ready body step has run (`mover.Tick` and `ticks++` at `player/player.go:209-210`). A ready tick that intentionally needs no movement packet is therefore a confirmed successful body execution for the Task 32 recording contract, not the not-ready no-op at `player/player.go:184-186`. `LiveLoop` should call `finish` and record it once. This is a static control-flow verdict, not server-side confirmation.

### Required case table

| Case | Current `(executed, error)` behavior | `flybody.LiveLoop` finish/record behavior | Task 30/32 verdict |
|---|---|---|---|
| Not ready | `(false, nil)` at `player/player.go:184-186`, before the body step | Manual pre-ready preparation returns no pending tick at `flybody/live.go:361-364`; if the ticker is invoked, `Tick` returns unexecuted without `finish` at `:222-238`. Runner acknowledgement clears any pending record and does not finish at `:329-347`; a no-pending `(false, nil)` ack is ignored at `:320-327`. No recording. | Matches: a not-ready no-op is not confirmed and is not recorded. |
| Ready, successful packet write | `(true, nil)` after `s.write` succeeds and sent state is updated at `player/player.go:245-257` | Manual path calls `finish` at `flybody/live.go:239-244`; runner path calls it at `:349-351`. `finish` sets `Executed=true` and calls `WriteTick` at `:428-436`. | Matches: one confirmed successful execution is recorded once per acknowledgement. |
| Ready, no packet required | `(true, nil)` at `player/player.go:242-243`, after the body step at `:209-215`; no movement write is needed | The same manual/runner `finish` path records once at `flybody/live.go:428-436`. | Matches: intentional packet suppression is not a failed tick and is distinct from not-ready. |
| Sprint command succeeds, then movement packet fails | Sprint write/state update occurs at `player/player.go:192-196`; the body step follows, and the movement write returns `(false, err)` at `:245-246` | Manual tick-error return skips `finish` at `flybody/live.go:228-230`. Runner acknowledgement clears pending and takes the tick-error branch without `finish` at `:329-341`; the runner returns the tick error at `player/live_run.go:73-79`. No recording. | Matches: the failed game tick is not confirmed or recorded, even though its local body step may already have occurred. |
| Movement packet write fails | `(false, err)` at `player/player.go:245-246` | Manual and runner tick-error paths skip `finish` as above; no recording. | Matches the failed-tick exclusion. |
| Runner exits with a pending tick | No tick acknowledgement arrives; the pending result is discarded with `Executed=false` and `ErrLiveUnconfirmed` at `flybody/live.go:299-307` | No `finish` or `WriteTick`; final status and runner errors are then joined at `:308-315` and `:580-593`. | Matches: an unconfirmed pending record is discarded and the exit is an error. |

### Coverage and optional hardening

Existing made-up coverage is useful but not complete for the two packet-sequencing cases:

- `player/live_run_test.go:102-120` checks not-ready `(false, nil)` and failing writes with `Sprint=true, Yaw=20`. `failAt=1` is the sprint-write failure; `failAt=2` covers a successful sprint write followed by movement-write failure. It does not cover a movement-only write failure with sprint unchanged.
- `player/live_run_test.go:122-163` checks `RunLiveWithAck` ready/not-ready outcomes and callback-error return; `:165-211` checks that a callback error skips the tick and cleans up. `player/live_yaw_test.go:66-76` checks a successful emitted-yaw tick. The old standing-still test at `player/player_test.go:147-159` indirectly exercises no-packet ticks, but `Tick` discards the boolean at `player/player.go:175-177` and does not assert live recording.
- `flybody/live_test.go:590-648` checks fake not-ready, write-error, and confirmed outcomes in manual and runner modes, including record counts. `:650-666` checks pending runner exit, `:668-687` checks recorder plus runner errors, and `:689-715` checks final-status plus runner errors.

Optional test hardening, **not blockers**:

1. Add an explicit ready/no-packet regression asserting `(true, nil)`, no movement packet, a body-tick increment, and exactly one `LiveLoop` recording in manual and runner modes. The current code already has the correct control flow; the missing assertion is coverage only.
2. Add a standalone movement-packet write failure with sprint unchanged, asserting `(false, err)` and zero recordings through both live-loop paths. The existing player fail-at cases cover sprint failure and sprint-success/move-failure, while the flybody fake write-error case does not exercise player packet sequencing.
3. Optionally add duplicate/no-pending acknowledgement and pending-exit-with-nil-runner-error cases. The code clears pending before `finish` (`flybody/live.go:329-335`), rejects an executed ack without pending at `:320-326`, and discards pending on runner exit at `:299-307`; these are hardening opportunities, not observed contract violations.

### Error and privacy recheck

Callback errors return before `TickLive`/acknowledgement at `player/live_run.go:67-71`; tick outcomes are acknowledged and tick errors returned at `:73-79`. Runner/final-status errors remain visible through the finalization and joining logic at `flybody/live.go:299-317,580-593`. Clearing pending before `finish` prevents a second acknowledgement from recording the same pending tick again. No duplicate record or omitted error was found in the specified paths.

Manual scoped privacy inspection found no private addresses, credentials, machine paths, bundle/cell data, or current latch output in the reviewed material; fixtures use made-up values. Scoped whitespace check: `git diff --check -- docs/tasks/42-live-ack-review.md` — passed with no output. No bundle/cell data, latch output, external system, real server/card, test, experiment, background process, source edit, or commit was used. This static review does not close Task 7 or Stage 2.
