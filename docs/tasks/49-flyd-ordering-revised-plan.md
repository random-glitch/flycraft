# Task 49: revised flyd ordering implementation plan

## Status, authority, and supersession

This is a static, implementation-ready plan, not an implementation or a flyd behavioral result. **No behavioral flyd result has been run.** This document supersedes `docs/tasks/39-flyd-ordering-implementation-plan.md` wherever they conflict on **B1–B4**, and incorporates the lead's O1/O2 dispositions. Task 39's remaining requirements stay in force.

No implementation is authorized by this document. Future implementation requires both release of the running sim latch's ownership of `cmd/wiretest` and a separate implementation authorization. This plan does not close Task 7 or Stage 2, does not accept flyd evidence, and does not authorize real flyd integration.

## Lead dispositions incorporated

| ID | Disposition |
|---|---|
| B1 | **Accepted.** For both IDs and counts, raw-array validation is presence/null/array, then a null-element scan, then validation/conversion of every element, and only then length. A wrong-length array containing an invalid element must report the element defect. Add combined-defect tests for IDs and counts. Preserve the remaining Task 39 rejection order and the empty-readout null-ID exception. |
| B2 | **Accepted.** Connect/Forget legacy typed decoding remains unchanged. Go accepts legacy `counts:null` as a nil slice and null elements in a typed `[]uint32` as zero values. For the non-array rule, a present, non-null, non-array legacy value is a typed-decoding failure; null and null elements are not failures under that rule. Explicit legacy null compatibility tests are required, including null elements where applicable. Raw tick null rejection remains strict. |
| B3 | **Accepted.** Atomicity is wiretest-local only. A rejected response contributes no counts, spikes, tick, or stage update in wiretest and returns no partial client result. Flyd may already have executed and committed the tick whose response is rejected; there is no end-to-end rollback or retry safety. A client must stop rather than retry assuming the server tick did not happen. Fake-server tests assert client behavior only. |
| B4 | **Accepted.** Replace the vacuous independent-source mutation test. Validate a fresh response, mutate the returned vector and verify `expected` is unchanged; revalidate, then mutate `expected` and verify the previously returned vector is unchanged. Keep separate saved copies of `total` for rejected-accumulator checks. Do not claim aliasing with an independent source that is not passed to the validator. |
| O1 | **Deferred explicitly.** This scoped fix continues legacy `steps_done`/`tick_spikes` scalar decoding semantics and does not claim presence-aware scalar schema validation. Missing/null scalar behavior remains a documented separate hardening item, not silently fixed or certified. Do not broaden connect/Forget decoding. |
| O2 | **Accepted.** Add a fake-server `StepsDone` mismatch after a valid earlier tick, asserting a nil `RunDetailed` result and no subsequent tick, plus one `Run` rejection case asserting a nil result. |

## Allowed file and exact future scope

For this planning edit, edit only `docs/tasks/49-flyd-ordering-revised-plan.md`. Do not edit source, tests, other specs, `PLAN.md`, `README.md`, `NEEDS.md`, module files, or commit.

After latch release and separate implementation authorization, the complete future source/test scope is exactly:

| File | Future changes |
|---|---|
| `cmd/wiretest/engine.go` | Split legacy and raw tick response types; add shared header validation, null-safe raw-array decoding, ID/count validation, wiretest-local atomic accumulation, and the `RunDetailed`/`Forget` call-site changes. Add the required `bytes` import for trimmed JSON null checks. |
| `cmd/wiretest/engine_test.go` | Add pure-validator, accumulator, header/scope, empty-readout, combined-defect, legacy-null, all-or-nothing, and bidirectional ownership tests using synthetic fixtures. |
| `cmd/wiretest/flyd_test.go` | Update existing fake responses and add fake-server `RunDetailed`, `Run`, connect, Forget, error-header, empty-readout, rejected-second-tick, and `StepsDone` mismatch tests. |

Do not edit `cmd/flyd/service.go`, `cmd/flyd/protocol.go`, `flyclient/client.go`, `mind/mind.go`, any other package, or any other task document during implementation. Those files are protocol references only. The separate implementation task may also edit its own `docs/tasks/50-flyd-ordering-implementation.md` spec/report as required by Task 43; no other task document is authorized. No new source or test file is needed; reuse `makeSyntheticBundle` and the existing loopback fake-server pattern.

## Protocol facts and compatibility contract

- `cmd/flyd/service.go` defines successful tick responses with `counts` and `cell_ids`. For a nonempty configured readout, `runTick` copies the readout and allocates counts before running the engine, so IDs are present even when all counts are zero.
- For an empty readout, the current encoding is `cell_ids:null` and `counts:[]`. Explicit `cell_ids:null` is accepted only when the expected readout is empty and counts are explicitly `[]`. It is not a general null-array allowance. Omitted IDs are always rejected, including for an empty expected readout.
- `cmd/flyd/protocol.go` writes error responses with `type:"error"`, `ok:false`, and an error message, without assuming a complete ID/count pair. Error headers must be rejected before tick payload validation or accumulation.
- Connect responses use `readout`, not tick `cell_ids`/`counts`. Forget responses do not consume tick counts. Neither connect nor Forget may be subjected to tick ID/count validation or acquire tick field requirements.
- Connect and Forget retain legacy typed decoding of `wireResponse`. In particular, legacy `counts:null` decodes as a nil slice, and null elements in a typed `[]uint32` decode as zero-valued elements. A present, non-null, non-array legacy `counts` value is a typed JSON decoding failure. Other legacy typed element decoding remains unchanged. These behaviors are not applied to raw tick arrays: raw tick `counts:null` and null elements are rejected strictly.
- Older tick responses without `cell_ids` are rejected. There is no positional fallback. Reordered IDs are rejected rather than sorted, permuted, or silently assigned by position.
- O1 is not silently changed: `steps_done` and `tick_spikes` retain their existing typed scalar decoding in both legacy and raw tick response structs. No presence-aware scalar schema validation is added in this scope. As before, omitted or null scalar JSON values retain their zero-value decoding behavior; this is documented only as a separate hardening limitation, not certified as valid schema behavior.
- All IDs in new examples are invented. `A = 0xF00D0001`, `B = 0xF00D0002`, `C = 0xF00D0003`, and `D = 0xF00D0004` are sentinels; synthetic zero is used only for synthetic null-element/empty-readout fixtures. Existing fake-server readouts such as `[0,1]` remain synthetic and in range of the synthetic bundle.

## Exact implementation changes

### 1. Preserve legacy decoding and split raw tick payloads

Keep `wireResponse` as the legacy typed response used by connect and Forget. Add a separate `wireTickResponse` for ticks, with raw `counts` and `cell_ids` fields. Use a shared embedded header in both types:

```go
type wireResponseHeader struct {
    Type  string `json:"type"`
    OK    bool   `json:"ok"`
    Error string `json:"error"`
}

type wireResponse struct {
    wireResponseHeader
    N          int      `json:"n"`
    Counts     []uint32 `json:"counts"`
    StepsDone  int      `json:"steps_done"`
    TickSpikes uint64   `json:"tick_spikes"`
}

type wireTickResponse struct {
    wireResponseHeader
    N          int             `json:"n"`
    Counts     json.RawMessage `json:"counts"`
    CellIDs    json.RawMessage `json:"cell_ids"`
    StepsDone  int             `json:"steps_done"`
    TickSpikes uint64          `json:"tick_spikes"`
}
```

The embedded header is flattened by `encoding/json`; existing promoted field access remains valid. The legacy `Counts []uint32` is deliberate: changing connect or Forget to raw messages would change its established null and typed-decoding behavior.

Add a shared method with exactly this predicate:

```go
func (h wireResponseHeader) validateHeader(operation string) error
```

It rejects when `h.Type == "error" || !h.OK || h.Error != ""`. A missing `ok` therefore remains unsuccessful. Use a nonempty fallback message such as `unsuccessful response` when formatting an error with an empty `Error` field. Do not add any other response-type or payload requirement.

Call `validateHeader` from:

- `connect`, after decoding the legacy `wireResponse` and before the existing `N` check;
- `decodeFlydResponse`, which now decodes and returns `wireTickResponse`;
- the start of `accumulateFlydResponse`, so direct accumulator callers cannot bypass header checks; and
- the new legacy Forget decoder, after decoding `wireResponse` and before returning success.

Add `decodeFlydForgetResponse` returning `wireResponse` and calling the same header check. Change `Forget` to use it. It must not call `validateFlydResponse` or require `cell_ids`/`counts`. Connect likewise never calls the tick validator. The existing connect `N` check remains unchanged (`N == 0` or `N == e.n` is accepted; a nonzero mismatch is rejected).

### 2. Add null-safe array decoding and validation

Add:

```go
func decodeFlydUint32Array(raw json.RawMessage, field string, want int) ([]uint32, error)
func validateFlydResponse(expected []uint32, response wireTickResponse) ([]uint32, error)
func accumulateFlydResponse(total, expected []uint32, response wireTickResponse) error
```

`decodeFlydUint32Array` requires a present, non-null JSON array and returns a newly allocated `[]uint32`. Its deterministic element/length order is:

1. Reject an omitted/empty raw field, an explicit JSON `null`, or a non-array value. The validator handles the sole empty-readout null-ID exception before calling this helper; counts never have that exception.
2. Decode the array into `[]json.RawMessage`; a non-array is an error.
3. Scan every raw element in wire order and reject when `bytes.TrimSpace(element)` equals `null`, before any uint32 conversion.
4. Validate/convert every element to `uint32` in wire order, returning the first element conversion error. Reject negative, overflowing, fractional, string, malformed, or otherwise invalid values. **Do not check length before this element phase.**
5. Only after all element validation/conversion succeeds, reject when `len(elements) != want`.
6. Return the newly allocated converted vector. Never return a slice aliasing the raw response, `expected`, or the caller's accumulator.

Thus a wrong-length array with a null, negative, overflowing, fractional, string, or other invalid element reports that element defect, not a length defect. The null scan precedes conversion, and conversion precedes length checking for both IDs and counts.

Field-level omitted/null handling belongs to the validator because empty-readout IDs have one explicit exception. Counts never have that exception.

`validateFlydResponse` returns a newly allocated count vector in exactly `expected` order and never mutates `expected`, the response, or the caller's accumulator. It does not sort the expected list or use a map to permute counts. It builds an ID-to-slot map only to validate the expected configuration and response ordering; it never uses that map to reorder counts.

`accumulateFlydResponse` calls the shared header check first, verifies `len(total) == len(expected)`, and calls the validator. It returns immediately on any error without touching `total`. Only after the complete response validates does it allocate/copy the validated count vector as needed and add it element by element to `total`.

### 3. Replace positional accumulation in `RunDetailed`

In `flydEngine.RunDetailed`, retain the existing `StepsDone` check, then replace the `len(response.Counts)` check and positional addition loop with:

```go
if err := accumulateFlydResponse(counts, e.readout, response); err != nil {
    return nil, fmt.Errorf("flyd tick %d: %w", tick, err)
}
```

Do not add `TickSpikes`, increment the tick counter, change the remaining-step/quiet-stop state, or append a stage result after a failed accumulation. Stage results are appended only after all ticks in that stage complete. On every tick/accumulation error, `RunDetailed` returns `nil, err`, even if earlier ticks or stages were valid; `Run` consequently returns a nil outer result as well. Earlier valid ticks may have contributed to the local accumulator, but the rejected tick contributes nothing and no partial result escapes.

## Complete rejection order

### Legacy connect and Forget

For connect and Forget, JSON decoding uses the legacy typed response first, preserving its payload type errors and legacy null behavior. After decoding succeeds, the shared header predicate is checked before any success-path processing. Connect then performs only its existing `N` check; Forget stops after header validation. Neither performs tick ID/count validation or a new `StepsDone` check. A legacy payload decoding error can therefore precede header rejection, as in Task 39.

### Tick path

After JSON decoding into `wireTickResponse` succeeds:

1. `decodeFlydResponse` rejects a bad shared header (`type:"error"`, `!OK`, or nonempty `Error`).
2. `RunDetailed` rejects a `StepsDone` mismatch using the existing scalar comparison. O1 does not add presence/null scalar validation.
3. `accumulateFlydResponse` repeats the shared header check, then rejects an accumulator/expected length mismatch.
4. Build an ID-to-slot map from `expected`; reject duplicate expected IDs as an ambiguous configuration.
5. Handle ID field presence/null/array form. Omitted IDs are always rejected. A field-level null is rejected for nonempty expected, but is accepted as an explicit empty list only for empty expected; for that exception, substitute an empty ID slice and skip array decoding. A non-array is rejected. Counts still follow the later count checks.
6. Decode a non-null ID array, scan all elements for null, validate/convert every ID element, and only then reject an ID length different from `len(expected)`.
7. Check response IDs in separate deterministic passes: reject duplicates, then unexpected IDs, then any ID whose expected slot differs from its wire position. The last case is reported as `reordered`. Do not sort or permute.
8. Require `counts` to be present and non-null; reject a non-array. Decode its raw elements, reject any null element before uint32 conversion, validate/convert every count element, and only then require `len(counts) == len(cell_ids) == len(expected)`.
9. Allocate/copy the validated count vector. Only this point permits addition to `total`.
10. After successful accumulation only, update wiretest-local spikes, tick, remaining-step/quiet-stop state, and eventually the stage result as described above.

For a direct `accumulateFlydResponse` call, steps 3–9 apply, including the header check at step 3; the function has no `StepsDone` argument or check. Direct validator tests use valid embedded headers because the production decode/accumulator paths perform header validation first.

Thus a rejected response cannot partially update the wiretest-local accumulator, spikes, tick state, or returned results. If multiple payload defects are present, the order above determines the reported category; in particular, element defects precede length defects within each raw array.

## Wiretest-local atomicity and retry limits

- A rejected response contributes no counts, spikes, tick, or stage update in wiretest. A direct rejected accumulator call leaves `total` unchanged.
- `RunDetailed` returns no partial stage/result slice on any rejection, and `Run` returns no partial outer slice. Earlier valid ticks may remain only in the local accumulator and are not returned.
- This is not end-to-end atomicity. Flyd may already have executed and committed the tick whose response is rejected, including its state, learning, and count-clearing operations. A client-side rejection cannot roll that tick back.
- There is no retry safety: after any such rejection, the client must stop rather than retry assuming the server tick did not happen. Fake-server tests assert only client results, local non-accumulation, and recorded requests; they do not assert or simulate a real server rollback.

## Test matrix

### Pure validator and accumulator tests (`engine_test.go`)

Use expected `[A,B,C]` unless a row says otherwise. Every direct validator or accumulator fixture used to exercise payload validation, including rejection cases, must have a valid embedded header (`OK:true`, empty `Error`, and non-error `Type`); only the dedicated header tests use bad headers. Error assertions must distinguish null-element, uint32-element, length, duplicate, unexpected, and reordered categories.

| Case | Fixture | Required assertion |
|---|---|---|
| Ordered | IDs `[A,B,C]`, counts `[1,2,3]` | Accepted; returned vector is `[1,2,3]`. |
| Zero counts | IDs `[A,B,C]`, counts `[0,0,0]` | Accepted; adds zero. |
| Repeated accumulation | First counts `[1,2,3]`, second ordered counts `[4,5,6]` | Starting from zero, final total is exactly `[5,7,9]`. |
| Reordered | IDs `[B,A,C]`, counts `[20,10,30]` | Rejected as reordered; counts are not realigned. |
| Missing IDs | `cell_ids` omitted, otherwise valid counts | Rejected; no positional fallback. |
| Null IDs, nonempty expected | `cell_ids:null` | Rejected. |
| Non-array IDs | `cell_ids:{}` or `cell_ids:"A"` | Rejected. |
| ID length mismatch | IDs `[A,B]`, counts `[1,2]` | Rejected as length after element validation. |
| Combined ID length and element defects | For wrong-length IDs `[A,-1]`, `[A,1.5]`, `[A,"x"]`, `[A,4294967296]`, and `[A,null]` with counts `[1,2]` | Each must report the invalid/null ID element, not the wrong length; no accumulation. |
| Null ID element with expected zero | Expected `[0,A,B]`, IDs `[null,A,B]`, counts `[1,2,3]` | Rejected as null; it must not become synthetic ID zero and pass. |
| Duplicate IDs | IDs `[A,A,C]` | Rejected as duplicate. |
| Unexpected ID | IDs `[A,B,D]` | Rejected as unexpected. |
| Duplicate expected configuration | Expected `[A,A,B]` | Rejected before response payload acceptance. |
| Missing counts | Valid IDs, `counts` omitted | Rejected. |
| Null counts | Valid IDs, `counts:null` | Rejected, including for empty expected. |
| Non-array counts | Valid IDs, `counts:{}` | Rejected. |
| Count length mismatch | IDs `[A,B,C]`, counts `[1,2]` | Rejected as length after element validation. |
| Null count element | IDs `[A,B,C]`, counts `[1,null,3]` | Rejected; null must not become zero. |
| Invalid uint32 values | Negative, overflowing, fractional, string, or otherwise invalid ID/count elements | Rejected without accumulation. |
| Combined count length and element defects | Valid IDs `[A,B,C]`; wrong-length counts `[1,-1]`, `[1,1.5]`, `[1,"x"]`, `[1,4294967296]`, and `[1,null]` | Each must report the invalid/null count element, not the wrong length; no accumulation. |
| Empty readout, explicit arrays | Expected `[]`, `cell_ids:[]`, `counts:[]` | Accepted as an empty vector. |
| Empty readout, current null encoding | Expected `[]`, `cell_ids:null`, `counts:[]` | Accepted only as the explicit empty-list encoding. |
| Empty readout, omitted IDs | Expected `[]`, `cell_ids` omitted, `counts:[]` | Rejected. |
| Empty readout, invalid counts | Expected `[]`, explicit empty IDs, `counts:null` or omitted counts | Rejected. |
| Accumulator shape mismatch | `len(total) != len(expected)` | Rejected; total unchanged. |

For every rejection case with nonempty `expected` and matching `total`/`expected` lengths, initialize `total` to a nonzero synthetic vector, save a separate copy, call `accumulateFlydResponse`, require an error, and compare `total` element-for-element with the saved copy. For empty-readout and accumulator-shape-mismatch cases, save the actual fixture's `total` and verify it is likewise unchanged. Include a valid first response followed by a rejected response with large counts; the prior total must remain exactly the post-first-response value. A direct validator rejection should return no count vector.

### Header and decoding-scope tests

| Path | Required cases |
|---|---|
| Shared header/helper and tick decoder | Reject `type:"error"` with `ok:true`, `ok:false`, and `ok:true` with nonempty `Error`; reject missing/false `ok`. Valid headers with missing IDs reach payload validation and are rejected there. |
| Connect | A successful response with no tick IDs/counts is accepted. The three bad header forms are rejected before the `N` check. Existing `N` mismatch behavior remains. Legacy `counts:null` is accepted as a nil slice; legacy `counts:[null,2]` is accepted with the null element becoming zero. A present non-null, non-array legacy `counts` value fails typed JSON decoding before the header/`N` success path. |
| Forget | A successful legacy response with no IDs/counts is accepted. Bad headers are rejected. Legacy `counts:null` and null elements in typed counts are accepted with the same Go semantics as connect; a present non-null, non-array legacy `counts` value fails typed decoding. The final Forget response does not require `cell_ids`, tick counts, or a new `StepsDone` check. |
| Direct accumulator | Each bad header form is rejected at function entry and leaves a nonzero total unchanged, even with otherwise valid raw payloads. |
| Raw tick null separation | Raw tick `counts:null`, null count elements, and nonempty/null or omitted IDs follow the strict raw rules above; legacy null compatibility must not leak into tick validation. |
| O1 scalar scope | No presence-aware `steps_done`/`tick_spikes` validation or missing/null scalar certification is added in this scope. Connect/Forget decoding is not broadened. |

### Fake-server `RunDetailed` and `Run` tests (`flyd_test.go`)

Update `TestFlydEngineChunksTicksAndLearnsOnce` and `TestFlydDetailedLearnsBeforeQuietAndStops` so every normal fake tick response includes `cell_ids` equal to its synthetic `connect.Readout` and a matching count length. In the first test, make the Forget response a legacy success without tick IDs, proving that Forget does not acquire the new requirement. New fake servers should echo their synthetic connect readout rather than introducing catalogue or external cell IDs.

| Scenario | Required assertion |
|---|---|
| Valid ordered first tick, then reordered second tick with large counts | Error and `result == nil`; no partial stage/run result is returned. The accumulator unit test proves the rejected tick did not alter the prior total. |
| Valid first tick, then count-length-mismatched second tick | Error and `result == nil`. |
| Invalid first tick (missing IDs, null ID element, or null count element) | Error and `result == nil`; no counts are accepted from that tick. |
| Wrong-length IDs plus an invalid ID element, and valid IDs plus wrong-length counts with an invalid count element | Error identifies the element defect rather than length; `result == nil`. |
| Error header on a tick, including `type:"error", ok:true` and nonempty `Error` with `ok:true` | Decoder/`RunDetailed` error and `result == nil`, even without IDs/counts. |
| Valid earlier tick, then `StepsDone` mismatch with additional ticks still requested | Error and nil `RunDetailed` result; the fake server records exactly the valid tick and the mismatched tick, with no subsequent tick. |
| One dedicated `Run` rejection after a valid earlier tick | Error and nil outer `Run` result, not a partial count slice. |
| Valid ordered zero-count ticks across stages | Exact per-stage zero vectors, spike totals, and stage boundaries; accumulators do not leak between stages. |
| Empty readout with explicit `cell_ids:[]` and with `cell_ids:null`, both with `counts:[]` | Accepted; omitted IDs or null/omitted counts produce an error and nil result. |
| Connect and Forget compatibility | Connect success without tick fields and Forget success without tick fields are accepted; legacy null counts and null elements retain Go typed semantics; bad headers are rejected; present non-null, non-array legacy counts fail typed decoding; no tick validator is called. |

These fake-server tests use only synthetic fixtures and loopback listeners. They assert client behavior only, not real flyd execution or rollback.

### Aliasing and atomicity tests

For each ownership direction, use a fresh valid raw response and a fresh `expected` slice; do not independently decode a source slice and claim to test its aliasing:

1. Validate a fresh response and save a copy of `expected`. Mutate the returned vector and verify `expected` is unchanged.
2. Revalidate a fresh response to obtain another returned vector and save a copy of that vector. Mutate `expected` and verify the returned vector still equals its saved copy.
3. Keep separate saved copies of `total` before rejected accumulator calls and verify each rejected call leaves its own saved total unchanged. A successful second call must produce the exact expected sum.

These tests compare actual slices passed to or returned by the validator/accumulator. They do not claim to test aliasing with an independent source that is not passed to the validator.

## Future verification commands

Do not run these while the sim latch owns `cmd/wiretest`. After implementation is authorized, format only the three scoped files and run the offline package checks with the bundle variable unset:

```sh
gofmt -w cmd/wiretest/engine.go cmd/wiretest/engine_test.go cmd/wiretest/flyd_test.go
env -u FLYCRAFT_BUNDLE go test -count=1 ./cmd/wiretest
env -u FLYCRAFT_BUNDLE go test -race -count=1 ./cmd/wiretest
env -u FLYCRAFT_BUNDLE go vet ./cmd/wiretest
```

No real flyd integration command is authorized by this plan. Any later real integration run requires a separate opt-in task with explicit authorization and must not be represented as having been run here.

## Limits and remaining design ambiguity

- O1 remains a separate hardening item. Missing/null `steps_done` and `tick_spikes` retain legacy scalar decoding semantics in this scoped fix; they are not presence-aware validated or certified here. Connect/Forget decoding is not broadened.
- Older tick peers without IDs are intentionally rejected, and reordered IDs are rejected. The explicit null-ID exception for an empty readout must remain covered by tests so it cannot be broadened accidentally.
- The separate `flyclient` implementation is read-only reference scope and is not changed or certified by this plan.
- Real flyd/card integration is opt-in and unrun. No behavioral flyd result has been run. Task 7 and Stage 2 remain open; no latch output, pass mark, seed, smell strength, or behavioral verdict is changed or inferred by this plan.
- There is no remaining design ambiguity within the scoped B1–B4/O2 implementation plan. O1 is explicitly deferred rather than left as a choice for the implementation worker.

## Planning-task checks

Only this document was edited. No tests, experiments, source edits, bundle/cell-data or latch-output reads, external service access, real flyd integration, background processes, staging, or commits were performed. The scoped manual privacy review found only schema names, source citations, and synthetic test fixtures. Scoped whitespace checks are `git diff --check -- docs/tasks/49-flyd-ordering-revised-plan.md` and `git diff --no-index --check /dev/null docs/tasks/49-flyd-ordering-revised-plan.md`; both completed with no diagnostics, and the manual privacy review passed.

This document records a plan only. It is not an implementation, test run, experiment, flyd result, Task 7 closure, or Stage 2 closure.

## Lead review

- The lead checked the Task 46 citations against the current wiretest accumulator/decoder, flyd tick execution, error-header writer, and fake-server tests; B1-B4 are accepted and O2 is included. O1 remains explicitly deferred rather than silently broadening this fix.
- The lead corrected the future scope to permit the separate Task 50 implementation spec/report required by Task 43 and clarified accumulator-preservation assertions for empty-readout and shape-mismatch fixtures.
- No implementation, behavioral test, experiment, real flyd integration, bundle/cell-data read, latch-output read, or external-system access was performed for this lead review.
