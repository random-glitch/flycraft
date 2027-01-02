# Task 38: independently check the legacy decisions draft

## What and why

Task 37 drafted `docs/decisions.md` from Task 33 while the current latch continues. Independently check the transcription and public-claim boundaries before the lead adds latch results.

## Allowed files

Edit only `docs/tasks/38-decisions-draft-review.md`. Read `docs/decisions.md`, Task 31, Task 33, and Task 37. Do not edit the draft or any other file, read handover/raw result artifacts or current latch output, access bundle/cell data, or commit.

## Required investigation

- Compare every legacy table and numerical claim in `docs/decisions.md` with Task 33, including real and per-shuffle/per-gap target results, aggregate counts, tests 2–5, equal-target values, and legacy smell coverage.
- Check seed counts/separation, the +31.75 correction-artifact explanation, zero-denominator semantics, and the absence of invented pass marks.
- Verify that unsupported smell strength/round/causal metadata is not asserted and that the document is prominently incomplete pending the latch.
- Check the final placeholder against every Task 31 lead action, especially selected-smell stuck exclusion, real versus all-brain verdict fields, partial coverage, and flyd B1.
- Perform a scoped privacy review. Report exact discrepancies or explicitly state none; distinguish transcription review from independent recomputation of the original JSON.

## Done means

1. The spec contains exact findings and required corrections, or explicitly approves the draft within this transcription/privacy scope.
2. No source/result edit, experiment, server, card, network service, bundle/cell data, current latch output, or background process occurs.
3. Scoped privacy and whitespace checks pass; failures are recorded exactly.
4. State that this review does not close Task 7 or Stage 2 and that `docs/decisions.md` must remain uncommitted while incomplete.

## Review performed

This was a static, read-only transcription and boundary review of `docs/decisions.md` against Task 33, Task 31, and Task 37. The original JSON, handover/raw result artifacts, current latch output, bundle/cell data, and external systems were not accessed. The table comparison below is against Task 33's sanitized audit, not an independent recomputation from the original JSON. No experiment, test suite, server, card, network service, background process, or commit was used.

### Legacy tables and claims

**No discrepancies found in the legacy transcription or numerical claims.** A corrected comparison matched all 8 table schemas and 148 data rows exactly against Task 33: 5 seed rows, 66 real/per-shuffle/per-gap target rows, 11 aggregate target rows, 22 looming rows, 11 feeding rows, 11 walking rows, 11 held-out equal-target rows, and 11 legacy smell-coverage rows. The draft's separate real and shuffled target tables were grouped for this comparison.

The following prose and numerical claims were also checked against Task 33:

| Area | Review result |
|---|---|
| Provenance and settings | The 11-brain scope, `seed_count=20`, `steps=3000`, and `left_pull_correction=31.75` match. Rounds, backend, and smell-strength settings are not inferred. |
| Seeds and separation | The inclusive ranges and counts 20/20/20/20/10, pairwise disjointness, real-only calibration trials, shuffle-seed correspondence, and the limit on reconstructing per-seed smell execution match. Confirmation is correctly described as not run. |
| Target method and results | The raw/corrected sign rules, zero-is-not-towards rule, calibration sum `635/20 = 31.75`, real left/right `60/60` results, every per-gap and aggregate value, and the stored `real_target_pass` cross-check match. No additional shuffled pass/fail mark is invented. |
| Correction artifact | The shuffled totals raw left `82/600`, raw right `14/600`, corrected left `0/600`, and corrected right `600/600`, plus the 30 right-case row disclosure, match Task 33. This is an arithmetic check of the transcribed tables, not a rerun of the original JSON. |
| Tests 2–5 | All looming, feeding, walking, and equal-target values match. Zero-denominator `n/a` is correctly defined as an undefined ratio, not zero activity. Raw equal-target means, corrected means, and raw-turn sign counts match; no new pass mark is asserted. |
| Legacy smell coverage | The 20 declared selection seeds, 10 candidates, complete 10-by-10 matrices, zero recorded counts, absent confirmation, fixed-rule enumeration, exact selection-failure string, null fields, and fixed smell thresholds match Task 33. The draft does not assert unsupported smell strength, rounds, per-seed execution, quiet telemetry, or causal stuck-activity provenance. |

### Pending-latch checklist

The checklist correctly includes actual stages/settings/seeds, selected-smell stuck training/probe/all-six/confirmation/combination exclusion and the stop rule, `real_confirmation_pass` versus all-brain `confirmation_pass`, legacy `real_target_pass`, separate shuffled results, raw/corrected metrics, failures and unrun stages, flyd B1 response-ordering hold with the sim exception, and the final incomplete combination. Two exact discrepancies remain against Task 31's lead actions:

1. **Missing command-line inference prohibition.** `docs/decisions.md:254-256` includes the JSON inspection action but omits Task 31 lead action 1's explicit instruction not to infer a result from the process command line (`docs/tasks/31-wiretest-review.md:82`). Required correction: add that instruction to the checklist.
2. **Quiet-profile coverage exception weakens the fixed rule.** `docs/decisions.md:261` says not to cite non-smell quiet profiles as 20-seed behavior evidence “unless their actual coverage is shown.” Task 31 lead action 4 instead says not to cite those profiles as 20-seed behavior evidence and states that they start with three seeds and extend to 20 only after a stuck trial (`docs/tasks/31-wiretest-review.md:85`). Required correction: remove the exception and preserve the exact partial-coverage rule, reporting actual coverage separately.

No current latch result was inspected, so this review makes no latch acceptance verdict. Within the transcription/privacy scope, the legacy sections are approved; the pending-latch checklist requires corrections 1–2 before it is a complete Task 31 transcription.

### Incomplete and privacy boundary

The draft is prominently marked **INCOMPLETE — current latch pending**, keeps the current latch section pending, and does not claim Task 7, Stage 2, live play, or the smell mark is complete. The scoped privacy review found no FlyWire cell IDs/names/lists, bundle contents, destination counts, recordings, private addresses, personal details, or machine paths in `docs/decisions.md` or this review.

This review does not close Task 7 or Stage 2. `docs/decisions.md` must remain uncommitted while incomplete; no commit was made.

### Comparison failure and checks

- Intermediate failure: the first table-comparison script keyed tables only by header. Because the draft splits the target table into real and shuffled sections, it reported `mismatches=128` and made no edits. The corrected script grouped same-header tables and reported `mismatches=0` across 8 schemas and 148 data rows.
- Scoped `git diff --check -- docs/decisions.md docs/tasks/38-decisions-draft-review.md` returned 0 with no output. Because both files are untracked, a byte-level Node check also passed for trailing whitespace, final newline, and blank-line-at-EOF in both files; the scoped privacy-pattern scan of `docs/decisions.md` passed, and the manual privacy review covered this review.
- Scoped `git status --short` shows both files as `??`; `docs/decisions.md` remains uncommitted. No tests or experiments were run, no background process was started, and no commit was made.

## Follow-up recheck

Read-only recheck confirmed both corrections in `docs/decisions.md`:

1. `docs/decisions.md:256` now prohibits inferring executed stages or results from the process command line and states that command arguments alone do not prove binary provenance. This satisfies Task 31 lead action 1 and resolves the prior finding 1.
2. `docs/decisions.md:261` now states that non-smell quiet profiles start with three seeds, extend to 20 only after a stuck trial, must not be cited as 20-seed behavior evidence, and have actual coverage reported separately. This satisfies Task 31 lead action 4 and resolves the prior finding 2.

No current latch/raw results or bundle data were accessed; no experiments or commit occurred.

### Follow-up checks

- Scoped `git diff --check -- docs/decisions.md docs/tasks/38-decisions-draft-review.md` returned 0 with no output. The byte-level Node whitespace check passed for both scoped files, and the scoped privacy-pattern scan of `docs/decisions.md` passed; the manual review covered this follow-up.
- Scoped `git status --short` shows both files as `??`; `docs/decisions.md` remains uncommitted. No background process was started and no commit was made.
