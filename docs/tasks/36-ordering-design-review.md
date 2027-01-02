# Task 36: review the flyd ordering-fix design

## What and why

Task 34 designed a fail-closed fix for Task 31 B1 but did not implement it. Review that design before code is written after the sim latch releases `cmd/wiretest`.

## Allowed files

Edit only `docs/tasks/36-ordering-design-review.md`. Read Task 31, Task 34, `cmd/wiretest/engine.go` and tests, `cmd/flyd/service.go`, `flyclient/client.go`, and `mind/mind.go`. Do not edit source or other files and do not commit.

## Required investigation

- Verify the response-schema and empty-readout claims against the actual structs and encoding paths.
- Check that the proposed validation rejects missing, null, duplicate, unexpected, reordered, and length-mismatched IDs/counts without partial accumulation or positional fallback.
- Assess whether rejecting reordered responses is the minimal unambiguous contract and whether explicit null IDs for an empty expected readout are handled safely.
- Check error-response handling, connect/forget scope, accumulator aliasing, and whether the proposed made-up tests exercise the real `RunDetailed` path without requiring fly data.
- Identify unnecessary complexity or compatibility hazards and give exact design corrections. Do not invent a blocker where the design is sound.

## Done means

1. The spec gives a requirement-by-requirement verdict and exact implementation-ready corrections, or explicitly approves the design within the reviewed scope.
2. No code, experiment, server, card, network service, bundle/cell data, or current latch output is used; no background process remains.
3. Examples remain invented and sanitized. Scoped privacy and `git diff --check` checks pass; failures are recorded exactly.
4. State that this is a static design review, not a flyd result, and does not close Task 7 or Stage 2.

## Review performed

This was a static, read-only review of Task 34 against the current protocol and adapter source. No source code was changed or executed; no test, experiment, latch, server service, card, Minecraft, or network service was run or accessed; no bundle contents, cell lists, cell data, or current latch output were read; no background process or commit was made. This is not a flyd behavioral result and does not close Task 7 or Stage 2.

### Requirement-by-requirement verdicts

| Requirement | Verdict | Evidence and limits |
|---|---|---|
| Response schema and empty readout | Pass with a wording correction | `tickResponse` has non-omitempty `counts` and `cell_ids` slices (`cmd/flyd/service.go:27-49`). A successful configured tick copies the readout and allocates counts at `service.go:161-165`: nonempty responses carry IDs even for zero counts; an empty readout encodes as `cell_ids:null` and `counts:[]`. The internal partial `runTick` response is not the wire error pair: `writeWireError` constructs an error map without either field (`cmd/flyd/protocol.go:108-117,195-204`). Thus error responses must be rejected before payload validation, not assumed to contain partial IDs/counts. `flyclient.Response` and the separate connect schema match the Task 34 description (`flyclient/client.go:58-83,114-121`). |
| Fail-closed missing/null/duplicate/unexpected/reordered/length checks | Correction C1 required | The raw-field presence checks, expected-ID duplicate check, membership/slot checks, and count-length checks are otherwise sufficient and provide no positional fallback. However, decoding a raw array directly into `[]uint32` accepts JSON `null` elements as zero without an error. That can silently accept a null count as zero, or a null ID as synthetic ID zero when zero is expected. See C1. |
| Reordering and explicit null for an empty expected readout | Pass | Rejecting a same-set/different-order response is a minimal, unambiguous contract; permutation support is unnecessary because flyd is configured with the expected order. The expected order is copied at `cmd/wiretest/engine.go:198-206` and is the order consumed by `mind.Out` (`mind/mind.go:174-219,248-269`). For an empty expected readout, explicit `cell_ids:null` or `[]` is safe only when counts are explicitly `[]`; omitted IDs and null/missing counts remain errors. |
| No partial accumulation | Pass with test clarification | The proposed validator returns a new vector and the wrapper adds only after every payload check, so a rejected tick contributes no counts. `RunDetailed` returns a nil result on error, discarding earlier valid ticks in that aborted run (`cmd/wiretest/engine.go:281-350`). Tests must distinguish “no part of the rejected tick was added” from “no earlier tick was ever added.” See C2 for the header-test boundary. |
| Error, connect, and Forget scope | Correction C2 required | Tightening `decodeFlydResponse` covers tick and Forget error headers, while count validation remains only in `RunDetailed`; connect must not require tick `cell_ids`/`counts`. But `connect` currently checks only `!OK` for the error header (`engine.go:222-234`; it separately checks `N`), so `type:"error", ok:true` or a nonempty error with `ok:true` would pass there. The actual current flyd error paths use `ok:false`, but the stated fail-closed rule should be shared. Also, making `Counts` a `json.RawMessage` in the struct shared by Forget stops Forget from rejecting a present non-array counts value that the old typed slice rejected. Split the raw tick response from the legacy connect/Forget response, or explicitly approve that scope change. See C2. |
| Accumulator and slice aliasing | Pass with test clarification | `newFlydEngine` clones the readout and each stage allocates its own accumulator (`engine.go:198-206,304`). The validator must copy decoded counts rather than return an alias; the wrapper must not touch `total` on error. Make the aliasing test mutate both the returned vector and an independently decoded source slice to prove both directions, rather than comparing unrelated raw JSON bytes. |
| Synthetic tests through `RunDetailed` | Feasible with the stated scope | The existing fake loopback server and `makeSyntheticBundle` pattern can exercise the real `flydEngine.RunDetailed` method without fly data (`cmd/wiretest/flyd_test.go`, `bundle_test.go:20-75`). Keep the real flyd integration tests opt-in. Large invented sentinel IDs are suitable for pure validator tests; for fake-server tests either use small synthetic in-range IDs or have the fake server explicitly echo its connect readout, and do not describe that as a real flyd configuration test. |

### Exact design corrections

1. **C1 — reject null array elements before uint32 conversion.** In `validateFlydResponse`, decode both raw arrays as `[]json.RawMessage` (or pointer elements) and reject every element whose trimmed JSON is `null` before converting it to `uint32`. Apply this to `cell_ids` and `counts`; retain the existing field-level rules for omitted fields, field-level null, non-arrays, and lengths. Add rejection tests for a null ID element when the expected list contains synthetic ID zero, and for a null count element in an otherwise valid response. For every such rejection, assert that the accumulator is unchanged.
2. **C2 — share header validation and fix the test boundary.** Factor the predicate `Type == "error" || !OK || Error != ""` into a small header check and call it from `connect`, `decodeFlydResponse`, and the start of `accumulateFlydResponse`. This makes the proposed direct accumulator rejection tests valid; set `OK:true` in successful accumulator fixtures and test error responses through both the decoder and real `RunDetailed`. Do not call the ID/count validator from connect or Forget; Forget needs header/error handling only. Resolve the raw-field compatibility change explicitly: use a separate raw tick response or header-only Forget decoder to preserve the old payload type checking, or record the weakening as an intentional accepted scope change rather than unchanged behavior.
3. **C3 — make the integration assertions explicit.** For each invalid second tick, assert an error and a nil `RunDetailed` result, and use the accumulator unit test to prove the rejected tick did not alter the prior total. For aliasing, independently decode the source payload, mutate the returned vector and then the source, and verify neither mutation changes the other. Update the existing fake responses with the synthetic connect readout IDs, including the Forget response where applicable, without adding tick count validation to Forget.

### Scoped approval

The Task 34 ordering design is statically sound in its rejection of reordered responses, empty-readout handling, and all-or-nothing count accumulation, but it is approved only after C1 and C2 are incorporated; C3 specifies the required test clarifications. No flyd result is approved or measured here, and this review does not close Task 7 or Stage 2.

### Review checks

- No implementation or behavioral test was run. No source file was edited by this review.
- Scoped privacy review of this file found only invented/synthetic examples and no private data, credentials, addresses, bundle contents, cell lists, or latch output.
- `git diff --check -- docs/tasks/36-ordering-design-review.md` produced no diagnostics; because this file is untracked, `git diff --no-index --check /dev/null docs/tasks/36-ordering-design-review.md` was also run and produced no whitespace diagnostics.
- The scoped privacy grep for private-path, credential-material, address-literal, and invented-sentinel patterns returned no matches; a known-string control confirmed that the include scoped the search to this file.
