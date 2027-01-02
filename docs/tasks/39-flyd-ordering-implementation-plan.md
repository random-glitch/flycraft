# Task 39: final implementation plan for flyd response ordering

## Status and restrictions

This is a static, implementation-ready plan, not an implementation or a flyd behavioral result. It does not close Task 7 or Stage 2 and does not accept any flyd result. The sim latch remains untouched: this task does not edit `cmd/wiretest` or any other source, run tests or experiments, inspect bundle/cell data or current latch output, access Minecraft/cards/network services, start a background process, or commit.

The plan incorporates Task 31 B1 and Tasks 34/36, including corrections C1, C2, and C3. Real flyd integration remains opt-in and unrun.

## Exact future file scope

Implementation is authorized only after the running sim experiment releases `cmd/wiretest` and a separate implementation task permits it. The complete future source/test scope is:

| File | Future changes |
|---|---|
| `cmd/wiretest/engine.go` | Split legacy and raw tick response types; add shared header validation, null-safe raw-array decoding, ID/count validation, atomic accumulation, and the `RunDetailed`/`Forget` call-site changes. Add the required `bytes` import for trimmed JSON null checks. |
| `cmd/wiretest/engine_test.go` | Add pure validator, accumulator, header, empty-readout, all-or-nothing, and bidirectional aliasing tests using synthetic fixtures. |
| `cmd/wiretest/flyd_test.go` | Update existing fake responses and add fake-server `RunDetailed`, connect, Forget, error-header, empty-readout, and rejected-second-tick integration tests. |

Do not edit `cmd/flyd/service.go`, `cmd/flyd/protocol.go`, `flyclient/client.go`, `mind/mind.go`, any other package, `PLAN.md`, `README.md`, `go.mod`, or task documents during implementation. The flyd and flyclient files are protocol references only. No new source or test file is needed; reuse `makeSyntheticBundle` and the existing loopback fake-server pattern.

## Protocol facts and compatibility contract

- `cmd/flyd/service.go` defines successful tick responses with `counts` and `cell_ids`. For a nonempty configured readout, `runTick` copies the readout and allocates counts before running the engine, so IDs are present even when all counts are zero.
- For an empty readout, the current encoding is `cell_ids:null` and `counts:[]`. Explicit `cell_ids:null` is therefore accepted only when the expected readout is empty and counts are explicitly `[]`. It is not a general null-array allowance.
- `cmd/flyd/protocol.go` writes error responses with `type:"error"`, `ok:false`, and an error message, without assuming a complete ID/count pair. Error headers must be rejected before payload validation or accumulation.
- Connect responses have a different schema (`readout`, not tick `cell_ids`/`counts`). Forget responses do not consume tick counts. Neither connect nor Forget may be subjected to tick ID/count validation.
- Older responses without `cell_ids` are rejected for ticks, including an empty expected readout. There is no positional fallback. Reordered IDs are rejected rather than sorted, permuted, or silently assigned by position.
- All IDs in new examples are invented. `A = 0xF00D0001`, `B = 0xF00D0002`, `C = 0xF00D0003`, and `D = 0xF00D0004` are sentinels; synthetic zero is used only for the C1 null-element test. Existing fake-server readouts such as `[0,1]` remain synthetic and in range of the synthetic bundle.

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

The embedded header is flattened by `encoding/json`; existing promoted field access remains valid. The legacy `Counts []uint32` is deliberate: changing connect or Forget to raw messages would stop rejecting a present non-array `counts` value that the old typed decoder rejected.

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

Add `decodeFlydForgetResponse` returning `wireResponse` and calling the same header check. Change `Forget` to use it. It must not call `validateFlydResponse` or require `cell_ids`/`counts`. Connect likewise never calls the tick validator.

### 2. Add null-safe array decoding and validation

Add:

```go
func decodeFlydUint32Array(raw json.RawMessage, field string, want int) ([]uint32, error)
func validateFlydResponse(expected []uint32, response wireTickResponse) ([]uint32, error)
func accumulateFlydResponse(total, expected []uint32, response wireTickResponse) error
```

`decodeFlydUint32Array` requires a present, non-null JSON array, decodes its elements as `[]json.RawMessage`, and returns a newly allocated `[]uint32`. Its element handling is:

1. Decode the array into raw elements; a non-array is an error.
2. Scan every element and reject when `bytes.TrimSpace(element)` equals `null`, before any uint32 conversion.
3. Require `len(elements) == want`.
4. Convert each element to `uint32`; reject negative, overflowing, fractional, string, malformed, or otherwise invalid values.
5. Return the new slice. Never return a slice aliasing the raw response or an independently decoded source slice.

Field-level omitted/null handling belongs to the validator because empty-readout IDs have one explicit exception. Counts never have that exception.

`validateFlydResponse` returns a newly allocated count vector in exactly `expected` order and never mutates `expected`, the response, or the caller's accumulator. It does not sort the expected list or use a map to permute counts.

`accumulateFlydResponse` calls the shared header check first, verifies `len(total) == len(expected)`, calls the validator, and returns immediately on any error without touching `total`. Only after the complete response validates does it add the returned vector element by element to `total`.

### 3. Replace positional accumulation in `RunDetailed`

In `flydEngine.RunDetailed`, retain the existing `StepsDone` check, then replace the `len(response.Counts)` check and positional addition loop with:

```go
if err := accumulateFlydResponse(counts, e.readout, response); err != nil {
    return nil, fmt.Errorf("flyd tick %d: %w", tick, err)
}
```

Do not add `TickSpikes`, increment the tick counter, or append a stage result after a failed accumulation. Stage results are appended only after all ticks in that stage complete. On every tick/accumulation error, `RunDetailed` returns `nil, err`, even if earlier ticks or stages were valid; `Run` consequently returns nil as well. Earlier valid ticks may have contributed to the local accumulator, but the rejected tick contributes nothing and no partial result escapes.

## Exact rejection order

For connect and Forget, JSON decoding uses the legacy typed response first, preserving its payload type errors. After decoding succeeds, the shared header predicate is checked before any success-path processing. Connect then performs only its existing `N` check; Forget stops after header validation. Neither performs tick ID/count validation.

For a tick, after JSON decoding succeeds:

1. `decodeFlydResponse` rejects a bad shared header (`type:"error"`, `!OK`, or nonempty `Error`).
2. `RunDetailed` rejects a `StepsDone` mismatch.
3. `accumulateFlydResponse` repeats the shared header check, then rejects an accumulator/expected length mismatch.
4. Build an ID-to-slot map from `expected`; reject duplicate expected IDs as an ambiguous configuration.
5. Require `cell_ids` to be present. Omitted IDs are always rejected. A field-level null is rejected for nonempty expected, but is accepted as an explicit empty list only for empty expected. A non-array is rejected. For the empty-readout null exception, substitute an empty ID slice and skip array decoding; counts still follow step 8.
6. Decode a non-null ID array; reject any null element before uint32 conversion; reject ID length different from `len(expected)`; reject invalid uint32 elements.
7. Check response IDs in separate deterministic passes: reject duplicates, then unexpected IDs, then any ID whose expected slot differs from its wire position. The last case is reported as `reordered`. Do not sort or permute.
8. Require `counts` to be present and non-null; reject a non-array. Decode it as raw elements, reject any null element before uint32 conversion, require `len(counts) == len(cell_ids) == len(expected)`, and reject invalid uint32 elements.
9. Allocate and copy the validated count vector. Only this point permits addition to `total`.

Thus a rejected tick cannot partially update counts, spikes, tick state, or returned results. If multiple payload defects are present, the order above determines the reported category; every listed defect is still a rejection.

## Test matrix

### Pure validator and accumulator tests (`engine_test.go`)

Use expected `[A,B,C]` unless a row says otherwise. Every direct validator or accumulator fixture used to exercise payload validation, including rejection cases, must have a valid embedded header (`OK:true`, empty `Error`, and non-error `Type`); only the dedicated header tests use bad headers.

| Case | Fixture | Required assertion |
|---|---|---|
| Ordered | IDs `[A,B,C]`, counts `[1,2,3]` | Accepted; returned vector is `[1,2,3]`. |
| Zero counts | IDs `[A,B,C]`, counts `[0,0,0]` | Accepted; adds zero. |
| Repeated accumulation | First counts `[1,2,3]`, second ordered counts `[4,5,6]` | Starting from zero, final total is exactly `[5,7,9]`. |
| Reordered | IDs `[B,A,C]`, counts `[20,10,30]` | Rejected as reordered; counts are not realigned. |
| Missing IDs | `cell_ids` omitted, otherwise valid counts | Rejected; no positional fallback. |
| Null IDs, nonempty expected | `cell_ids:null` | Rejected. |
| Non-array IDs | `cell_ids:{}` or `cell_ids:"A"` | Rejected. |
| ID length mismatch | IDs `[A,B]`, counts `[1,2]` | Rejected. |
| Null ID element with expected zero | Expected `[0,A,B]`, IDs `[null,A,B]`, counts `[1,2,3]` | Rejected as null; it must not become synthetic ID zero and pass. |
| Duplicate IDs | IDs `[A,A,C]` | Rejected as duplicate. |
| Unexpected ID | IDs `[A,B,D]` | Rejected as unexpected. |
| Duplicate expected configuration | Expected `[A,A,B]` | Rejected before response payload acceptance. |
| Missing counts | Valid IDs, `counts` omitted | Rejected. |
| Null counts | Valid IDs, `counts:null` | Rejected, including for empty expected. |
| Non-array counts | Valid IDs, `counts:{}` | Rejected. |
| Count length mismatch | IDs `[A,B,C]`, counts `[1,2]` | Rejected before accumulation. |
| Null count element | IDs `[A,B,C]`, counts `[1,null,3]` | Rejected; null must not become zero. |
| Invalid uint32 values | Negative, overflowing, fractional, or string ID/count elements | Rejected without accumulation. |
| Empty readout, explicit arrays | Expected `[]`, `cell_ids:[]`, `counts:[]` | Accepted as an empty vector. |
| Empty readout, current null encoding | Expected `[]`, `cell_ids:null`, `counts:[]` | Accepted only as the explicit empty-list encoding. |
| Empty readout, omitted IDs | Expected `[]`, `cell_ids` omitted, `counts:[]` | Rejected. |
| Empty readout, invalid counts | Expected `[]`, explicit empty IDs, `counts:null` or omitted counts | Rejected. |
| Accumulator shape mismatch | `len(total) != len(expected)` | Rejected; total unchanged. |

For every nonempty rejection case, initialize `total` to a nonzero synthetic vector, call `accumulateFlydResponse`, require an error, and compare `total` element-for-element with its original value. Include a valid first response followed by a rejected response with large counts; the prior total must remain exactly the post-first-response value. A direct validator rejection should return no count vector.

### Header and decoding-scope tests

| Path | Required cases |
|---|---|
| Shared header/helper and tick decoder | Reject `type:"error"` with `ok:true`, `ok:false`, and `ok:true` with nonempty `Error`; reject missing/false `ok`. Valid headers with missing IDs reach payload validation and are rejected there. |
| Connect | A successful response with no tick IDs/counts is accepted. The three bad header forms are rejected before the `N` check. Existing `N` mismatch behavior remains. |
| Forget | A successful legacy response with no IDs/counts is accepted. Bad headers are rejected. A present non-array legacy `counts` value still fails typed JSON decoding; no tick validator is called. |
| Direct accumulator | Each bad header form is rejected at function entry and leaves a nonzero total unchanged, even with otherwise valid raw payloads. |

### Fake-server `RunDetailed` tests (`flyd_test.go`)

| Scenario | Required assertion |
|---|---|
| Valid ordered first tick, then reordered second tick with large counts | Error and `result == nil`; no partial stage/run result is returned. The accumulator unit test proves the rejected tick did not alter the prior total. |
| Valid first tick, then count-length-mismatched second tick | Error and `result == nil`. |
| Invalid first tick (missing IDs, null ID element, or null count element) | Error and `result == nil`; no counts are accepted from that tick. |
| Error header on a tick, including `type:"error", ok:true` and nonempty `Error` with `ok:true` | Decoder/`RunDetailed` error and `result == nil`, even without IDs/counts. |
| Valid ordered zero-count ticks across stages | Exact per-stage zero vectors, spike totals, and stage boundaries; accumulators do not leak between stages. |
| Empty readout with explicit `cell_ids:[]` and with `cell_ids:null`, both with `counts:[]` | Accepted; omitted IDs or null/omitted counts produce an error and nil result. |
| Connect and Forget compatibility | Connect success without tick fields and Forget success without tick fields are accepted; bad headers are rejected; legacy Forget payload type checking is retained. |

Update `TestFlydEngineChunksTicksAndLearnsOnce` and `TestFlydDetailedLearnsBeforeQuietAndStops` so every normal fake tick response includes `cell_ids` equal to its synthetic `connect.Readout` and a matching count length. In the first test, make the Forget response a legacy success without tick IDs, proving that Forget does not acquire the new requirement. New fake servers should echo their synthetic connect readout rather than introducing catalogue or external cell IDs.

### Aliasing and atomicity tests

For each aliasing direction, independently decode a valid raw `counts` payload into a fresh source `[]uint32` and call `validateFlydResponse` with a fresh response. In the first direction, mutate the returned vector and verify the source and `expected` retain their original values. In the second direction, mutate the source and verify the returned vector retains its original values. Also verify a rejected accumulator call leaves the prior total unchanged and a successful second call produces the exact expected sum. These tests must compare actual slices, not unrelated raw JSON bytes.

## Future verification commands

Do not run these while the sim latch owns `cmd/wiretest`. After implementation is authorized, format only the three scoped files and run the offline package checks with the bundle variable unset:

```sh
gofmt -w cmd/wiretest/engine.go cmd/wiretest/engine_test.go cmd/wiretest/flyd_test.go
env -u FLYCRAFT_BUNDLE go test -count=1 ./cmd/wiretest
env -u FLYCRAFT_BUNDLE go test -race -count=1 ./cmd/wiretest
env -u FLYCRAFT_BUNDLE go vet ./cmd/wiretest
```

No real flyd integration command is authorized by this plan. Any later real integration run requires a separate opt-in task with explicit authorization and must not be represented as having been run here.

## Unresolved issues and limits

There is no unresolved design blocker in the scoped wiretest plan. The remaining limitations are verification limits, not measured results: real flyd/card integration is opt-in and unrun, older tick peers without IDs are intentionally rejected, and the separate `flyclient` implementation is read-only reference scope and is not changed or certified by this plan. The explicit null-ID exception for an empty readout must remain covered by tests so it cannot be broadened accidentally.

## Planning-task checks

Only this document was edited. No tests, experiments, source edits, bundle/cell-data or latch-output reads, external service access, background processes, staging, or commits were performed. The scoped privacy scan found no prohibited patterns, and both scoped whitespace checks (`git diff --check` and `git diff --no-index --check`) produced no diagnostics.

This document records a plan only. It is not an implementation, test run, experiment, flyd result, Task 7 closure, or Stage 2 closure.
