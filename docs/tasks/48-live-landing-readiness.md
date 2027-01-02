# Task 48: audit future Task 18/16 landing readiness

## What and why

Independently audit the uncommitted live-adapter drafts against the approved Task 40 landing split before those commits become critical-path work. This is a static review only; it does not land or close Task 18, Task 16, Task 7, or Stage 2.

## Allowed file

Edit only `docs/tasks/48-live-landing-readiness.md`. Read Tasks 16, 18, 32, 35, 40, 42, and 44 and the current uncommitted motor/player/flybody/cmd/flybody files. Do not edit source, tests, other specs, PLAN/README/NEEDS, Task 7 packages, module files, or active-worker files. Do not commit.

## Review requirements

1. Compare current `git status --short --untracked-files=all` with Task 40's exact Task 18 and Task 16 staging lists. Identify every relevant uncommitted path omitted from, or incorrectly assigned to, either future commit. Explicitly confirm that `mind/`, `cmd/wiretest/`, `docs/decisions.md`, and unrelated specs must remain excluded.
2. Check that the Task 18 dependency on `mind/` and Task 16 dependency on Task 18 are accurately stated. Confirm the narrow existing-player-file exception covers only `player/player.go` and `player/packets.go`.
3. Review the current drafts for contradictions with the reviewed contracts: server yaw/pitch separation, ready/no-packet acknowledgement, failed-tick non-recording, exactly-once confirmed recording, runner final-status/error handling, external motor gains/correction, and no planner/target selection/unstick policy.
4. Check public documentation wording for unsupported live/server/card/Stage 2 claims. Task 16 documentation must retain offline-made-up-fixture limits, and future NEEDS wording must still say no qualifying real recording/run exists.
5. Report exact file/line references and classify each finding as a blocker, optional improvement, or verified-no-finding. Do not propose broad staging or moving Task 7 files into Task 18/16.

## Done means

1. Every current relevant uncommitted path is accounted for in the Task 7/18/16/excluded disposition.
2. Any blocker has an exact file/line reference and a minimal correction recommendation; no source fix is made by this worker.
3. State plainly that this is static/offline review, not a real-server/card/result pass.
4. Run scoped whitespace and manual privacy checks on the report. Do not access bundle/cell data, current latch output, external systems, or background processes.

## Independent Task 48 audit result

Static/offline review only. This does not land or close Task 7, Task 18, Task 16, or Stage 2, and it is not a real-server, real-card, or real-result pass. No tests, race runs, vet, formatting, server/card/network access, bundle or current latch output, background process, staging, or commit was used. Only this report was edited.

### Current status and exact ownership

Task 40's Task 18 list is at `docs/tasks/40-landing-split-checklist.md:48-60`; its Task 16 list is at `:106-120`. The final status recheck used here contains 40 uncommitted paths and no staged paths. An earlier snapshot also showed `docs/tasks/46-flyd-plan-review.md`; it disappeared during this read-only review and `docs/tasks/49-flyd-ordering-revised-plan.md` appeared. The disposition below uses the final recheck; both are unrelated specs and are excluded in either case.

- **Task 18 future commit (10 current paths):** `player/packets.go` (M), `player/player.go` (M), and the untracked paths `player/live_yaw.go`, `player/live_yaw_test.go`, `player/live_run.go`, `player/live_run_test.go`, `motor/motor.go`, `motor/motor_test.go`, `docs/motor.md`, and `docs/tasks/18-motor-yaw.md`. These exactly match the current Task 18-owned portion of Task 40's list.
- **Task 16 future commit (9 current paths):** `flybody/live.go`, `flybody/live_config.go`, `flybody/live_config_test.go`, `flybody/live_integration_test.go`, `flybody/live_test.go`, `cmd/flybody/main.go`, `cmd/flybody/main_test.go`, `docs/flybody-live.md`, and `docs/tasks/16-live-adapter.md` (all untracked). These exactly match the current Task 16-owned portion of Task 40's list.
- **Task 7 and excluded from both future commits (18 current paths):** `mind/mind.go`, `mind/mind_test.go`, and every current `cmd/wiretest/` file: `bundle.go`, `bundle_test.go`, `cells.go`, `cells_test.go`, `engine.go`, `engine_test.go`, `experiments.go`, `experiments_test.go`, `flyd_test.go`, `integration_test.go`, `latch.go`, `latch_test.go`, `main.go`, `parallel.go`, `smell_sets.go`, and `smell_sets_test.go`. In particular, neither `mind/` nor `cmd/wiretest/` may be staged in Task 18 or Task 16 to satisfy a dependency.
- **Other excluded current paths (3):** incomplete `docs/decisions.md`, unrelated `docs/tasks/49-flyd-ordering-revised-plan.md`, and this audit report `docs/tasks/48-live-landing-readiness.md`. No unrelated spec is assigned to either future commit.

Thus every current path is accounted for, and no current Task 18/16-owned uncommitted path is omitted from or incorrectly assigned to its future commit. `PLAN.md` is not currently modified; Task 40 requires a lead-owned Task 18 entry and a separate Task 16 entry before those future staging operations. `README.md` and `NEEDS.md` are also not currently modified; Task 40 requires their lead-owned Task 16 updates. They are not current omissions and must not be edited or broadly staged by this worker.

### Dependency and exception verdicts

- **verified-no-finding:** Task 18 must follow Task 7, and Task 16 must follow Task 18, exactly as stated at `docs/tasks/40-landing-split-checklist.md:22-27`. The dependency is real: `motor/motor.go:10,36,49,56` imports and calls `mind`; `flybody/live.go:63-74` uses `TickLive`, `LiveYaw`, and `RunLiveWithAck`, while `cmd/flybody/main.go:178-186,229-236` uses the Task 18 motor/player APIs. The required order is Task 7, then Task 18, then Task 16.
- **verified-no-finding:** The existing-player-file exception is narrow and covers only `player/player.go` and `player/packets.go`, as stated at `docs/tasks/40-landing-split-checklist.md:16-18` and `docs/tasks/32-live-review-fixes.md:66`. The new `player/live_*` files are separately listed in Task 40; no other existing `player/` file is authorized, and broad `player/` staging remains prohibited.

### Reviewed contract verdicts

| Contract | Classification | Exact static evidence |
|---|---|---|
| Server yaw/pitch separation | **verified-no-finding** | `player/player.go:66-69,138-139,197-203` keeps `serverYaw`/`serverPitch` separate from `currentYaw`/`currentPitch`; `player/packets.go:198-208` uses the current orientation for relative flags and then updates both server fields; `player/live_yaw.go:5-11` returns only `serverYaw` under the session lock. `player/live_yaw_test.go:66-94` covers emitted-yaw independence, relative rotation, pitch, and spawn reset. |
| Ready and no-packet acknowledgement | **verified-no-finding** | Not-ready returns `(false,nil)` at `player/player.go:184-186`. A ready body step runs at `:209-210`; the intentional no-packet default returns `(true,nil)` at `:242-243`, while a successful write returns true at `:245-257`. Sprint and movement write failures return false with the error at `:187-196,245-246`. `player/live_run_test.go:102-166` covers not-ready, write failures, body-tick advancement, periodic position, and no-packet ticks. |
| Failed-tick non-recording | **verified-no-finding** | Manual tick errors and `(false,nil)` skip `finish` at `flybody/live.go:222-244`. Runner acknowledgement clears pending and skips `finish` for tick errors or unexecuted outcomes at `:320-351`; the real runner returns the tick error at `player/live_run.go:73-79`. `flybody/live_test.go:590-652` checks zero records for not-ready/write-error cases and one for confirmed execution. |
| Exactly-once confirmed recording | **verified-no-finding** | Pending is cleared before finalization at `flybody/live.go:329-335`, and `finish` makes one `WriteTick` call at `:428-440`. An unconfirmed runner-exit pending record is discarded with `ErrLiveUnconfirmed` at `:299-307`; a second acknowledgement cannot finish the same pending record. `flybody/live_test.go:590-670` covers confirmed-once and pending-exit behavior. This is one recording attempt per confirmed tick, not a claim that a failed recorder write persisted. |
| Runner final status and error handling | **verified-no-finding on the actual runner-return path** | `flybody/live.go:299-317` discards an unconfirmed pending tick, checks final kick/death/correction status, and joins the runner error; `stop` joins later errors at `:580-593`. `player/live_run.go:49-79` preserves callback, tick, and connection returns. `flybody/live_test.go:654-720` covers pending disposal, combined recorder/runner errors, and final status without pending. The early unsupported-runner/already-stopped returns at `flybody/live.go:247-256` are optional hardening, not a production-runner blocker (Task 35 explicitly scoped this at `docs/tasks/35-live-fix-recheck.md:40,47`). |
| External motor gains/correction/thresholds | **verified-no-finding** | `motor/motor.go:13-19,26-39,60-78` takes all values from `motor.Config`, validates finite values, and applies the specified response/yaw-only arithmetic and thresholds. `flybody/live_config.go:37-78,127-177` validates without `Build` and constructs in `Build`; `cmd/flybody/main.go:174-186` calls the injected build once. `docs/motor.md:17,31,39` states that Task 7's measured correction is not included and lists live limits. |
| No planner, target selection, or authored unstick policy | **verified-no-finding for the current executable path** | `flybody/live.go:354-425` performs sensory preparation, one brain call, validation, and `translate(response,yaw)` only; `motor/motor.go:42-79` receives no world, entities, position, or previous motor state. `cmd/flybody/main.go:217-236` joins a fresh session and runs it without hands, `LookAt`, feeding, smell drive, target, path, or unstick calls. The inherited aim override at `player/player.go:198-201` (`player/hands.go:307-323`) is not armed by this executable; reuse with a pre-armed session is an optional hardening limit below. |
| Production group catalogue and zero group 0 | **verified-no-finding on the command path** | External configuration derives and compares the complete ordered catalogue at `flybody/live_config.go:81-94,145-156`; `cmd/flybody/main.go:183-186,229-236` passes those groups to the client and loop. `flybody/live.go:387-396` requires 32 strengths and forces group 0 to zero, and `flybody/channels.go:73-105` also forces it to zero. The narrower exported-API hardening is noted below. |

### Optional improvements, not blockers

- `flybody/live.go:247-256` can return early for an unsupported runner or an already-stopped loop without the common final-status/error join. Task 35 classified this as optional API hardening because the production runner path is covered; if broadening that API contract, route these returns through the same finalization and preserve the prior `stopErr`.
- `flybody/live.go:135-143,174-176` does not itself require exactly 32 groups or catalogue equality at the exported `ConnectLive`/`NewLive` boundary; the command path does enforce it through `flybody/live_config.go:145-156`. If those exported APIs are intended to carry the full guarantee themselves, add that validation or document the command-only guarantee. This does not change Task 40 ownership.
- `flybody/live.go:529-539` does not explicitly reject `response.Type == "error"`; the real client already rejects error responses at `flyclient/client.go:401-415`. An explicit type check is optional defense-in-depth for other `Brain` implementations, not a newly observed production blocker.
- If `LiveLoop` is reused with an already-armed player session, the inherited target-based aim override at `player/player.go:198-201` and `player/hands.go:307-323` should be explicitly guarded. The current `cmd/flybody` path uses a fresh join and does not arm hands or look targets, so this is optional hardening, not a blocker in the reviewed executable.
- `player/live_run.go:36-46` discards the client close error, matching the existing `Run` cleanup style. Returning it would be optional cleanup hardening; Task 18 requires preserving the existing runner behavior.

### Public documentation verdicts

- **verified-no-finding:** `docs/flybody-live.md:49-53` labels the integration as offline, small-bundle, made-up-fixture work and expressly says no real Minecraft server, real FlyWire bundle, FPGA card, smell drive, hands, live reset, or scored live behavior was tested. It also lists untested real yaw/runner/configuration/live behavior.
- **verified-no-finding:** `docs/motor.md:17,35-39` says the correction is not Task 7's measured value, tests use made-up fixtures, and real server/card/bundle/live behavior is untested.
- **verified-no-finding:** `README.md:10-12,19,31` says live brain control is not tested, no brain is attached, and neither service proof used actual Minecraft game input. `PLAN.md:138-140,166-169` labels the adapter as an unlanded draft, says no real recording/backend provenance was tested, and leaves the Stage 2 recorded-game-input item open.
- **verified-no-finding for current wording:** `NEEDS.md:5-7,18-21` says no qualifying run and no qualifying real-server/card recording exists. Task 40 requires the future lead-owned Task 16 update (`docs/tasks/40-landing-split-checklist.md:104,151`) to retain that no-qualifying-real-recording/run wording while updating landed-status wording; the current draft is not evidence that such a run exists.

### Blockers, landing gates, and verified limits

**No new source or staging-ownership blocker was found in the reviewed current drafts.** The existing landing gates remain: Task 7's `mind/` package must already be landed before Task 18 (`docs/tasks/40-landing-split-checklist.md:24-26`; `motor/motor.go:10`), and Task 18 must be landed before Task 16 (`:26`; `flybody/live.go:63-74`). The lead-owned future `PLAN.md`, `README.md`, and `NEEDS.md` updates described above are also still required by Task 40. These are dependency/documentation gates, not reasons to move Task 7 files into Task 18/16 or to stage anything now.

This audit verified static control flow and wording only. It did not rerun the offline integration or any test/race/vet/gofmt check, and it establishes no real-server, real-card, real-bundle, scored-live, or Stage 2 result. Historical offline results quoted in the documentation were not independently reproduced here.

### Report checks

- `git diff --check -- docs/tasks/48-live-landing-readiness.md` — passed with no output.
- `git diff --no-index --check /dev/null docs/tasks/48-live-landing-readiness.md` — passed with no output.
- Manual privacy review of this report found no private addresses, credentials, machine paths, real cell lists, bundle contents, or current latch output. It contains repo-relative paths and static source references only; no regex privacy scan is claimed.
- The final status recheck still showed the same 40 uncommitted paths and no staged paths. No source, other spec, PLAN/README/NEEDS, or Task 7 file was edited; no background process or commit was made.

## Lead review

- The lead rechecked current status after the separate Task 46/49 report commits. Those committed specs no longer appear as untracked paths; every current Task 18/16 source/document path still matches Task 40, and Task 7/incomplete/unrelated files remain excluded.
- No new source or staging blocker was found. This was a static/status review; the lead did not rerun tests or access a real server/card, bundle/cell data, or latch output.
