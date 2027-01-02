# Task 40: prepare the Task 18/16 landing split

## What and why

Task 32's reviewed fixes span drafts that must land in dependency order after Task 7. This is a landing plan, not a landed result. It does not close Task 7, Task 16, Task 18, or Stage 2, and it does not authorize a real-server or card run.

Only `docs/tasks/40-landing-split-checklist.md` was edited for this task. No tests, experiments, external systems, bundle/cell data, or current latch output were accessed; no background process or commit was made.

## Current basis and exact ownership

- The tracked working-tree diff at inspection was limited to `player/packets.go` and `player/player.go`; there were no staged paths. The live-adapter files below were untracked and must be added explicitly.
- Task 18 owns the motor package, the new player live APIs/tests, `docs/motor.md`, and `docs/tasks/18-motor-yaw.md`. Task 32 additionally owns the player-side fixes in `player/player.go` and `player/packets.go` and assigns them to the later Task 18 landing (`docs/tasks/32-live-review-fixes.md:66`).
- Task 16 owns the `flybody/live*` files, `cmd/flybody/`, `docs/flybody-live.md`, and `docs/tasks/16-live-adapter.md`. This includes the Task 32 flybody/command fixes and the Task 29 producer brain-kind option, header write, tests, and documentation.
- Task 29's independent `livecheck` validator, its tests, `docs/record.md`, its report, and its already-committed PLAN validator entry are not re-staged below. New lead-owned Task 18 and Task 16 PLAN entries are separate requirements below. Task 29 explicitly leaves the producer for Task 16 (`docs/tasks/29-recording-brain-kind.md:37`).

### Lead ownership disposition

The ownership conflict is resolved: the later Task 32 lead specification is an explicit, narrow exception to Task 18's original no-existing-player-files clause (`docs/tasks/18-motor-yaw.md:9`) for `player/player.go` and `player/packets.go` only. Those two existing files may be staged in Task 18; no other existing `player/` file is authorized, and no broad `player/` staging is permitted. The new Task 18 player live files remain separately listed below.

Status also changed while this checklist was prepared: `docs/tasks/38-decisions-draft-review.md` was initially untracked and is now tracked/committed, and `docs/tasks/41-latch-evaluation-guide.md` appeared as untracked. Worker ownership was not queried because external systems were prohibited. Exclude both paths regardless; re-check status immediately before every staging operation and exclude every other active-worker file.

## Dependency order

1. Task 7 must already be landed before either future commit. At minimum, its `mind/` package must be in the clean commit: `motor/motor.go` imports `mind` and calls `mind.ReadoutCells` and `mind.Out`. Do not stage `mind/` or `cmd/wiretest/` in Task 18 or Task 16 to satisfy this dependency.
2. Land Task 18 next. Task 18 cannot cleanly land before `mind/`; its motor package does not compile in a clean copy without that package.
3. Land Task 16 after Task 18. `flybody/live.go` uses `player.Session.TickLive`, `LiveYaw`, and `RunLiveWithAck`, and the flybody/command code uses `motor.Translator` and `mind`. A Task 16 commit without Task 18's player/motor delta is not a clean landing.
4. Task 7's measured smell strength and turn correction are not included in these drafts. Do not use current latch output or bundle/cell data to fill them in.

## Files that must remain unstaged

- Incomplete `docs/decisions.md`.
- The complete Task 7 packages `mind/` and `cmd/wiretest/`, including every current or future file in those directories.
- Already-committed reports: `docs/tasks/29-recording-brain-kind.md`, `docs/tasks/30-live-adapter-review.md`, `docs/tasks/32-live-review-fixes.md`, and `docs/tasks/35-live-fix-recheck.md`.
- Already-committed Task 29 validator files: `cmd/flyreplay/livecheck.go`, `cmd/flyreplay/livecheck_test.go`, and `docs/record.md`.
- Unrelated or planning specs, including `docs/tasks/38-decisions-draft-review.md`, `docs/tasks/40-landing-split-checklist.md`, `docs/tasks/41-latch-evaluation-guide.md`, and every spec other than the explicitly listed Task 16 or Task 18 spec for the current commit.
- Every active-worker file and every other path not named in the applicable `git add` command. In particular, do not use `git add .`, `git add -A`, or a broad directory add.
- Worker edits to `PLAN.md`, `README.md`, or `NEEDS.md`; only the lead-owned entries explicitly required below may be staged in their assigned future commits.
- `go.mod`, `go.sum`, `go.sh`, and `.gitignore`.

## Future Task 18 commit (after Task 7)

This commit contains the Task 32 player-side split, the Task 18 motor/yaw delta, and the lead-owned Task 18 `PLAN.md` entry. It does not contain `flybody/`, `cmd/flybody/`, `README.md`, `NEEDS.md`, or the Task 16 spec.

### Stage exactly these paths

The lead must prepare the Task 18 `PLAN.md` entry before staging; workers must not edit `PLAN.md` now. Immediately before `git add`, run `git status --short --untracked-files=all` and re-check every active-worker path. Stop and re-resolve ownership if anything changed.

```sh
git add -- \
  PLAN.md \
  player/packets.go \
  player/player.go \
  player/live_yaw.go \
  player/live_yaw_test.go \
  player/live_run.go \
  player/live_run_test.go \
  motor/motor.go \
  motor/motor_test.go \
  docs/motor.md \
  docs/tasks/18-motor-yaw.md
```

### Bundle-unset verification

Run these in the clean landing copy after Task 7 is present:

```sh
env -u FLYCRAFT_BUNDLE go test -count=1 ./motor ./player
env -u FLYCRAFT_BUNDLE go test -race -count=1 ./motor ./player
env -u FLYCRAFT_BUNDLE go vet ./motor ./player
gofmt -l motor player/live_yaw.go player/live_yaw_test.go player/live_run.go player/live_run_test.go player/player.go player/packets.go
git diff --check
git diff --cached --check
git diff --cached --name-only
git status --short --untracked-files=all
```

The `gofmt -l` output must be empty. The staged path list must exactly match the staging command above; the status command must show every exclusion still unstaged.

Manually review the complete staged diff for private addresses, machine paths, credentials, keys, and FlyWire/bundle contents:

```sh
git diff --cached --unified=0
```

Do not claim a regex scan ran. After the commit, the landing scanner must perform its own private-data review; local manual review does not replace the landing scanner.

Broader clean-copy checks, only after confirming that Task 7's own tests are bundle-unset safe:

```sh
env -u FLYCRAFT_BUNDLE go test -count=1 ./...
env -u FLYCRAFT_BUNDLE go test -race -count=1 ./...
env -u FLYCRAFT_BUNDLE go vet ./...
```

If that safety cannot be confirmed, record the broader checks as not run; do not access bundle/cell data or current latch output to make them pass.

## Future Task 16 commit (after Task 18)

This commit contains the Task 32 flybody/command split, the Task 29 producer brain-kind changes, and the lead-owned Task 16 `PLAN.md`, `README.md`, and `NEEDS.md` updates. Task 7 and Task 18 files must already be in HEAD; do not re-stage them.

### Stage exactly these paths

The lead must prepare the Task 16 `PLAN.md` entry and the `README.md`/`NEEDS.md` updates before staging; workers must not edit those files now. `NEEDS.md` must still say that no qualifying real recording/run exists. Immediately before `git add`, run `git status --short --untracked-files=all` and re-check every active-worker path. Stop and re-resolve ownership if anything changed.

```sh
git add -- \
  PLAN.md \
  README.md \
  NEEDS.md \
  flybody/live.go \
  flybody/live_config.go \
  flybody/live_config_test.go \
  flybody/live_integration_test.go \
  flybody/live_test.go \
  cmd/flybody/main.go \
  cmd/flybody/main_test.go \
  docs/flybody-live.md \
  docs/tasks/16-live-adapter.md
```

### Bundle-unset verification

These are the Task 32 prescribed package checks, covering Task 16, the Task 18 player dependency, and the already-landed Task 29 validator:

```sh
env -u FLYCRAFT_BUNDLE go test -count=1 ./player ./flybody ./cmd/flybody ./cmd/flyreplay
env -u FLYCRAFT_BUNDLE go test -race -count=1 ./player ./flybody ./cmd/flybody ./cmd/flyreplay
env -u FLYCRAFT_BUNDLE go vet ./player ./flybody ./cmd/flybody ./cmd/flyreplay
gofmt -l flybody/live.go flybody/live_config.go flybody/live_config_test.go flybody/live_integration_test.go flybody/live_test.go cmd/flybody/main.go cmd/flybody/main_test.go
git diff --check
git diff --cached --check
git diff --cached --name-only
git status --short --untracked-files=all
```

The `gofmt -l` output must be empty. The staged path list must exactly match the staging command above; the status command must show every exclusion still unstaged. Repeat the manual staged-diff private-data review with `git diff --cached --unified=0`; do not claim a regex scan ran. The landing scanner must perform its own private-data review after the commit.

Broader clean-copy checks, with the same Task 7 bundle-unset safety condition as above:

```sh
env -u FLYCRAFT_BUNDLE go test -count=1 ./...
env -u FLYCRAFT_BUNDLE go test -race -count=1 ./...
env -u FLYCRAFT_BUNDLE go vet ./...
```

The flybody package run includes the fixed-seed offline integration test. It is not a real-server, real-card, real-bundle, or scored-live result.

## Landing, documentation, and upstream rules

- Lead-owned documentation is required: the Task 18 commit includes a Task 18 `PLAN.md` entry, and the Task 16 commit includes a Task 16 `PLAN.md` entry plus `README.md` and `NEEDS.md` because the public adapter/landed-checkout status changes then. Workers must not edit these files now; this Task 40 update leaves them untouched. `NEEDS.md` must still say that no qualifying real recording/run exists, and `README.md` must retain the offline and untested-live limits.
- Before each future commit, update with `git pull --no-rebase /landing/upstream.git main`, then re-check status/diffs and repeat the applicable staging and verification checks. The landing script tests a clean copy, so an uncommitted dependency is not sufficient.
- Commit only the listed delta, one task per commit, and never use a broad add. After committing, inspect `/landing/log`: `LANDED` means public; `REFUSED` requires reading `/landing/last-failure.txt` and fixing in a new commit; `UPDATE` requires pulling `/landing/upstream.git` before the next task.
- No real Minecraft server or FPGA card run is authorized by this checklist.

## Task 40 completion

The staging lists, exclusions, dependency order, and verification commands above are a plan only. Task 7, Task 16, Task 18, and Stage 2 remain open.

## Lead disposition and scoped recheck

- Lead accepted the later Task 32 specification as the explicit, narrow exception for `player/player.go` and `player/packets.go` only. The ownership conflict is resolved; no broad `player/` staging is allowed.
- Lead requires `PLAN.md` entries in both future commits and `README.md` plus `NEEDS.md` with Task 16. Workers must not edit those files now. `NEEDS.md` must still say that no qualifying real recording/run exists.
- Removed both `rg` privacy-command blocks after the lead reported `/usr/bin/bash: line 1: rg: command not found`. Replaced them with manual staged-diff private-data review plus the landing scanner. No regex scan is claimed for this recheck.
- Actual scoped checks after this update: `git diff --check -- docs/tasks/40-landing-split-checklist.md` and `git diff --no-index --check /dev/null docs/tasks/40-landing-split-checklist.md` produced no whitespace diagnostics. Manual review of the edited spec found no private data. No tests, experiments, external systems, bundle/cell data, or current latch output were accessed; no staging or commit was made.
- Re-check active-worker paths with `git status --short --untracked-files=all` immediately before either future `git add`; stop and re-resolve ownership if they changed.
