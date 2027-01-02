# Task 32: fix the independent live-adapter review blockers

## What and why

Task 30 found five blockers in the uncommitted Task 16/18 drafts. The lead verified the cited paths. Fix them before any live-adapter commit; made-up tests must exercise the failure paths, not only the successful path.

## Allowed files

Edit only:

- `player/player.go`, `player/packets.go`, `player/live_yaw.go`, `player/live_yaw_test.go`, `player/live_run.go`, `player/live_run_test.go`
- `flybody/live.go`, `flybody/live_config.go`, `flybody/live_test.go`, `flybody/live_integration_test.go`, `flybody/live_config_test.go`
- `cmd/flybody/main.go`, `cmd/flybody/main_test.go`
- `docs/tasks/16-live-adapter.md`, `docs/tasks/18-motor-yaw.md`, `docs/flybody-live.md`, `docs/motor.md`, only where the corrected contract needs documentation
- this spec, `docs/tasks/32-live-review-fixes.md`

Do not edit Task 30/31 reports, `mind/`, `cmd/wiretest/`, `motor/`, `PLAN.md`, `README.md`, `NEEDS.md`, module files, or any other package. Do not commit.

## Required fixes

1. **Server yaw:** keep server-reported yaw separate from yaw emitted by motor ticks. `LiveYaw` must return only server-reported state under the session lock. Server position/rotation packets must update that state, including correct relative-flag behavior, and spawn/reset must initialize it. Emitted motor yaw must not overwrite it. Add a regression test that emits a different motor yaw and verifies `LiveYaw` still returns the server yaw, plus a server-packet update test.
2. **Confirmed execution:** propagate an explicit per-tick execution outcome through both manual and runner paths. A not-ready no-op, sprint/packet write error, or other failed game tick must never call `finish` or write a recording tick. Only a confirmed successful execution may be recorded, exactly once. A runner exit with an unconfirmed pending tick must return an error and discard that pending record. Preserve existing non-live `player.Tick`/`RunLive` callers where practical; a clean additional live method is preferred over weakening the old API.
3. **Error preservation:** runner, tick-finalization, recorder, and stop errors must all remain visible with `errors.Is`/`errors.Join`; an earlier `stop` must not hide a later runner error. Add a combined-error regression test.
4. **Final status:** check kick, death, and position correction on every runner exit, including exits with no pending tick, and join any status error with the other exit errors.
5. **Single construction:** `LoadLiveExternalConfig` must decode and validate required fields without calling `Build`; `runLive` must construct the external mapper/translator exactly once. Preserve required-field validation, side-effect-free brain-kind rejection, and the validated `software`/`card` recording header.

Do not add targets, paths, planners, display rows, smell drive, hands, feeding, authored unstick behavior, or any live policy. Do not change motor arithmetic or Task 7 code.

## Done means

1. All five fixes and regression tests are implemented with made-up fakes/fixtures only.
2. Tests explicitly cover not-ready/no-op and write-error non-recording, confirmed-once recording, unconfirmed pending exit, combined errors, final status without pending, server-versus-emitted yaw, and single external construction.
3. Run and report exactly:
   - `env -u FLYCRAFT_BUNDLE go test -count=1 ./player ./flybody ./cmd/flybody ./cmd/flyreplay`
   - `env -u FLYCRAFT_BUNDLE go test -race -count=1 ./player ./flybody ./cmd/flybody ./cmd/flyreplay`
   - `env -u FLYCRAFT_BUNDLE go vet ./player ./flybody ./cmd/flybody ./cmd/flyreplay`
4. Run gofmt on edited Go files and scoped `git diff --check`; report any failure exactly and do not hide it.
5. Append a result to this spec listing changed contracts, tests actually run, failures, and remaining limits. State that this is not a real-server/card/result pass and does not close Task 7 or Stage 2.
6. No real Minecraft server, FPGA card, network service, or FlyWire bundle may be used. No background process may remain.

## Implementation result

- Changed contracts: server-reported yaw/pitch are separate from emitted motor yaw; `TickLive` and `RunLiveWithAck` carry explicit execution outcomes while the old `Tick`/`RunLive` APIs remain available. The live loop records only confirmed executions, discards unconfirmed pending records, joins runner/finalization/recorder/stop/final-status errors, and checks final kick/death/correction status on every runner exit. Configuration loading validates without `Build`; `runLive` builds the external mapper/translator once. The Task 29 brain-kind validation and `software`/`card` recording header remain intact.
- Made-up regression coverage includes server-versus-emitted and relative-flag yaw, spawn reset, not-ready and sprint/packet-write non-recording, confirmed-once recording, unconfirmed runner exit, combined errors, final status without a pending tick, real player runner acknowledgements, and single external construction.
- Final fixture cleanup: `flybody/live_integration_test.go` no longer copies emitted motor yaw into its server-yaw field; the prescribed normal, race, and vet checks were rerun and passed.
- `env -u FLYCRAFT_BUNDLE go test -count=1 ./player ./flybody ./cmd/flybody ./cmd/flyreplay` — passed for all four packages.
- `env -u FLYCRAFT_BUNDLE go test -race -count=1 ./player ./flybody ./cmd/flybody ./cmd/flyreplay` — passed for all four packages.
- `env -u FLYCRAFT_BUNDLE go vet ./player ./flybody ./cmd/flybody ./cmd/flyreplay` — passed with no output.
- gofmt on edited Go files and `gofmt -l` verification — clean. Scoped tracked and untracked `git diff --check` checks — clean. No `flyd` or `flybody` background process remained.
- Failures: none in the final test, race, vet, formatting, or whitespace runs.
- Limits: these are offline made-up-fixture tests, not a real-server, real-card, or real-result pass. The prescribed flybody suite includes its existing local offline flyd integration test; its processes were stopped. No real Minecraft server, FPGA card, external network service, or FlyWire data was used. This does not close Task 7 or Stage 2. No commit was made.

## Lead-review protocol fix result

- Restored `currentYaw`/`currentPitch` as the base for relative player-position rotation flags. `serverYaw`/`serverPitch` remain separate, are updated from the resulting packet, and are read by `LiveYaw`.
- Updated `TestLiveYawUsesServerPacketsNotEmittedMotorYaw`: server 10/5, emitted motor 80/0, and relative packet +5/-2 now produce server 85/-2; `LiveYaw` remains 10 before the packet and reads 85 afterward.
- `env -u FLYCRAFT_BUNDLE go test -count=1 ./player ./flybody ./cmd/flybody ./cmd/flyreplay` — passed for all four packages after the fix.
- `env -u FLYCRAFT_BUNDLE go test -race -count=1 ./player ./flybody ./cmd/flybody ./cmd/flyreplay` — passed for all four packages after the fix.
- `env -u FLYCRAFT_BUNDLE go vet ./player ./flybody ./cmd/flybody ./cmd/flyreplay` — passed with no output after the fix.
- gofmt on the edited Go files, `gofmt -l`, scoped tracked/untracked `git diff --check`, and background-process checks — clean. Failures: none.
- Limits: offline made-up fixtures only; no real Minecraft server, FPGA card, external network service, or FlyWire data was used. This is not a real-server/card/result pass and does not close Task 7 or Stage 2. No commit was made.

## Lead verification and landing split

- After the relative-rotation correction, the lead independently reran the prescribed normal tests, race tests, and vet for `./player ./flybody ./cmd/flybody ./cmd/flyreplay`; all passed. Scoped `gofmt -l` and `git diff --check` were clean.
- The player yaw/execution changes belong to the later Task 18 landing. The flybody/command/configuration changes belong to the later Task 16 landing. This report does not make those drafts landed or authorize a real-server/card run.
- Task 35 independently rechecked the corrected code and found no remaining blocker in its reviewed static scope. Its optional hardening notes are not pass-mark changes or live-result claims.
