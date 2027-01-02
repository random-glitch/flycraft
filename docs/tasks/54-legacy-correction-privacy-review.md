# Task 54: review legacy correction privacy disposition

## What and why

Task 53 flagged the fixed `+31.75` value in Task 51 as a possible restricted-result/privacy blocker. The lead found contrary controlling language: public Tasks 33/37 explicitly call the legacy audit sanitized and require the frozen `+31.75` correction, while Task 43 requests a placeholder in its planning-table instruction. Resolve that documentary conflict independently without accessing any raw result artifact.

## Allowed file

Edit only `docs/tasks/54-legacy-correction-privacy-review.md` to append the review.

Read current Tasks 33/37/38/41/43/45/47/51/53 and the tracked public baseline using read-only Git commands. Do not edit any other file.

## Review requirements

1. Determine whether the numeric legacy correction in Task 51's method/procedure is an explicitly allowed sanitized legacy input or a prohibited restricted result under the actual controlling documents and approved privacy disposition.
2. Distinguish that fixed method input from blank final-report aggregate fields, current-latch results, raw trial data, bundle metadata, and identifier mappings.
3. Check whether Task 51 now states the distinction clearly and provides `<legacy-left-pull-correction>` plus a calibration-cross-check placeholder for final-report filling.
4. Give an explicit allowed/blocker disposition with exact citations. If wording remains ambiguous, propose the smallest correction; do not remove or change the fixed correction or any pass mark.
5. Record files read, checks, failures, and residual limitations. No behavioral verdict.

## Done means

1. The report answers the privacy question explicitly rather than merely repeating one side of the conflict.
2. Any remaining blocker has an exact location and controlling citation; allowed sanitized legacy aggregates are not mislabeled as raw/restricted data without a controlling rule.
3. No tests, experiments, bundle/cell data, current/handover/raw latch outputs, external systems, background processes, other-file edits, or commits are used.

## Independent privacy disposition — 2027-01-02

**ALLOWED — not a restricted-result blocker for Task 51's fixed `+31.75` legacy method input.** The blank final-report placeholders are clear as well. This is a documentary and privacy disposition only; it supplies no behavioral verdict and does not close Task 7 or Stage 2.

### Controlling tracked public evidence

- `HEAD:docs/tasks/33-legacy-results-audit.md:1,19,24,40,62-64` calls the legacy audit sanitized, requires subtraction of the frozen `31.75` correction, and records that value as the legacy setting and calibration cross-check. Its sanitization requirements exclude identifiers, cell lists, bundle contents, recordings, private details, and machine paths; they do not exclude this expressly cited fixed method input.
- `HEAD:docs/tasks/37-legacy-decisions-draft.md:16-17,24,32` requires use of Task 33's sanitized measurements and expressly includes the frozen `+31.75` correction in the sanitized legacy draft. Its completion note says that no restricted data or current latch output was used.
- `HEAD:docs/tasks/38-decisions-draft-review.md:14,28,38,40` independently records the correction and calibration cross-check as matching the sanitized Task 33 transcription, while stating that the original JSON and raw/handover artifacts were not accessed.
- `HEAD:docs/tasks/41-latch-evaluation-guide.md:65,99,147` requires sanitized legacy steering aggregates and retention of the legacy frozen correction, while prohibiting wholesale current-latch raw trial JSON or per-trial records.
- `HEAD:docs/tasks/43-task7-landing-checklist.md:142-152`, especially `:150`, asks for the legacy frozen correction **as a placeholder in the final raw/corrected aggregate table**. That is a final-report filling instruction, not a prohibition on identifying the already-published fixed value in a method/procedure section.
- `HEAD:docs/tasks/45-task7-privacy-review.md:13-16,23` and `HEAD:docs/tasks/43-task7-landing-checklist.md:248-251` preserve the general prohibition on restricted result values, root IDs, mapping tables, and non-public bundle metadata. Read with the specific sanitized-legacy instructions above, they do not provide a controlling rule that reclassifies this already-published fixed input as a raw or current-latch result.
- `HEAD:docs/tasks/47-task7-status-wording.md:27,75` likewise requires sanitized aggregates/placeholders and reviewed evidence in final status wording, not disclosure of raw or restricted results.

Thus Task 53's B1 finding at `docs/tasks/53-latch-worksheet-review.md:37` is not sustained as a privacy blocker. Its cited placeholder requirements do not prohibit the fixed method input, and its claimed blanket placeholder-only contradiction does not match the current Task 51 text.

### Task 51 method input versus final-report fields

- Current `docs/tasks/51-latch-evaluation-worksheet.md:14,39,293` identifies `+31.75` as the fixed sanitized legacy input and limits its use to legacy target/equal-target steering. Current `:559` expressly excepts the fixed contract values and cited sanitized legacy correction from the worksheet's placeholder/procedure-only statement and says blank final-report result fields remain placeholders.
- Current `:37` and `:480-490` make the final-report aggregate template placeholder-only. In particular, `:490` contains both `legacy.left_pull_correction = <legacy-left-pull-correction>` and `real calibration mean cross-check: <calibration-mean-and-discrepancy>`. These are exactly the requested correction and calibration-cross-check placeholders, consistent with Task 43:150 and Task 47:75.
- The fixed method input is therefore distinct from blank final-report aggregate fields, current-latch results, raw trial data, bundle metadata, and identifier mappings. This review does not approve or access any of those latter artifacts.
- **No Task 51 wording correction is required.** If Task 53 is later revised, the smallest correction to B1 is to replace its demand to remove the numeric literal with: “Retain `+31.75` as the cited sanitized legacy method input; keep `<legacy-left-pull-correction>` and `<calibration-mean-and-discrepancy>` in the final-report template.” Task 53 was not edited here.

### Files read, checks, failures, and residual limitations

- Read current Tasks 33, 37, 38, 41, 43, 45, 47, 51, 53, and 54 at the repo-relative paths under `docs/tasks/`.
- Read-only Git checks performed: `git status --short --untracked-files=all`; `git ls-files` for the cited task files and `PLAN.md`/`README.md`; `git log --oneline -5` for Tasks 33/37/43/51; and `git grep` against `HEAD` for the correction, placeholder, sanitization, and restricted-result citations. The baseline query confirmed Tasks 33/37/38/41/43/45/47 are tracked; current Tasks 51/53/54 are untracked. The status also showed pre-existing unrelated working-tree changes, which were not touched.
- No command failed. No tests, experiments, privacy regex scan, raw/handover/current latch output access, bundle/cell data access, external system, background process, staging, or commit was used. No other file was edited.
- Residual limitations: Task 51's current wording is not yet in the tracked public baseline, so this review does not establish that it has landed. The legacy field/calibration values and all behavioral outcomes were not independently verified. Final reports and staged changes still require their separate authorized sanitized review; Task 53's separate non-privacy findings are not adjudicated here.
