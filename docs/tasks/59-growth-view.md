# Task 59: show growth audit events in flyview

## What and why

Implement the display side of the open Stage 6 requirement that every added/removed link and neuron be visible in a different colour. Consume the existing `grow` audit semantics through an injected source and render made-up events in `flyview`; do not change growth rules or claim a real-brain visualization.

## Allowed files

Edit only `flyview/` and append results to this spec. Read `grow/` for audit types and semantics but do not edit or import uncommitted packages. Do not edit `gpu/`, `cmd/gpucheck/`, `mind/`, `cmd/wiretest/`, any other package, PLAN.md, README.md, NEEDS.md, module files, go.sh, or .gitignore. Do not commit.

## Required implementation

- Add an injected growth-audit source and bounded `/growth` SSE stream plus snapshot replay. Events need positive JavaScript-safe sequence/generation values, explicit life transitions, add/remove operation, neuron/link kind, origin, stable creation identity, endpoints where applicable, time, and reason. Reject malformed, duplicate, older, and old-generation events without mutating the last good state.
- Preserve the existing hub guarantees: deep copies, bounded replay with dropped-oldest metrics, slow-consumer disconnect without blocking producers, cancellation, heartbeats, close draining, and write deadlines covering Write and Flush.
- Add a browser growth pane/list. Added and removed events and neuron and link events must have distinct CSS classes/colours and explicit text labels so meaning does not depend on colour alone. Render all IDs/endpoints/reasons as text, preserve the last good state on malformed input, and prevent old-life replay from restoring cleared events.
- Keep the existing tick/frame/group-0/readout behavior and all Task 57 tests unchanged. Use only made-up numeric IDs and labels.

## Done means — fixed before implementation/tests

1. Run exactly `env -u FLYCRAFT_BUNDLE go test -count=1 ./flyview`, `env -u FLYCRAFT_BUNDLE go test -race -count=1 ./flyview`, `env -u FLYCRAFT_BUNDLE go vet ./flyview`, `gofmt -l flyview`, `node --test flyview/*.test.js`, `git diff --check`, and scoped tracked/untracked whitespace checks.
2. Go tests prove growth validation, generation/sequence rejection, atomicity, deep copies, replay bounds/metrics, both existing streams plus growth, cancellation/heartbeats/close, write-plus-Flush deadlines, and slow-consumer producer/handler shutdown.
3. Node tests prove distinct added/removed and neuron/link classes with text labels, HTML/text escaping, malformed-event atomicity, duplicate/older rejection, and new-life/reset replay behavior. Fake DOM only.
4. Append exact files, commands, observed results, every intermediate failure, and limitations. State that no real growth run, brain, bundle, server, card, browser, or Stage 6/8 completion claim was produced. Do not tick PLAN.md.

## Rules

Go and dependency-free JavaScript only. The brain decides and the body obeys; add no planner, target picker, motor policy, or unstick behavior. No real bundle, FlyWire identifier/mapping, private data, external process, or background process.

## Implementation and verification record

- Changed files: `flyview/assets.go`, `flyview/http.go`, `flyview/view.go`, `flyview/growth.go`, `flyview/page.html`, `flyview/page.css`, `flyview/page.js`, `flyview/growth.js`, `flyview/growth_test.go`, `flyview/growth_http_test.go`, `flyview/growth.test.js`, and this spec. Existing Task 57 source tests and `flyview/live.js` were not changed.
- Added numeric made-up growth audit events with safe sequence/generation/creation values, explicit `new_life`, add/remove and neuron/link kinds, origin, stable creation identity, endpoints, time, reason, and optional trigger. Added `GrowthAuditSource` injection through the existing `Run` method, `/growth` SSE replay, snapshot `growth_generation`/`growth`/`replay_growth`, and growth publication/replay/malformed metrics. Growth lifecycle state is independent of tick/frame lifecycle state.
- Growth rejection emits live error metadata without appending to the good replay buffer or changing the last good event state. Valid new-life events clear old growth replay; duplicate, older, malformed, and old-generation events are atomic rejections. Subscriber queues, deep-copy snapshots, heartbeats, cancellation, close draining, slow-consumer disconnects, and Write+Flush deadlines are shared with the existing streams.
- Added a dependency-free browser growth pane and fake-DOM renderer. `growth-added`/`growth-removed` and `growth-neuron`/`growth-link` have distinct colours, with explicit `ADDED`/`REMOVED` and `NEURON`/`LINK` text labels; IDs, endpoints, creation identity, time, origin, reason, and trigger are rendered with `textContent`.
- Intermediate failure 1: `gofmt -w flyview/growth.go flyview/growth_test.go flyview/growth_http_test.go flyview/view.go flyview/http.go flyview/assets.go && env -u FLYCRAFT_BUNDLE go test -count=1 ./flyview` failed with `--- FAIL: TestGrowthWriteDeadlineCoversFlush (2.00s)`, `growth_http_test.go:192: growth handler did not exit after write-plus-flush deadline`, and `FAIL github.com/random-glitch/flycraft/flyview 2.200s`. The fake writer's `Flush` could not return an error; a `FlushError` writer was added, the targeted rerun passed in `0.035s`, and the full package passed.
- Intermediate failure 2: `node --test --test-name-pattern='malformed, duplicate, and older growth events' flyview/growth.test.js` failed with `Missing expected exception` at `flyview/growth.test.js:156` because a snapshot could smuggle a same-generation `new_life` flag. Snapshot lifecycle validation was tightened; the targeted rerun passed 1 test, and the full Node run passed 19 tests.
- Final post-spec-update `env -u FLYCRAFT_BUNDLE go test -count=1 ./flyview` — PASS (`ok github.com/random-glitch/flycraft/flyview 0.228s`).
- Final post-spec-update `env -u FLYCRAFT_BUNDLE go test -race -count=1 ./flyview` — PASS (`ok github.com/random-glitch/flycraft/flyview 1.250s`).
- Final `env -u FLYCRAFT_BUNDLE go vet ./flyview` — PASS with no output.
- Final `gofmt -l flyview` — PASS with no output.
- Final post-spec-update `node --test flyview/*.test.js` — PASS, 19 tests, 0 failures, `duration_ms 62.082554` (fake DOM only).
- Final `git diff --check` — PASS with no output. Scoped tracked `git diff --check -- flyview` — PASS with no output.
- Final scoped untracked-file whitespace check — PASS with no output: `failed=0; while IFS= read -r file; do output=$(git diff --no-index --check /dev/null "$file" 2>&1); code=$?; if [ -n "$output" ] || [ "$code" -gt 1 ]; then printf '%s\n' "$output"; failed=1; fi; done < <(git ls-files --others --exclude-standard -- flyview docs/tasks/59-growth-view.md); exit "$failed"`.
- Limitations: synthetic made-up numeric fixtures and fake DOM/`httptest` only. No real growth run, brain, bundle, real/external server, card, browser, background process, or Stage 6/8 completion claim was produced. No real browser geometry or live behavioral result was tested. `PLAN.md` was not ticked, and no commit was made.

## Lead review snapshot-validation follow-up

- Follow-up edits are limited to `flyview/growth.js`, `flyview/growth.test.js`, and this spec. The lead reproductions were independently run with Node, `require('./flyview/growth.js')`, and valid made-up link events before the correction.
- Pre-fix `HISTORY_REWRITE_ACCEPTED tampered` — `ACCEPTED {"generation":1,"events":[[1,false,"tampered"],[2,false,"made-up link 2"]]}`. A changed reason on overlapping sequence 1 was accepted when the tail still matched.
- Pre-fix `SAME_GENERATION_LIFE_ACCEPTED [[1,true],[6,false]]` — `ACCEPTED {"generation":1,"events":[[1,true,"made-up link 1"],[6,false,"made-up link 6"]]}`. A same-generation new-life transition replaced prior history.
- Pre-fix `CONFLICTING_LATEST_ACCEPTED replay` — `ACCEPTED {"generation":1,"events":[[1,false,"made-up link 1"],[2,false,"made-up link 2"]]}`. A conflicting `snapshot.growth` was silently ignored when the replay tail matched the old latest event.
- Pre-fix `NONZERO_EMPTY_ACCEPTED 1 true` — `ACCEPTED {"generation":1,"events":[]}`. A fresh model accepted a nonzero generation with neither latest nor replay event.
- Regression-first `node --test --test-name-pattern='lead regression|valid bounded-tail' flyview/growth.test.js` — 5 tests, 4 failures, 1 pass; each lead regression failed with `Missing expected exception` / `ERR_ASSERTION`, while the valid bounded-tail/idempotent control passed (`duration_ms 47.064194`).
- Correction: normalized events are compared deeply; nonzero empty snapshots are rejected; `snapshot.growth` must equal the replay tail; every overlapping/covered current-history sequence must be identical; and a same-generation initial `new_life` is allowed only as an identical overlap with the already-accepted initial event. Validation completes before `replace`, so rejected snapshots preserve the last good model.
- Post-fix targeted `node --test --test-name-pattern='lead regression|valid bounded-tail' flyview/growth.test.js` — PASS, 5 tests, 0 failures (`duration_ms 48.572894`).
- Post-fix full `node --test flyview/*.test.js` — PASS, 24 tests, 0 failures (`duration_ms 52.291145`; fake DOM only).
- Follow-up `env -u FLYCRAFT_BUNDLE go test -count=1 ./flyview` — PASS (`ok github.com/random-glitch/flycraft/flyview 0.234s`).
- Follow-up `env -u FLYCRAFT_BUNDLE go test -race -count=1 ./flyview` — PASS (`ok github.com/random-glitch/flycraft/flyview 1.253s`).
- Follow-up `env -u FLYCRAFT_BUNDLE go vet ./flyview` and `gofmt -l flyview` — PASS with no output.
- Follow-up `git diff --check`, scoped tracked `git diff --check -- flyview`, and the scoped untracked-file whitespace loop — PASS with no output.
- Follow-up limitations remain synthetic made-up fixtures and fake DOM/`httptest`; no real browser or growth run was performed, no Stage 6/8 completion is claimed, `PLAN.md` was not ticked, and no commit was made.
- Final post-follow-up `env -u FLYCRAFT_BUNDLE go test -count=1 ./flyview` — PASS (`ok github.com/random-glitch/flycraft/flyview 0.231s`).
- Final post-follow-up `env -u FLYCRAFT_BUNDLE go test -race -count=1 ./flyview` — PASS (`ok github.com/random-glitch/flycraft/flyview 1.253s`).
- Final post-follow-up `env -u FLYCRAFT_BUNDLE go vet ./flyview` and `gofmt -l flyview` — PASS with no output.
- Final post-follow-up `node --test flyview/*.test.js` — PASS, 24 tests, 0 failures (`duration_ms 67.572521`; fake DOM only).
- Final post-follow-up `git diff --check`, scoped tracked `git diff --check -- flyview`, and scoped untracked-file whitespace loop — PASS with no output.
- Post-fix original Node reproductions — all rejected with `unchanged= true`: `HISTORY_REWRITE_ACCEPTED tampered` (`conflicting growth snapshot event`), `SAME_GENERATION_LIFE_ACCEPTED [[1,true],[6,false]]` (`growth new_life must mark a later generation`), `CONFLICTING_LATEST_ACCEPTED replay` (`growth snapshot latest event does not equal replay tail`), and `NONZERO_EMPTY_ACCEPTED 1 true` (`nonzero growth snapshot requires a latest or replay event`).

## Lead independent verification

- `env -u FLYCRAFT_BUNDLE go test -count=1 ./flyview` — PASS (`0.234s`); `env -u FLYCRAFT_BUNDLE go test -race -count=1 ./flyview` — PASS (`1.251s`); `env -u FLYCRAFT_BUNDLE go vet ./flyview`, `gofmt -l flyview`, and `git diff --check` — PASS with no output.
- `node --test flyview/*.test.js` — PASS, 24 tests, 0 failures, `duration_ms 52.781701` (fake DOM only).
- An independent Node probe reran all four lead regressions and added a covered-history omission case. Every malformed snapshot rejected without changing generation, latest event, events, sequence map, minimum generation, or awaiting-life state. A valid bounded-tail extension from sequences 1/2/3 to replay 2/3/4 was accepted.
- Scoped tracked/untracked whitespace checks and privacy scans of the changed source and this spec — PASS with no findings. Limitations remain synthetic fixtures, `httptest`, and fake DOM; no real browser, growth run, brain, server, card, or Stage 6/8 completion claim was produced.
