# Task 30: independent pre-landing live-adapter review

## What and why

Task 16/18/29 drafts will become the real recording path after Task 7 lands. Obtain an independent read-only safety and contract review before the lead stages them; passing made-up tests alone is not enough.

## Allowed files

Edit only this spec. Read the uncommitted `flybody/live*`, `cmd/flybody/`, `mind/`, `motor/`, `player/live*`, `cmd/flyreplay/livecheck*`, and their Task 7/16/18/29 documents, plus landed interfaces they call. Do not edit any other file or use Minecraft/cards/network/FlyWire data.

## Required investigation

- Check every original Task 16/18 pass-mark requirement against the actual draft: exact group catalogue and empty/zero group 0, one brain call per executed tick, server yaw only, response+yaw-only motor translation, external scales/correction/thresholds, pre/post server state, new-life/learn/forget flags, and exact steps.
- Trace ordinary and uncertain brain errors, recorder errors, kick/death/correction, and cleanup. Look for automatic retries, failed-tick execution, omitted errors, or a partial recording presented as complete.
- Review the Task 29 brain-kind option and validator for side-effect-free rejection and honest provenance limits. Check that no display row, smell drive, hands, target, path, planner, or authored unstick entered the production path.
- Report concrete issues with file/line references and severity. Distinguish blockers from optional improvements; do not invent an issue to justify changes.

## Done means

1. This spec contains a requirement-by-requirement verdict table and exact blocker/fix list, or explicitly says no blocker was found within the reviewed scope.
2. It states that review is not a real-server/card/result pass and does not close Task 7 or Stage 2.
3. No code or documentation other than this spec is changed; no new measurement is claimed.
4. `git diff --check` passes for this spec, scoped privacy review finds no private data, and no background process remains.

## Rules

- Read-only except for this spec; no commit. Record intermediate failures exactly.

## Independent review result

Static review only. No test, measurement, Minecraft server, card, network, or FlyWire-data run was performed for this review.

### Requirement-by-requirement verdicts

| Original requirement | Verdict | Static evidence |
|---|---|---|
| Adapt the real session, sensor, channel mapper, brain client, and recorder with a fakeable game side | Pass | `flybody/live.go:26-59` defines the game/runner interfaces and real session adapter; `cmd/flybody/main.go:225-246` wires the real components. |
| At most one brain call per executed tick and exact requested steps | Pass for the normal prepared-tick path; execution accounting is failed below | `flybody/live.go:317-328` makes one `Brain.Tick` call; `flybody/live.go:454-464` requires `StepsDone` to equal the requested steps. |
| Translate only the brain response and current yaw; no target, direction, path, or unstick choice | Pass for the motor path; the yaw source is failed below | `flybody/live.go:334-348` calls only `Translate(response, yaw)` and constructs keys; `motor/motor.go:42-79` implements the response-only translation. |
| No hands, feeding, smell drive, display rows, planner, or authored live policy in the production path | Pass in the reviewed path | `flybody/channels.go:69-110` consumes sight/looming/touch signals, not `Signal.Smell` or `Reading.Things`; the reviewed live command does not call hands, feeding, target, path, or unstick APIs. |
| Build sensory input from server position, yaw, blocks, and entities | Fail because yaw is not kept server-only | `flybody/live.go:368-412` uses status, blocks, and entities, but `flybody/live.go:291-297` obtains yaw through the defective `LiveYaw` path described below. |
| Exact 32-group catalogue, order, and empty group 0 at connect | Pass on the command path; optional public-API hardening noted below | `flybody/live_config.go:80-127` derives and compares the complete catalogue; `flybody/live.go:130-135` validates group 0 before connecting. |
| Group 0 strength zero on every tick | Pass | `flybody/channels.go:104` and `flybody/live.go:316` force group 0 to zero. |
| External cells and motor configuration; no hardcoded scales, correction, or thresholds | Pass for configuration values; the single-build requirement is failed below | `flybody/live_config.go:26-34,95-127` and `motor/motor.go:13-39` take all values from the caller. |
| `LiveYaw` returns current server-reported yaw under the session lock and rejects nil | Fail | `player/live_yaw.go:5-11` locks and rejects nil, but returns the same `currentYaw` that `Session.Tick` overwrites with emitted keys at `player/player.go:189-194`. |
| `RunLive` preserves pacing, game handling, cleanup, and callback-error return before `Session.Tick` | Pass in `player`; flybody pending-tick accounting is failed below | `player/live_run.go:11-70` mirrors `Run` and returns callback errors at lines 55-60 before the tick at lines 62-64. |
| Motor readout alignment, `mind.Out`, arithmetic, thresholds, and invalid-value rejection | Pass | `motor/motor.go:26-79` checks configuration/readout IDs, uses `mind.Out`, implements the specified arithmetic, and rejects non-finite or out-of-range values without clipping. |
| Record exact brain input/response and distinguish pre-tick sensory state from post-tick state | Partial | `flybody/live.go:477-502` records both state objects and keys, but `finish` can record a pending tick without confirmed execution as described below. |
| New life resets sensor history and learn/forget/new-life flags pass through | Pass at the loop API; real live reset remains untested | `flybody/live.go:288-320` resets the sensor and copies all three flags; `cmd/flybody/main.go:229-231` supplies initial new life only. |
| Stop on ordinary and uncertain brain errors without automatic retry | Pass for the callback-error path | `flybody/live.go:322-328` stops on brain errors, and the stopped guards at lines 185-186 and 222-224 prevent another brain call. |
| Stop on recorder errors | Partial | `flybody/live.go:357-360` stops and returns the recorder error, but the combined runner/finalization path can omit another error below. |
| Stop on kick, death, and position correction | Partial | `flybody/live.go:435-451,361-364` checks these states, but a runner exit with no pending tick does not perform a final status check. |
| Preserve connection cleanup | Pass for the real runner's defer; optional close-error limitation noted below | `player/live_run.go:25-35` closes the client and waits for game handling; `cmd/flybody/main.go:187-224,240-245` closes brain, writer, and session on setup paths. |
| Required command inputs and no hardcoded addresses, real cell lists, personal details, or machine paths | Pass | `cmd/flybody/main.go:82-144` requires flags/environment inputs; the reviewed fixtures use made-up values. |
| Required brain kind, exact `software`/`card` rejection, header value, and structural provenance limit | Pass | `cmd/flybody/main.go:114-116,156-163,194-198` validates before setup and writes the validated value; `cmd/flyreplay/livecheck.go:158-162` accepts exactly those values; `docs/record.md:54` states the provenance limit. |
| Build the external mapper and translator once in `runLive` | Fail | `flybody/live_config.go:74` calls `config.Build()` during loading, and `cmd/flybody/main.go:170-175` calls `external.Build()` again. |
| Offline tests and real-server/card results | Not independently run | Task 30 prohibits new runs; existing verification logs were read but are not treated as a real-server/card/result pass. |

### Exact blocker/fix list

1. **High — yaw can be the previously emitted motor yaw, not server-reported yaw.** `player/live_yaw.go:9-11` returns `currentYaw`; `player/player.go:189-194` overwrites that field with the yaw just emitted by `Session.Tick`, while `player/packets.go:198-207` also writes server position yaw into it. After a motor tick, the next `flybody/live.go:291-297,334` translation can therefore use the previous output yaw. **Fix:** keep server-reported yaw separate from emitted movement yaw, update the former from server packets, and make `LiveYaw` read only that state; add a test that emits a motor yaw and then checks that `LiveYaw` still returns the server yaw.
2. **High — a pending tick can be marked executed and recorded without a confirmed game tick.** In the manual path, `flybody/live.go:198-205` assumes a nil `Tick` error means execution, but `player.Session.Tick` returns nil without doing anything when not ready at `player/player.go:171-177`. In the runner path, `player/live_run.go:53-64` can return a `Session.Tick` error after the callback prepared `l.pending`; `flybody/live.go:256-265` then calls `finish`, which unconditionally sets `Executed=true` and writes the tick at lines 351-359. A sprint/packet write error at `player/player.go:179-187` can therefore produce a false complete record. **Fix:** propagate an explicit per-iteration execution outcome/acknowledgement and call `finish` only for confirmed executions; do not mark or record an unexecuted pending tick as complete.
3. **High — runner and finalization errors can be omitted.** If finalization at `flybody/live.go:256-265` calls `finish` and that returns an error, `l.stop` sets `stopErr`; the later `l.stop(runErr)` at lines 270-272 is a no-op because `stop` is idempotent at lines 505-514, so the returned `l.stopErr` can omit the original runner error. **Fix:** preserve and return the joined runner, finalization, and stop errors rather than relying on the first `stop` call; add a combined-error test.
4. **Medium — final kick/death/correction status is not checked on every runner exit.** Status checks occur in `prepare` and `finish`, but the exit path at `flybody/live.go:256-274` only inspects status through a non-nil `pending`. With no pending tick, a connection exit can return a generic runner error, or a nil context exit can hide a final kick/death/correction. **Fix:** check the final game status on every runner exit and join any status error with the other exit errors.
5. **Medium — external construction/validation happens twice.** `flybody/live_config.go:74` calls `Build` inside `LoadLiveExternalConfig`, and `cmd/flybody/main.go:174` calls `external.Build()` again; this contradicts the single-build decision in `docs/tasks/16-live-adapter.md:43` and `docs/flybody-live.md:37`. **Fix:** make loading decode/required-field validation only, or return the already-built objects, and construct the mapper/translator exactly once in `runLive`.

### Optional improvements (not blockers in the reviewed production path)

- `flybody/live.go:454-464` does not itself reject `response.Type == "error"`; the real `flyclient` rejects error responses at `flyclient/client.go:401-415`, but another `Brain` implementation could supply one. Add an explicit response-type check for defense in depth.
- `flybody/live.go:120-127` checks only the maximum group count and group 0, not exactly 32 or catalogue equality. The command's `Build` path is exact; consider enforcing the same contract at the public `ConnectLive`/`NewLive` boundary.
- `player/live_run.go:25-35` discards the client close error, matching the existing `Run` cleanup style. Consider returning it if cleanup failures must be visible; this was not treated as a new blocker because Task 18 requires preserving `Run` behavior.

### Review limits and checks

- This is not a real-server, real-card, or real-result pass and does not close Task 7 or Stage 2. No new measurement is claimed.
- Scoped privacy inspection and grep of the reviewed live files found no private addresses, credentials, machine paths, or FlyWire bundle contents; reviewed fixtures use made-up IDs and names. FlyWire data was not accessed.
- No background process was started by this review. Only this spec was edited; no commit was made.
- Scoped `git diff --check` and an untracked-file whitespace check for this spec pass with no output.
