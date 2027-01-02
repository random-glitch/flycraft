# Task 43: prepare Task 7 verification and landing checklist

## Scope and disposition

This is a future verification and landing procedure, not a behavioral result. The sim latch is still running. No latch output, handover result table, bundle contents, cell list, restricted identifier mapping, Minecraft server, FPGA card, network service, test, or experiment was used for this report. No current result is calculated or inferred, and Task 7 and Stage 2 remain open.

The static review covered the 18 handed-over Go source/test files and the three current Task 39 B1 files. Local Git status was inspected only to identify untracked files and exclusions; no active-worker or external service was queried.

## 1. Exact files and ownership

### Task 7 source/test files: all 18 must be present

```text
mind/mind.go
mind/mind_test.go
cmd/wiretest/bundle.go
cmd/wiretest/bundle_test.go
cmd/wiretest/cells.go
cmd/wiretest/cells_test.go
cmd/wiretest/engine.go
cmd/wiretest/engine_test.go
cmd/wiretest/experiments.go
cmd/wiretest/experiments_test.go
cmd/wiretest/flyd_test.go
cmd/wiretest/integration_test.go
cmd/wiretest/latch.go
cmd/wiretest/latch_test.go
cmd/wiretest/main.go
cmd/wiretest/parallel.go
cmd/wiretest/smell_sets.go
cmd/wiretest/smell_sets_test.go
```

The three Task 39 B1 files are `cmd/wiretest/engine.go`, `cmd/wiretest/engine_test.go`, and `cmd/wiretest/flyd_test.go`; they are already members of this 18-file set. The package imports require the complete `mind` package and the complete `cmd/wiretest` package. No new module dependency is authorized.

### Final documentation and lead-owned status files

- `docs/decisions.md` is the required final sanitized Task 7 report. It is currently incomplete and must not be committed as final evidence.
- `docs/tasks/07-decisions.md` is the Task 7 contract/reference. Include it only if the lead separately updates and authorizes it; do not alter its pass marks.
- `PLAN.md` Stage 0 entries and the `README.md` wiring-test status may be changed only by the lead after the corresponding acceptance items are actually established. Do not stage unrelated status edits.
- A Task 39 implementation report may be landed separately as a documentation-only commit under its own authorization, following the Task 32 report precedent. That report commit must not contain the reviewed B1 source files while they remain uncommitted.
- This Task 43 checklist and other planning/review reports are not source dependencies. Do not mix them into the Task 7 code commit; any separate report commit requires explicit lead authorization.

### Exclusions

Exclude every Task 16 path, including `flybody/live.go`, `flybody/live_config.go`, `flybody/live_config_test.go`, `flybody/live_integration_test.go`, `flybody/live_test.go`, `cmd/flybody/main.go`, `cmd/flybody/main_test.go`, `docs/flybody-live.md`, and `docs/tasks/16-live-adapter.md`.

Exclude every Task 18 path, including `player/live_yaw.go`, `player/live_yaw_test.go`, `player/live_run.go`, `player/live_run_test.go`, `motor/motor.go`, `motor/motor_test.go`, `docs/motor.md`, and `docs/tasks/18-motor-yaw.md`.

Exclude every Task 32 path: `player/player.go`, `player/packets.go`, all six Task 18 player live files listed above, the five Task 16 flybody live files listed above, `cmd/flybody/main.go`, `cmd/flybody/main_test.go`, `docs/flybody-live.md`, `docs/motor.md`, `docs/tasks/16-live-adapter.md`, `docs/tasks/18-motor-yaw.md`, and `docs/tasks/32-live-review-fixes.md`.

Exclude `docs/tasks/42-live-ack-review.md` and every file owned or reviewed by an active Task 42 worker. Exclude all other active-worker files. Local status currently shows modified player files and untracked Task 16/18 files; re-check ownership immediately before every future staging operation and stop if anything changes.

Also exclude `docs/tasks/38-decisions-draft-review.md`, `docs/tasks/40-landing-split-checklist.md`, `docs/tasks/41-latch-evaluation-guide.md`, this Task 43 report, every other unrelated planning spec, all handover/result outputs, external bundle/cell files, temporary latch outputs, `go.mod`, `go.sum`, `go.sh`, `.gitignore`, and `NEEDS.md`. Never use a broad add of `.`, `player/`, `flybody/`, `motor/`, `mind/`, `cmd/wiretest/`, or `docs/`.

## 2. Future bundle-unset verification — not run now

**Do not run any of these while the latch owns `cmd/wiretest`, its package, or the CPU.** Wait for the latch to finish and for the package/CPU to be released. These are future commands only.

```sh
env -u FLYCRAFT_BUNDLE go test -count=1 ./...
env -u FLYCRAFT_BUNDLE go test -race -count=1 ./mind ./cmd/wiretest
env -u FLYCRAFT_BUNDLE go vet ./...
gofmt -l mind cmd/wiretest
```

The `gofmt -l` output must be empty. After the exact staging operation, also run:

```sh
git diff --check
git diff --cached --check
git diff --cached --name-only
```

The ordinary diff check does not cover untracked files; the cached check must cover every newly staged Task 7 file. Tests requiring fly data must skip with a clear reason when the bundle/integration environment is absent. Do not make them pass by reading or creating a bundle, cell list, or external service. In particular, the real-flyd and real-bundle integration tests remain skipped unless a separate task explicitly authorizes them.

No real flyd integration, Minecraft, card, or network run is authorized by this checklist.

## 3. Static source privacy review and lead disposition

The initial review flagged vocabulary conservatively and redacted it. The lead then checked the tracked public baseline and obtained an explicit disposition: vocabulary already in that baseline is grandfathered. Independently, the project privacy rule expressly allows standard published Drosophila anatomy/cell-type names, including `ORN_*` and `MBON` labels, and generic neuron-model constants such as `KDepQ`/`LamQ` in source, tests, and docs.

| File and lines | Final disposition |
|---|---|
| `cmd/wiretest/cells.go:237-270` | The literals are standard published cell-type/anatomy labels and generic role/subclass selectors, not root cell IDs or cell-ID mapping tables. Allowed under the express project rule; names also present in the tracked baseline are grandfathered by the lead disposition. |
| `cmd/wiretest/experiments.go:29-32` | The candidate pool uses standard `ORN_*` anatomy labels, which the project rule expressly allows in source. No root IDs, annotation rows, mapping tables, or bundle result values are embedded. |
| `cmd/wiretest/integration_test.go:99` | The stimulus uses an allowed standard `ORN_*` label. The real integration test remains opt-in and skipped without external data; this label alone is not a privacy blocker. |
| `cmd/wiretest/cells_test.go:29-43` | Root IDs are invented synthetic fixtures. Cell/smell vocabulary is allowed standard anatomy or invented generic MBON fixture labeling; no real annotation mapping is included. |
| `cmd/wiretest/latch_test.go:60-69` | The fixture uses allowed standard `ORN_*` labels and synthetic trial cases. It contains no real root ID or restricted mapping. |
| `cmd/wiretest/bundle.go:36-41` | The fallbacks are the generic `KDepQ`/`LamQ` model constants expressly allowed by the project rule and already established in tracked card/flyd code. They are not transcribed bundle metadata results. |

No private absolute machine path, credential, key, external address, 18-digit root cell ID, cell-ID mapping table, embedded bundle table, non-public bundle metadata value, or restricted result table was found in the 18 files. Relative external-data filenames, environment-variable names, schema field names, allowed standard anatomy labels, synthetic numeric IDs/labels, synthetic bundle fixtures, generic model constants, and loopback fake-listener addresses are allowed. This is a manual static review, not a claim that a regex privacy scan was run.

**Privacy gate:** the flagged vocabulary is resolved as allowed; there is no source-privacy blocker from these findings. The final staged-diff review must still reject any actual root IDs, mapping tables, non-public bundle contents/metadata, restricted results, credentials, or machine paths. Allowed standard anatomy names must not be used to smuggle those prohibited values into reports.

## 4. Final evaluation and sanitized reporting procedure

### Fixed coverage and verdict semantics

The following are contract checks, not observed current-run values. Verify actual arrays and executed trials rather than assuming them from flags or defaults:

| Coverage | Required contract check |
|---|---|
| Calibration | 1000–1019 inclusive, 20 seeds; legacy calibration/target evidence only. |
| Behavior/test | 2000–2019 inclusive, 20 seeds; legacy simple tests 1–5. |
| Selection | 3000–3019 inclusive, 20 seeds; the alone screen uses the first three, and the full follow-up is conditional. |
| Confirmation | 4000–4019 inclusive, 20 seeds, disjoint from selection. |
| Quiet | 5000–5019 inclusive, 20 configured seeds; each profile starts with the first three and extends only after a stuck trial. |
| Combinations | 6000–6019 inclusive, 20 seeds. |
| Shuffles | 7101–7110 inclusive, 10 shuffles; report every one separately and identify missing or duplicate entries. |

A complete run has the real brain plus ten shuffled brains. For the base-seed-bearing matrix, search, all-six, and combination stages, derived training-round seeds need not appear in a top-level array, but each trial's `base_seed` must be present. Legacy `simpleTrial` records have only `seed` (`cmd/wiretest/experiments.go:42-54`). For non-smell quiet coverage, use actual `non_smell_quiet[j].trials[i].seed` uniformly. `runLatchTrial` sets `BaseSeed` (`cmd/wiretest/latch.go:329-350`), so the `targets_left`, `targets_right`, `looming_left`, `looming_right`, and `sugar` quiet profiles have `base_seed`; `runLatchWalkingTrial` does not set it (`cmd/wiretest/latch.go:354-395`), so the `walk` and `walk_then_sugar` quiet profiles omit it. Never drop, add, reuse, or tune seeds to obtain coverage, and do not fabricate missing `base_seed` values.

The real corrected target mark remains at least 90% towards the stronger target separately for left and right at ratio at least two. The smell mark remains at least six distinct selected members, own reduction at least `0.5`, cross-reduction to every other chosen member at most `0.2`, positive baseline for each training member, and disjoint confirmation seeds. Use stored matrix means; do not invent per-seed reductions or relax a mark.

Use `real_confirmation_pass` only for the real chosen-set latch smell verdict. `confirmation_pass` is an all-brain AND, not a real-brain verdict and not a comprehensive selection/all-six/combination verdict. The latch schema has no `real_target_pass` or target correction; use the legacy run's `real_target_pass` and correction only for the earlier target evidence. Latch shuffled coverage is smell-only; legacy simple tests supply tests 1–5 for the real brain and every shuffle.

Do not accept flyd-backend evidence until Task 31 B1 is implemented and its ordering tests pass. This restriction does not prevent later evaluation of the observed sim latch.

### Selected-smell stuck audit and stop rule

Before any clean or pass claim, audit final selected-set stages at frozen strength `<H>` and rounds `<R>`. Separately, audit the complete search at frozen strength `<H>` across every executed round matrix and set attempt, labeling actual rounds because the handover exclusion is strength-based; do not restrict that search audit to `<R>` or broaden it to other strengths.

1. For every selected placeholder `<S>`, inspect the real and each reached shuffle's `brains[k].selection.trials`, `brains[k].all_six`, `brains[k].confirmation.trials`, and `brains[k].combinations.trials`. Audit the complete search at frozen strength `<H>` through `search[i].alone.trials`, `search[i].screen.trials`, every executed round matrix, and every `set_attempts[k].all_six`; include every executed round rather than only `<R>`, label actual strength/round values, and do not double-count duplicated chosen copies.
2. Associate matrix/screen trials using structured `training` and `probe` fields. For older fixtures with both fields empty, reproduce the exact legacy case-encoding rule from Task 41, including baseline, training, training-round, and probe cases. All-six trials are set-level; identify alone combination trials only by the exact selected-name encoding.
3. Check `stuck == !settled`, `total_trials == len(trials)`, and each stage's stuck/total counts. A selection matrix's aggregate stuck count can include unselected candidates; that aggregate alone does not disqualify a chosen set. The selected-stuck fields are cross-checks, not a replacement for the trial-level audit.
4. If any selected `<S>` has a stuck training, probe, all-six, confirmation, or combination trial at the frozen setting, record a miss and stop acceptance review. Do not retry, reseed, tune, change the mark, or call the result clean even when a pass boolean or useful flag is true. This applies Task 31 B2's handover exclusion rule over the source's informational-stuck behavior.

Non-smell quiet stuck trials are separate failures, not a substitute for this selected-smell audit. Unselected-candidate stuck trials remain search information unless they involve a chosen `<S>` under the association rules.

### Partial coverage and early returns

Distinguish absent, `null`, zero, false, and empty arrays. A default false boolean on an early return is not a measured confirmation failure.

- If no setting is frozen, record empty/null selection, zero frozen settings, actual search entries, and the exact failure category. List any skipped full 20-seed follow-up, unreached confirmation/combinations, and every unreached shuffle explicitly. `largest_passing` or a fallback matrix is not a frozen selected set.
- For each actual search strength, check whether `alone`, `screen`, round searches, set attempts, and `useful` exist. Record skipped follow-up, unreached lower strengths/rounds, and unattempted set attempts. Do not call confirmation run when it was not reached.
- On the frozen-setting path, require real selection, all-six, confirmation, and combinations before making a real smell claim. Missing stages are unrun/incomplete, not passes or measured misses.
- Require one brain entry per recorded shuffle seed. For every shuffle, inspect selection, all-six, confirmation, and combinations separately; a missing brain is incomplete coverage, and a present shuffle with missing confirmation also affects the all-brain boolean.
- Non-smell quiet profiles start with three seeds. If no initial trial is stuck they remain at three and must not be cited as 20-seed evidence, and that limited result does not by itself authorize rerunning or tuning the profile; if an initial trial is stuck they extend as a whole to the configured quiet-array length. Record actual `seed_count`, `extended`, stuck/total, and failures for every profile.
- If a complete JSON was not produced, do not treat truncated or in-memory stage data as a result.

### Required sanitized final tables and values

When the eventual outputs are reviewed under separate authorization, add the following to `docs/decisions.md` using anonymous stable `<set>`, `<S>`, `<T>`, `<P>`, `<C>`, `<brain>`, `<stage>`, `<profile>`, `<shuffle-method>`, and `<shuffle-result>` placeholders. Never create or retain a mapping back to restricted identifiers.

1. **Settings and seed coverage:** actual seed arrays/counts, timing, configured versus executed search strengths/rounds, actual search entries, selected-set count/placeholder, frozen settings, base-seed coverage for stages that bear it (actual `seed` coverage uniformly for legacy and non-smell quiet trials), and every skipped seed/stage.
2. **Real search:** one row per actual strength and round with alone/screen stuck and total counts, settling/pool counts, selection passing/valid/largest counts, selected-stuck count, all-six stuck/total, `useful`, failures, rejected set-attempt coverage, and unrun follow-up/rounds. Do not double-count duplicated chosen copies.
3. **Quiet:** one row per `<profile>` with actual seeds, `extended`, stuck/total, failures, and unrun status; explicitly mark three-seed profiles.
4. **Real and every shuffle:** one row per anonymous stable brain, with only the experimental shuffle seed and sanitized method/result labels. Include selection/all-six/confirmation/combination raw stuck and total counts, fixed-mark outcomes, `real_confirmation_pass`/`confirmation_pass` semantics, failures, and missing stages. Never collapse shuffles and never transcribe `static_edges`, `plastic_edges`, or `changed_destinations` values.
5. **Raw/corrected aggregates:** retain sanitized raw left/right/`turn=left-right` steering summaries, the legacy frozen correction as a placeholder here, corrected per-side/per-gap results, and the raw equal-target mean beside corrected values. Do not copy wholesale current-latch raw trial JSON or per-trial records into the repository report.
6. **Fixed-mark table:** for each real/shuffle matrix, report placeholder-labeled own/cross reduction checks, the unchanged `>=0.5`/`<=0.2` thresholds, at least six members, disjoint confirmation seeds, and any miss; do not replace this with a boolean alone.
7. **Failures and unrun stages:** preserve every failure string/category after sanitization, every stuck trial/count, exact partial coverage, skipped full follow-up, unreached confirmation/shuffles/combinations, and unreached search strengths/rounds/set attempts. Replace restricted identifiers in failure text with stable placeholders without retaining a mapping.

Combine legacy tests 1–5 and the legacy target verdict with the latch smell evidence only after that review. Retain every failure and unrun stage; do not claim Task 7, Stage 2, live play, or the smell mark complete until then.

## 5. Status-update logic

- Tick only acceptance items actually established by complete, reviewed evidence. Configured settings, source defaults, a running process, or incomplete output are not evidence of execution or success.
- Never tick smell, target, live, or Stage 2 items from configured values, incomplete JSON, a missing stage, or an all-brain boolean used as a real-brain verdict.
- Preserve every miss and partial-coverage disclosure. A pass-mark miss is a result: report it and stop; do not change the mark, drop seeds, retry seeds, or tune on test seeds.
- Preserve the Stage 0 stop rule: if shuffled brains do as well as the real brain, the wiring explanation fails and the work must be rethought rather than presented as a success.
- Task 7 remains open until its source, privacy, verification, documentation, and acceptance requirements are all established. Stage 2 remains open; no live/card claim is authorized here.

## 6. Dependency-complete Task 39 B1/Task 7 landing sequence

### Current B1 blocker

The inspected current/handover copies still show the pre-B1 implementation: `cmd/wiretest/engine.go:189-196` has no tick cell-ID field, `cmd/wiretest/engine.go:238-246` checks only the legacy success flag, and `cmd/wiretest/engine.go:328-333` accumulates counts by position. The fake responses in `cmd/wiretest/flyd_test.go` likewise lack the required ID/count pairing. No B1 implementation or ordering-test pass was verified. Flyd evidence is therefore blocked; the observed sim latch is a separate question.

### Sequence

1. Wait for the latch and all active workers to release their files/CPU. Recheck the resolved privacy disposition and obtain authorization to implement/review Task 39 B1. Do not run the latch or any experiment for this checklist.
2. Optionally land a Task 39 implementation report by itself under separate authorization, using the Task 32 report precedent. Do not stage only `engine.go`, `engine_test.go`, and `flyd_test.go`. A clean commit containing only those files would omit the other `cmd/wiretest` files and `mind`, and is not a valid landing.
3. Implement and statically review exactly the three B1 files. After the latch releases the package, the scoped future checks are:

   ```sh
   gofmt -w cmd/wiretest/engine.go cmd/wiretest/engine_test.go cmd/wiretest/flyd_test.go
   env -u FLYCRAFT_BUNDLE go test -count=1 ./cmd/wiretest
   env -u FLYCRAFT_BUNDLE go test -race -count=1 ./cmd/wiretest
   env -u FLYCRAFT_BUNDLE go vet ./cmd/wiretest
   ```

   These are offline made-up-fixture checks only. No real flyd integration is authorized.
4. Complete the authorized latch review and final sanitized `docs/decisions.md`. Prepare only warranted lead-owned `PLAN.md`/`README.md` status updates. Do not use configured settings as results.
5. Before either future commit, update with the project upstream and re-check ownership and diffs:

   ```sh
   git pull --no-rebase /landing/upstream.git main
   git status --short --untracked-files=all
   git diff --unified=0
   git diff --check
   ```

   Repeat status/diff review after the pull and stop if active-worker paths or unrelated edits appear.
6. Stage the dependency-complete Task 7 delta explicitly. The source portion is all 18 files, including the reviewed B1 three-file delta:

   ```sh
   git add -- \
     mind/mind.go \
     mind/mind_test.go \
     cmd/wiretest/bundle.go \
     cmd/wiretest/bundle_test.go \
     cmd/wiretest/cells.go \
     cmd/wiretest/cells_test.go \
     cmd/wiretest/engine.go \
     cmd/wiretest/engine_test.go \
     cmd/wiretest/experiments.go \
     cmd/wiretest/experiments_test.go \
     cmd/wiretest/flyd_test.go \
     cmd/wiretest/integration_test.go \
     cmd/wiretest/latch.go \
     cmd/wiretest/latch_test.go \
     cmd/wiretest/main.go \
     cmd/wiretest/parallel.go \
     cmd/wiretest/smell_sets.go \
     cmd/wiretest/smell_sets_test.go \
     docs/decisions.md
   ```

   If the lead prepared actual status updates, also stage exactly `PLAN.md` and/or `README.md`; if there is no warranted status change, leave them out and record why. Include `docs/tasks/07-decisions.md` only if it was separately updated and authorized. Do not add any Task 16/18/32/42 file or other active-worker file.
7. Verify the index before committing:

   ```sh
   git diff --cached --check
   git diff --cached --name-only
   git diff --cached --unified=0
   git status --short --untracked-files=all
   ```

   The staged source set must be exactly all 18 Task 7 files plus the reviewed B1 changes, with only the authorized final documentation/status delta. Manually review the complete staged diff for private machine paths, credentials, keys, actual root cell identifiers, cell-ID mapping tables, non-public bundle contents/metadata, and restricted result values. Standard published anatomy/`ORN_*`/`MBON` labels and generic model constants are expressly allowed, but must not conceal prohibited values. Do not claim a regex scan. The landing scanner must perform its own review after commit.
8. In a clean copy containing HEAD plus exactly this staged delta, rerun the bundle-unset commands from section 2. The clean copy must contain `mind/` and every `cmd/wiretest/` file; an uncommitted dependency is not sufficient. Do not use a clean copy containing only the three B1 files, and do not mix Task 18 `motor` or Task 16 `flybody` files into this commit.
9. Commit only after all checks and privacy gates pass, with a plain commit message containing no co-author, generated-by, or session lines. No commit is made by this report.
10. After committing, inspect `/landing/log`. `LANDED` means public; `REFUSED` requires reading `/landing/last-failure.txt` and fixing in a new commit; `UPDATE` requires `git pull --no-rebase /landing/upstream.git main` before the next task. Ensure each new commit contains the current upstream `main`.

Task 18 must still follow the landed Task 7 `mind` dependency, and Task 16 must follow Task 18; neither is part of this Task 7 commit.

## 7. Current blockers and report checks

- **Privacy disposition:** the flagged standard anatomy/`ORN_*`/`MBON` vocabulary and generic model constants are allowed under the project rule and the lead's tracked-baseline disposition. No root IDs, mapping tables, non-public bundle values, credentials, or machine paths were found; repeat the final staged-diff gate.
- **Flyd blocker:** Task 31 B1/Task 39 is not implemented or verified in the inspected copies; no flyd result may be accepted.
- **Evidence blocker:** the latch and final evaluation are pending. `docs/decisions.md` is incomplete, and no current result, smell strength, correction, target verdict, or live/Stage 2 verdict is established here.
- **Landing blocker:** all 18 Task 7 files are untracked in the inspected status. A three-file B1-only commit is not dependency-complete; Task 16/18/32/42 files must remain excluded.

For this report edit, only scoped whitespace and manual privacy checks are permitted. No tests, experiments, external systems, bundle/cell data, current/handover latch outputs, background processes, staging, or commits were used. This document supplies no behavioral verdict and does not close Task 7 or Stage 2.

## 8. Lead privacy disposition

- The lead compared the flagged literals with the tracked public baseline and asked for the policy disposition. The approved decision grandfathers vocabulary already present in that baseline; root cell IDs, bundle tables, non-public metadata values, and restricted results remain prohibited.
- The lead also applied the project's express allowance for standard published Drosophila anatomy/cell-type names, `ORN_*`/`MBON` labels, and generic `KDepQ`/`LamQ` constants in source, tests, and docs. This resolves every section 3 finding without changing the running experiment or its code.
- The two fallback constants were independently located in tracked card/flyd code, so they are established generic model parameters rather than newly copied bundle metadata. No bundle file was read for this disposition.
- Section 3 and the blocker list were corrected accordingly. The final report/staging privacy gate remains mandatory, especially for sanitized latch outputs and any root-ID or mapping-table material.
