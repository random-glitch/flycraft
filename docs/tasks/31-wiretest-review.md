# Task 31: independent Task 7 implementation review

## What and why

The long Task 7 latch is running on `local`. Use the idle cloud coder for a read-only review of the decision/wiretest implementation and experimental contract so the lead can verify the eventual result without rerunning seeds or changing pass marks.

## Allowed files

Edit only this spec. Read `docs/tasks/07-decisions.md`, `HANDOVER.md` and `SUMS`, uncommitted `mind/` and `cmd/wiretest/`, and landed interfaces they call. Do not edit other files or access bundle contents, cell lists, cards, Minecraft, or network services.

## Required investigation

- Compare the implementation with the fixed Task 7 contract: exact catalogue/readout derivation, empty group 0 at strength zero, response cell ordering, raw and corrected steering metrics, correction-artifact disclosure, and brain-decides/body-obeys boundary.
- Check the latch command's seeds, shuffle count, strengths, rounds, step counts, output schema, selection versus confirmation separation, and pass marks against the spec. Do not run the latch or any new experiment.
- Verify the handed-over source checksums read-only if practical. Identify any mismatch between the handover, current source, and command actually running.
- Report concrete blockers with file/line references and severity, or explicitly state none found in the reviewed scope. Distinguish code-review findings from unmeasured behavioral claims.

## Done means

1. This spec contains a requirement-by-requirement verdict table, checksum/command comparison, and exact lead actions for the eventual latch result.
2. It preserves every fixed seed, strength, round, pass mark, and failure-disclosure rule; no result is inferred from code review.
3. No private cell IDs, bundle contents, recordings, addresses, personal details, keys, or machine paths are included.
4. `git diff --check` passes for this spec, no background process is started, and no commit is made.

## Rules

- Read-only except for this spec. Record intermediate failures exactly.

## Review performed

This was a static, read-only review. No latch, test, or new experiment was run. No bundle contents, cell lists, cards, Minecraft, or network services were accessed. Findings below are code-review findings, not behavioral pass or fail claims.

### Concrete blockers

| ID | Severity | Finding and required lead action |
|---|---|---|
| B1 | High, flyd backend only | **Response cell ordering is not validated.** `wireResponse` has no cell-ID field (`cmd/wiretest/engine.go:189-196`), and `RunDetailed` checks only count length before summing counts by position (`cmd/wiretest/engine.go:328-333`). The landed flyd response does carry cell IDs (`cmd/flyd/service.go:27-49,164-165`), so a reordered response would be silently assigned to the wrong readout classes. This does not affect the observed default-sim latch. **Lead:** do not accept flyd results until response ordering is validated and tested; no code change was made in this review. |
| B2 | High, latch acceptance | **The handover stuck-exclusion rule conflicts with later latch stages.** HANDOVER.md:23-26 excludes a smell whose activity stays stuck after stimulation at that strength. In contrast, `cmd/wiretest/latch.go:150-152,666-668,1341-1348,1407-1409` explicitly makes training/probe/confirmation stuck counts informational rather than automatic exclusions. A chosen smell can therefore remain frozen and `real_confirmation_pass` can be true despite such a trial. **Lead:** resolve this contract conflict before accepting the latch. Inspect selected-smell stuck trials at the frozen strength and apply the handover rule; record a miss and stop rather than retrying or tuning. |
| B3 | Medium, result semantics | **`confirmation_pass` is an all-brain AND, not the fixed real-brain mark.** `cmd/wiretest/experiments.go:654-665` and `cmd/wiretest/latch.go:1401-1409` set it false for any shuffled-brain miss. Task 7 makes the 90% target mark real-brain and asks for shuffled brains to be reported (`docs/tasks/07-decisions.md:32-35`); the chosen-set smell mark is not stated as an all-brain AND. **Lead:** use legacy `real_target_pass` and latch `real_confirmation_pass` for real-brain verdicts (B5), and report each shuffled brain separately. Do not use the broader boolean as a real-brain verdict. |
| B4 | Medium, failure disclosure | **The no-frozen-setting path can misstate coverage.** If fewer than six candidates are clean in the three-seed alone screen, `cmd/wiretest/latch.go:1199-1203` skips the full 20-seed follow-up. `cmd/wiretest/latch.go:1297-1312` then returns before the shuffle loop at `cmd/wiretest/latch.go:1351-1399`, while the failure at line 1305 says no strength had six smells settling for all 20 seeds. That wording does not establish the unrun follow-up. **Lead:** on this path report exactly which stages ran and that full follow-up and shuffled smell runs were not reached; do not claim complete Task 7 or drop seeds. |
| B5 | Medium, acceptance coverage and schema | **Latch JSON is not a complete Task 7 result and has no target-pass field.** `latchResults` includes `real_confirmation_pass` but no `real_target_pass` (`cmd/wiretest/latch.go:201-227`). Real non-smell quiet profiles run only on the real brain (`cmd/wiretest/latch.go:1156-1170`), while the shuffled loop runs frozen smell selection, all-six, confirmation, and combination checks only (`cmd/wiretest/latch.go:1351-1399`). For the specified sim run, the legacy `experimentResults` does contain `real_target_pass` (`cmd/wiretest/experiments.go:81-97`) and runs the simple tests on real and every shuffled brain (`cmd/wiretest/experiments.go:465-643`). **Lead:** use the legacy `run` JSON for tests 1–5 and the earlier target verdict, and the latch JSON for smell results; do not claim latch alone covers every test or read a nonexistent `real_target_pass` from latch output. |

### Requirement-by-requirement verdicts

| Requirement | Verdict | Evidence and limits |
|---|---|---|
| Catalogue derivation | Static pass; actual contents unmeasured | `cmd/wiretest/cells.go:217-309` derives the required target, looming, taste, drive, punishment, smell, steering, escape, feeding, walking, approach, and avoid categories. No external catalogue or cell list was read, so this is not a claim about its contents. |
| Empty group 0 at strength zero | Pass | `mind/mind.go:101-163` leaves group 0 empty and its rate zero; omitted cells remain group 0 in the landed brain (`brain/brain.go:580-605`). Quiet stages also send all-zero rates (`cmd/wiretest/latch.go:282-298`). |
| Readout selection and ordering | Sim alignment pass; B1 for flyd | `mind/mind.go:174-269` uses one bounded, category-ordered selection for both `ReadoutCells` and `Out`, with deterministic spreading and first-class overlap handling. The sim engine uses that same list (`cmd/wiretest/engine.go:133-140`). Flyd response IDs are not checked (B1). |
| Raw and corrected steering metrics | Pass at data level; final-report action remains | Raw left, right, and left-minus-right values are retained (`cmd/wiretest/experiments.go:42-54,166-171`). The correction is the mean equal-target raw turn on calibration seeds (`cmd/wiretest/experiments.go:174-183,562-566`); corrected pass decisions subtract it (`cmd/wiretest/experiments.go:436-451`). The Markdown discloses the correction and raw equal-target mean (`cmd/wiretest/experiments.go:704-735`). Final documentation must show per-gap raw and corrected values, not just the summary. |
| Correction-artifact disclosure | Pass in source; final report must retain it | Calibration and held-out behavior seeds are separate, and the correction is frozen before target evaluation (`cmd/wiretest/experiments.go:539-566,645-650`). The equal-target raw mean and correction are disclosed in the table header/body (`cmd/wiretest/experiments.go:704-735`). |
| Brain decides, body obeys | Pass in reviewed scope | `mind` only translates inputs and sums selected counts; it does not compare targets, remember, or choose a side (`mind/mind.go:1-3,248-269`). Side/pass comparisons in `cmd/wiretest` are experimental evaluation, not a body controller. |
| Fixed seeds and separation | Pass for the specified invocation; quiet-coverage caveat below | Calibration 1000–1019, behavior 2000–2019, selection 3000–3019, and confirmation 4000–4019 are disjoint (`cmd/wiretest/experiments.go:23-27,539-549`). Latch quiet and combination seeds are 5000–5019 and 6000–6019; shuffle seeds are 7101–7110 (`cmd/wiretest/latch.go:21-25,1139-1151`). Selection chooses settings and confirmation uses new seeds (`cmd/wiretest/latch.go:1315-1378`). |
| Fixed strengths, steps, and rounds | Pass for the specified invocation; verify output | The running flags match the handover. The source defaults and fixed behavior strengths are listed below; no value was changed during this review. The output must be checked to distinguish configured from actually executed stages. |
| Shuffled brains | Static pass; no run performed; B5 coverage caveat | At least ten are required for sim, with fixed seeds and a deterministic shuffle that preserves row/link structure and strengths (`cmd/wiretest/latch.go:1094-1102,1149-1151`; `cmd/wiretest/bundle.go:109-221`). The legacy run executes simple tests on real and every shuffle (`cmd/wiretest/experiments.go:465-643`); latch's shuffled loop is smell-only (B5). No shuffle was run here. |
| Selection versus confirmation | Pass for seed separation; B2/B3 remain acceptance blockers | Real selection uses selection seeds; confirmation uses confirmation seeds at frozen strength and rounds (`cmd/wiretest/latch.go:1315-1378`). Shuffled brains reuse those frozen settings, not newly chosen ones (`cmd/wiretest/latch.go:1363-1378`). |
| Target and smell pass marks | Formula pass; B3 semantics remain | Real corrected target pass is at least 90% separately for each side at ratio at least two (`cmd/wiretest/experiments.go:436-451,645-650`). Smell sets require own reduction at least 0.5 and cross-reduction to every other chosen smell at most 0.2 (`cmd/wiretest/smell_sets.go:74-89`). |
| Failure disclosure and output schema | B2, B4, and B5 blockers | JSON retains trial raw counts, stuck flags, seed/strength/round settings, selection/confirmation matrices, and failure strings (`cmd/wiretest/latch.go:75-227`). The no-setting early return, stuck-rule conflict, and missing latch target-pass field require the lead actions below; no output was inspected or inferred here. |

### Fixed contract preserved

| Item | Fixed value |
|---|---|
| Seeds | Calibration 1000–1019; behavior 2000–2019; selection 3000–3019; confirmation 4000–4019; latch quiet 5000–5019; combinations 6000–6019; shuffles 7101–7110. The specified behavior count is 20 and the specified shuffle count is 10. Training round 1 uses the base seed; later rounds use base plus round times `0x9e3779b1` modulo 2^32 (`cmd/wiretest/experiments.go:280-287`). The alone screen uses the first three selection seeds; the full 20-seed follow-up is conditional on at least six clean candidates (B4). |
| Behavior strengths | Equal targets 50/50 Hz; stronger-target gaps 100/50, 100/25, and 100/10 Hz in both directions; looming 100 Hz; sugar and bitter 100 Hz; walk drive 100 Hz; walk then sugar uses 100/100 Hz; punishment during training is 100 Hz. The legacy smell matrix uses 80 Hz for baseline, training, and probes and defaults to 30 punished rounds (`cmd/wiretest/experiments.go:289-337`). |
| Latch smell strengths | Search defaults are 150, 100, 80, 50, 25, and 10 Hz in descending order. Confirmation, combinations, and shuffled frozen-setting checks use the selected strength unchanged. The approach-screen threshold is 10 mean approach spikes, not a strength. Compatibility-only translator checks use punishment 100 Hz and smell strength 1; they are not measured behavior trials (`cmd/wiretest/latch.go:461-499`). |
| Latch timing and rounds | Both commands default to 3000 steps per trial. Latch input is 3000 steps; quiet limit is 12000 steps in 500-step chunks; training-round settings are 30, 60, and 100. Walking splits the input into 1500/1500 steps. The specified worker count is 4 and screen pool is 12. |
| Pass marks | At least 20 seeds on the real brain and every shuffled brain, and at least 10 shuffled brains; at least six smells (the selector requests six); real corrected stronger-target pass at least 90% for left and right separately at ratio at least two, with shuffled target results reported using the same metric; own smell approach reduction at least 50%; cross-reduction to every other chosen smell no more than 20%. |
| Coverage | For the specified sim invocation, the legacy `run` covers tests 1–5 on real and shuffled brains; latch's shuffled loop covers frozen smell checks only (B5). |
| Failure rules | Choose on selection seeds and confirm on disjoint confirmation seeds. Never change a pass mark, drop seeds, reuse confirmation seeds, or tune on test seeds. Report every test, seed count, shuffle, miss, stuck trial, and unrun stage. A miss is a result; stop rather than retrying or tuning. |

### Checksum and running-command comparison

| Check | Result |
|---|---|
| Handover checksums | All 18 SHA-256 values in `SUMS` match the current `mind/` and `cmd/wiretest/` Go files after mapping the handover's `wiretest/` names to `cmd/wiretest/`. No current-source checksum mismatch was found. |
| Running command | One `go run ./cmd/wiretest latch` process and its compiled child were present from the repository root. The final arguments match the handover flags: `-steps 3000 -quiet-steps 12000 -quiet-chunk 500 -seeds 20 -shuffles 10 -workers 4 -rounds 30,60,100 -screen-pool 12`; backend defaults to sim. Output paths are intentionally omitted here. |
| Running-binary provenance | The executable timestamp is later than the reviewed source timestamps, which is consistent with a build from the current tree but does not cryptographically prove it. Command arguments alone cannot establish binary provenance. No mismatch was observed; verify the eventual JSON settings and executed search entries before acceptance. The handover mentions completed 150/100/80/50 Hz screens, while the current default list also contains 25 and 10 Hz; do not claim unexecuted strengths were tested. |

### Exact lead actions for the eventual latch result

1. Check the JSON seed arrays, `search_strengths`, `rounds_setting`, `input_steps`, `quiet_steps`, `quiet_chunk`, `shuffle_seeds`, and the actual `search` entries. Distinguish configured values from stages that ran; do not infer a result from the process command line.
2. Use `real_confirmation_pass` from the latch JSON for the real chosen-set smell verdict. Use `real_target_pass` from the legacy `run` JSON for the earlier real target verdict; latch JSON has no `real_target_pass` field (B5). Report every shuffled brain separately; do not use the all-brain `confirmation_pass` boolean as a real-brain verdict (B3).
3. Inspect every selected smell's stuck training, probe, all-six, confirmation, and combination trials at the frozen strength. Apply the handover exclusion rule before calling the result clean or passing; if a chosen smell is stuck, record the miss and stop without retrying or changing the mark (B2).
4. If no setting is frozen, disclose the exact partial coverage, including any skipped full 20-seed follow-up and unreached shuffled smell runs (B4). The non-smell quiet profiles start with three seeds and extend to 20 only after a stuck trial (`cmd/wiretest/latch.go:431-455`); do not cite those profiles as 20-seed behavior evidence.
5. Do not use flyd-backend results until B1 is fixed and ordering is tested. This restriction does not prevent evaluating the observed sim latch.
6. Final Task 7 documentation must combine the legacy tests 1–5 results with the latch smell results, retain raw per-trial steering, the frozen correction, corrected per-side/per-gap results, the equal-target artifact, all seed counts, every shuffle, all strengths/rounds/steps, and every miss or unrun stage. This review supplies no behavioral result.

### Review checks and intermediate failure

- `git diff --check` passes for this spec; an untracked-file whitespace check also passes. No tests or latch were run, no background process was started by this review, and no commit was made.
- Intermediate failure: the first edit attempt used an old string with an incorrect leading dash and changed nothing. The corrected exact-string edit succeeded.
- Intermediate failure: the first untracked-file whitespace check reported `new blank line at EOF`. The extra blank line was removed and the check was rerun.
- Intermediate failure: an edit replacing the B3 lead-action phrase failed with `Could not find oldString in the file. It must match exactly, including whitespace, indentation, and line endings.` It changed nothing; a smaller exact-string replacement succeeded.
