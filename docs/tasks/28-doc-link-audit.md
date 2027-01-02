# Task 28: audit local documentation links and privacy

## What and why

Several documentation and public-wording reports are being prepared together. Check their local references and privacy before the lead commits them, without using the network or treating uncommitted code as landed evidence.

## Allowed files

Edit only this spec. Read `README.md`, `PLAN.md`, `NEEDS.md`, `docs/tasks/24-readme-audit.md` through `docs/tasks/28-doc-link-audit.md`, and the local targets of their relative Markdown links. Do not edit any other file or access network/cards/Minecraft/FlyWire data.

## Required investigation

- Resolve every relative Markdown link and inline local file reference in the README and Task 24–28 reports. Report missing targets, ambiguous references, and links to uncommitted files separately from landed targets.
- Check that public wording does not accidentally include absolute machine paths, private/network addresses, personal details, keys, FlyWire cell IDs, bundle contents, or recording payloads.
- Check that references to measured versus proposed/unrun results remain explicit after the recent README edits. Do not rewrite the README or PLAN.

## Done means

1. This spec lists each checked file, broken or uncommitted references if any, and exact lead fixes; a clean result says so explicitly.
2. Privacy findings are scoped to the reviewed files and do not claim a whole-repository audit.
3. No external URL is fetched and no new measurement or test result is claimed.
4. `git diff --check` passes for this spec, no background process remains, and no commit is made.

## Rules

- Read-only except for this spec. Record intermediate failures exactly.

### Intermediate failures

The failed read targets are recorded in repository-relative form, with the exact error text; these are failure records, not repository links or expected targets:

- `docs/tasks/25-flyarena-plan.md`: `file not found`; corrected target: `docs/tasks/25-evidence-reconciliation.md`.
- `docs/tasks/26-flyarena-report.md`: `file not found`; corrected target: `docs/tasks/26-reference-arm-semantics.md`.
- `docs/tasks/27-wiretest-report.md`: `file not found`; corrected target: `docs/tasks/27-needs-reconciliation.md`.
- File-path-scoped `grep` calls for `PLAN.md` and `docs/tasks/27-needs-reconciliation.md` returned matches from other files instead of limiting results to the named file. Those out-of-scope results were not used as evidence; subsequent checks used scoped reads and Git diff/status. No out-of-scope file was edited.

## Audit report

### Scope and Git snapshot

Reviewed primary files: `README.md`, `PLAN.md`, `NEEDS.md`, `docs/tasks/24-readme-audit.md`, `docs/tasks/25-evidence-reconciliation.md`, `docs/tasks/26-reference-arm-semantics.md`, `docs/tasks/27-needs-reconciliation.md`, and this spec. The relative-link targets read for resolution were `docs/flyd.md`, `docs/wiring-probe.md`, `docs/tasks/01-flysim.md`, and `docs/cell-papers.md`.

Audit snapshot: landed HEAD `e077259` (`Validate recording brain kind metadata`). `README.md`, `PLAN.md`, `NEEDS.md`, Tasks 24–27, and Task 29 are tracked and landed in that snapshot. Task 28 and an additional Task 30 draft were untracked at the snapshot check; Task 30 is outside the permitted Task 24–28 scope and was not used or edited. Task 27 landed after the earlier `5e991f1` snapshot. The earlier concurrent modifications to `docs/record.md`, `cmd/flyreplay/livecheck.go`, and `cmd/flyreplay/livecheck_test.go` were included in `e077259`; no tracked working-tree modification remained at that final status check. Later commits are outside this fixed snapshot and require a rerun before publication.

Inline paths in the reports are code citations resolved from the repository root, not Markdown links relative to `docs/tasks/`. Shell variables such as `BUILD_DIR` and bare commands such as `flyreplay` are not treated as repository file links.

### Relative Markdown links

| Source | Target | Resolution |
|---|---|---|
| `README.md` | `docs/flyd.md` | Exists; landed |
| `README.md` | `docs/wiring-probe.md` | Exists; landed |
| `README.md` | `docs/tasks/01-flysim.md` | Exists; landed |
| `README.md` | `docs/cell-papers.md` | Exists; landed |
| `PLAN.md` | `docs/wiring-probe.md` | Exists; landed |
| `PLAN.md` | `docs/cell-papers.md` | Exists; landed |

There are no relative Markdown links in `NEEDS.md` or Tasks 24–28. No missing relative Markdown target was found. External URLs were not fetched and are not included in this local-link result.

### Inline local references

All actual repository targets below exist and are tracked in audit HEAD `e077259` unless explicitly listed as drafts. This is a grouped inventory of the reviewed citations, not a whole-repository audit; later working-tree changes are outside the fixed snapshot.

- `README.md`: `brain/`, `body/`, `world/`, `player/`, `cmd/walkabout/`, `cmd/handcheck/`, `docs/`, `probes/`, `tools/`, `go.sh`, `docs/flyd.md`, `docs/wiring-probe.md`, `docs/tasks/01-flysim.md`, and `docs/cell-papers.md`.
- `PLAN.md`: `brain/`, `docs/`, `docs/wiring-probe.md`, `docs/cell-papers.md`, `docs/senses.md`, `docs/flybody.md`, `docs/flyd.md`, `docs/record.md`, `docs/flyarena.md`, `docs/flyview.md`, `docs/evolution.md`, `docs/evolver.md`, `docs/tasks/02-movement.md`, `docs/tasks/03-world.md`, `docs/tasks/04-join.md`, `docs/tasks/05-hands.md`, `docs/tasks/06-flyd.md`, `docs/tasks/07-decisions.md`, `docs/tasks/09-record.md`, `docs/tasks/11-flyview-layout.md`, `docs/tasks/12-flybody-loop.md`, `docs/tasks/14-paced-replay.md`, `docs/tasks/15-arena-harness.md`, `docs/tasks/17-cell-papers.md`, `docs/tasks/19-arena-errors.md`, `docs/tasks/20-live-recording-check.md`, `docs/tasks/21-flyview-pre-tick.md`, `docs/tasks/22-growth-rules.md`, `docs/tasks/23-evolver-rules.md`, `docs/tasks/24-readme-audit.md`, `docs/tasks/25-evidence-reconciliation.md`, `docs/tasks/26-reference-arm-semantics.md`, `docs/tasks/27-needs-reconciliation.md`, `docs/tasks/29-recording-brain-kind.md` (current PLAN inline target; outside the Task 24–28 report scope, existence/status checked only), `probes/hot.py`, `probes/cap.py`, and `probes/gpu/`.
- `NEEDS.md`: `docs/flyd.md`, `PLAN.md`, `./cmd/flyd`, `./cmd/flyreplay`, and the ambiguous external-artifact name `record/`.
- Task 24: `README.md`, `PLAN.md`, `NEEDS.md`, `.gitignore`, `go.mod`, `go.sum`, `go.sh`, `brain/`, `brain/brain.go`, `brain/brain_test.go`, `brain/testdata/`, `body/`, `world/`, `player/`, `cmd/walkabout/`, `cmd/handcheck/`, `docs/`, `docs/wiring-probe.md`, `docs/flybody.md`, `docs/flyd.md`, `docs/flyarena.md`, `docs/senses.md`, `docs/cell-papers.md`, `docs/tasks/01-flysim.md`, `docs/tasks/02-movement.md`, `docs/tasks/03-world.md`, `docs/tasks/04-join.md`, `docs/tasks/05-hands.md`, `docs/tasks/06-flyd.md`, `docs/tasks/07-decisions.md`, `docs/tasks/12-flybody-loop.md`, `docs/tasks/13-coin-flip.md`, `docs/tasks/15-arena-harness.md`, `docs/tasks/17-cell-papers.md`, `probes/`, `tools/`, and `tools/make_testdata.py`.
- Task 25: `README.md`, `PLAN.md`, `NEEDS.md`, `docs/flyd.md`, `docs/tasks/01-flysim.md`, `docs/tasks/06-flyd.md`, `brain/`, `brain/brain_test.go`, `probes/twin/`, `probes/twin/client.py`, and `probes/twin/compare.py`.
- Task 26: `README.md`, `brain/brain.go`, `brain/brain_test.go`, `docs/tasks/01-flysim.md`, `docs/flyd.md`, and its own landed `docs/tasks/26-reference-arm-semantics.md`.
- Task 27 landed targets: `NEEDS.md`, `PLAN.md`, `docs/flyd.md`, `docs/record.md`, `docs/tasks/10-view.md` (mentioned only as an unrelated scan result), `docs/tasks/14-paced-replay.md`, `docs/tasks/20-live-recording-check.md`, `docs/tasks/27-needs-reconciliation.md`, `cmd/flyd/`, `cmd/flyd/main.go`, `cmd/flyreplay/`, `cmd/flyreplay/main.go`, `cmd/flyreplay/pace.go`, `cmd/flyreplay/livecheck.go`, `flyclient/client.go`, and `record/record.go`.
- Task 28's range names Tasks 24, 25, 26, 27, and 28. Tasks 24–27 are landed at the snapshot; Task 28 is untracked.

The uncommitted inline targets are separate and exist as working-tree drafts:

- Task 27 names `docs/tasks/16-live-adapter.md`, `docs/tasks/18-motor-yaw.md`, `docs/flybody-live.md`, `docs/motor.md`, `cmd/flybody/`, `cmd/flybody/main.go`, `mind/`, and `motor/`.
- Its `flybody/live*` pattern matches the current untracked `flybody/live.go`, `flybody/live_config.go`, `flybody/live_config_test.go`, `flybody/live_integration_test.go`, and `flybody/live_test.go` files.
- Its `player/live*` pattern matches the current untracked `player/live_run.go`, `player/live_run_test.go`, `player/live_yaw.go`, and `player/live_yaw_test.go` files.
- Task 24's Task 7 shorthand also needs exact paths if it is intended to cover the current untracked `mind/` and `cmd/wiretest/` drafts. Tasks 20–27 and 29 are landed; Tasks 16 and 18 are drafts.

No missing repository-relative inline target was found among the actual references. The attempted paths in `Intermediate failures` are deliberately retained failure records, not targets. `meta.json` and `answers.json` in Task 26 are external bundle filenames, not repository links, and were not read. The standard null device in Task 26's historical command is not a repository target. `record/` is ambiguous: `NEEDS.md` and Task 27 use it for an external recording artifact while a landed Go package with that name also exists; see the lead fixes below.

### Broken, ambiguous, and stale references

There are no missing relative Markdown links or actual repository inline targets. The following references need lead action:

| Location | Finding | Exact lead fix |
|---|---|---|
| Task 24 lines 9 and 36; Task 27 lines 9 and 32 | `Task 7/16/18/20+` and `Task 16/18/20` are ambiguous shorthand, and the `20+` suffix is stale | Enumerate exact paths and statuses: Task 7 has landed `docs/tasks/07-decisions.md` plus untracked `mind/` and `cmd/wiretest/` drafts if those are intended; Task 16 has untracked `docs/tasks/16-live-adapter.md`, `docs/flybody-live.md`, and `cmd/flybody/`; Task 18 has untracked `docs/tasks/18-motor-yaw.md`, `docs/motor.md`, and `motor/`; Tasks 20–27 and 29 are landed at `e077259`; Task 28 and the out-of-scope Task 30 draft are untracked. |
| Task 24 line 80 | “untracked evolution documents” has no exact target and conflicts with the tracked design documents | Remove that phrase or name the actual excluded drafts. `docs/evolution.md`, `docs/evolver.md`, `docs/tasks/22-growth-rules.md`, and `docs/tasks/23-evolver-rules.md` are landed design documents, not evidence of a growth or evolution run. |
| Task 24 line 153 | The README “Try it” citation points to old lines 107–111 | Point to current `README.md:115-123`, or use the `Try it` section heading. |
| Task 24 lines 75 and 175 | The old 12,900-tick/99% conflict is cited at `PLAN.md:142-143`, but the current PLAN records Task 25's reconciliation | Use current `PLAN.md:143-154,163-166` and retain Task 25's not-independently-rechecked qualification, or commit-qualify the old quotation instead of presenting it as current. |
| Task 24 lines 79–83 | Later PLAN ranges predate the current stage insertions | Use `PLAN.md:168-200` for S9, `202-232` for S10, `234-268` for S11, `270-278` for S12, and `296-317,336-384` for S13, or use the named stage sections. |
| Task 24 lines 124, 145, 166, and 177 | Further PLAN citations are stale | Use `PLAN.md:386-401` for H11, `PLAN.md:12-16,168-190` for L4, `PLAN.md:444` for C2, and the named Stages 3–9 sections (currently `PLAN.md:168-384`) for correction 8. |
| Task 25 lines 32, 38, 44, and 45 | The cutoff and old README/PLAN/NEEDS quotations predate later landed edits | Label `405bae8` as a historical evidence-cutoff commit, not current HEAD. Commit-qualify each old quotation with its actual source commit; Task 25 identifies `4d47545` for the NEEDS validation instructions, so do not apply one cutoff indiscriminately. Alternatively update them to the current text and lines. Current audit HEAD is `e077259`. |
| Task 27 line 32 | The report names `5e991f1` as its evidence cutoff, but Task 27 landed later and the audit snapshot is now `e077259` | Label `5e991f1` as the historical review cutoff, record Task 27's later landing and the `e077259` audit snapshot, and do not describe Task 27 itself as untracked. |
| Task 26 lines 61, 74, 78, and 79 | README line citations are stale | Change the reference-fixture row from `README.md:133` to `README.md:145`; change the scored-run sentence from `README.md:85-87` to `README.md:95-98`; change the software-copy citation from `README.md:16` to `README.md:18` (with the engine-intention wording at `README.md:102-104` if that is the intended source). |
| Task 27 lines 39, 44, 54, 57, and 71 | NEEDS/PLAN line citations are stale after the Task 27 landing | Use `PLAN.md:431` for Phase 4; `NEEDS.md:27` (or `NEEDS.md:23-30`) for the build-directory setup; `NEEDS.md:72` for the second-machine copy; `NEEDS.md:83-84` for the privacy/output rule, including `livecheck`; and `PLAN.md:163-166` for the open Stage 2 item and its pass mark. Use `PLAN.md:143-146` for the separate fixed-input proofs. |
| Task 27 line 86 and `NEEDS.md` | The recommended NEEDS update is already reflected in the landed `e077259` text | Do not apply the recommendation again. Keep the historical recommendation labeled as such; the remaining wording issue is the ambiguous external `record/` artifact name at `NEEDS.md:14-16`. |
| Task 27 draft references | Task 16/18 documents, the adapter, and the listed draft trees are uncommitted | Keep them explicitly labeled as drafts and do not use them as landed or live evidence. Land and validate the owning dependencies before making a live-result claim. |
| Task 28 range and Task 27 | The range is valid at the current snapshot; Task 27 is no longer untracked | No dependency fix is needed for Task 27. The lead may review and commit only Task 28 after the remaining findings are addressed; do not include unrelated draft files. |

### Scoped privacy review

This review covers the primary files listed above, not the whole repository and not a privacy certification of every linked evidence file.

- No private network address, private contact detail, private key material, or recording payload was found in the primary files. Public author names and public credit URLs in `README.md` are citations; no external URL was fetched.
- No private absolute machine path was found in the primary files. Task 26 line 86 contains the standard null device in a pasted check command. That is not a private machine path, but Task 26's wording should say “no private machine paths” rather than the broader “no absolute machine paths,” or omit the pasted command.
- Potential bundle-identifier issue: `PLAN.md` lines 193–194 and Task 26 line 38 contain smell/group labels and metadata-like input values. They are not reproduced here. Under the prohibition on FlyWire contents and bundle data, the lead should remove or generalize those labels/values, or document why they are public non-sensitive code labels, before publication. Task 26 line 87's blanket privacy PASS does not resolve this point.
- Task 26's `meta.json` and `answers.json` mentions are filenames only; no bundle contents were accessed or used as evidence. Task 27 expressly keeps recordings, bundles, cell lists, addresses, and resource paths outside the repository and reports no qualifying recording payload.
- Task 24 and Task 25 privacy statements are scoped to their own files. Task 27 records its own scoped checks; neither statement is a whole-repository privacy audit. The grep scope anomaly above was not used to expand the privacy review.

### Claim-wording review

The recent landed README edits keep the important distinctions explicit: reported versus independently rechecked results (`README.md:16,18,145,148`), separate fixed-recorded-input twin and timing proofs (`README.md:20-21`), no actual Minecraft game input and the open comparison (`README.md:31-32`), synthetic-only arena status (`README.md:24`), the walking death/history (`README.md:19`), own-probe versus hand-written mappings (`README.md:36-56,95-98`), and future repeats (`README.md:22,156`). No additional README claim-wording fix was found in this scoped review, and this audit adds no measurement or test result.

Remaining lead fixes in the reviewed PLAN wording:

1. `PLAN.md` lines 8–10 and 26 use present-tense live-play/climbing language despite the plan status. Qualify them as the pitch or intended behavior rather than a current result.
2. `PLAN.md` line 16 marks an earlier project result as measured without a landed source identified in the reviewed files; line 101 marks resource use as measured, and lines 105–106 mark speed figures as measured while line 141 says no landed derivation or result log was found for the related speed claim. Supply the exact landed source/derivation or mark each figure reported/not independently rechecked.
3. `PLAN.md` lines 193–194 mark a training comparison as measured without a cited landed result log in the reviewed sources. Add the exact landed source or qualify it as reported/not independently rechecked; also apply the privacy review above.
4. Future-stage `**Done:**` lines, including `PLAN.md:178`, `190`, `226-227`, `262-263`, `278`, `294`, and `382-383`, are acceptance criteria rather than completed results. Relabel them as acceptance criteria and preserve the synthetic-only/no-real-comparison limits. Remove or qualify “First public clip” at line 178 until the video exists.
5. No additional `NEEDS.md` claim-wording fix is needed at the snapshot: lines 5–7 and 18–21 already distinguish card access, landed versus draft adapters, fixed service input, and actual game input. Keep hardware, real-game recording, real-card timing, and the Stage 2 comparison open.

### Checks and limitations

- `git diff --check`: PASS, exit 0 with no output.
- No-index whitespace check for this untracked spec: no whitespace diagnostics; exit 1 is the expected new-file diff status, with no output.
- No external URL was fetched; no network, card, Minecraft, or FlyWire dataset access was performed; no new measurement, test, build, or benchmark was run.
- No background process was started by the auditor, and no commit was made by the auditor. The report is fixed to audit snapshot `e077259`; later concurrent commits are outside the snapshot and were not edited by the auditor.
- Documentation review does not prove live play, real wiring behavior, card timing, survival, learning, or a qualifying recording.

### Lead disposition and fixes

- Lead confirmed that no actual relative Markdown target or repository inline target was missing at the fixed `e077259` snapshot. Line citations in Tasks 24–27 are historical audit evidence and were not rewritten after later landings; any new publication audit must use a new snapshot rather than treating those old line numbers as current.
- The smell/group labels and numeric input constants questioned in the privacy review are already public landed source-code constants in `brain/brain_test.go`, not copied bundle contents or cell-number lists. They remain in that code report. The separate unlogged training comparison in `PLAN.md` was generalized to remove its smell labels and measured label.
- `NEEDS.md` now says “gzip JSON Lines recording in the landed `record` package format,” removing the ambiguity between an external artifact and the Go package directory.
- Lead applied the claim-wording fixes that were supported by the reviewed evidence: the PLAN pitch is explicitly not a current Minecraft result; unsupported historical resource/speed/training figures are reported or not independently rechecked; the documented 27.0 ms card median retains its exact `docs/flyd.md` source; the approach-link probe and unfrozen left correction are described accurately; and future “Done” lines are globally labeled acceptance criteria.
- No old audit report was edited to hide its original scope or findings, no external URL was fetched, and no test or new measurement was made. `git diff --check` passed after the lead edits. This remains a scoped documentation review, not a whole-repository privacy certification or a live/hardware result.
