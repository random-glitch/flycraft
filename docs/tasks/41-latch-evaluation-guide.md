# Task 41: prepare the current-latch evaluation guide

## What and why

The sim latch is still running. Prepare an exact read-only guide for evaluating its eventual JSON without inferring results, weakening the stuck-exclusion rule, or exposing restricted smell/cell data.

## Allowed files

Edit only `docs/tasks/41-latch-evaluation-guide.md`. Read Task 31, the pending section of `docs/decisions.md`, and `cmd/wiretest/latch.go` plus directly related result-schema code. Do not read `/tmp/latch-results-v3*`, handover latch outputs, bundle/cell data, or any current result. Do not edit source/results or commit.

## Required guide

1. Map the exact JSON fields for configured versus executed settings, seed arrays, search strengths/rounds, selected setting, real and per-shuffle selection/all-six/confirmation/combination matrices, stuck flags/counts, failures, and pass booleans.
2. Explain how to associate every selected smell with its training/probe/all-six/confirmation/combination stuck trials at the frozen strength and apply the handover exclusion before any clean/pass claim. Use placeholders only; do not reproduce actual smell names or cell IDs.
3. Distinguish `real_confirmation_pass` from all-brain `confirmation_pass`, and latch smell coverage from legacy `real_target_pass`. State the fixed own/cross reduction marks without changing them.
4. Give exact early-return/partial-coverage checks: skipped full follow-up, unreached confirmation/shuffles/combinations, and non-smell quiet profiles that start with three seeds and extend only after a stuck trial.
5. List the final sanitized tables/values the lead must add to `docs/decisions.md`, including every shuffle, raw counts, failures, and unrun stages. Do not calculate or infer any current result.

## Done means

1. The guide has exact field paths and evaluation steps tied to source lines, with explicit stop/miss rules and privacy limits.
2. No current/handover latch result, experiment, server, card, network service, bundle/cell data, or background process is used.
3. Scoped privacy and whitespace checks pass; failures are recorded exactly.
4. State that this guide supplies no behavioral verdict and does not close Task 7 or Stage 2.

## Read-only evaluation guide

This guide is a procedure for the eventual latch JSON, not a result. It supplies no behavioral verdict and does not close Task 7 or Stage 2. Do not copy smell names, cell IDs, bundle contents, bundle-derived metadata values, or current/handover latch output into this document or the final decision tables. Use anonymous stable placeholders: `<set>` for the selected-smell array, `<S>` for one selected smell, `<T>` for a training smell, `<P>` for a probe smell, `<C>` for a candidate set, `<brain>` for a brain label, `<stage>` for a stage label, and `<profile>` for a quiet profile. Never create or retain a mapping back to restricted identifiers. Schema field names may be documented, but their restricted values may not.

### 1. Exact field paths and provenance

The top-level schema is `latchResults` (`cmd/wiretest/latch.go:201-227`). The following distinguishes recorded configuration from evidence that a stage executed.

| JSON field path | What to inspect |
|---|---|
| `seed_count`, `input_steps`, `quiet_steps`, `quiet_chunk`, `workers`, `screen_pool` | Recorded options/timing (`latch.go:1139-1148`). They are not proof that every stage used that many seeds or steps. Check each executed object's `seed_count`, trials, and settings separately. |
| `rounds_setting`, `search_strengths`, `search_rule` | Recorded search configuration (`latch.go:206,210-211,1142-1144`). Defaults are sorted by `withDefaults`: rounds ascending and strengths descending (`latch.go:42-72`). Do not infer execution from these arrays or the rule string. |
| `calibration_seeds`, `selection_seeds`, `confirmation_seeds`, `combination_seeds`, `quiet_seeds`, `shuffle_seeds` | Recorded seed arrays (`latch.go:212-217`). The latch records `calibration_seeds` but does not run a calibration stage in `runLatchExperiments`; use the legacy run JSON for calibration/target evidence. Verify the other arrays by stage: base-seed coverage for matrix/search/all-six/combination stages, and actual `seed` coverage uniformly for non-smell quiet profiles. Legacy `simpleTrial` records have only `seed`. |
| `search` | Real-brain strength-search entries actually present (`latch.go:218,1189-1296`). `search[i].strength_hz` identifies the attempted strength; absence of a configured strength from `search` means it was not reached in a completed result. |
| `selected_smells`, `largest_passing`, `frozen_strength_hz`, `frozen_rounds` | The chosen set and frozen settings only when a setting was frozen (`latch.go:219-222,1315-1319`). `largest_passing` is fallback/largest-valid-set information, not a selected six-smell set. Empty/`null` selection and zero frozen values mean no frozen setting; do not substitute source defaults. |
| `non_smell_quiet` | Real-brain, non-smell quiet profiles and their actual seed coverage (`latch.go:127-133,222,431-459,1156-1175`). |
| `brains` | Real brain followed by any shuffled brains reached (`latch.go:190-199,223,1311-1312,1340,1351-1399`). Locate by `brains[k].name`, not by assuming an index. |
| `real_confirmation_pass`, `confirmation_pass`, `failures` | Source-computed booleans and all failure strings to inspect (`latch.go:224-226`). Publish only sanitized failure text under section 6. Their semantics and limits are below; a false default on an early return is not a measured confirmation failure. |

For the specified sim contract, the expected arrays to verify are calibration 1000–1019, behavior/test 2000–2019 in the legacy run, selection 3000–3019, confirmation 4000–4019, quiet 5000–5019, combinations 6000–6019, and shuffles 7101–7110. The latch has no `test_seeds` field. These are contract checks, not values to assume: transcribe only the permitted experimental seed arrays and report any mismatch; never transcribe candidate/smell/cell arrays or bundle-derived metadata. The source requires at least 20 seeds and at least 10 shuffles for sim (`latch.go:1091-1096`). Selection and confirmation seeds must remain disjoint; never drop, add, reuse, or tune seeds to obtain coverage (`docs/tasks/31-wiretest-review.md:60-70`).

The nested schemas are:

| Parent path | Exact fields |
|---|---|
| `search[i]` | `strength_hz`, `alone`, `screen`, `settling`, `pool_fallback`, `round_searches`, `matrix`, `all_six`, `selected_stuck_trials`, `all_six_stuck`, `largest_passing`, `useful` (`latch.go:173-188`). |
| `search[i].alone` and `search[i].screen` | `candidates`, `seed_count`, `strength_hz`, `baseline`, `eligible`, `pool`, `excluded_low_signal`, `stuck_candidates`, `incompatible`, `trials`, `stuck_trials`, `total_trials` (`latch.go:135-148`). `alone` is the three-seed screen; `screen` is the conditional full follow-up (`latch.go:173-176,1189-1225`). |
| `search[i].round_searches[j]` | `rounds`, `matrix`, `selected`, `largest_passing`, `selected_stuck`, `all_six`, `all_six_stuck`, `set_attempts`, `useful` (`latch.go:161-171`). |
| `search[i].round_searches[j].set_attempts[k]` | `set`, `all_six`, `all_six_stuck`, `selected_stuck`, `useful` (`latch.go:150-159`). These retain rejected all-six attempts as well as the chosen attempt. |
| `brains[k].selection` and `brains[k].confirmation` | `candidates`, `seed_count`, `strength_hz`, `rounds`, `baseline`, `post`, `reduction`, `passing`, `valid_sets`, `largest_passing`, `trials`, `stuck_trials`, `total_trials` (`latch.go:102-116`). |
| `brains[k].all_six` | The final all-six `latchTrial` array; for the real brain it is the chosen attempt, while each shuffle has its frozen-setting all-six check (`latch.go:194,1319-1320,1370`). |
| `brains[k].combinations` | `seed_count`, `strength_hz`, `rounds`, `trials`, `stuck_trials`, `total_trials` (`latch.go:118-125`). |
| `brains[k]` | `name`, `shuffle`, `selection`, `all_six`, `confirmation`, `combinations`, `stuck_trials`, `total_trials` (`latch.go:190-199`). Brain totals sum only selection, all-six, confirmation, and combinations; they do not include search screens or quiet profiles (`latch.go:967-984`). |
| `brains[k].shuffle` | The JSON schema contains `seed`, `static_edges`, `plastic_edges`, and `changed_destinations` (`cmd/wiretest/bundle.go:45-52`). The latter three are bundle-derived FlyWire metadata and must not be transcribed into this guide, `docs/decisions.md`, or any repository report, even as aggregates. Retain only the experimental shuffle seed and sanitized method/result labels (`<shuffle-method>`, `<shuffle-result>`), with anonymous stable `<brain>` row labels; do not report the three metadata values. It is omitted for the real brain. |
| `non_smell_quiet[j]` | `case`, `seed_count`, `extended`, `trials`, `stuck_trials` (`latch.go:127-133`). |
| Every trial under `trials` or `all_six` | `seed`, `base_seed` (optional/`omitempty`), `case`, `strength_hz`, `training`, `probe`, `round`, `learn`, `turn`, `left`, `right`, `walk`, `walk_first`, `walk_second`, `escape`, `bite`, `approach`, `avoid`, `quiet_spikes`, `settled`, `stuck` (`latch.go:75-100`). Raw turn is `left - right` (`latch.go:309-312`). `stuck` is `!settled`; settling stops at the first zero quiet chunk, while a nonzero full quiet window is stuck (`latch.go:315-326`). |

`base_seed` is not universally present. `runLatchTrial` sets `BaseSeed` (`cmd/wiretest/latch.go:329-350`), so the `targets_left`, `targets_right`, `looming_left`, `looming_right`, and `sugar` quiet profiles have it. `runLatchWalkingTrial` does not set it (`cmd/wiretest/latch.go:354-395`), so the `walk` and `walk_then_sugar` quiet profiles omit it. For non-smell quiet coverage, use actual `non_smell_quiet[j].trials[i].seed` uniformly, including for profiles whose trials also have `base_seed`; do not fabricate missing values. Legacy `simpleTrial` records have only `seed` (`cmd/wiretest/experiments.go:42-54`).

Schema field names above are documentation only. Evaluation may inspect their values read-only, but candidate/smell lists, raw `case`/`training`/`probe` values, raw `quiet_spikes` arrays, and raw trial records must not be copied into repository reports; use the sanitized aggregates and anonymous stable placeholders specified below. Actual experimental seed arrays and sanitized aggregates remain required where specified.

The chosen real matrix is duplicated in `search[i].matrix`/`search[i].round_searches[j].matrix` and `brains[real].selection`; the chosen all-six array is likewise duplicated in search and brain fields. Use `brains[real]` as the canonical final-stage record and use `search` for the complete search audit. Do not double-count duplicate copies. `search[i].matrix` is present only for the chosen round at a useful strength; every executed round has its own `round_searches[j].matrix` (`latch.go:1231-1289`).

### 2. Frozen settings and stage/seed association

When `selected_smells` is nonempty, set `<set>` to that array, `<H>` to `frozen_strength_hz`, and `<R>` to `frozen_rounds`. Verify that `<set>` is the intended six-member set and that the final records use those values:

| Final stage | Exact path | Required seed/settings association |
|---|---|---|
| Real selection | `brains[real].selection` | `selection_seeds`; matrix `strength_hz=<H>` and `rounds=<R>`. |
| Real all-six | `brains[real].all_six` | `selection_seeds`; each trial has `strength_hz=<H>`. |
| Real confirmation | `brains[real].confirmation` | Disjoint `confirmation_seeds`; matrix `strength_hz=<H>` and `rounds=<R>`. |
| Real combinations | `brains[real].combinations` | `combination_seeds`; `strength_hz=<H>` and `rounds=<R>`. |
| Each shuffle selection/all-six | `brains[<shuffle>].selection`, `.all_six` | The same frozen `<set>`, `<H>`, `<R>` and `selection_seeds`; shuffled brains do not choose a new set (`latch.go:1363-1370`). |
| Each shuffle confirmation/combinations | `brains[<shuffle>].confirmation`, `.combinations` | The same frozen settings with `confirmation_seeds` and `combination_seeds`, respectively (`latch.go:1374-1378`). |
| Non-smell quiet | `non_smell_quiet[j]` | Real brain only; use the conditional `quiet_seeds` rule below. |

For the base-seed-bearing matrix, search, all-six, and combination stages, `base_seed` is the original base seed. Training and combination rounds use `seed=roundSeed(base_seed, round)`; round 1 retains the base seed, and later rounds add `round * 0x9e3779b1` modulo uint32 (`cmd/wiretest/experiments.go:280-287`). Thus a derived round `seed` need not appear in the top-level seed array, but `base_seed` must be present in those stages. Baseline, probe, and all-six trials use the base seed directly. Check actual `seed`, `base_seed`, `round`, `strength_hz`, and matrix `seed_count` rather than inferring coverage from the top-level `seed_count`. For legacy `simpleTrial` and non-smell quiet coverage, use the stage-specific rules above rather than requiring `base_seed`.

Match every shuffle by `brains[k].shuffle.seed` to `shuffle_seeds`; require one distinct brain entry per `shuffle_seeds` entry and report missing or duplicate entries. The real brain has no `shuffle` object. Do not collapse shuffles into one verdict (`docs/decisions.md:256-263`).

### 3. Fixed marks and verdict semantics

Apply the fixed set-level smell mark without changing it (`cmd/wiretest/smell_sets.go:74-89,196-198`):

- The contract requires at least six selected smells; this latch's selector requests six and freezes a six-member set. Verify that no selected set has fewer than six distinct members.
- For every training member `<T>` in the chosen set, require `baseline[<T>] > 0` and own reduction `reduction[<T>][<T>] >= 0.5`.
- For every ordered pair of distinct chosen members `<T>` and `<P>`, require cross-reduction `reduction[<T>][<P>] <= 0.2`.
- The stored reduction is `1 - post/baseline` when baseline is positive, otherwise zero (`cmd/wiretest/experiments.go:365-370`). Use the stored matrix means; do not invent per-seed reductions or relax the thresholds.
- `passing` is the union of valid sets, not a list of independently passing smells (`smell_sets.go:164-179`). `valid_sets` and `largest_passing` describe set-level choices; do not use `len(passing)` as a pass boolean.

`real_confirmation_pass` (`latch.go:224,1343`) is the real brain's chosen-set mark on `brains[real].confirmation`, using the frozen `<set>`. It is not a target verdict and does not include the handover stuck exclusion. `confirmation_pass` (`latch.go:225,1401-1409`) starts with that real value and ANDs the confirmation chosen-set mark for every shuffled brain present in the result; a present shuffle with a missing confirmation also makes it false. A missing brain entry is incomplete coverage and must be reported separately, not silently treated as a pass. It is an all-brain boolean, not a real-brain verdict and not a comprehensive selection/all-six/combination verdict (`docs/tasks/31-wiretest-review.md:38-39`).

The latch schema has no `real_target_pass` and no `left_pull_correction` (`latch.go:201-227`). Use legacy `experimentResults.real_target_pass` and `left_pull_correction` from the legacy run JSON for the earlier target verdict and correction artifact (`cmd/wiretest/experiments.go:81-97,436-451,645-650`). Do not read a nonexistent latch field or calculate a new correction. Retain the required legacy steering values as sanitized raw/corrected per-side and per-gap aggregates and the raw equal-target mean alongside corrected values, using anonymous stable labels and no restricted-identifier mapping; latch smell coverage is separate (`docs/decisions.md:252-263`).

### 4. Selected-smell stuck audit and mandatory exclusion

Before any clean or pass claim, perform the final selected-set audit at frozen strength `<H>` and rounds `<R>`. Separately, perform the complete search audit at frozen strength `<H>` across every executed round matrix and set attempt, labeling their actual rounds because the handover exclusion is strength-based; do not restrict that search audit to `<R>` or broaden it to other strengths.

1. For every `<S>` in `selected_smells`, inspect the canonical real and per-shuffle records: `brains[k].selection.trials`, `brains[k].all_six`, `brains[k].confirmation.trials`, and `brains[k].combinations.trials`. For the complete search audit at frozen strength `<H>`, also inspect `search[i].alone.trials`, `search[i].screen.trials`, every executed `search[i].round_searches[j].matrix.trials`, and every `search[i].round_searches[j].set_attempts[k].all_six`; include every executed round rather than only `<R>`, label the actual strength/round values, and do not double-count duplicate chosen copies. Record anonymous stable `<brain>`, `<stage>`, and `<S>` labels plus numeric `seed`, `base_seed`, `round`, `strength_hz`, `settled`, and `stuck`; do not copy raw `case`, `training`, `probe`, candidate, or cell values into the report.
2. In selection/confirmation matrix and screen trials, associate a trial with `<S>` when structured `training == <S>` or `probe == <S>`; this includes baseline probes, training rounds, post-training probes, and screen probes. For older matrix fixtures where both fields are empty, reproduce `latchSelectedStuck` exactly (`latch.go:243-279`): `case == "baseline_"+<S>`, `case == "train_"+<S>`, `strings.HasPrefix(case, "train_"+<S>+"_round_")`, or, for every `<T>` in that matrix's `candidates`, `case == "probe_"+<T>+"_"+<S>`. Do not invent a different parser.
3. Every final all-six trial is set-level and involves every member of `<set>` at `<H>`. In combinations, identify alone trials by the exact selected-name case encoding `alone_<S>_round_<round>`; set-level combination cases involve every member of `<set>`. Any stuck trial in either form is a chosen-set stuck event. Use the case encoding only for the read-only association; report anonymous stage labels with `round` and `base_seed`, never raw smell-bearing `case` values or cell IDs.
4. Check `stuck == !settled`, `total_trials == len(trials)`, and each matrix/screen/combination `stuck_trials` against the number of `trials` with `stuck=true`. A selection matrix's aggregate `stuck_trials` also includes unselected candidates; do not disqualify a chosen set from that aggregate alone. The `selected_stuck` fields are useful cross-checks, but the trial-level audit above is authoritative for the handover rule (`latch.go:239-280,666-684`).
5. If any selected `<S>` has a stuck training, probe, all-six, confirmation, or combination trial at the frozen strength, including the search records above, record a miss and stop the acceptance review. Do not retry, reseed, tune, or change the mark. Apply this even when `real_confirmation_pass`, `confirmation_pass`, `useful`, or an all-six attempt is true: the source explicitly reports training/probe stuck trials as informational rather than automatic exclusions (`latch.go:666-668,1341-1348,1407-1409`), which is the Task 31 B2 conflict (`docs/tasks/31-wiretest-review.md:38`).

If no setting is frozen, this selected-smell audit cannot be completed; report the partial result and do not claim a clean set. Non-smell quiet stuck trials are separate failures, not a substitute for the selected-smell audit. Unselected-candidate stuck trials remain search/screen information unless they involve a chosen `<S>` through the rules above.

### 5. Early returns and partial coverage

First distinguish absent (`omitempty`), `null`, zero, false, and an empty array. A missing field is not automatically a measured zero or failure.

**No frozen setting (`chosen == nil`, `latch.go:1297-1312`):**

- Expect empty/`null` `selected_smells`, zero `frozen_strength_hz`/`frozen_rounds`, only the real brain in `brains`, and no real confirmation/combinations or shuffled brain entries. `real_confirmation_pass=false` and `confirmation_pass=false` are default booleans, not confirmation measurements.
- `largest_passing` and `brains[real].selection` may describe the best fallback matrix; they are not a frozen selected set.
- For every `search[i]`, check `alone`, `screen`, `round_searches`, and `useful`. If `alone` exists but `screen` does not, verify `len(alone.eligible) < 6` and record that the full 20-seed follow-up was skipped for that strength (`latch.go:1194-1203`). If `screen` exists but no round searches exist, verify `len(settling) < 6` or `len(pool) < 6` (`latch.go:1213-1225`). If rounds ran but none was useful, record the exact all-six/set-attempt coverage rather than calling confirmation run.
- Record the exact failure category: no six settling for all 20 seeds; no six-smell set passed; or no passing six-set survived all-six settling (`latch.go:1303-1310`). Preserve every actual failure string after applying the sanitization rule in section 6, and independently list unrun follow-up, confirmation, combinations, and every shuffle. The generic “no selection matrix was run” wording does not prove which screens or matrices ran (`docs/tasks/31-wiretest-review.md:41`).

**Frozen-setting path (`latch.go:1315-1411`):**

- Require the real selection, all-six, confirmation, and combinations records before making a real smell claim. If any is missing in a completed JSON, mark that stage unrun/incomplete; do not interpret absence as a pass or as a measured miss.
- The strength loop stops at the first useful strength; within that strength all configured round searches run, and the first useful round is chosen (`latch.go:1231-1290`). Compare actual `search` strengths and `round_searches` with `search_strengths` and `rounds_setting`; report configured but unreached lower strengths and any unreached rounds. `runLatchSetAttempts` likewise stops after the first useful all-six attempt, so later unattempted set attempts must be listed as unrun (`latch.go:669-689`).
- Require one brain entry per recorded `shuffle_seeds` entry. For every shuffle, check selection, all-six, confirmation, and combinations separately. Missing brain entries are unreached/incomplete coverage; a present shuffle with a missing confirmation also makes the source all-brain `confirmation_pass` false (`latch.go:1401-1405`). Do not collapse or omit a shuffle.
- If the process did not produce a complete JSON, do not treat in-memory or truncated stage data as a result.

**Non-smell quiet profiles (`latch.go:431-455`):**

- Each profile starts with exactly the first three `quiet_seeds`. If none of those initial trials is stuck, it remains at three seeds with `extended=false`; it is not 20-seed behavior evidence, and that limited result does not by itself authorize rerunning or tuning the profile.
- If an initial trial is stuck and more quiet seeds exist, the whole case is extended with all remaining seeds, to the configured quiet-array length (20 for the specified run), with `extended=true`; it does not rerun or tune only the stuck seed. `seed_count` and `len(trials)` must show the actual coverage. A three-seed profile is never to be cited as 20-seed evidence, and these real-only profiles are not shuffle coverage.
- Record every profile's actual `seed_count`, `extended`, `stuck_trials`, and failures. Any nonzero quiet stuck count is retained as a failure (`latch.go:1171-1175`).

As structural completeness checks only, a complete screen has `total_trials = seed_count * len(candidates)`; a complete matrix has `total_trials = seed_count * len(candidates) * (rounds + len(candidates) + 1)`; a complete all-six stage has one trial per base seed; and a complete combinations object has `total_trials = seed_count * (len(selected_smells) + 7) * rounds` (`latch.go:527-577,738-783,814-844,864-943`). Also require unique expected `base_seed` coverage for these base-seed-bearing stages and the relevant array length. These formulas detect missing trials; they are not behavioral results and must not be used to fill in unrun stages.

### 6. Sanitized final tables and values for the lead

When the eventual JSON is reviewed, the lead must add the following to `docs/decisions.md`, using anonymous stable `<set>`, `<S>`, `<T>`, `<P>`, `<brain>`, `<stage>`, and `<profile>` placeholders instead of smell/cell identifiers, with no mapping back to restricted identifiers:

1. **Settings and seed coverage:** actual top-level seed arrays, `seed_count`, timing, `search_strengths`, `rounds_setting`, `search` entries, `selected_smells` as a count/placeholder set, `frozen_strength_hz`, and `frozen_rounds`; separately list configured versus executed stages and every skipped seed or stage.
2. **Real search table:** one row per actual strength and round, with alone/screen stuck and total counts, settling/pool counts, selection passing/valid/largest counts, selected-stuck count, all-six stuck/total, `useful`, failures, and unrun follow-up/rounds. Include rejected `set_attempts` coverage without double-counting the chosen copy.
3. **Quiet table:** one row per `<profile>` with actual seeds, `extended`, stuck/total, and failure/unrun status; explicitly mark three-seed profiles.
4. **Real and every-shuffle table:** one row per anonymous stable `<brain>` for the real brain and every recorded shuffle, with only the experimental shuffle seed and sanitized method/result labels (`<shuffle-method>`, `<shuffle-result>`); never transcribe `static_edges`, `plastic_edges`, or `changed_destinations`. Include selection/all-six/confirmation/combination raw stuck and total counts, fixed-mark outcomes, `real_confirmation_pass`/`confirmation_pass` semantics, failures, and missing stages. Never collapse shuffles.
5. **Sanitized coverage and raw/corrected aggregates:** Do not copy wholesale current-latch raw trial JSON or per-trial records into the repository/final report. For each anonymous stable `<brain>`/`<set>` placeholder, report sanitized per-stage/per-seed coverage: actual seed counts and base-seed coverage where that field applies (actual `seed` coverage uniformly for legacy and non-smell quiet trials), trial totals, stuck counts, failures, and unrun stages. Raw metrics remain required in sanitized aggregate form, including raw left/right/`turn=left-right` steering summaries, the legacy frozen correction and corrected per-side/per-gap results, and the raw equal-target mean beside corrected values. Retain legacy steering values and correction semantics, using anonymous stable brain/smell placeholders with no mapping back to restricted identifiers; do not include cell IDs or smell names.
6. **Fixed-mark table:** for each real/shuffle matrix, report placeholder-labeled own/cross reduction checks and the unchanged `>=0.5`/`<=0.2` thresholds, at least six members, disjoint confirmation seeds, and any miss. Do not replace these with a boolean alone.
7. **Failures and unrun stages:** preserve every failure string/category, every stuck trial/count, exact partial coverage, skipped full follow-up, unreached confirmation/shuffles/combinations, and unreached search strengths/rounds. Replace any smell/cell identifier with an anonymous stable placeholder while preserving counts and meaning; do not create or retain a mapping back to restricted identifiers.

Combine these with the legacy tests 1–5 and `real_target_pass` only after the latch review. Retain all failures and unrun stages; do not claim Task 7, Stage 2, live play, or the smell mark complete until that review is finished (`docs/decisions.md:256-263`). Do not accept flyd-backend results until response ordering is validated and tested; this does not prevent evaluating the observed sim latch (`docs/tasks/31-wiretest-review.md:37,86`).

### 7. Scope and checks

This guide was prepared from Task 31, the pending decisions section, and source/schema code only. No current or handover latch output, bundle/cell data, experiment, server, card, network service, or background process was used. It provides no behavioral verdict and does not close Task 7 or Stage 2.

- Earlier scoped whitespace check: the untracked-file `git diff --no-index --check` passed with no diagnostics.
- Earlier scoped privacy check: the final scan passed and found placeholders only. Intermediate failure: a broad scan reported `privacy scan hits: bundle/` because it matched the allowed phrase `bundle/cell data`; the corrected scan excluded that prose and passed. No restricted identifier or result value was added.
- No tests or experiments were run, and no commit was made.

## Lead review findings and final scoped checks

- Lead finding: `brains[k].shuffle.static_edges`, `brains[k].shuffle.plastic_edges`, and `brains[k].shuffle.changed_destinations` are bundle-derived FlyWire metadata. Under the project rule and Task 33's sanitized destination-count precedent, their values must not be transcribed even as aggregates. The guide now retains only the experimental shuffle seed and sanitized method/result labels, with anonymous stable brain labels.
- Lead finding: section 6 item 5 must not instruct wholesale copying of current-latch raw trial JSON. It now requires sanitized per-stage/per-seed coverage, required raw/corrected aggregates, and legacy steering values with anonymous stable brain/smell placeholders and no mapping back to restricted identifiers.
- Additional privacy review: schema field names remain documentation only. Raw candidate/smell/case/training/probe values and restricted identifiers in failure text must not be copied; every failure, category, count, seed count, stuck count, shuffle, raw aggregate metric, correction semantic, and unrun stage remains disclosed under the sanitization rules.
- Actual scoped whitespace check: the untracked-file `git diff --no-index --check` passed with no diagnostics after these revisions.
- Actual scoped privacy check: a read-only scan of this file checked for the superseded copy phrases and restricted identifier patterns and verified the metadata prohibition, no-wholesale-raw-JSON rule, and no-mapping rule; it passed. No current/handover latch output or bundle/cell data was read, and no experiment, external system, or commit was used.
