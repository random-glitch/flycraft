# Task 47: prepare Task 7 public status wording

## What and why

Prepare lead-owned PLAN/README wording templates for the possible Task 7 outcomes before the latch result exists. This prevents a pass, miss, or partial run from being described ambiguously later. Do not choose an outcome or infer one from the running process.

## Allowed files

Edit only `docs/tasks/47-task7-status-wording.md`. Read Task 7, Tasks 41/43, current PLAN Stage 0 and README wiring-status/limits sections, and the pending `docs/decisions.md`. Do not edit PLAN/README/NEEDS/source/other specs or commit.

## Required templates

1. **All acceptance marks established:** exact evidence required before any checkbox is ticked, including complete real/every-shuffle coverage, fixed target and smell marks, stuck exclusion, disjoint confirmation seeds, bundle-unset tests, and sanitized documentation. Preserve any remaining limits and do not imply live/Stage 2 closure.
2. **Pass-mark miss or Stage 0 stop rule:** wording that publishes the measured miss, actual coverage, every failure/unrun stage, and the required stop/rethink disposition. Do not tick failed acceptance items or soften the mark.
3. **Incomplete/early-return run:** wording that distinguishes configured from executed settings, default false booleans from measured failures, three-seed quiet profiles from 20-seed evidence, and missing confirmation/shuffles/stages from measured misses. State whether Task 7 remains open.
4. For each template, give separate concise PLAN and README wording with placeholders only. Include the exact evidence links a lead must fill and a final privacy check. Standard published anatomy labels are allowed, but final reports remain sanitized under Tasks 41/43; no root IDs, mapping tables, bundle contents/metadata, restricted results, private paths, or identifier mappings.

## Done means

1. All three outcomes have distinct, accurate wording and explicit checkbox rules.
2. No outcome is selected, no current result is inferred, and no pass mark is changed.
3. Scoped whitespace/manual privacy checks pass. No tests, experiments, bundle/cell data, latch outputs, external systems, or background processes are used.
4. The document does not close Task 7 or Stage 2.

## Lead-owned conditional PLAN/README wording

These are templates only. No outcome is selected, no current latch result is inferred, and no pass mark is changed. This report does not close Task 7 or Stage 2. Replace every `<...>` only with reviewed, sanitized evidence; never fill a placeholder by guessing.

### Common evidence rules

Before the pass template is used, the lead must establish and link all of the following. Configured settings, a running process, a default boolean, or partial output are not evidence of execution or success:

1. **Complete coverage:** the real brain and every required shuffled brain, at least 20 seeds for each required test and at least 10 shuffles, with actual executed trial/base-seed coverage and every shuffle reported separately. Selection and confirmation seeds must be disjoint; no seeds may be dropped, added, reused, or tuned.
2. **Fixed target mark:** after the frozen correction, the real brain must turn towards the stronger target in at least 90% of trials, separately for left and right, when one target is at least twice the other. Shuffled brains must be reported with the same metric.
3. **Fixed smell mark:** at least six distinct selected members, a positive baseline for each training member, own reduction at least `0.5`, cross-reduction to every other chosen member at most `0.2`, and confirmation on disjoint seeds. Use the stored matrix means and do not relax the mark.
4. **Stuck exclusion:** audit every selected member's required training, probe, all-six, confirmation, combination, and applicable search trials at the frozen setting, including real and per-shuffle records without double-counting duplicates. Any qualifying selected-smell stuck trial is a measured miss and stops the acceptance review; do not retry, reseed, tune, or change the mark.
5. **Bundle-unset verification:** link successful future runs of `env -u FLYCRAFT_BUNDLE go test -count=1 ./...`, `env -u FLYCRAFT_BUNDLE go test -race -count=1 ./mind ./cmd/wiretest`, and `env -u FLYCRAFT_BUNDLE go vet ./...`; `gofmt -l mind cmd/wiretest` must be empty. Fly-data-dependent tests must skip with a clear reason when the bundle/integration environment is absent. These commands are future evidence requirements, not checks run for this report.
6. **Sanitized documentation and review:** the final `docs/decisions.md` must contain every test and seed count, every shuffle separately, and every failure and unrun stage. The Task 41/43 privacy, source, dependency, verification, and documentation gates must also be satisfied.

Keep target and smell evidence separate. Use the legacy target evidence for the target verdict and `real_confirmation_pass` only for the real chosen-set smell verdict; the all-brain `confirmation_pass` is not a real-brain verdict. A default `false` boolean is not a measured failure.

For every outcome, use code-form paths and evidence placeholders, not Markdown links. When copying template wording into root-level `PLAN.md` or `README.md`, use these fixed root-relative paths:

- `docs/decisions.md` — final sanitized Task 7 report, after the lead completes it.
- `docs/tasks/07-decisions.md` — Task 7 acceptance contract.
- `docs/tasks/41-latch-evaluation-guide.md` — latch evaluation, stuck-exclusion, and coverage procedure.
- `docs/tasks/43-task7-landing-checklist.md` — verification and landing checklist.

For this report's location under `docs/tasks/`, the corresponding report-relative code-form paths are `../decisions.md`, `07-decisions.md`, `41-latch-evaluation-guide.md`, and `43-task7-landing-checklist.md`. Fill the outcome-specific evidence placeholders below; do not convert them to Markdown links.

### Pass template — use only after the common gate is complete

**Checkbox rule:** Tick Task 7 and only the specifically established Stage 0 items. Leave every other Stage 0 item and every Stage 2/live item unticked unless its own acceptance evidence is separately established. Never tick from a boolean, configuration, process, or incomplete output alone.

**PLAN wording**

> **Task 7: PASS — conditional template only.** <sanitized-result-summary>. Actual coverage: <real-and-every-shuffle-coverage>. Fixed target evidence: <fixed-target-evidence>. Fixed smell evidence: <fixed-smell-evidence>. Stuck exclusion: <stuck-audit-evidence>.
>
> - [x] Task 7 (`docs/decisions.md`; `<pass-task7-evidence-path>`)
> - [x] <each-specifically-established-Stage-0-item> (`<pass-stage0-evidence-path>`)
> - [ ] <remaining-Stage-0-item-or-limit> (`<pass-remaining-evidence-path>`)
>
> **Remaining limits:** <remaining-limits>. Stage 2 and live play remain open; no live or Stage 2 closure is claimed.

**README wording**

> **Task 7 wiring tests: PASS — conditional template only.** <concise-sanitized-result>. Coverage and every shuffle: <coverage-evidence>. Fixed target and smell marks: <fixed-mark-evidence>. Stuck exclusion and disjoint confirmation: <stuck-and-confirmation-evidence>.
>
> **Limits:** <remaining-limits>. This is not live brain control and does not close Stage 2.
>
> Evidence: `docs/decisions.md` · `<pass-readme-verification-evidence>` · `<pass-readme-privacy-evidence>`

**Evidence paths/placeholders to fill:** PLAN acceptance evidence `<pass-plan-acceptance-evidence>`, README verification evidence `<pass-readme-verification-evidence>`, and final privacy evidence `<pass-privacy-evidence>`, in addition to the fixed root-relative document paths above.

**Final privacy check:** manually review the exact PLAN, README, `docs/decisions.md`, and linked-evidence delta. Confirm sanitized aggregates/placeholders only: no root IDs, mapping tables, bundle contents or metadata values, restricted results, private paths, raw latch/per-trial JSON, or identifier mappings. Standard published anatomy labels are allowed; never retain a mapping back to restricted identifiers. Tick `<pass-privacy-check>` only after that review.

### Pass-mark miss or Stage 0 stop template

**Checkbox rule:** Leave Task 7 and every failed acceptance item unticked. Publish the measured miss without softening the fixed mark. List unrun stages separately rather than calling them measured misses. If shuffled brains do as well as the real brain, apply the Stage 0 stop/rethink rule.

**PLAN wording**

> **Task 7: PASS-MARK MISS — conditional template only.** Measured miss: <measured-miss-with-unchanged-mark>. Actual coverage: <actual-coverage>. Measured failures: <every-sanitized-failure>. Unrun stages and coverage: <every-unrun-stage>.
>
> - [ ] Task 7 (`docs/decisions.md`; `<miss-task7-evidence-path>`)
> - [ ] <failed-target-smell-coverage-or-stuck-acceptance-item> (`<miss-failed-item-evidence-path>`)
>
> **Required disposition:** Report the miss and stop. Do not change the mark, drop seeds, retry seeds, or tune on test seeds. If shuffled brains do as well as the real brain, the wiring explanation fails and the work must be rethought. <stage-0-stop-rethink-disposition>. Stage 2 and live play remain open.

**README wording**

> **Task 7 wiring tests: MISS — conditional template only.** <measured-miss>; actual coverage <actual-coverage>; measured failures <every-sanitized-failure>; unrun stages <every-unrun-stage>. The fixed mark is unchanged. <required-stop-or-rethink-disposition>. Task 7 acceptance is not established; Stage 2 and live play remain open.
>
> Evidence: `docs/decisions.md` · `<miss-verification-evidence>` · `<miss-privacy-evidence>`

**Evidence paths/placeholders to fill:** PLAN miss evidence `<miss-plan-evidence>`, README coverage/failure evidence `<miss-readme-evidence>`, and final privacy evidence `<miss-privacy-evidence>`, in addition to the fixed root-relative document paths above.

**Final privacy check:** manually review the exact PLAN, README, `docs/decisions.md`, and linked-evidence delta for complete sanitized disclosure of the miss, coverage, failures, and unrun stages. Reject root IDs, mapping tables, bundle contents or metadata values, restricted results, private paths, raw latch/per-trial JSON, and identifier mappings. Standard published anatomy labels are allowed; never retain a mapping back to restricted identifiers. Tick `<miss-privacy-check>` only after that review.

### Incomplete or early-return template

**Checkbox rule:** Leave Task 7 and all affected Stage 0 acceptance items unticked. **Task 7 remains open.** Do not convert missing confirmation, shuffles, or stages into measured misses, and do not convert default false booleans into measured failures. Do not infer a pass or a final miss from an early return.

**PLAN wording**

> **Task 7: INCOMPLETE — remains open.** Configured settings: <configured-settings>. Executed settings and coverage: <executed-settings-and-coverage>. Default false booleans are not measured failures; measured failures, if established: <measured-failures-or-not-established>. Missing or unrun confirmation, shuffles, and stages: <missing-confirmation-shuffles-stages>, which are not measured misses. Quiet profiles: <actual-quiet-seed-counts-and-extended-flags>; a three-seed profile is not 20-seed evidence, and 20-seed evidence requires actual 20-seed execution: <actual-20-seed-quiet-evidence>.
>
> - [ ] Task 7 (`docs/decisions.md`; `<incomplete-task7-evidence-path>`)
> - [ ] <affected-Stage-0-acceptance-item> (`<incomplete-stage0-evidence-path>`)
>
> **Early-return disposition:** <early-return-reason-and-required-follow-up>. No pass or final miss is inferred. Stage 2 and live play remain open.

**README wording**

> **Task 7 wiring tests: INCOMPLETE; Task 7 remains open.** Configured settings <configured-settings> differ from executed settings/coverage <executed-settings-and-coverage>. Default false booleans are not measured failures; measured failures <measured-failures-or-not-established>. Missing confirmation, shuffles, and stages <missing-confirmation-shuffles-stages> are unrun, not measured misses. Quiet profiles <actual-quiet-seed-counts-and-extended-flags>: three-seed profiles are not 20-seed evidence; actual 20-seed evidence is <actual-20-seed-quiet-evidence>. <early-return-note>. Stage 2 and live play remain open.
>
> Evidence: `docs/decisions.md` · `<incomplete-verification-evidence>` · `<incomplete-privacy-evidence>`

**Evidence paths/placeholders to fill:** PLAN partial-coverage evidence `<incomplete-plan-evidence>`, README configured/executed evidence `<incomplete-readme-evidence>`, and final privacy evidence `<incomplete-privacy-evidence>`, in addition to the fixed root-relative document paths above.

**Final privacy check:** manually review the exact PLAN, README, `docs/decisions.md`, and linked-evidence delta. Confirm that configured versus executed settings, default booleans versus measured failures, quiet-profile seed counts, and missing versus failed stages remain distinct and sanitized. Reject root IDs, mapping tables, bundle contents or metadata values, restricted results, private paths, raw latch/per-trial JSON, and identifier mappings. Standard published anatomy labels are allowed; never retain a mapping back to restricted identifiers. Tick `<incomplete-privacy-check>` only after that review.

### Preparation checks for this report

- Only `docs/tasks/47-task7-status-wording.md` was edited; no PLAN or README status was changed.
- The three templates are conditional; no outcome or current latch result is selected or inferred, and the fixed marks are unchanged.
- Scoped manual whitespace check: no trailing whitespace was added.
- Scoped manual privacy check: the addition contains placeholders and procedure only, with no root IDs, mapping tables, bundle contents or metadata values, restricted results, private paths, current/handover latch outputs, or identifier mappings.
- No tests, experiments, external bundle/cell files, current/handover latch outputs, external systems, background processes, staging, or commits were used. Task 7 and Stage 2 remain open.

### Post-review scoped manual checks

- Link mechanics: PASS. Manual review found no Markdown link destinations or placeholder Markdown links; checkbox syntax and all outcome/checkbox rules are unchanged. The root-relative paths `docs/decisions.md`, `docs/tasks/07-decisions.md`, `docs/tasks/41-latch-evaluation-guide.md`, and `docs/tasks/43-task7-landing-checklist.md` were manually confirmed present; the report-relative code-form mappings from `docs/tasks/` were manually checked.
- Whitespace: PASS. Manual review of the edited report found no trailing whitespace.
- Privacy: PASS. Manual review found only code-form paths/evidence placeholders and procedure; no root IDs, mapping tables, bundle contents or metadata values, restricted results, private paths, current/handover latch outputs, or identifier mappings were added.
