# Task 53: independent latch worksheet source audit

## What and why

Independently review the current `docs/tasks/51-latch-evaluation-worksheet.md` before it lands. The worksheet will guide the eventual original-latch verdict, so exact schema paths, coverage formulas, fixed-mark semantics, failure classification, and privacy limits must match source and the controlling task documents.

## Allowed file

Edit only `docs/tasks/53-latch-worksheet-review.md` to append this review.

Read Tasks 07/31/41/43/47/51 and current `cmd/wiretest/*.go` as needed. Do not edit Task 51 or any other file: Tasks 41/43 are owned by another active worker and Task 51 is owned by the lead.

## Review requirements

1. Check the legacy and latch JSON field dictionaries against the actual structs and tags.
2. Recompute the screen, matrix, all-six, combination, brain-total, round-seed, and quiet-coverage rules from source. Check the quiet `base_seed` distinction by profile.
3. Check target correction/sign/per-side semantics and real-versus-shuffle Stage 0 wording against source and PLAN without changing any mark.
4. Check selection/confirmation member and ordered-pair semantics, real versus all-brain booleans, selected-smell stuck scope, early returns, and pass/miss/incomplete rules against Tasks 07/31/41/43/47 and source.
5. Check that the fillable report remains sanitized: no raw trial dump, restricted identifier/mapping, bundle-derived shuffle metadata, private path, or behavioral outcome.
6. Report each blocker with exact Task 51 line/section, the controlling source citation, and the smallest correction. Separate blockers from optional improvements and residual limitations. Do not infer or evaluate the running experiment.

## Done means

1. The review states explicitly whether Task 51 has any source/privacy blocker.
2. Every claimed blocker has a precise source citation and actionable correction; optional suggestions are labeled separately.
3. Append exact files read, checks performed, failures, and residual limitations to Task 53.
4. No tests, experiments, bundle/cell data, current/handover latch outputs, external systems, background processes, source edits, or commits are used.

## Independent review — 2027-01-02

**Verdict:** Task 51 has a source/privacy blocker (B1) and schema/verdict blockers (B2/B3). This is a static worksheet audit, not a behavioral result; it does not evaluate the running experiment or close Task 7 or Stage 2.

### Blockers

| ID | Exact Task 51 location | Controlling source citation | Finding and smallest correction |
|---|---|---|---|
| B1 — source and privacy | Task 51:14 and :39; also contradicts the placeholder-only/no-raw-result claim at :37 and :555 | `cmd/wiretest/experiments.go:562-566` computes `left_pull_correction` as the mean real-calibration `turn`; `experiments.go:436-451` applies the stored correction. Task 31:50 requires the calibration-mean disclosure. Task 41:147 and Task 43:150 require the legacy correction as a placeholder in sanitized reports. | The worksheet hard-codes an artifact-specific measured correction while claiming placeholders only. Replace the numeric literal at :14 and :39 with `<legacy-left-pull-correction>`; set `C = legacy.left_pull_correction`, verify it against the real calibration mean, and use it only for legacy target/equal-target steering, never latch or smell matrices. Record any field/calibration discrepancy rather than substituting a value. Do not change the fixed 90% mark. |
| B2 — exact schema paths | Task 51:30-33 defines `legacy:`/`latch:` prefixes, but the dictionaries at :47-63 and :117-145 use `legacy.`/`latch.`; :544 then instructs use of the colon prefixes for every path | Task 41:30-67 requires exact field paths and distinguishes the two schemas; Task 51's own dictionary uses dot-qualified paths. | The instruction can produce paths that are not the JSON field paths. Change :544 to require the artifact-qualified `legacy.` and `latch.` paths used throughout the worksheet (and align the labels at :30-33). No schema or mark change is needed. |
| B3 — real versus shuffle verdict rule | Task 51:293, :472-474 | Task 07:32-35 makes the 90% target mark real-brain and asks for shuffled results to be reported. PLAN:129-130 makes Stage 0 stop when shuffled brains do as well. Task 31:39 and `cmd/wiretest/experiments.go:645-665`, `cmd/wiretest/latch.go:1343,1401-1409` distinguish the real verdict from all-brain booleans. Task 47:34-40 preserves those scopes. | The unqualified statement “a measured fixed-mark miss” stops the review, although Task 51:293 says the fixed target mark is real-only and the per-shuffle tables can contain control misses. As written, a shuffled brain missing the real mark can be mistaken for a real-brain acceptance miss, contrary to the Stage 0 parity stop. Clarify :472-474: apply the pass-mark miss/stop rule to real fixed-mark misses and qualifying selected-smell stuck exclusions; report every shuffled brain separately, treat its miss of the real mark as a control result rather than an automatic real-brain miss, and apply Stage 0 stop/rethink only when shuffled brains do as well. Do not invent an all-brain smell pass mark. |

### Checks performed with no additional blocker found

- **Field dictionaries/tags:** manually compared the explicitly listed legacy and latch fields with `simpleTrial`, `smellMatrix`, `brainResult`, `experimentResults`, `latchTrial`, `latchMatrix`, `latchCombinations`, `quietCaseResult`, `latchScreen`, `latchSetAttempt`, `roundSearch`, `strengthSearch`, `latchBrainResult`, `latchResults`, and `ShuffleReport` (`cmd/wiretest/experiments.go:42-97`, `latch.go:78-227`, `bundle.go:45-52`). The listed names and `omitempty` distinctions match. The search-matrix cross-reference is an optional clarity improvement below.
- **Coverage formulas:** recomputed the screen, matrix, all-six, combination, brain-total, round-seed, and quiet rules. Task 51:276-285 matches `latch.go:527-624,738-783,814-844,864-943,967-984` and `experiments.go:280-287`. The quiet `base_seed` distinction at Task 51:273, :276, :287, and :545 matches `latch.go:329-395,431-455`: target/looming/sugar profiles set it through `runLatchTrial`; walking profiles omit it through `runLatchWalkingTrial`.
- **Target semantics:** Task 51:291-328 has the correct `turn = left - right`, sign, per-side, per-gap, and real-brain boolean semantics (`experiments.go:166-171,186-204,436-451,645-650`). B1 is the correction-value/privacy problem, not a sign error. The real-versus-shuffle Stage 0 rule needs B3's clarification.
- **Smell semantics and booleans:** Task 51:391-433 correctly uses positive baselines, own reduction, every ordered distinct pair, stored matrix means, set-level `passing`, and separate real/all-brain confirmation booleans (`smell_sets.go:74-89,164-179,196-198`; `latch.go:582-615,986-993,1343,1401-1409`). B3 concerns the surrounding pass/miss disposition.
- **Stuck scope and early returns:** Task 51:373-387 and :435-451 matches the frozen-strength/frozen-round final audit, the frozen-strength all-round search audit, structured/fallback association, informational-versus-exclusion conflict handling, and no-frozen partial-coverage rules (`latch.go:239-280,666-689,1189-1312,1331-1348,1401-1411`; Task 31:38-41; Task 41:101-137).
- **Privacy and future commands:** apart from B1, the worksheet contains no raw trial dump, root identifier/mapping, bundle metadata value, private path, or identifier mapping in the reviewed text. The future commands at Task 51:528-540 match Task 43:60-75 and were not run.

### Optional improvements (not blockers)

1. At Task 51:149-229, state explicitly that `latch.search[i].matrix` and `latch.search[i].round_searches[j].matrix` use the same `latchMatrix` field dictionary as `latch.brains[k].selection|confirmation` (`latch.go:102-116`). This makes the already-correct search paths directly fillable without source inference.
2. At Task 51:391, clarify that the stored cross-pair value `reduction[<T>][<P>]` is computed from `post[<T>][<P>]` against `baseline[<P>]` (`latch.go:608-615`; legacy equivalent `experiments.go:346-356`). The worksheet already says to use stored means, so this is only a recomputation safeguard.
3. At Task 51:498, add explicit labeled fields/columns for `latch.real_confirmation_pass` and all-brain `latch.confirmation_pass` (and legacy `confirmation_pass` separately if reported) to the aggregate template at :494-496 or :502-504; the instruction is present but the tables do not provide a place for them.
4. At Task 51:441 and :443, replace “legacy case-encoding fallback” with “older latch-matrix case encoding” to avoid confusing the fallback with the separate legacy run artifact. The exact association rule at :447 is otherwise source-matched.

### Residual limitations

- This was a read-only static audit. No tests, experiments, bundle/cell data, current or handover latch outputs, external systems, background processes, source edits, or commits were used. No behavioral pass, miss, or incomplete outcome was inferred.
- Legacy smell matrices contain aggregate means rather than per-seed trials/stuck telemetry (`experiments.go:56-66,293-362`; Task 51:111, :267-268, :349), so their per-seed execution cannot be independently reconstructed from those JSON fields alone. Task 51 already discloses this limitation.
- The Task 33 statement about an older artifact's absent `rounds` field was not independently checked because Task 33 and artifacts were outside this review. The current `smellMatrix.Rounds` tag was checked at `experiments.go:56-66`.
- Flyd evidence remains a separate source restriction: current `engine.go:189-196` has no response cell-ID field and `engine.go:328-333` accumulates counts by position. Task 51:387 correctly preserves the requirement not to accept flyd evidence until ordering is implemented and tested; no ordering test was run here.
- PLAN:129-130 does not define a cross-shuffle aggregation rule for “shuffled brains do as well.” This review does not invent one; B3 requires preserving separate per-shuffle reporting while applying the Stage 0 rule.

### Exact files read and review record

- `docs/tasks/53-latch-worksheet-review.md`
- `docs/tasks/07-decisions.md`
- `docs/tasks/31-wiretest-review.md`
- `docs/tasks/41-latch-evaluation-guide.md`
- `docs/tasks/43-task7-landing-checklist.md`
- `docs/tasks/47-task7-status-wording.md`
- `docs/tasks/51-latch-evaluation-worksheet.md`
- `PLAN.md`
- `cmd/wiretest/experiments.go`
- `cmd/wiretest/latch.go`
- `cmd/wiretest/smell_sets.go`
- `cmd/wiretest/bundle.go`
- `cmd/wiretest/main.go`
- `cmd/wiretest/engine.go`
- `cmd/wiretest/parallel.go`

Checks were manual source/schema comparison and arithmetic recomputation only. Intermediate failures: none. Only this Task 53 file was edited; no other file was changed and no commit was made.

## Focused lead-revision verification — 2027-01-02

**Verdict:** B2 and B3, including the real-versus-shuffled-control pass-rule classification, are resolved. All four optional improvements are also addressed. B1 is not a remaining source/privacy blocker under the controlling public specifications. This focused review found no remaining concrete blocker; it remains a static worksheet audit, not a behavioral result, and does not close Task 7 or Stage 2.

- **B2 resolved:** Task 51:30-33 now defines artifact-qualified `legacy.` and `latch.` paths; the dictionaries at :47-63 and :117-145 and the instruction at :548 use the same dot-qualified form. This matches the top-level structs at `cmd/wiretest/experiments.go:81-97` and `cmd/wiretest/latch.go:201-227`.
- **B3 and the pass rule resolved:** Task 51:295, :401, :423, :457, :474, :476, and :478 now distinguish the real acceptance verdict from separately reported shuffled control results. Task 07:32-39 makes the fixed target mark real-brain and requires shuffled brains to be reported; PLAN:129-130 separately requires Stage 0 stop/rethink when shuffled brains do as well. `cmd/wiretest/experiments.go:645-665` and `cmd/wiretest/latch.go:1401-1409` confirm the real target boolean and the separate all-brain confirmation AND. A shuffled fixed-mark miss is no longer treated automatically as a real-brain miss or a new all-brain smell gate. Task 47:36 still requires any qualifying selected-smell stuck exclusion, including a per-shuffle record, to stop acceptance; Task 51:476 preserves that separate rule.
- **B1 disposition:** Task 51:14 explicitly requires the fixed sanitized legacy `+31.75` correction. Task 33:17-19 requires recording and disclosing that audited legacy correction, including its correction-artifact semantics, and Task 37:17 explicitly requires the frozen `+31.75` value in the sanitized legacy report. Thus the numeric value at Task 51:39 and :293 is an explicitly permitted sanitized legacy input, not restricted fly data or a current-latch result. `cmd/wiretest/experiments.go:562-566` computes the correction from the real calibration mean, and :436-451 applies subtraction; Task 51:39 and :293 require field/calibration verification and prohibit substitution for a disagreeing artifact, while :490 keeps the final-report field as `<legacy-left-pull-correction>` with a calibration cross-check. The earlier request to replace the numeric literal with a placeholder is superseded by these controlling citations; no B1 blocker remains.
- **Optional improvements resolved:** the shared `latchMatrix` dictionary is explicit at Task 51:231; the cross-pair `post[<T>][<P>]` against `baseline[<P>]` rule is explicit at :393; separate labeled `legacy.confirmation_pass`, `latch.real_confirmation_pass`, and `latch.confirmation_pass` fields are present at :502; and the fallback is labeled “older latch-matrix case encoding” at :443.
- **Remaining concrete blocker:** none found in this focused static re-review. No current or handover latch output, bundle/cell data, test, experiment, external system, background process, source edit, or commit was used.

Follow-up files read: `docs/tasks/51-latch-evaluation-worksheet.md`, `docs/tasks/53-latch-worksheet-review.md`, `docs/tasks/33-legacy-results-audit.md`, `docs/tasks/37-legacy-decisions-draft.md`, `docs/tasks/07-decisions.md`, `docs/tasks/31-wiretest-review.md`, `docs/tasks/41-latch-evaluation-guide.md`, `docs/tasks/43-task7-landing-checklist.md`, `docs/tasks/47-task7-status-wording.md`, `PLAN.md`, `cmd/wiretest/experiments.go`, and `cmd/wiretest/latch.go`.

Follow-up inspection failures: two guessed filenames, `docs/tasks/33-latch-output-sanitization.md` and `docs/tasks/37-task7-evidence-reconciliation.md`, returned file-not-found errors; globbing located the actual Task 33 and Task 37 files listed above. Some broad reads were truncated, so the relevant sections were re-read in bounded chunks. No test or experiment was run, and no behavioral pass, miss, or incomplete outcome was inferred.

## Lead landing disposition — 2027-01-02

The original B1/B2/B3 findings remain above as audit history, not as unresolved current blockers. The focused re-review cleared B2/B3 and every optional improvement. Task 54 independently returned **ALLOWED** for Task 51's fixed sanitized legacy correction and confirmed the final-report placeholders, so B1 is not sustained. The lead's final wording cleanup did not change a schema, seed, mark, correction, or decision rule. No behavioral outcome was evaluated.
