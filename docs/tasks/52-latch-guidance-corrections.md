# Task 52: correct latch seed and stuck-audit guidance

## What and why

Lead review of the Task 51 worksheet found two source-level documentation issues in the earlier guides. Correct them without changing any seed, pass mark, experimental setting, or result.

## Allowed files

Edit only:

- `docs/tasks/41-latch-evaluation-guide.md`
- `docs/tasks/43-task7-landing-checklist.md`
- `docs/tasks/52-latch-guidance-corrections.md`

Read the current `cmd/wiretest/latch.go` and `experiments.go` for citations. Do not edit source/other specs/PLAN/README/NEEDS or commit.

## Required corrections

1. **Qualify `base_seed` coverage.** Task 43 currently says every trial's `base_seed` must be present. Limit that requirement to the base-seed-bearing matrix/search/all-six/combination stages. Legacy `simpleTrial` has only `seed`. For non-smell quiet coverage, use actual `trials[i].seed` uniformly. Source facts to state precisely: `runLatchTrial` sets `BaseSeed` (`latch.go:329-350`), so target/looming/sugar quiet profiles using it have `base_seed`; `runLatchWalkingTrial` does not set it (`latch.go:354-395`), so the two walking quiet profiles omit it. Do not claim all quiet trials omit it and do not fabricate missing values. Add the corresponding clarification to Task 41 if needed.
2. **Clarify stuck-audit scope.** Final selected-set stages use frozen strength `<H>` and rounds `<R>`. The complete search audit at frozen strength `<H>` includes every executed round matrix/set attempt, with actual rounds labeled, because the handover exclusion is strength-based. Do not silently restrict the search audit to `<R>` or broaden it to other strengths. Align Task 41 section 4 and Task 43's selected-smell audit wording; preserve the selected-smell miss/stop rule exactly.
3. Preserve the conditional quiet-profile rule: three initial seeds with no stuck is limited evidence and must not be cited as 20-seed evidence; it is not, by itself, authorization to rerun or tune. An initial stuck trial extends the whole profile as already documented. Do not create a new pass mark.

## Done means

1. Both guides agree with the source and with each other on these three points.
2. No fixed seed, strength, round, threshold, stop rule, or result is changed.
3. Append exact edits and scoped whitespace/manual privacy checks to Task 52. No tests, experiments, bundle/cell data, current/handover latch outputs, external systems, or background processes are used.

## Correction record

### Exact edits

- `docs/tasks/41-latch-evaluation-guide.md`: the seed-array row now requires base-seed coverage only for matrix/search/all-six/combination stages and actual `seed` coverage uniformly for non-smell quiet profiles; `base_seed` is marked optional/`omitempty`. The added source/quiet sentence is exactly: “`runLatchTrial` sets `BaseSeed` (`cmd/wiretest/latch.go:329-350`), so the `targets_left`, `targets_right`, `looming_left`, `looming_right`, and `sugar` quiet profiles have it. `runLatchWalkingTrial` does not set it (`cmd/wiretest/latch.go:354-395`), so the `walk` and `walk_then_sugar` quiet profiles omit it. For non-smell quiet coverage, use actual `non_smell_quiet[j].trials[i].seed` uniformly, including for profiles whose trials also have `base_seed`; do not fabricate missing values.” Legacy `simpleTrial` is identified as having only `seed`. The round-seed, structural-coverage, and final-reporting paragraphs were scoped to stages that actually bear `base_seed`.
- Task 41 section 4 now uses the exact scope distinction: “final selected-set audit at frozen strength `<H>` and rounds `<R>`” and “complete search audit at frozen strength `<H>` across every executed round matrix and set attempt,” with actual rounds labeled, no restriction to `<R>`, and no broadening to other strengths. The selected-smell miss/stop clause was not changed. The existing three-seed quiet rule now also says explicitly that its limited result does not by itself authorize rerunning or tuning.
- `docs/tasks/43-task7-landing-checklist.md`: the universal “each trial's `base_seed` must” requirement was replaced with the same stage-specific rule and the same source-cited quiet-profile distinction, including uniform use of `non_smell_quiet[j].trials[i].seed` and the two walking-profile omissions. The selected-smell audit now uses the same final `<H>`/`<R>` versus complete-search `<H>`/all-executed-rounds distinction; its miss/stop clause was not changed. Final coverage reporting was qualified accordingly, and the existing quiet rule now explicitly denies rerun/tune authorization from three clean initial seeds alone.
- `docs/tasks/52-latch-guidance-corrections.md`: appended this correction record only.

No fixed seed, strength, round, threshold, stop rule, or result was changed. No current or handover latch output was read or inferred, and no behavioral verdict is supplied.

### Scoped checks

- `git diff --check -- docs/tasks/41-latch-evaluation-guide.md docs/tasks/43-task7-landing-checklist.md`: passed with no diagnostics.
- `git diff --no-index --check /dev/null docs/tasks/52-latch-guidance-corrections.md`: passed with no diagnostics.
- Manual privacy review of the complete scoped diff: passed; the edits add only source citations, schema field names, profile labels, placeholders, and procedural wording, with no restricted identifier, bundle/cell data, current/handover latch output, or result value.
- No tests or experiments, bundle/cell data, current/handover latch outputs, external systems, background processes, staging, or commits were used.

## Lead review

- Verified the complete Task 41/43 diff against `runLatchTrial`, `runLatchWalkingTrial`, `runQuietProfile`, the matrix/combination constructors, and the frozen-search control flow. The quiet `base_seed` distinction and final `<H>`/`<R>` versus complete-search `<H>`/all-executed-rounds scopes match source. No fixed seed, strength, round, threshold, stop rule, or result changed; no blocker remains.
- Renamed the worker report heading to the neutral “Correction record” and clarified in Task 41 that the privacy exclusion covers raw `quiet_spikes` arrays, not the required experimental seed arrays. These are wording-only lead review edits.
- Repeated scoped whitespace and manual privacy checks after those edits; no diagnostics or restricted values found. No tests, experiments, current/handover latch outputs, external systems, or background processes were used.
