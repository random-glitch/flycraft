# Task 51: prepare the original-latch evaluation worksheet

## What and why

Prepare a fillable, sanitized worksheet for evaluating the original latch outputs when they arrive. This reduces the chance of confusing configured with executed coverage, real with all-brain confirmation, default booleans with measured failures, or missing stages with measured misses. Do not evaluate or infer the current run.

## Allowed file

Edit only `docs/tasks/51-latch-evaluation-worksheet.md`. Read Tasks 07/31/33/41/43/47 and the wiretest output structs/serialization needed to identify exact JSON fields. Do not edit source/other specs/PLAN/README/NEEDS or commit.

## Required worksheet content

1. Exact output-field paths and configured-versus-executed checks from Task 41, including actual seed/base-seed/trial coverage, every shuffle separately, early returns, and quiet-profile seed counts/extensions.
2. Separate target tables for real and each shuffled brain, with the fixed sanitized legacy `+31.75` correction applied only as specified and the fixed 90% per-side/2x-strength mark unchanged.
3. Separate smell selection and confirmation tables: chosen-set identity represented by anonymous placeholders, positive baselines, own reduction >=0.5, every cross reduction <=0.2, at least six members, disjoint confirmation seeds, `real_confirmation_pass` versus all-brain `confirmation_pass`, and stuck exclusion before any clean/pass claim.
4. A complete failure/unrun-stage checklist and explicit pass, pass-mark-miss/stop, and incomplete/early-return decision rules. Default false is not a measured failure; missing evidence is not a pass or measured miss.
5. A sanitized final-report aggregate template with placeholders only. No raw trial JSON, root IDs, mapping tables, bundle contents/metadata values, restricted results, private paths, or identifier mappings. Standard published anatomy labels are allowed in source, but this final worksheet remains anonymous under Tasks 41/43.
6. Exact lead verification commands from Task 43 as future requirements, clearly marked not run.

## Done means

1. Another reviewer can fill the worksheet directly from both latch output files without changing a mark, dropping a case, or guessing missing values.
2. Real/shuffle, selection/confirmation, configured/executed, measured-failure/unrun, and pass/miss/incomplete distinctions are explicit.
3. Scoped whitespace and manual privacy checks pass. No tests, experiments, bundle/cell data, current/handover latch outputs, external systems, or background processes are used.

## Fillable sanitized evaluation worksheet

**Status:** blank template only. No outcome is selected or inferred, and no running result is evaluated. This worksheet supplies no behavioral verdict and does not close Task 7 or Stage 2. Fill it later only from the permitted legacy run JSON and latch JSON under separate authorization.

Use artifact-qualified paths so that identically named fields in the two schemas cannot be confused:

- `legacy.` means the top-level `experimentResults` JSON (`cmd/wiretest/experiments.go:81-97`).
- `latch.` means the top-level `latchResults` JSON (`cmd/wiretest/latch.go:201-227`).

Here `legacy.brains[real]` and `latch.brains[real]` mean the entry whose `name` is `real`; they are not assumed array indices.

Use anonymous stable placeholders `<set>`, `<S>`, `<T>`, `<P>`, `<C>`, `<brain>`, `<stage>`, `<profile>`, `<shuffle-method>`, and `<shuffle-result>`. Do not retain a mapping back to restricted identifiers. Schema field names below are documentation only; do not copy raw trial JSON, candidate/smell/cell values, raw `quiet_spikes` arrays, bundle contents or metadata values, restricted raw results, private paths, root IDs, mapping tables, or identifier mappings into this report. Actual experimental seed arrays and sanitized aggregates remain required where the tables below request them.

For the specified audited legacy artifact, the fixed target correction is `left_pull_correction = +31.75`. This is the sanitized legacy input already published in Tasks 33/37, not a current-latch result. Apply it only to legacy target/equal-target steering as `corrected_turn = raw_turn - (+31.75)`; do not recalculate it, apply it to smell matrices, read a correction from latch JSON, or substitute it for a disagreeing artifact. Verify the legacy field and real calibration mean before using it. Blank final-report aggregate fields use `<legacy-left-pull-correction>` until that verification is complete; any field/calibration discrepancy goes to lead resolution.

### 1. Exact output-field dictionary and configured-versus-executed checks

#### 1.1 Legacy run schema

Top-level fields:

```text
legacy.seed_count
legacy.steps
legacy.rounds
legacy.left_pull_correction
legacy.calibration_seeds
legacy.test_seeds
legacy.selection_seeds
legacy.confirmation_seeds
legacy.shuffle_seeds
legacy.brains
legacy.selected_smells
legacy.largest_passing
legacy.real_target_pass
legacy.confirmation_pass
legacy.failures
```

Brain and trial fields:

```text
legacy.brains[k].name
legacy.brains[k].shuffle.seed
legacy.brains[k].calibration[i]
legacy.brains[k].targets[i]
legacy.brains[k].looming[i]
legacy.brains[k].feeding[i]
legacy.brains[k].walking[i]
legacy.brains[k].equal[i]
legacy.brains[k].selection
legacy.brains[k].confirmation
```

Every legacy `simpleTrial` at `calibration[i]`, `targets[i]`, `looming[i]`, `feeding[i]`, `walking[i]`, or `equal[i]` has exactly these JSON fields:

```text
seed, case, turn, left, right, walk_first, walk_second, bite, escape, approach, avoid
```

It has no `base_seed`, `strength_hz`, `round`, `settled`, `stuck`, or `quiet_spikes` field. Use its `seed`, not a latch-style `base_seed`.

Legacy selection/confirmation matrices have these fields:

```text
legacy.brains[k].selection.candidates
legacy.brains[k].selection.seed_count
legacy.brains[k].selection.rounds
legacy.brains[k].selection.baseline
legacy.brains[k].selection.post
legacy.brains[k].selection.reduction
legacy.brains[k].selection.passing
legacy.brains[k].selection.valid_sets
legacy.brains[k].selection.largest_passing
legacy.brains[k].confirmation.candidates
legacy.brains[k].confirmation.seed_count
legacy.brains[k].confirmation.rounds
legacy.brains[k].confirmation.baseline
legacy.brains[k].confirmation.post
legacy.brains[k].confirmation.reduction
legacy.brains[k].confirmation.passing
legacy.brains[k].confirmation.valid_sets
legacy.brains[k].confirmation.largest_passing
```

The legacy matrices contain aggregate means, not per-seed trials or stuck counts. `seed_count` is recorded coverage metadata, not independent proof that every per-seed trial executed. The current struct has a `rounds` tag, but Task 33 found it absent from the audited older artifact; an absent field is unrecorded, not zero or a source default.

In either artifact, only `legacy.brains[k].shuffle.seed` or `latch.brains[k].shuffle.seed`, as applicable, is an allowed experimental shuffle value for the sanitized report. Do not retain values of `static_edges`, `plastic_edges`, or `changed_destinations`.

#### 1.2 Latch schema

Top-level fields:

```text
latch.seed_count
latch.input_steps
latch.quiet_steps
latch.quiet_chunk
latch.rounds_setting
latch.frozen_rounds
latch.workers
latch.screen_pool
latch.search_rule
latch.search_strengths
latch.calibration_seeds
latch.selection_seeds
latch.confirmation_seeds
latch.combination_seeds
latch.quiet_seeds
latch.shuffle_seeds
latch.search
latch.selected_smells
latch.largest_passing
latch.frozen_strength_hz
latch.non_smell_quiet
latch.brains
latch.real_confirmation_pass
latch.confirmation_pass
latch.failures
```

There is no latch `test_seeds`, `real_target_pass`, or `left_pull_correction` field. `latch.calibration_seeds` is recorded but the latch does not run a calibration stage; use the legacy artifact for calibration and target evidence.

Nested fields:

```text
latch.search[i].strength_hz
latch.search[i].alone
latch.search[i].screen
latch.search[i].settling
latch.search[i].pool_fallback
latch.search[i].round_searches
latch.search[i].matrix
latch.search[i].all_six
latch.search[i].selected_stuck_trials
latch.search[i].all_six_stuck
latch.search[i].largest_passing
latch.search[i].useful

latch.search[i].alone|screen.candidates
latch.search[i].alone|screen.seed_count
latch.search[i].alone|screen.strength_hz
latch.search[i].alone|screen.baseline
latch.search[i].alone|screen.eligible
latch.search[i].alone|screen.pool
latch.search[i].alone|screen.excluded_low_signal
latch.search[i].alone|screen.stuck_candidates
latch.search[i].alone|screen.incompatible
latch.search[i].alone|screen.trials
latch.search[i].alone|screen.stuck_trials
latch.search[i].alone|screen.total_trials

latch.search[i].round_searches[j].rounds
latch.search[i].round_searches[j].matrix
latch.search[i].round_searches[j].selected
latch.search[i].round_searches[j].largest_passing
latch.search[i].round_searches[j].selected_stuck
latch.search[i].round_searches[j].all_six
latch.search[i].round_searches[j].all_six_stuck
latch.search[i].round_searches[j].set_attempts
latch.search[i].round_searches[j].useful

latch.search[i].round_searches[j].set_attempts[k].set
latch.search[i].round_searches[j].set_attempts[k].all_six
latch.search[i].round_searches[j].set_attempts[k].all_six_stuck
latch.search[i].round_searches[j].set_attempts[k].selected_stuck
latch.search[i].round_searches[j].set_attempts[k].useful

latch.brains[k].name
latch.brains[k].shuffle.seed
latch.brains[k].selection
latch.brains[k].all_six
latch.brains[k].confirmation
latch.brains[k].combinations
latch.brains[k].stuck_trials
latch.brains[k].total_trials

latch.brains[k].selection|confirmation.candidates
latch.brains[k].selection|confirmation.seed_count
latch.brains[k].selection|confirmation.strength_hz
latch.brains[k].selection|confirmation.rounds
latch.brains[k].selection|confirmation.baseline
latch.brains[k].selection|confirmation.post
latch.brains[k].selection|confirmation.reduction
latch.brains[k].selection|confirmation.passing
latch.brains[k].selection|confirmation.valid_sets
latch.brains[k].selection|confirmation.largest_passing
latch.brains[k].selection|confirmation.trials
latch.brains[k].selection|confirmation.stuck_trials
latch.brains[k].selection|confirmation.total_trials

latch.brains[k].combinations.seed_count
latch.brains[k].combinations.strength_hz
latch.brains[k].combinations.rounds
latch.brains[k].combinations.trials
latch.brains[k].combinations.stuck_trials
latch.brains[k].combinations.total_trials

latch.non_smell_quiet[j].case
latch.non_smell_quiet[j].seed_count
latch.non_smell_quiet[j].extended
latch.non_smell_quiet[j].trials
latch.non_smell_quiet[j].stuck_trials
```

`latch.search[i].matrix` and `latch.search[i].round_searches[j].matrix` use the same `latchMatrix` field dictionary as `latch.brains[k].selection|confirmation` (`cmd/wiretest/latch.go:102-116`). The `alone|screen` objects use the `latchScreen` fields listed above (`cmd/wiretest/latch.go:135-148`).

The latch trial schema under `trials` or `all_six` contains these JSON field names (some are omitted when empty):

```text
seed, base_seed, case, strength_hz, training, probe, round, learn,
turn, left, right, walk, walk_first, walk_second, escape, bite,
approach, avoid, quiet_spikes, settled, stuck
```

`base_seed`, `strength_hz`, `training`, `probe`, `round`, `walk_first`, and `walk_second` use `omitempty`; absence, null, zero, false, and an empty array must be distinguished. Raw turn is `turn = left - right`; `stuck = !settled`. Do not copy the restricted `case`, `training`, `probe`, candidate, or raw `quiet_spikes` values into the report.

#### 1.3 Configuration is not execution

| Field path | What it records | Executed evidence to check |
|---|---|---|
| `legacy.seed_count`, `legacy.steps`, `legacy.rounds` | Recorded options; `rounds` may be absent in an older artifact | Actual trial arrays and their counts; do not infer stage-level steps or rounds from the top-level values |
| `legacy.*_seeds`, `legacy.shuffle_seeds` | Recorded seed arrays | Actual `seed` values in legacy trials and `legacy.brains[k].shuffle.seed`; legacy has no per-trial `base_seed` |
| `legacy.real_target_pass` | Source target boolean | Recompute from `legacy.brains[real].targets` and the frozen correction; use the boolean only as a cross-check |
| `legacy.confirmation_pass` | Source all-brain confirmation boolean | Only evaluate when the relevant confirmation matrices actually exist; a default false is not a measured confirmation failure |
| `latch.seed_count`, `latch.input_steps`, `latch.quiet_steps`, `latch.quiet_chunk`, `latch.workers`, `latch.screen_pool` | Recorded options/timing | Each executed object's own `seed_count`, trials, settings, and timing-related coverage; none proves universal execution |
| `latch.rounds_setting`, `latch.search_strengths`, `latch.search_rule` | Recorded search configuration | Compare with actual `latch.search[i]` and `latch.search[i].round_searches[j]`; configured but unreached entries are unrun |
| `latch.calibration_seeds` | Recorded array only | No latch calibration stage; use legacy calibration/target evidence |
| `latch.selection_seeds`, `latch.confirmation_seeds`, `latch.combination_seeds`, `latch.quiet_seeds`, `latch.shuffle_seeds` | Recorded arrays | Actual stage-appropriate trial `seed` coverage and `base_seed` coverage where that field applies, stage `seed_count`, trial counts, and shuffle seeds; report mismatches |
| `latch.search` | Strength-search entries actually present | Absence of a configured strength from `search` means it was not reached in a completed result; inspect each entry rather than inferring execution |
| `latch.selected_smells`, `latch.largest_passing`, `latch.frozen_strength_hz`, `latch.frozen_rounds` | Chosen set/settings only when frozen | Empty/null selection and zero frozen values mean no frozen setting; `largest_passing` or a fallback matrix is not a selected six-member set |
| `latch.brains` | Real brain and shuffled brains reached | Locate the real entry by `latch.brains[k].name == "real"` and shuffles by `latch.brains[k].shuffle.seed`; do not assume an index or collapse shuffles |
| `latch.non_smell_quiet` | Real-brain quiet profiles actually present | Check each profile's actual `seed_count`, `extended`, trials, and stuck count |
| `latch.real_confirmation_pass`, `latch.confirmation_pass`, `latch.failures` | Source booleans and failure strings | `real_confirmation_pass` is the real chosen-set confirmation mark; `confirmation_pass` is an all-brain AND; inspect failures and sanitization separately |

### 2. Actual seed, base-seed, and trial coverage

The following are contract checks, not observed values. Fill the actual fields with placeholders in the final report; never guess a missing value.

| Coverage | Fixed contract check | Exact executed evidence and required check |
|---|---|---|
| Legacy calibration | 1000–1019 inclusive, 20 seeds, real brain only | `legacy.calibration_seeds`; `legacy.brains[real].calibration[i].seed`; unique exact seed set; raw mean turn cross-checks `legacy.left_pull_correction` |
| Legacy behavior/tests 1–5 | 2000–2019 inclusive, 20 seeds for the specified run; targets six cases, looming two sides, feeding three cases, walking two cases, equal one held-out case per brain | `legacy.test_seeds`; each `legacy.brains[k].targets|looming|feeding|walking|equal[i].seed`; exact per-case seed sets and counts; real calibration is separate and shuffles have no calibration array |
| Legacy selection | 3000–3019 inclusive, 20 seeds | `legacy.selection_seeds`; `legacy.brains[k].selection.seed_count`; aggregate matrix only, so per-seed execution is not independently reconstructable from this JSON |
| Legacy confirmation | 4000–4019 inclusive, 20 seeds, disjoint from selection | `legacy.confirmation_seeds`; `legacy.brains[k].confirmation.seed_count`; absent matrix means unrun/incomplete, not a measured confirmation miss |
| Latch search screens | Selection array 3000–3019; alone uses its first three seeds; full follow-up is conditional | `latch.search[i].alone.seed_count` and `.trials[i].seed`/`.base_seed`; `latch.search[i].screen.seed_count` and `.trials[i].seed`/`.base_seed`; verify actual strengths and counts |
| Latch selection/all-six | Selection array 3000–3019, 20 seeds when complete | `latch.brains[k].selection.seed_count`, `.trials[i].seed`, `.base_seed`, `.round`, `.strength_hz`; `latch.brains[k].all_six[i].seed`/`.base_seed`; all-six has one trial per base seed |
| Latch confirmation | Confirmation array 4000–4019, 20 seeds, disjoint from selection | `latch.brains[k].confirmation.seed_count`, `.trials[i].seed`, `.base_seed`, `.round`, `.strength_hz`; require the same frozen set/settings as selection |
| Latch combinations | Combination array 6000–6019, 20 seeds when complete | `latch.brains[k].combinations.seed_count`, `.trials[i].seed`, `.base_seed`, `.round`, `.strength_hz`; exact base-seed coverage and trial formula below |
| Latch quiet | Quiet array 5000–5019 configured; each profile starts with its first three seeds and extends only after a stuck initial trial | `latch.non_smell_quiet[j].seed_count`, `.extended`, `.trials[i].seed`, `.stuck_trials`; use `seed` for uniform quiet coverage and record actual `base_seed` presence: target/looming/sugar profiles set it through `runLatchTrial`, while walking profiles omit it through `runLatchWalkingTrial` |
| Shuffles | Specified sim run: 7101–7110 inclusive, 10 distinct shuffles; at least 10 required | `latch.shuffle_seeds` or `legacy.shuffle_seeds`; one distinct `legacy.brains[k].shuffle.seed` or `latch.brains[k].shuffle.seed`, according to the artifact, per entry; real has no shuffle object; report missing and duplicate entries separately |

For every base-seed-bearing latch matrix/search/all-six/combination array, check unique expected `base_seed` coverage and relevant `seed` coverage. Quiet profiles are separate: use `seed` as the uniform coverage key. Target/looming/sugar quiet trials set `base_seed` through `runLatchTrial`; walking quiet trials omit it through `runLatchWalkingTrial`. Record actual presence per profile and never fabricate a missing value. Baseline, probe, and all-six trials use the base seed directly. Training and combination rounds use `seed = roundSeed(base_seed, round)`: round 1 retains the base seed; later rounds add `round * 0x9e3779b1` modulo uint32. A derived round seed need not appear in a top-level array, but its `base_seed` must. Check `round`, `strength_hz`, and the stage's own `seed_count`, not just the top-level `seed_count`.

Structural completeness checks, not behavioral results:

- A complete screen has `total_trials = seed_count * len(candidates)`.
- A complete matrix has `total_trials = seed_count * len(candidates) * (rounds + len(candidates) + 1)`.
- A complete all-six stage has one trial per base seed.
- A complete combinations object has `total_trials = seed_count * (len(selected_smells) + 7) * rounds`.
- For every screen/matrix/combination, `total_trials == len(trials)` and `stuck_trials` equals the number of trials with `stuck=true`.
- `latch.brains[k].stuck_trials` and `.total_trials` sum only selection, all-six, confirmation, and combinations; they exclude search screens and quiet profiles and therefore are not complete-run coverage.

Fill one coverage row per actual stage/brain with `<actual-seed-count>`, `<actual-base-seed-coverage>`, `<trial-count>`, `<stuck-count>`, `<total-count>`, and `<unrun-or-missing>`. For legacy simple trials, use `<not-available>` in the base-seed column. For quiet profiles, record the actual `base_seed` coverage or `<not-available>` for the walking profiles that omit it; do not generalize that omission to every quiet profile. Missing evidence is not zero and is not a measured miss.

### 3. Target tables — legacy raw and corrected steering

For each trial in `legacy.brains[k].targets[i]`, verify `turn = left - right`. Set `C = legacy.left_pull_correction` only after verifying the field and real calibration mean; for the specified audited legacy artifact, `C = +31.75` as cited above. Corrected turn is `turn - C`. Raw towards is positive turn for a left-stronger case and negative turn for a right-stronger case; corrected towards applies the same sign test after subtraction. Zero is not towards. Compute counts trial by trial, not from a mean.

The fixed real-brain mark is at least 90% corrected towards the stronger target separately for left and right over trials where one target is at least twice the other. Report every gap separately as well. The source's real boolean is the two side-level percentages: left `>= 90%` and right `>= 90%`. Report each shuffled brain separately with the same raw/corrected per-side metric and the same 90% comparison needed for the PLAN Stage 0 decision. Task 7's fixed 90% pass mark applies to the real brain; a shuffle missing that mark is a separately reported control result, not automatically a real-brain Task 7 miss. Stage 0 separately applies its stop/rethink rule to the reviewed shuffled target evidence if shuffled brains do as well as the real brain; do not invent a per-gap threshold, cross-shuffle aggregation rule, or smell-based Stage 0 comparison, and leave Stage 0 open for lead resolution if that comparison is ambiguous. Do not collapse shuffles.

#### 3.1 Real brain target table

Locate the real entry by `legacy.brains[k].name == "real"`; use its `targets` array, not latch output.

| Fixed case and stimulus | Trials | Raw left mean | Raw right mean | Raw turn mean | Corrected turn mean | Raw towards/total | Corrected towards/total | Corrected percent | Status/failure |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `left_2x` (100/50 Hz) | `<n>` | `<raw-left>` | `<raw-right>` | `<raw-turn>` | `<corrected-turn>` | `<raw-towards>/<total>` | `<corrected-towards>/<total>` | `<percent>` | `<status>` |
| `left_4x` (100/25 Hz) | `<n>` | `<raw-left>` | `<raw-right>` | `<raw-turn>` | `<corrected-turn>` | `<raw-towards>/<total>` | `<corrected-towards>/<total>` | `<percent>` | `<status>` |
| `left_10x` (100/10 Hz) | `<n>` | `<raw-left>` | `<raw-right>` | `<raw-turn>` | `<corrected-turn>` | `<raw-towards>/<total>` | `<corrected-towards>/<total>` | `<percent>` | `<status>` |
| `right_2x` (50/100 Hz) | `<n>` | `<raw-left>` | `<raw-right>` | `<raw-turn>` | `<corrected-turn>` | `<raw-towards>/<total>` | `<corrected-towards>/<total>` | `<percent>` | `<status>` |
| `right_4x` (25/100 Hz) | `<n>` | `<raw-left>` | `<raw-right>` | `<raw-turn>` | `<corrected-turn>` | `<raw-towards>/<total>` | `<corrected-towards>/<total>` | `<percent>` | `<status>` |
| `right_10x` (10/100 Hz) | `<n>` | `<raw-left>` | `<raw-right>` | `<raw-turn>` | `<corrected-turn>` | `<raw-towards>/<total>` | `<corrected-towards>/<total>` | `<percent>` | `<status>` |

| Real side summary over all ratio-at-least-2 cases | Raw towards/total | Raw percent | Corrected towards/total | Corrected percent | Fixed 90% per-side check | `legacy.real_target_pass` cross-check |
|---|---:|---:|---:|---:|---|---|
| left | `<raw-towards>/<total>` | `<percent>` | `<corrected-towards>/<total>` | `<percent>` | `<pass-or-miss>` | `<cross-check>` |
| right | `<raw-towards>/<total>` | `<percent>` | `<corrected-towards>/<total>` | `<percent>` | `<pass-or-miss>` | `<cross-check>` |

#### 3.2 Every shuffled brain target table

Duplicate the following six-case block plus two side summaries once for every distinct shuffled brain, using an anonymous stable `<brain>` label. Associate it only through `legacy.brains[k].shuffle.seed` and the recorded shuffle array; never collapse shuffles or omit a missing entry.

| `<brain>` | Fixed case | Trials | Raw left mean | Raw right mean | Raw turn mean | Corrected turn mean | Raw towards/total | Corrected towards/total | Corrected percent | Metric/status |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `<brain>` | `left_2x` | `<n>` | `<raw-left>` | `<raw-right>` | `<raw-turn>` | `<corrected-turn>` | `<raw-towards>/<total>` | `<corrected-towards>/<total>` | `<percent>` | `<status>` |
| `<brain>` | `left_4x` | `<n>` | `<raw-left>` | `<raw-right>` | `<raw-turn>` | `<corrected-turn>` | `<raw-towards>/<total>` | `<corrected-towards>/<total>` | `<percent>` | `<status>` |
| `<brain>` | `left_10x` | `<n>` | `<raw-left>` | `<raw-right>` | `<raw-turn>` | `<corrected-turn>` | `<raw-towards>/<total>` | `<corrected-towards>/<total>` | `<percent>` | `<status>` |
| `<brain>` | `right_2x` | `<n>` | `<raw-left>` | `<raw-right>` | `<raw-turn>` | `<corrected-turn>` | `<raw-towards>/<total>` | `<corrected-towards>/<total>` | `<percent>` | `<status>` |
| `<brain>` | `right_4x` | `<n>` | `<raw-left>` | `<raw-right>` | `<raw-turn>` | `<corrected-turn>` | `<raw-towards>/<total>` | `<corrected-towards>/<total>` | `<percent>` | `<status>` |
| `<brain>` | `right_10x` | `<n>` | `<raw-left>` | `<raw-right>` | `<raw-turn>` | `<corrected-turn>` | `<raw-towards>/<total>` | `<corrected-towards>/<total>` | `<percent>` | `<status>` |
| `<brain>` | left side summary | `<total>` | `<raw-left>` | `<raw-right>` | `<raw-turn>` | `<corrected-turn>` | `<raw-towards>/<total>` | `<corrected-towards>/<total>` | `<percent>` | `<same-metric-status>` |
| `<brain>` | right side summary | `<total>` | `<raw-left>` | `<raw-right>` | `<raw-turn>` | `<corrected-turn>` | `<raw-towards>/<total>` | `<corrected-towards>/<total>` | `<percent>` | `<same-metric-status>` |

Retain the raw equal-target mean beside the corrected mean for every brain using `legacy.brains[k].equal[i]`: `<raw-equal-turn-mean>` and `<raw-equal-turn-mean - C>`, with trial count and raw turn positive/negative/zero counts. Calibration uses only the real `calibration` array and its calibration seeds; held-out equal rows use behavior seeds. Do not recalibrate on shuffled or held-out seeds. A near-zero raw steering value can produce an apparent corrected side pass after subtracting the positive correction; retain the raw counts and do not present that artifact as target selection.

### 4. Legacy tests 2–5 and legacy smell coverage

Use these aggregate paths separately from latch smell evidence. Task 7 specifies no additional fixed pass mark for looming, feeding, walking, or held-out equal-target measurements; report measurements and missing/not-run stages without inventing one.

| `<brain>` | Stage and exact array | Case/side | Actual trials | Sanitized aggregate values | Ratio/undefined convention | Status/failure |
|---|---|---|---:|---|---|---|
| `<brain>` | `legacy.brains[k].looming` | `<side>` | `<n>` | `<mean-turn>`, `<mean-left>`, `<mean-right>`, `<mean-escape>` | `<not-applicable>` | `<measured-or-unrun>` |
| `<brain>` | `legacy.brains[k].feeding` | `<case>` | `<n>` | `<mean-bite>` | `<both/sugar-ratio-or-n/a>` | `<measured-or-unrun>` |
| `<brain>` | `legacy.brains[k].walking` | `<case>` | `<n>` | `<mean-walk-first>`, `<mean-walk-second>` | `<sugar/control-ratio-or-n/a>` | `<measured-or-unrun>` |
| `<brain>` | `legacy.brains[k].equal` | held-out equal | `<n>` | `<raw-left>`, `<raw-right>`, `<raw-turn>`, `<corrected-turn>` | `<raw-sign-counts>` | `<measured-or-unrun>` |

A zero denominator makes a ratio undefined (`n/a`), not a measured zero ratio. Keep raw values and do not copy per-trial records.

For the separate legacy smell result, fill one row per real/shuffle brain:

| `<brain>` | Selection `seed_count` / `rounds` | Selected/valid/largest counts | Confirmation presence and actual coverage | Sanitized failure or unrun stage |
|---|---|---|---|---|
| `<brain>` | `<seed-count>`, `<rounds-or-unrecorded>` | `<selected-count>`, `<valid-set-count>`, `<largest-count>` | `<present-counts-or-unrun>` | `<failure-or-unrun>` |

Legacy selection matrices have no per-seed trials, stuck telemetry, or smell-strength metadata. Do not infer an 80 Hz/one-round protocol, a causal stuck explanation, or a current latch result from them. A selection failure is not a completed confirmation failure.

### 5. Latch search, quiet profiles, and early returns

#### 5.1 Real search table

One row per actual `latch.search[i]`, and one row per actual `latch.search[i].round_searches[j]`; do not copy candidate/set arrays or double-count the chosen matrix/all-six copies duplicated in search and brain fields.

| Search strength/round | Alone coverage and stuck/total | Screen coverage and stuck/total | Settling/pool counts | Matrix selection passing/valid/largest counts | Selected/all-six stuck and totals | Set-attempt coverage | `useful` | Unrun stages/failures |
|---|---|---|---|---|---|---|---|---|
| `<strength>`, `<round>` | `<alone-seed-count>`, `<alone-stuck>/<alone-total>` | `<screen-seed-count>`, `<screen-stuck>/<screen-total>` or `<unrun>` | `<settling-count>`, `<pool-count>` | `<passing-count>`, `<valid-set-count>`, `<largest-count>` | `<selected-stuck>`, `<all-six-stuck>/<all-six-total>` | `<attempted-count>`, `<unattempted-count>` | `<useful>` | `<unrun-and-sanitized-failures>` |

Compare actual search strengths and rounds with `latch.search_strengths` and `latch.rounds_setting`. The strength loop stops at the first useful strength; within that strength all configured round searches run and the first useful round is chosen. `runLatchSetAttempts` stops after the first useful all-six attempt; list later unattempted set attempts as unrun.

#### 5.2 Quiet-profile table

Use `<profile>` instead of the raw `case` value. These profiles are real-brain only and are not shuffle coverage.

| `<profile>` | Actual `seed_count` | `extended` | Trial count | Stuck/total | Initial three-seed coverage | Extended coverage | Failure/unrun status |
|---|---:|---|---:|---:|---|---|---|
| `<profile>` | `<n>` | `<true-or-false>` | `<n>` | `<stuck>/<total>` | `<seed-coverage>` | `<seed-coverage-or-not-extended>` | `<status>` |

Each profile starts with exactly the first three `latch.quiet_seeds`. If none of those initial trials is stuck, it remains at three seeds with `extended=false`; it is not 20-seed behavior evidence. If an initial trial is stuck and more quiet seeds exist, the whole case extends with all remaining seeds to the configured quiet-array length (20 for the specified run), with `extended=true`; it does not rerun or tune only the stuck seed. Check actual `seed_count`, `len(trials)`, and seed coverage. Record every nonzero quiet stuck count as a failure; quiet stuck trials are separate from the selected-smell audit.

#### 5.3 Early-return and partial-coverage checklist

- [ ] A complete JSON was produced. If not, do not treat truncated or in-memory stage data as a result; mark the run incomplete.
- [ ] Absent, `null`, zero, false, and empty arrays are distinguished. A default false boolean is not a measured failure; missing evidence is neither a pass nor a measured miss.
- [ ] If no setting is frozen (`selected_smells` empty/null and frozen strength/rounds zero), record only the actual real fallback/search coverage. Expected no-frozen path has no real confirmation/combinations and no shuffled brain entries; false confirmation booleans are defaults, not measurements. `largest_passing` and `latch.brains[real].selection` may be fallback information, not a frozen selected set.
- [ ] For every `latch.search[i]`, inspect `alone`, `screen`, `round_searches`, and `useful`. If `alone` exists but `screen` does not, verify `len(alone.eligible) < 6` and record that the full 20-seed follow-up was skipped for that strength.
- [ ] If `screen` exists but no round searches exist, verify `len(settling) < 6` or `len(pool) < 6`; do not claim that a selection matrix ran.
- [ ] If rounds ran but none was useful, record exact all-six and set-attempt coverage rather than calling confirmation run.
- [ ] Record the exact no-frozen failure category: no six settling for all 20 seeds; no six-smell set passed; or no passing six-set survived all-six settling. Preserve every actual failure after sanitization and independently list unrun follow-up, confirmation, combinations, and every shuffle.
- [ ] On the frozen-setting path, compare actual search strengths/rounds with configured values and list configured but unreached lower strengths, rounds, and set attempts.
- [ ] Require real selection, all-six, confirmation, and combinations before a real smell claim. If any is missing in a completed JSON, mark that stage unrun/incomplete; do not interpret absence as a pass or measured miss.
- [ ] Require one brain entry per recorded shuffle seed. For every shuffle, inspect selection, all-six, confirmation, and combinations separately. Missing brain entries are unreached/incomplete; a present shuffle with missing confirmation also makes the source all-brain `confirmation_pass` false. Never collapse or omit a shuffle.
- [ ] Check every quiet profile's actual three-seed or extended coverage and failures; never cite a three-seed profile as 20-seed evidence.
- [ ] Keep legacy tests 1–5 and `legacy.real_target_pass` separate from latch smell coverage. Do not read nonexistent latch target fields or infer latch calibration/target execution.
- [ ] Do not accept flyd-backend evidence until Task 31 B1 response ordering is implemented and its ordering tests pass. This does not prevent later evaluation of the observed sim latch.

### 6. Smell selection and confirmation — separate fixed-mark tables

The fixed smell mark is unchanged: at least six distinct selected members; for every training member `<T>`, `baseline[<T>] > 0` and own reduction `reduction[<T>][<T>] >= 0.5`; for every ordered pair of distinct chosen members `<T>` and `<P>`, cross-reduction `reduction[<T>][<P>] <= 0.2`. Use stored matrix means. For training `<T>` and probe `<P>`, the stored cross value `reduction[<T>][<P>]` is computed from `post[<T>][<P>]` against `baseline[<P>]`. The stored reduction is `1 - post/baseline` when baseline is positive, otherwise zero; do not invent per-seed reductions or relax thresholds. `passing` is the union of valid sets, not a list of independently passing smells; do not use `len(passing)` as a pass boolean. `valid_sets` and `largest_passing` are set-level information.

#### 6.1 Selection stage coverage — real and every shuffle

| `<brain>` | Canonical matrix | Chosen set | Set count/distinct count | Frozen strength/rounds vs matrix | Selection seed array / actual `seed_count` | Base-seed/trial coverage | Selection stuck/total | Selection fixed-mark result | Stuck exclusion result |
|---|---|---|---|---|---|---|---|---|---|
| `<brain>` | `latch.brains[k].selection` | `<set>` | `<count>`, `<distinct-count>` | `<H>`, `<R>` vs `<strength>`, `<rounds>` | `<selection-seeds>`, `<actual-count>` | `<coverage>` | `<stuck>/<total>` | `<pass-or-miss-or-incomplete>` | `<clear-or-miss-or-incomplete>` |

Use `latch.brains[real].selection` as the canonical real final-stage record. For each shuffle, use the same frozen `<set>`, `<H>`, and `<R>` and the same selection seeds; shuffled brains do not choose a new set. A real selection matrix missing the fixed mark is a real acceptance miss; a shuffled selection matrix missing it is a separately reported control result, not automatically a real-brain Task 7 miss or an all-brain smell gate. The chosen real matrix is duplicated in `latch.search[i].matrix`/`latch.search[i].round_searches[j].matrix`; audit search separately and do not double-count it. If no setting was frozen, mark the fallback as not a selected set and leave the selected-set audit incomplete. Qualifying selected-smell stuck exclusions follow the separate stop rule for both real and shuffled records.

#### 6.2 Selection member checks — repeat for every brain and every `<T>` in `<set>`

| `<brain>` | Training member `<T>` | `latch.brains[k].selection.baseline[<T>] > 0` | `latch.brains[k].selection.reduction[<T>][<T>]` | Own reduction `>= 0.5` |
|---|---|---|---|---|
| `<brain>` | `<T>` | `<baseline-check>` | `<own-reduction>` | `<pass-or-miss>` |

#### 6.3 Selection ordered cross-pair checks — repeat for every brain and every ordered pair `<T> != <P>`

| `<brain>` | Training `<T>` | Probe `<P>` | `latch.brains[k].selection.reduction[<T>][<P>]` | Cross reduction `<= 0.2` |
|---|---|---|---|---|
| `<brain>` | `<T>` | `<P>` | `<cross-reduction>` | `<pass-or-miss>` |

Do not substitute a maximum or a single aggregate for the required ordered-pair checks.

#### 6.4 Confirmation stage coverage — real and every shuffle

| `<brain>` | Confirmation matrix | Chosen set | Same frozen `<set>`, `<H>`, `<R>`? | Confirmation seeds disjoint from selection? | Actual `seed_count` and base-seed/trial coverage | Confirmation stuck/total | Confirmation fixed-mark result | Stuck exclusion result |
|---|---|---|---|---|---|---|---|---|
| `<brain>` | `latch.brains[k].confirmation` | `<set>` | `<check>` | `<check>` | `<coverage>` | `<stuck>/<total>` | `<pass-or-miss-or-unrun>` | `<clear-or-miss-or-incomplete>` |

A missing confirmation matrix is unrun/incomplete, not a measured miss. For the real brain, a present confirmation matrix that misses the fixed mark is a measured real-brain pass-mark miss. For a shuffled brain, the same matrix result is a separately reported control result and affects the all-brain boolean; it is not automatically a real-brain Task 7 miss or a new all-brain smell acceptance mark. For the real brain, `latch.real_confirmation_pass` is the source's chosen-set confirmation boolean, not a target verdict and not a substitute for the stuck exclusion. `latch.confirmation_pass` starts with that real value and ANDs the chosen-set mark for every shuffled brain present; a present shuffle with missing confirmation also makes it false. It is an all-brain boolean, not a real-brain verdict and not a comprehensive selection/all-six/combination verdict. Report each shuffle's own confirmation result separately. A qualifying selected-smell stuck exclusion follows the separate stop rule below for every required real or per-shuffle record.

#### 6.5 Confirmation member checks — repeat for every brain and every `<T>` in `<set>`

| `<brain>` | Training member `<T>` | `latch.brains[k].confirmation.baseline[<T>] > 0` | `latch.brains[k].confirmation.reduction[<T>][<T>]` | Own reduction `>= 0.5` |
|---|---|---|---|---|
| `<brain>` | `<T>` | `<baseline-check>` | `<own-reduction>` | `<pass-or-miss>` |

#### 6.6 Confirmation ordered cross-pair checks — repeat for every brain and every ordered pair `<T> != <P>`

| `<brain>` | Training `<T>` | Probe `<P>` | `latch.brains[k].confirmation.reduction[<T>][<P>]` | Cross reduction `<= 0.2` |
|---|---|---|---|---|
| `<brain>` | `<T>` | `<P>` | `<cross-reduction>` | `<pass-or-miss>` |

### 7. Selected-smell stuck exclusion before any clean/pass claim

Perform this read-only audit for final selected-set stages at frozen `<H>` and `<R>`, and for the complete search at frozen strength `<H>` across every executed round, before calling any selected set clean or passing. The handover exclusion is strength-based: label actual search rounds, do not restrict that search audit to `<R>`, and do not include other strengths. Use anonymous labels in the report and aggregate counts only; do not paste raw trial records.

| `<brain>` | Exact stage paths to inspect | `<S>` association | Trial/stuck aggregate | Audit result |
|---|---|---|---|---|
| `<brain>` | `latch.brains[k].selection.trials` | structured `training == <S>` or `probe == <S>`; use the older latch-matrix case-encoding fallback below only when both are empty | `<trial-count>`, `<selected-stuck-count>` | `<clear-or-miss-or-incomplete>` |
| `<brain>` | `latch.brains[k].all_six` | set-level trial involves every member of `<set>` | `<trial-count>`, `<selected-stuck-count>` | `<clear-or-miss-or-incomplete>` |
| `<brain>` | `latch.brains[k].confirmation.trials` | structured `training == <S>` or `probe == <S>`; same fallback rule | `<trial-count>`, `<selected-stuck-count>` | `<clear-or-miss-or-incomplete>` |
| `<brain>` | `latch.brains[k].combinations.trials` | alone trials use exact `alone_<S>_round_<round>` encoding; set-level combination cases involve every member of `<set>` | `<trial-count>`, `<selected-stuck-count>` | `<clear-or-miss-or-incomplete>` |
| `<brain>` | frozen-strength `latch.search[i].alone.trials`, `latch.search[i].screen.trials`, every executed `latch.search[i].round_searches[j].matrix.trials`, and every `latch.search[i].round_searches[j].set_attempts[k].all_six` | same structured/fallback association; label actual strength/round and do not double-count chosen copies | `<trial-count>`, `<selected-stuck-count>` | `<clear-or-miss-or-incomplete>` |

For older matrix fixtures where `training` and `probe` are both empty, reproduce the source association exactly: `case == "baseline_"+<S>`, `case == "train_"+<S>`, a `case` with prefix `"train_"+<S>+"_round_"`, or, for every `<T>` in that matrix's `candidates`, `case == "probe_"+<T>+"_"+<S>`. Do not invent a different parser, and do not copy the resulting smell-bearing case strings into the report.

Also check `stuck == !settled`, `total_trials == len(trials)`, and each stage's stuck count. A selection matrix's aggregate `stuck_trials` can include unselected candidates; that aggregate alone does not disqualify a chosen set. `selected_stuck` fields are cross-checks, not a replacement for the trial-level audit.

If any selected `<S>` has a stuck training, probe, all-six, confirmation, or combination trial at the frozen strength, including the search records above, record a miss and stop the acceptance review; final selected-set stages must also use the frozen rounds. Do not retry, reseed, tune, or change the mark, even when `real_confirmation_pass`, `confirmation_pass`, `useful`, or an all-six attempt is true. Non-smell quiet stuck trials are separate failures, not a substitute for this audit. Unselected-candidate stuck trials remain search information unless they involve a chosen `<S>` under these rules. If no setting is frozen, the selected-smell audit cannot be completed; do not claim a clean set.

### 8. Complete failure/unrun checklist and decision rules

Fill every row; use `<measured-real-acceptance-failure>`, `<measured-shuffled-control-result>`, `<unrun-incomplete>`, or `<not-established>` rather than leaving an ambiguity.

| Area | Required checklist item | Filled status/evidence |
|---|---|---|
| Output | Complete JSON, backend, and artifact provenance established | `<status>` |
| Legacy calibration/targets | Real calibration, all six target cases, correction, and held-out equal coverage checked | `<status>` |
| Legacy tests 2–5 | Looming, feeding, walking, and equal arrays checked for real and every shuffle | `<status>` |
| Legacy smell | Selection and confirmation separately checked; no aggregate-only execution claim | `<status>` |
| Latch quiet | Every `<profile>` checked for initial/extended seed coverage and stuck failures | `<status>` |
| Latch search | Every actual strength, alone/screen, round matrix, set attempt, all-six, useful flag, and unreached configured entry checked | `<status>` |
| Latch real final stages | Selection, all-six, confirmation, and combinations separately checked | `<status>` |
| Latch shuffles | Every shuffle seed and every selection/all-six/confirmation/combination stage checked separately | `<status>` |
| Fixed marks | Target per-side/ratio-at-least-2 and smell member/ordered-pair marks recomputed without changing thresholds | `<status>` |
| Stuck exclusion | Every selected member's required training/probe/all-six/confirmation/combination/search trials audited | `<status>` |
| Failures | Every source failure retained after sanitization and classified as real acceptance failure, shuffled control result, or unrun/incomplete | `<status>` |
| Verification/privacy | Future bundle-unset checks, sanitized documentation, and manual privacy review established before any pass claim | `<status>` |

**Pass rule:** Use a pass disposition only when complete reviewed evidence establishes all applicable acceptance gates: actual required legacy tests 1–5 and smell coverage on the real brain and every required shuffle, at least 20 seeds for each required 20-seed test/matrix and at least 10 shuffles for the specified sim run; the unchanged real corrected target mark and a lead-reviewed PLAN Stage 0 target comparison showing that shuffled brains do not do as well (ambiguous parity leaves Stage 0 open rather than inventing an aggregation rule); the unchanged real chosen-set smell member/ordered-pair mark with at least six distinct members and disjoint confirmation seeds, using `real_confirmation_pass` as the source real-brain verdict and independently checking the matrix and stuck exclusion; every shuffle and every source failure reported separately without substituting all-brain `confirmation_pass` or inventing an all-brain smell pass mark; no unresolved real-brain acceptance failure or qualifying selected-smell stuck exclusion, with every real/stuck/Stage 0 stop rule applied and shuffled control misses disclosed rather than converted into an all-brain smell gate; no required stage unrun; and the future verification/sanitized-documentation gates. Report conditional quiet profiles at their actual coverage and never call a clean three-seed profile 20-seed evidence. Source booleans and configured settings alone are insufficient. A pass does not close Stage 2 or authorize a live claim.

**Pass-mark miss/stop rule:** A measured real-brain fixed-mark miss, or a qualifying selected-smell stuck exclusion in any required real or per-shuffle record, is a result. Publish the miss with the unchanged mark, actual coverage, every measured failure, and every unrun stage separately; leave failed acceptance items unticked and stop. Do not change the mark, drop seeds, retry seeds, or tune on test seeds. A shuffled brain's own target or smell matrix missing the real-brain mark is a separately reported control result, not automatically a real-brain Task 7 miss or a new all-brain smell acceptance mark. Report every shuffled target result separately using the same metric; if the reviewed shuffled target evidence does as well as the real brain under PLAN Stage 0, apply its stop/rethink rule rather than presenting a wiring-success claim. Do not invent a cross-shuffle aggregation rule or per-gap threshold; ambiguous parity leaves Stage 0 open for lead resolution.

**Incomplete/early-return rule:** If JSON is incomplete, a required brain/stage/seed is missing, a required follow-up was not executed, or required coverage is absent, mark the affected coverage incomplete and Task 7 open. Classify a no-frozen-setting return from the actual evidence: an executed search that measured failure to find six smells or a passing set is a measured miss under the miss/stop rule; an interrupted run or unreached required stage is incomplete, not a measured confirmation failure. A quiet profile that completed its initial three seeds with no stuck trial and `extended=false` is limited additional evidence, not 20-seed evidence; it is not by itself a measured miss or authorization to rerun or tune. If acceptance relies on that profile for 20-seed coverage, mark that claim incomplete; if an initial stuck trial triggered extension but required seeds are missing, mark the profile incomplete. Do not convert missing confirmation, shuffles, or stages into measured misses, and do not convert default false booleans into measured failures. List configured versus executed settings and every unrun stage. If a measured miss also exists, report it separately and apply the miss/stop rule; incomplete coverage does not erase it.

### 9. Sanitized final-report aggregate template

Copy only reviewed aggregates into the final report. Every fillable value below is a placeholder; do not include raw trial JSON or any restricted identifier/value.

#### 9.1 Settings and coverage aggregate

| Artifact | Backend | Configured settings | Executed settings/coverage | Selected set count | Frozen settings | Verification/privacy evidence |
|---|---|---|---|---|---|---|
| `<legacy-or-latch>` | `<backend>` | `<settings>` | `<executed-coverage>` | `<set-size>` | `<strength>`, `<rounds>` | `<verification-and-privacy>` |

Legacy correction field: `legacy.left_pull_correction = <legacy-left-pull-correction>`; real calibration mean cross-check: `<calibration-mean-and-discrepancy>`.

| `<brain>` | `<stage>` | Seed array | Actual seed count | Actual base-seed coverage | Trial count | Stuck count | Total count | Extended | Missing/unrun | Sanitized failure |
|---|---|---|---:|---|---:|---:|---:|---|---|---|
| `<brain>` | `<stage>` | `<seed-array>` | `<n>` | `<coverage>` | `<n>` | `<n>` | `<n>` | `<true-false-or-n/a>` | `<unrun>` | `<failure>` |

#### 9.2 Real and every-shuffle aggregate

| `<brain>` | Shuffle seed | `<shuffle-method>` | `<shuffle-result>` | Target/raw-corrected aggregate reference | Selection stuck/total | All-six stuck/total | Confirmation stuck/total | Combinations stuck/total | Missing stages | Failures |
|---|---|---|---|---|---|---|---|---|---|---|
| `<brain>` | `<shuffle-seed-or-n/a>` | `<shuffle-method>` | `<shuffle-result>` | `<aggregate-reference>` | `<stuck>/<total>` | `<stuck>/<total>` | `<stuck>/<total>` | `<stuck>/<total>` | `<missing>` | `<failures>` |

Do not include shuffle metadata values other than the experimental seed. Fill these as separate labeled fields: `legacy.confirmation_pass = <legacy-all-brain-value-or-unrun>`; `latch.real_confirmation_pass = <real-latch-value>`; and `latch.confirmation_pass = <latch-all-brain-value>`. Never substitute one for another or use either all-brain boolean as the real verdict.

#### 9.3 Fixed-mark aggregate

| `<brain>` | `<stage>` | `<set>` size/distinct count | Positive-baseline checks | Own `>=0.5` checks | Every ordered cross `<=0.2` checks | Confirmation seed disjointness | Stuck exclusion | Fixed-mark result |
|---|---|---|---|---|---|---|---|---|
| `<brain>` | selection or confirmation | `<count>`, `<distinct>` | `<checks>` | `<checks>` | `<ordered-pair-checks>` | `<check>` | `<clear-or-miss-or-incomplete>` | `<pass-or-miss-or-unrun>` |

#### 9.4 Search, quiet, and failure aggregates

| `<strength>` | `<round>` | Alone stuck/total | Screen stuck/total | Settling/pool counts | Selected/all-six stuck/total | Useful | Unrun stages | Sanitized failure |
|---|---|---|---|---|---|---|---|---|
| `<strength>` | `<round>` | `<stuck>/<total>` | `<stuck>/<total-or-unrun>` | `<counts>` | `<stuck>/<total>` | `<useful>` | `<unrun>` | `<failure>` |

| `<profile>` | Actual seeds | Extended | Stuck/total | Failure/unrun |
|---|---:|---|---|---|
| `<profile>` | `<n>` | `<true-false>` | `<stuck>/<total>` | `<status>` |

| Failure category | Sanitized failure text | Real acceptance failure / shuffled control result / unrun-incomplete | Actual coverage | Required disposition |
|---|---|---|---|---|
| `<category>` | `<sanitized-text>` | `<classification>` | `<coverage>` | `<stop-or-follow-up>` |

Conditional status wording for the lead, with no outcome selected here:

```text
PASS (only after every gate): <pass-summary>; <coverage>; <target-evidence>; <smell-evidence>; <stuck-evidence>; <verification-evidence>; <privacy-evidence>.
PASS-MARK MISS: <real-acceptance-or-qualifying-stuck-miss-with-unchanged-mark>; <actual-coverage>; <every-failure-and-shuffled-control-result>; <every-unrun-stage>; stop without retrying or tuning; apply Stage 0 rethink if triggered.
INCOMPLETE: <configured-settings>; <executed-coverage>; <measured-failures-or-not-established>; <missing-confirmation-shuffles-stages>; Task 7 remains open; no pass or final miss is inferred from incomplete coverage alone; report any separate measured miss under the miss rule.
```

### 10. Future lead verification commands — NOT RUN

These are exact Task 43 future requirements, clearly not run for this worksheet. Wait until the latch and package/CPU are released and separate authorization exists. The `gofmt -l` output must be empty. Fly-data-dependent tests must skip with a clear reason when the bundle/integration environment is absent; do not create or read a bundle/cell list to make them pass. No real flyd integration, Minecraft, card, or network run is authorized by this worksheet.

```sh
env -u FLYCRAFT_BUNDLE go test -count=1 ./...
env -u FLYCRAFT_BUNDLE go test -race -count=1 ./mind ./cmd/wiretest
env -u FLYCRAFT_BUNDLE go vet ./...
gofmt -l mind cmd/wiretest
git diff --check
git diff --cached --check
git diff --cached --name-only
```

### 11. Resolved conventions and output-anomaly actions

1. **Resolved artifact qualification:** use the `legacy.` and `latch.` prefixes above for every path. Both schemas reuse field names but have different nested trial/matrix types; do not use unqualified `brains[...]` paths when filling the worksheet.
2. **Resolved quiet seed coverage:** use `non_smell_quiet[j].trials[i].seed` uniformly. Target/looming/sugar quiet trials set `base_seed` through `runLatchTrial`; walking quiet trials omit it through `runLatchWalkingTrial`. Record actual presence per profile and never fabricate missing values.
3. **Output provenance check:** the current legacy struct has `rounds`, but Task 33 found it absent in the audited older artifact. Record presence and artifact provenance; absence means unrecorded, not zero or a source default.
4. **Output-anomaly action:** locate the real brain by `latch.brains[k].name == "real"`, shuffles by `latch.brains[k].shuffle.seed`, and use `latch.brains[real].selection` as the canonical final real selection. Multiple real entries, duplicate/missing shuffle seeds, or disagreeing chosen search/brain copies are discrepancies requiring lead resolution; do not choose by index, silently select a copy, or double-count duplicates.
5. **Resolved boolean scopes:** never substitute `legacy.confirmation_pass` for `latch.confirmation_pass` or vice versa. `latch.real_confirmation_pass` is only the real latch chosen-set confirmation mark; `latch.confirmation_pass` is an all-brain AND. Keep legacy target evidence separate from latch smell evidence.
6. **Output dependency:** latch alone cannot supply legacy target/calibration coverage because `latch.test_seeds`, `latch.real_target_pass`, `latch.left_pull_correction`, and latch calibration/target trials are absent. Use the permitted legacy artifact or mark target/calibration coverage incomplete; do not infer those values.

### Preparation scope and checks

- Only `docs/tasks/51-latch-evaluation-worksheet.md` was edited for this worksheet.
- Preparation used Tasks 07/31/33/41/43/47 and wiretest output structs/serialization only. No current/handover latch output, bundle/cell data, tests, experiments, external systems, background processes, or commits were used.
- Scoped whitespace and manual privacy checks pass; apart from fixed contract values and the explicitly cited sanitized legacy correction, the worksheet contains placeholders and procedure only, with no current-latch or restricted result values or identifier mappings. Blank final-report result fields remain placeholders. An intermediate optional regex scan failed because the regex engine did not support look-around; it changed nothing and was not used as evidence.
- Lead review corrected the quiet `base_seed` distinction, conditional three-seed disposition, no-frozen miss/incomplete classification, real-versus-shuffle Stage 0 rule, and frozen-strength/frozen-round stuck-audit scope. Cross-guide corrections are tracked separately in Task 52.
- Final lead review made the seed-coverage row stage-appropriate, limited the quiet privacy exclusion to raw `quiet_spikes`, and made the incomplete template preserve any separately measured miss. Task 53's focused re-review found B2/B3 and all optional improvements resolved with no remaining concrete blocker. Task 54 independently returned **ALLOWED** for the fixed sanitized legacy `+31.75` method input and confirmed that the blank correction/calibration final-report fields are distinct; no wording correction was required.
- Final lead checks were `git diff --no-index --check /dev/null docs/tasks/51-latch-evaluation-worksheet.md` (no output) and a scoped whitespace/conflict-marker/private-path/root-ID/credential search (no current-worksheet match). Upstream fetch confirmed `HEAD == FETCH_HEAD == 78ed384` before landing. No test, experiment, current/handover latch output, bundle/cell data, or external system was used.
- This worksheet supplies no behavioral verdict and does not close Task 7 or Stage 2.
