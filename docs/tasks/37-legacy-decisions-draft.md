# Task 37: draft the sanitized legacy sections of the Task 7 report

## What and why

The current latch is still running on `local`. Prepare the already-audited legacy portion of `docs/decisions.md` now, with an explicit incomplete/pending latch section, so the final report can be completed without rerunning any seeds.

## Allowed files

Edit only `docs/decisions.md` and this spec, `docs/tasks/37-legacy-decisions-draft.md`.

Read `docs/tasks/07-decisions.md`, Task 31, and Task 33. Do not read the handover draft, bundle/cell data, current latch output, or any other result artifact. Do not edit source, PLAN/README/NEEDS, other specs, or module files. Do not commit.

## Required draft

1. Mark the document clearly **INCOMPLETE — current latch pending** at the top. Do not claim Task 7, Stage 2, live play, or the smell mark is complete.
2. Use only Task 33's sanitized audited legacy measurements. State that they were handed over and audited, not independently rerun by the lead.
3. Include exact legacy settings and seed counts, the frozen +31.75 correction and disjoint calibration/behavior seeds, real per-gap raw/corrected target results, and every shuffle separately with raw and corrected results. Explain that the shuffles' apparent corrected right-side passes are correction artifacts, not target selection.
4. Include tests 2–5 for the real brain and every shuffle, including zero-denominator `n/a` semantics and held-out equal-target raw/corrected values. Do not invent pass marks.
5. Include the legacy smell selection failure and absent confirmation separately from the pending current latch. The JSON does not establish smell strength, rounds, per-seed smell trials, quiet telemetry, or the draft's causal explanation; do not present those as audited facts.
6. End with a clearly marked `Current latch results — PENDING` section listing the required final inputs from Task 31: actual stages/settings/seeds, selected-smell stuck trials, real confirmation verdict, every shuffle, raw/corrected metrics, failures, and unrun stages. Leave no invented values.

## Done means

1. The legacy report is self-contained, sanitized, numerically faithful to Task 33, and explicitly incomplete pending the latch.
2. No FlyWire cell IDs/names/lists, bundle contents, destination counts, recordings, private addresses, personal details, or machine paths appear.
3. No experiment, test suite, server, card, network service, bundle, or current latch output is used; no background process remains.
4. Scoped privacy review and tracked/untracked whitespace checks pass. Record any failure exactly in this spec, along with files changed and remaining lead actions.

## Task 37 draft completed

- Files changed: `docs/decisions.md` (new audited legacy draft) and this spec.
- The draft uses only Task 33's sanitized handed-over measurements. No current latch output or restricted data was read; no experiment, test suite, server, card, or network service was run; no background process was started; no commit was made.
- Scoped checks: `git diff --check` returned 0; Node byte-level whitespace checks passed for both allowed files, including the untracked files; the final scoped privacy scan passed for `docs/decisions.md` and this completion note.
- Intermediate failure: the first scoped check command ran `git diff --check` successfully, then stopped at `python: command not found` because `python` was unavailable. The shell's absolute executable path was omitted to keep machine paths out. The check made no edits; the Node-based rerun passed.
- Remaining lead actions: inspect the eventual current latch result and fill the final placeholder using the Task 31 inputs, including actual stages/settings/seeds, selected-smell stuck trials, the real confirmation verdict, every shuffle, raw/corrected metrics, failures, and unrun stages. Do not claim Task 7, Stage 2, live play, or the smell mark is complete until that review is finished.

## Lead review and landing boundary

- The lead read the complete 263-line draft against Task 33 and found the tables, correction-artifact disclosure, legacy failure/coverage limits, and pending-latch checklist consistent. `docs/decisions.md` remains deliberately uncommitted because it is incomplete; only this task report is ready for a separate commit.
