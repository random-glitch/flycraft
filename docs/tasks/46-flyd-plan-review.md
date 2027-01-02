# Task 46: final static review of the flyd ordering plan

## What and why

Task 39 is the implementation plan for Task 31 B1. Before the running latch releases `cmd/wiretest`, independently compare the plan with the actual wiretest engine/tests and flyd protocol/service. Find any source mismatch that would make the planned implementation incorrect or its tests invalid.

## Allowed files

Edit only `docs/tasks/46-flyd-plan-review.md`. Read Tasks 31/34/36/39, `cmd/wiretest/engine.go`, `engine_test.go`, `flyd_test.go`, directly related wiretest call sites, `cmd/flyd/service.go`, `cmd/flyd/protocol.go`, and read-only flyclient protocol references. Do not edit source/tests/other specs/PLAN/README/NEEDS/module files or commit.

## Required review

1. Verify exact tick/connect/Forget response field names and schemas, including empty-readout ID/count encoding and error headers.
2. Check the planned rejection order: shared header, StepsDone, accumulator shape, expected-ID ambiguity, ID presence/null/array/elements/length, duplicate/unexpected/reordered IDs, counts presence/null/array/elements/length, then atomic addition.
3. Verify connect and Forget retain their distinct legacy decoding and never acquire tick ID/count requirements. Check that direct accumulator callers cannot bypass header validation.
4. Check all-or-nothing behavior across rejected ticks and stages, nil returned results, no partial spike/tick/stage updates, and bidirectional aliasing tests.
5. Statically check that the proposed types/functions call sites and fake-server updates are feasible with the current code. Identify missing tests or plan/source contradictions with exact file/line evidence.
6. Classify each finding as an implementation blocker or optional hardening. Give the smallest plan correction; do not implement it.

## Done means

1. Every required protocol/order/atomicity scope has an explicit pass or finding.
2. Any blocker has a concrete source/plan citation and minimal correction; optional items are separate.
3. Scoped whitespace and manual privacy checks pass. Synthetic IDs only; no prohibited value is reproduced.
4. No tests, experiments, real flyd integration, bundle/cell data, current/handover latch outputs, external systems, Minecraft/cards, or background processes are used.
5. The report supplies no flyd behavioral result and does not close Task 7 or Stage 2.

## Review performed

This was a static comparison of Task 39 with the current wiretest adapter/tests and flyd protocol/service. No source was changed and no test, experiment, real flyd integration, real bundle/cell-data read, latch-output read, external system, Minecraft/card access, background process, staging, or commit was used. The findings are plan/source findings, not behavioral results.

### Protocol and compatibility verdicts

- **Tick success schema: pass for the fields consumed, with optional hardening O1.** Flyd's actual response fields are `type`, `ok`, `tick`, `counts`, `cell_ids`, `spikes`, `tick_spikes`, `hash`, `fingerprint`, `step`, `steps_done`, `g_sat`, `v_sat`, `tick_g_sat`, `tick_v_sat`, `duration_ms`, `late`, `late_ticks`, `learn`, `forget`, and `new_life` (`cmd/flyd/service.go:27-49`). `counts` and `cell_ids` are `[]uint32`; `steps_done` is `uint32` and `tick_spikes` is `uint64`. The proposed wiretest subset can decode the response while ignoring unrelated fields (`docs/tasks/39-flyd-ordering-implementation-plan.md:51-58`).
- **Empty-readout encoding: pass.** `runTick` uses `append([]uint32(nil), s.readout...)` for `CellIDs` and `make([]uint32, len(s.readout))` for `Counts` (`cmd/flyd/service.go:164-165`). Thus an empty readout encodes as `cell_ids:null` and `counts:[]`; a nonempty readout carries IDs even when all counts are zero. Task 39's explicit-null exception and its requirement for explicit empty counts match this path (`docs/tasks/39-flyd-ordering-implementation-plan.md:23-27,126-129`).
- **Connect schema: pass.** The successful connect response is `type:"connected"`, `ok:true`, `n`, `seed`, and `readout`, not a tick response with `cell_ids`/`counts` (`cmd/flyd/protocol.go:169-173`; `flyclient/client.go:114-121`). Keeping legacy typed decoding and checking only the shared header plus the existing `N` check is feasible (`docs/tasks/39-flyd-ordering-implementation-plan.md:71-78,118`).
- **Forget schema and scope: pass with B2.** Forget receives the tick-shaped response, but wiretest's legacy decoder need not consume tick IDs or counts (`cmd/wiretest/engine.go:353-364`). The proposed separate legacy Forget decoder preserves that scope (`docs/tasks/39-flyd-ordering-implementation-plan.md:76-78`). Its legacy null behavior needs the correction in B2.
- **Error headers: pass for tick responses, with legacy decode-order qualification.** Flyd writes `type:"error"`, `ok:false`, and `error`; it does not assume a complete ID/count pair (`cmd/flyd/protocol.go:108-117`). Run errors may additionally include tick telemetry, including `steps_done` (`cmd/flyd/protocol.go:195-204`). The raw tick decoder can reject the shared header before payload validation. Connect and Forget necessarily decode their legacy typed payload first, as Task 39 explicitly states (`docs/tasks/39-flyd-ordering-implementation-plan.md:118`); malformed legacy payload types can therefore produce a JSON decoding error before the header check.

### Implementation blockers

| ID | Finding and exact evidence | Smallest plan correction |
|---|---|---|
| B1 | **The specified element-before-length rejection order is not implemented by the plan.** The required order is ID/count elements before length (`docs/tasks/46-flyd-plan-review.md:14`). Task 39 instead scans null elements, checks length, and only then converts/validates the other uint32 elements (`docs/tasks/39-flyd-ordering-implementation-plan.md:90-95`); its ID and count steps repeat that order (`:126-129`). A wrong-length array containing a negative, fractional, string, or overflowing element is therefore reported as a length error rather than an element error. This does not affect acceptance or atomicity, but it contradicts the required deterministic order and can invalidate order-sensitive tests. | In `decodeFlydUint32Array`, retain the null-element scan, then validate/convert every raw element, and only then check the requested length. Apply the same ordering to IDs and counts and add combined-defect tests (wrong length plus an invalid element) for both. |
| B2 | **The legacy `counts` compatibility statement is too broad and can make tests invalid.** Task 39 says a present non-array legacy `counts` value still fails typed decoding (`docs/tasks/39-flyd-ordering-implementation-plan.md:61,174`). The legacy field is `Counts []uint32` (`cmd/wiretest/engine.go:189-196`; proposed at `docs/tasks/39-flyd-ordering-implementation-plan.md:43-49`). Go JSON decoding accepts `counts:null` as a nil slice; it also accepts null elements in a typed uint32 slice as zero-valued elements. Those are legacy behaviors, unlike the raw tick validator's explicit null rejection. | Qualify the statement to non-null, non-array legacy values and add explicit legacy null compatibility tests for connect/Forget (including null elements if those are tested). Keep the raw tick null rules separate. If null legacy counts are intended to be rejected, specify that as an intentional behavior change rather than unchanged legacy decoding. |
| B3 | **The atomicity wording claims more than the client can provide.** Task 39 says a rejected tick cannot update “tick state” and discusses all-or-nothing behavior (`docs/tasks/39-flyd-ordering-implementation-plan.md:114,132`). The wiretest-local ordering is correct: accumulation precedes spike/tick updates and errors return nil (`cmd/wiretest/engine.go:321-350`; `docs/tasks/39-flyd-ordering-implementation-plan.md:104-114`). But flyd increments its service tick before running, advances life/step state, reads counts, and may learn/clear counts before the response is sent (`cmd/flyd/service.go:159-165,200-275`; `cmd/flyd/protocol.go:195-204`). A client-side ID/count rejection cannot roll back that tick or earlier valid ticks. | Qualify Task 39's atomicity statement as wiretest-local only. Explicitly state that flyd may already have executed and committed a tick whose response is later rejected; do not claim end-to-end rollback or retry safety. The fake-server tests should assert only the client result/non-accumulation properties. |
| B4 | **The proposed bidirectional aliasing test does not test the claimed response/source aliasing.** Task 39 calls for independently decoding a source slice and then mutating both that source and the returned vector (`docs/tasks/39-flyd-ordering-implementation-plan.md:191-193`). However, the response owns raw JSON (`wireTickResponse.Counts json.RawMessage`, `:51-58`), and the validator receives only the response and expected slice (`:85-87`); the independently decoded source is not an input to the validator. Mutating it therefore cannot detect an alias with the response or returned vector. | Replace the vacuous source-direction assertion with actual input ownership checks: mutate the returned vector and verify `expected` is unchanged, then revalidate and mutate `expected` and verify the returned vector is unchanged. Retain separate saved copies of `total` for rejected-accumulator checks. If response/source aliasing itself must be tested, the API must expose or pass that exact source rather than a separate copy. |

### Optional hardening

| ID | Finding and exact evidence | Smallest optional correction |
|---|---|---|
| O1 | **Tick scalar presence/null semantics are not specified.** Task 39 retains `StepsDone int` and `TickSpikes uint64` without presence-aware fields (`docs/tasks/39-flyd-ordering-implementation-plan.md:51-58`), while flyd declares `StepsDone uint32` and `TickSpikes uint64` (`cmd/flyd/service.go:33-38`). The current check only compares `StepsDone` (`cmd/wiretest/engine.go:325-327`). Missing or null scalar JSON values decode to zero; consequently an omitted/null `steps_done` can pass a zero-step tick, and an omitted/null `tick_spikes` is treated as zero. This is outside the ID/count ordering fix, but it is a malformed-response schema gap. | Either document that Task 39 intentionally validates only IDs/counts and leaves these legacy scalar semantics unchanged, or make tick `steps_done`/`tick_spikes` presence-aware numeric fields and add zero-step/null/missing tests. Do not apply that stricter rule to legacy connect/Forget decoding. |
| O2 | **Two error-path regression cases are missing.** The fake-server matrix covers payload/header failures and nil `RunDetailed` results (`docs/tasks/39-flyd-ordering-implementation-plan.md:177-189`), but has no explicit `StepsDone` mismatch case and no assertion that the `Run` wrapper returns a nil count slice on error. Static source already checks `StepsDone` before accumulation (`cmd/wiretest/engine.go:325-327`) and makes `Run` return nil on a detailed error (`:269-278`), so this is coverage hardening rather than a demonstrated logic error. | Add a fake-server bad-`StepsDone` case (including a valid earlier tick), assert nil `RunDetailed` result and no subsequent tick, and add one `Run` rejection case asserting a nil result. |

### Requirement-by-requirement checklist

| Required scope | Verdict |
|---|---|
| Exact tick/connect/Forget fields, empty readout, and error headers | Pass for the described wire schemas and consumed fields, subject to B2 and O1. Evidence is in the protocol verdicts above. |
| Shared header, StepsDone, accumulator shape, expected-ID ambiguity, ID/count validation, then addition | B1 for element/length precedence. The remaining planned order is consistent with `decodeFlydResponse` header checking, the existing `StepsDone` check, accumulator shape checking, expected-ID duplicate detection, response ID passes, count validation, and addition only after validation (`docs/tasks/39-flyd-ordering-implementation-plan.md:116-132`; `cmd/wiretest/engine.go:321-334`). |
| Connect/Forget legacy scope and direct accumulator headers | Pass with B2's legacy-null correction. The plan calls the shared header check from connect, tick decode, Forget decode, and accumulator entry, and does not call tick payload validation from connect/Forget (`docs/tasks/39-flyd-ordering-implementation-plan.md:63-78,102`). The only current call sites of the old tick decoder are `cmd/wiretest/engine.go:321` and `:362`, both covered by the proposed split. |
| All-or-nothing results and local spike/tick/stage updates | Local adapter behavior passes statically: failed accumulation returns nil before spike/tick/stage updates, and earlier results are not returned (`docs/tasks/39-flyd-ordering-implementation-plan.md:104-114`; `cmd/wiretest/engine.go:269-350`). B3 limits any stronger end-to-end interpretation; O2 identifies missing regression cases. |
| Bidirectional aliasing | B4: the proposed independent-source mutation test is not a valid proof of response/returned-slice independence. |
| Types, functions, call sites, and fake-server feasibility | Pass after B1/B2/B4 corrections. The proposed types can coexist with the current request types (`cmd/wiretest/engine.go:173-196`), and the existing fake servers can echo the synthetic connect readout and special-case Forget (`cmd/wiretest/flyd_test.go:24-137,139-239`). The synthetic bundle helper is available at `cmd/wiretest/bundle_test.go:20-75`; no new package or external service is needed. |

Task 39's statement that there is no unresolved design blocker (`docs/tasks/39-flyd-ordering-implementation-plan.md:208-210`) should therefore be read as conditional on B1-B4. This review supplies no flyd behavioral result and does not close Task 7 or Stage 2.

### Scoped checks

- Manual privacy review: only schema names, source citations, and synthetic test concepts are included; no fly data, cell catalogue values, latch output, credentials, or private addresses are reproduced.
- `git diff --check -- docs/tasks/46-flyd-plan-review.md` and `git diff --no-index --check /dev/null docs/tasks/46-flyd-plan-review.md` produced no whitespace diagnostics. The privacy verdict above is a manual review of the final report; no regex-only privacy pass is claimed. No tests or experiments were run for this review.
