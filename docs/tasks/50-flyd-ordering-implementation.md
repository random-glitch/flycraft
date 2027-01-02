# Task 50: implement fail-closed flyd tick response ordering

## Status and authorization

Preparation only. The running sim latch still owns `cmd/wiretest`; no source or test edit is authorized until the lead confirms that the latch worker/process has finished and sends an explicit implementation authorization. This document does not authorize real flyd integration, accept any flyd result, close Task 7, or close Stage 2.

## Governing plan

Implement `docs/tasks/49-flyd-ordering-revised-plan.md`, which supersedes Task 39 on B1-B4. Incorporate Task 46 and the lead dispositions recorded in Task 49:

- Raw ID/count arrays reject presence/null/array defects, then null elements, then invalid uint32 elements, then length. Combined-defect tests must prove element-before-length precedence.
- Connect/Forget retain legacy typed decoding, including legacy null counts/null elements. Raw tick null rules remain strict.
- Atomicity is wiretest-local only. A rejected response adds no local counts/spikes/tick/stage state and returns no partial result. Flyd may already have committed the server tick; there is no rollback or retry safety.
- Ownership tests mutate actual returned/expected slices in both directions; do not use an unrelated independent source.
- Add the valid-earlier-tick `StepsDone` mismatch/no-subsequent-tick test and a `Run` nil-result rejection test.
- O1 scalar presence/null validation is explicitly deferred. Do not silently broaden scalar or connect/Forget schema behavior.

## Future allowed files after explicit authorization

Edit only:

- `cmd/wiretest/engine.go`
- `cmd/wiretest/engine_test.go`
- `cmd/wiretest/flyd_test.go`
- `docs/tasks/50-flyd-ordering-implementation.md` (this spec/result report)

No new source/test file, other package, other task document, PLAN/README/NEEDS, module file, or active-worker file may be edited. Do not commit.

## Done means after authorization

1. Every Task 49 requirement and test-matrix row is implemented with synthetic fixtures only; existing normal fake ticks carry matching `cell_ids` and counts, while Forget retains legacy decoding.
2. Run and report exactly:
   - `gofmt -w cmd/wiretest/engine.go cmd/wiretest/engine_test.go cmd/wiretest/flyd_test.go`
   - `env -u FLYCRAFT_BUNDLE go test -count=1 ./cmd/wiretest`
   - `env -u FLYCRAFT_BUNDLE go test -race -count=1 ./cmd/wiretest`
   - `env -u FLYCRAFT_BUNDLE go vet ./cmd/wiretest`
3. Run scoped tracked/untracked whitespace checks and manually review the complete diff for private data. Report every failure exactly; do not weaken a test or rejection rule to obtain a pass.
4. Append actual changed-file, test, formatting, whitespace, and privacy results to this report. Distinguish client-local atomicity from server execution and state that no real flyd/card integration or behavioral flyd result was run.
5. Use no bundle/cell data, latch output, external system, real flyd integration, Minecraft/card, or background process. Leave no stray process.

## Implementation result template

- Authorization received: <lead message/time and confirmed latch release>.
- Files changed: <exact paths>.
- Requirements implemented: <B1-B4/O2 and remaining Task 49 scope>.
- Tests/vet/gofmt/whitespace: <exact commands and observed results, including failures>.
- Privacy review: <manual staged/unstaged diff result; no regex-only claim>.
- Limits: <O1 deferred; wiretest-local atomicity only; no rollback/retry safety; no real flyd/card result; Task 7/Stage 2 open>.

## Implementation handoff checklist (not authorization)

After the sim latch is released and the lead gives separate explicit implementation authorization, use this checklist:

- [ ] **Error categories:** every rejection test must assert category-specific error substrings, not merely `err != nil` or an unspecified exact sentence. Identify the relevant field and presence/null/array category for omitted/non-array/null fields; use `null element` for null elements, `uint32 element` for negative/overflowing/fractional/string/other invalid elements, `length` for wrong length with otherwise valid elements, `duplicate` for repeated IDs, `unexpected` for IDs outside `expected`, and `reordered` for valid IDs in wrong slots. Surrounding error wording may vary. For combined wrong-length plus invalid/null-element fixtures for both IDs and counts, assert the element category rather than length; null scanning precedes uint32 conversion, and conversion precedes length checking.
- [ ] **Legacy nulls:** cover Connect and Forget separately. Accept legacy `counts:null` with nil-slice semantics and `counts:[null,2]` with the null element decoded as zero; assert present, non-null, non-array legacy counts fail typed JSON decoding before the success path. These exceptions never apply to raw ticks. Raw null counts/elements are rejected, omitted IDs are always rejected, and null IDs are rejected for nonempty expected readouts; only explicit empty-readout `cell_ids:null` with explicit `counts:[]` is accepted.
- [ ] **Local-only atomicity:** for every rejected accumulator call, compare `total` with a separate saved copy, including empty-readout and shape-mismatch cases. After a valid first response, a rejected large-count response must preserve the post-first total. `RunDetailed` and `Run` must return nil results on rejection, with no rejected-tick spike/tick/stage update. The valid-earlier-tick `StepsDone` mismatch case must record exactly the valid and mismatched ticks, with no subsequent tick. Fake servers assert client behavior and recorded requests only: flyd may already have committed the server tick, so no rollback, retry safety, or end-to-end atomicity is claimed.
- [ ] **Ownership:** with a fresh valid response and fresh `expected`, mutate the returned vector and verify `expected` is unchanged; revalidate, save the returned vector, mutate `expected`, and verify the returned vector is unchanged. Keep separate saved copies of `total` for rejected calls and verify the exact sum after a successful second call. Do not use an unrelated independent source.
- [ ] **Required report evidence:** record exact changed paths; B1–B4/O2 and remaining Task 49 scope; exact observed results for the scoped gofmt, normal test, race test, and vet commands; scoped tracked/untracked whitespace checks; and a manual review of the complete diff for private data, not a regex-only claim. Report every failure exactly. State that O1 is deferred, atomicity is wiretest-local only, there is no rollback/retry safety, no real flyd/card integration or behavioral flyd result was run, and Task 7/Stage 2 remain open.
- [ ] **File exclusions:** after authorization edit only `cmd/wiretest/engine.go`, `cmd/wiretest/engine_test.go`, `cmd/wiretest/flyd_test.go`, and this document. No new files. All other files are excluded/read-only, including `cmd/wiretest/bundle_test.go`, `cmd/flyd/service.go`, `cmd/flyd/protocol.go`, `flyclient/client.go`, `mind/mind.go`, `PLAN.md`, `README.md`, `NEEDS.md`, `go.mod`, Tasks 46/49, and other task documents. Do not commit.

## Lead preparation review

- The handoff is complete and consistent with Task 49. The lead changed error assertions to require category-specific substrings while allowing surrounding wording to vary; no exact error sentence is left as an implementation design decision.
- This commit records preparation only. The remaining blocker is confirmed latch/process release plus a separate explicit lead implementation authorization. No source/test edit, test run, experiment, real flyd integration, bundle/cell-data read, latch-output read, or external-system access was performed.
