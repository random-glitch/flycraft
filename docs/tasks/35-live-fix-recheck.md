# Task 35: independent recheck of the live-adapter fixes

## What and why

Task 32 addressed Task 30's five blockers, and lead review corrected the relative-rotation base. Obtain a fresh read-only recheck before the player changes join Task 18 and the flybody/command changes join Task 16.

## Allowed files

Edit only `docs/tasks/35-live-fix-recheck.md`.

Read the current `player/player.go`, `player/packets.go`, `player/live_yaw*`, `player/live_run*`, `flybody/live*`, `cmd/flybody/*`, Task 30, Task 32, and their tests. Do not edit source or any other file and do not commit.

## Required investigation

1. Recheck every Task 30 blocker against the current code and tests: server-only LiveYaw, confirmed execution, joined errors, final status on every exit, and exactly one external Build.
2. Verify relative player-position rotation still uses current emitted yaw/pitch while server-reported yaw/pitch are updated separately and returned by LiveYaw.
3. Trace manual not-ready/no-op behavior, runner acknowledgement without a pending tick, recorder failure inside acknowledgement, context/connection exit, and pending-tick disposal. Identify any silent success, duplicate record, omitted error, automatic retry, or failed-tick record.
4. Check that Task 29 brain-kind rejection/header behavior and the brain-decides/body-obeys boundary remain intact.
5. Report concrete remaining blockers with file/line references, or explicitly state none in the reviewed scope. Distinguish optional improvements from blockers.

## Done means

1. The spec contains a requirement-by-requirement verdict and exact remaining actions.
2. No tests or external systems are required; if any command is run, report it exactly. No Minecraft, card, network service, bundle, or current latch output may be used.
3. No source edit or background process occurs. Scoped privacy review and `git diff --check` pass.
4. State that static recheck is not a real-server/card/result pass and does not close Task 7 or Stage 2.

## Independent read-only recheck result

Static review only. I inspected the current player, live-loop, configuration, command, validator, and test code. I did not edit source, run tests or vet, use Minecraft/cards/network services, access bundle or current latch output, start a background process, or commit.

### Requirement-by-requirement verdicts

| Requirement | Verdict | Static evidence |
|---|---|---|
| Server-only `LiveYaw`, separate emitted orientation, and relative server rotation | Pass | `player/player.go:66-69,138-139,180-257` keeps `serverYaw`/`serverPitch` separate and changes only `currentYaw`/`currentPitch` on an emitted tick. `player/packets.go:198-208` uses `currentYaw`/`currentPitch` for relative flags and then updates both server fields. `player/live_yaw.go:5-11` returns only `serverYaw` under the session lock. `player/live_yaw_test.go:66-94` covers emitted-yaw independence, relative rotation, pitch, and spawn reset. |
| Explicit execution acknowledgement and confirmed-once recording | Pass | `player/player.go:180-257` returns `false` for not-ready and write failures and `true` only after the tick path completes. `player/live_run.go:15-20,73-79` requires and calls the acknowledgement with that outcome. `flybody/live.go:199-245,320-352` calls `finish` only for a confirmed, error-free execution; `finish` writes once at `flybody/live.go:428-440`. Pending runner records are cleared before finalization and discarded with `ErrLiveUnconfirmed` on an unconfirmed exit at `flybody/live.go:299-307`. Tests at `flybody/live_test.go:590-666` and `player/live_run_test.go:102-163` cover these paths. |
| Manual not-ready/no-op and runner acknowledgement without a pending tick | Pass for the specified no-op semantics | Manual pre-ready and `(executed=false, tickErr=nil)` outcomes return an unexecuted result without recording; a post-status error still stops (`flybody/live.go:208-244`). A no-pending `(false, nil)` runner acknowledgement is the corresponding not-ready no-op and does not record; no-pending `executed=true` or a tick error stops with an error (`flybody/live.go:320-327`). No duplicate `finish` call or failed-tick record was found. If strict rejection of an unexpected no-pending `(false, nil)` is desired, that needs callback/status tracking and is optional hardening, not a Task 32 blocker. |
| Recorder failure during acknowledgement and error preservation | Pass | `flybody/live.go:329-351` clears the pending record before `finish`, and a recorder error stops the loop without retrying it. `flybody/live.go:580-593` joins later stop errors instead of hiding them; `flybody/live.go:299-317` also joins final status and runner errors. `flybody/live_test.go:668-687` covers recorder plus later runner errors. |
| Final status, final errors, context/connection exit, and pending disposal | Pass on the actual runner-return path | `flybody/live.go:299-317` checks pending disposal, final kick/death/correction status, and `runErr` after every return from the runner invocation, including no-pending exits; `stop` preserves all of them. Tests at `flybody/live_test.go:650-715` cover unconfirmed pending exit, combined errors, and final status without pending. The early unsupported-runner/already-stopped returns at `flybody/live.go:247-256` do not invoke a runner; adding a final status check there would be optional API hardening, not a blocker in the reviewed production runner path. |
| Exactly one external `Build` | Pass | `flybody/live_config.go:37-78` decodes and validates without calling `Build`; construction is in `Build` at `flybody/live_config.go:165-177`. `cmd/flybody/main.go:170-181` calls the injected `buildLiveExternal` once, whose default is the single `Build` call at `cmd/flybody/main.go:48-50`. `cmd/flybody/main_test.go:381-399` checks the call count. |
| Task 29 brain-kind rejection and header behavior | Pass | Exact `software`/`card` validation is at `cmd/flybody/main.go:160-167`, before setup in parsing at `cmd/flybody/main.go:118-120` and again before configuration/connection/recording/join at `cmd/flybody/main.go:170-198`. The validated value is written to the header at `cmd/flybody/main.go:198-203`. `cmd/flyreplay/livecheck.go:158-175` accepts exactly those values. Tests at `cmd/flybody/main_test.go:305-399` and `cmd/flyreplay/livecheck_test.go:185-247` cover rejection and both valid kinds. The header remains structural metadata, not backend provenance (`docs/flybody-live.md:21`). |
| Brain-decides/body-obeys boundary | Pass in the reviewed live path | `flybody/live.go:354-425` builds sensory input, calls the brain once, validates the response, and calls only `translate(response, yaw)` for motor output. `flybody/live.go:393` forces group 0 strength to zero. The reviewed live path contains no target picking, path planner, hands, feeding, display-row drive, smell drive, or authored unstick policy. |

### Remaining blockers and actions

**Remaining blockers: none in the reviewed static scope.** No required source action remains for the five Task 30 blockers or the Task 32 fixes. Optional, non-blocking hardening is limited to adding a malformed-runner no-pending-acknowledgement test and, if the API contract is broadened, final-status checks on the early returns at `flybody/live.go:247-256`.

### Checks and limits

- Commands run: `git status --short && git diff -- player/player.go player/packets.go player/live_yaw.go player/live_run.go flybody/live.go flybody/live_config.go cmd/flybody/main.go docs/tasks/35-live-fix-recheck.md` (read-only status/diff); `git diff --check`; `git diff --no-index --check /dev/null docs/tasks/35-live-fix-recheck.md` (both whitespace checks produced no output).
- Scoped privacy inspection found no private addresses, credentials, machine paths, or FlyWire bundle contents in the reviewed files; reviewed fixtures use made-up values. No bundle or current latch output was accessed.
- This is not a real-server, real-card, or real-result pass. No test, race, vet, or formatting command was run during this recheck; existing tests were inspected statically. It does not close Task 7 or Stage 2. No source edit, background process, or commit was made.
