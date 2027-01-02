# Task 34: design the flyd response-ordering fix

## What and why

Task 31 B1 found that the wiretest flyd backend sums response counts by position without validating response cell IDs. The current latch uses the sim backend and is unaffected, but no flyd-backend result may be accepted until this is fixed. Produce an exact implementation and test design while the sim latch continues; do not edit the running experiment's package.

## Allowed files

Edit only `docs/tasks/34-flyd-ordering-design.md`.

Read `cmd/wiretest/engine.go` and its tests, `cmd/flyd/service.go`, landed flyclient protocol types, `mind/mind.go`, and Task 31. Do not edit any source or other document and do not commit.

## Required investigation

1. Identify the exact flyd response schema and whether cell IDs are always present, including empty/zero-count responses and error responses.
2. Specify how the backend must map IDs to the expected `mind.ReadoutCells` order and reject missing, duplicate, unexpected, reordered, or count-length-mismatched responses before any count is accepted. State whether reordering is safely supported or must be rejected; do not silently accept ambiguity.
3. Specify compatibility behavior for older flyd responses that lack IDs. Fail closed rather than guessing order.
4. Give exact function/struct changes and made-up unit/integration test cases, including a reordered valid response if supported and proof that no partial counts are accumulated on rejection.
5. Keep all example IDs invented and non-FlyWire. Do not access bundle data, cell lists, current latch output, Minecraft, cards, or network services.

## Done means

1. The spec contains a concrete minimal fix design with file/function references, schema findings, rejection rules, and test cases.
2. It states that no code was changed, no flyd result was accepted, and the observed sim latch is unaffected by B1.
3. No experiment or background process is started. Scoped privacy review and `git diff --check` pass; record any failure exactly.

## Read-only design result

This is a static design, not an implementation or a behavioral test result. No source code was changed, no flyd result was accepted, and no experiment, test, background process, bundle/cell-data read, latch-output read, Minecraft access, card access, or network service was used. B1 is confined to the flyd backend: `simEngine` has its own readout indexing and does not consume `wireResponse`, so the observed sim latch path is unaffected by B1. No latch result is inferred here.

### Schema findings

- `cmd/flyd/service.go:27-49` defines the tick response with both `counts` and `cell_ids` (`[]uint32` in Go). On the configured path, `service.runTick` copies the configured readout into `resp.CellIDs` and allocates `resp.Counts` with the readout length at `cmd/flyd/service.go:161-165`, before engine operations. For a nonempty readout, a successful tick response therefore carries the configured IDs even when every count is zero.
- An empty readout is a special encoding case. `append([]uint32(nil), empty...)` leaves `CellIDs` nil, so the JSON field is `cell_ids:null`; `make([]uint32, 0)` gives `counts:[]`. The field is not omitted, but null must not be confused with a nonempty ID array. Error paths can return before this initialization or return a partial response, so error responses cannot be assumed to contain a complete ID/count pair.
- `flyclient.Response` has `cell_ids`, `counts`, `type`, `ok`, and `error` fields (`flyclient/client.go:58-83`). Its error handling recognizes `type:"error"` or unsuccessful `ok` at `flyclient/client.go:393-415`. The connect response is a different schema, `connectedMessage`, with `readout` but no tick `cell_ids`/`counts` (`flyclient/client.go:114-121`); tick validation must not be applied to the connect response.
- The wiretest `wireResponse` at `cmd/wiretest/engine.go:189-196` currently has no `cell_ids` field, so JSON decoding discards it. `RunDetailed` checks only `len(response.Counts)` and then adds counts by position at `cmd/wiretest/engine.go:328-333`. The expected order is `e.readout`, copied from the caller and sent in the connect message (`cmd/wiretest/engine.go:198-206,218`); callers derive it with `mind.ReadoutCells`, whose category-ordered, distinct list is defined at `mind/mind.go:174-219`. `mind.Out` consumes counts in that same order at `mind/mind.go:248-269`.

### Exact implementation design

Make the following changes only when implementation is authorized; they are not made by this task.

1. In `cmd/wiretest/engine.go`, extend `wireResponse` with `Type string` and presence-aware raw wire fields:

   ```go
   Type      string          `json:"type"`
   Counts    json.RawMessage `json:"counts"`
   CellIDs   json.RawMessage `json:"cell_ids"`
   ```

   Keep the existing `OK`, `Error`, `N`, `StepsDone`, and `TickSpikes` fields. Raw messages are used deliberately: a plain slice cannot distinguish an omitted field from an explicit null, which matters for empty readouts and older responses. Decode the raw fields into slices only inside tick validation.

2. Tighten `decodeFlydResponse` so a response is rejected when `Type == "error"`, `!OK`, or `Error != ""`, before any count validation or accumulation. A missing `ok` remains unsuccessful because it decodes to false. This handles error responses even if they happen to contain IDs or counts; no error response is a count-bearing success.

3. Add a pure validator with this contract:

   ```go
   func validateFlydResponse(expected []uint32, response wireResponse) ([]uint32, error)
   ```

   It returns a newly allocated count vector in `expected` order and never mutates the caller's accumulator. Its exact checks, in order, are:

   - Build an ID-to-expected-slot map from `expected`; reject duplicate expected IDs as an ambiguous configuration. Do not sort the expected list or substitute another order.
   - Require the `cell_ids` field to be present. An omitted field is always an error, including for an empty expected readout. For a nonempty expected readout, null, a non-array value, or a length different from `expected` is an error. For an empty expected readout, explicit `cell_ids:null` (the current flyd empty-slice encoding) or explicit `cell_ids:[]` is accepted only as an explicit empty list; an omitted field is still rejected.
   - Require every response ID to occur exactly once, to occur in `expected`, and to occupy the same slot as in `expected`. Reject duplicates, unexpected IDs, and reordered IDs with distinct error categories. A same-set/different-order response is rejected as `reordered`; this minimal fix does not sort or permute counts. Although an ID map could support a permutation, reordering is intentionally not supported here, and there is no positional fallback.
   - Only after the ID checks pass, require `counts` to be present and non-null, decode it as an array, and require `len(counts) == len(cell_ids) == len(expected)`. Missing/null counts and every length mismatch are errors. Zero values in an otherwise correctly sized array are valid.
   - Copy the validated counts into the returned vector in expected order. No count value is accumulated before all of these checks pass.

4. Add a small accumulation wrapper:

   ```go
   func accumulateFlydResponse(total, expected []uint32, response wireResponse) error
   ```

   It must verify `len(total) == len(expected)`, call `validateFlydResponse`, and return immediately on error without changing `total`. Only after validation succeeds does it add the returned vector to `total`.

5. Replace the positional length check and addition loop in `flydEngine.RunDetailed` (`cmd/wiretest/engine.go:328-333`) with `accumulateFlydResponse(counts, e.readout, response)`. On any error, return `nil, err` with the tick context; do not return the partially built `result` or `counts`. Stage results remain appended only after their ticks complete. `connect` and `Forget` do not consume counts, so this minimal change does not impose tick count validation on them; their existing error handling remains in force.

### Test design (future implementation)

Use only these invented sentinel IDs in examples and tests: `A = 0xF00D0001`, `B = 0xF00D0002`, `C = 0xF00D0003`, and `D = 0xF00D0004`. They are not obtained from any catalogue or FlyWire data. The expected readout in the nonempty examples is `[A, B, C]`.

1. Add table-driven unit tests for `validateFlydResponse` and `accumulateFlydResponse` in `cmd/wiretest`:

   | Case | Response | Required result |
   |---|---|---|
   | Ordered | IDs `[A,B,C]`, counts `[1,2,3]` | Accepted; returned counts are `[1,2,3]`. |
   | Repeated accumulation | A second ordered response with counts `[4,5,6]` | Accumulates to `[5,7,9]`. |
   | Zero counts | IDs `[A,B,C]`, counts `[0,0,0]` | Accepted and adds zero. |
   | Reordered | IDs `[B,A,C]`, counts `[20,10,30]` | Rejected as reordered; not silently realigned. |
   | Missing IDs | `cell_ids` omitted, with otherwise valid counts | Rejected; no fallback to expected order. |
   | Null IDs, nonempty expected | `cell_ids:null` | Rejected. |
   | Duplicate IDs | IDs `[A,A,C]` | Rejected as duplicate. |
   | Unexpected ID | IDs `[A,B,D]` | Rejected as unexpected. |
   | ID length mismatch | IDs `[A,B]`, counts `[1,2]` | Rejected. |
   | Count length mismatch | IDs `[A,B,C]`, counts `[1,2]` | Rejected before accumulation. |
   | Empty readout, explicit empty array | Expected `[]`, `cell_ids:[]`, `counts:[]` | Accepted as an empty vector. |
   | Empty readout, current null encoding | Expected `[]`, `cell_ids:null`, `counts:[]` | Accepted only as the explicit empty-list encoding. |
   | Empty readout, omitted IDs | Expected `[]`, `cell_ids` omitted, `counts:[]` | Rejected. |
   | Error response | `type:"error", ok:false`, with no IDs/counts | Rejected by the error decoder; no counts accepted. |
   | Inconsistent error response | `ok:true`, nonempty `error` | Rejected by the error decoder. |

   For every rejection case, initialize `total` to a nonzero synthetic vector, call `accumulateFlydResponse`, require an error, and assert `total` is byte-for-byte/element-for-element unchanged. Also assert that a valid response does not alias or mutate the decoded response slices.

2. Add fake-server integration tests through `flydEngine.RunDetailed` in `cmd/wiretest/flyd_test.go`, using the existing synthetic bundle/test-server pattern and synthetic IDs only:

   - Send one valid ordered tick followed by a second tick with reordered or missing IDs and large nonzero counts. Assert an error, a nil result slice, and no partial stage/run counts. Repeat with a valid first tick and a count-length-mismatched second tick.
   - Send an invalid first tick and assert that no count accumulation occurred and no result was returned.
   - Send valid ordered ticks with zero counts and verify the final vector and stage boundaries.
   - Exercise empty readout with explicit `[]` and the current explicit null encoding, plus an omitted-ID rejection.

   Update the existing fake flyd responses in `TestFlydEngineChunksTicksAndLearnsOnce` and `TestFlydDetailedLearnsBeforeQuietAndStops` to include `cell_ids` equal to their synthetic connect readout (and matching count lengths), because those responses otherwise intentionally represent the older, now-rejected format. The real flyd integration tests remain opt-in and are not run by this design task.

## Review checks

- No implementation, test, or experiment was run; no background process was started and no commit was made.
- Scoped privacy review found only the invented sentinel IDs above and no private paths, addresses, credentials, bundle contents, cell lists, or latch output in this document. An initial grep with `path` set to the file was not scoped as intended and returned matches in other task documents; it made no edits and no matched content was copied here. The corrected scan used `include: 34-flyd-ordering-design.md` and returned no prohibited-pattern matches.
- `git diff --check -- docs/tasks/34-flyd-ordering-design.md` passes. Because this spec is untracked, that command does not inspect its content; `git diff --no-index --check /dev/null docs/tasks/34-flyd-ordering-design.md` also passes with no whitespace diagnostics.
- Scoped status shows the intended untracked spec and untracked `cmd/wiretest/` and `mind/` trees; no source file was edited by this task. No files were staged.
