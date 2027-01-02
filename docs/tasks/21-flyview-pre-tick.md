# Task 21: show pre-tick server state in flyview

## What and why

Task 16 recordings distinguish pre-tick sensory/server state from post-tick state. `flyview` currently shows post-tick health, hunger, position and keys, while `pre_tick` is only generic nested text. Add a small read-only pre-tick card so playback can audit that distinction without inferring behavior.

## Allowed files

Work only in `cmd/flyview/` and `docs/flyview.md`, plus this spec. Read Task 16's `docs/flybody-live.md` and extras producer but do not edit any other package. Do not touch `flybody/`, `cmd/flybody/`, `cmd/flyreplay/`, `flyarena/`, `mind/`, `motor/`, `player/`, `record/`, `cmd/wiretest/`, `PLAN.md`, `README.md`, `NEEDS.md`, `go.mod`, `go.sum`, `go.sh`, or `.gitignore`.

## Required shape

- Add a **Pre-tick server state** card to the existing game panel. When the current tick has an object `extras.pre_tick`, show its finite numeric `position` x/y/z, `health`, `hunger` (with `food` as alias), and sensory `yaw`. Missing fields are omitted, not replaced with zero. Position accepts the same array or x/y/z object forms as the existing trail.
- Label the display plainly as pre-tick state; current health/hunger/position/keys remain the recorded post-tick values. Do not calculate movement, corrections, targets, death, or a score from the two states.
- Hide the card for recordings without `pre_tick`, preserving their existing layout and values. A wrong-typed `pre_tick` remains text-safe generic extra data rather than being partially interpreted. Known valid fields must not be duplicated as generic JSON; unknown or wrong-typed nested fields remain available as text-safe generic data with a `pre_tick` prefix.
- Use the existing embedded HTML/CSS/plain JavaScript approach, text-safe DOM operations, responsive layout, and reduced-motion behavior. No dependencies, external assets, network requests, or live browser/brain connection.

## Done means

Pass marks fixed before implementation and test runs:

1. `go test -count=1 ./cmd/flyview`, `go test -race -count=1 ./cmd/flyview`, `go vet ./cmd/flyview`, `gofmt -l cmd/flyview` with no output, `node --test cmd/flyview/logic.test.js`, and `git diff --check` all pass. Existing tests and fixtures are not weakened or dropped.
2. Made-up logic/DOM tests prove exact pre-tick position/health/hunger/food-alias/yaw display, missing-field omission, array and object positions, hidden card without `pre_tick`, wrong-type fallback, unknown nested-field preservation, and HTML-looking strings remaining text. Existing post-tick values and recordings without the new field remain unchanged.
3. `go test -count=1 ./cmd/flyview -run TestCellLayout -v` still passes when Firefox is available. Add a real-embedded-page fixture with `pre_tick` and check at 1280x720 and 390x844 that the pre-tick values are visible, post-tick values remain visible, and the document has no horizontal overflow. If Firefox is unavailable, record the explicit skip and do not claim browser geometry was checked.
4. `docs/flyview.md` documents the new card, pre/post meaning, fallback behavior, and untested limits. It states that this is recorded-data display only, not live view, reset validation, correction detection, or a scored result.

## Rules

- Existing Go/HTML/CSS/JavaScript exceptions and modules only. No FlyWire data/cell IDs, real recordings, private addresses, personal details, or machine paths in the repo.
- Display only: no planner, pathfinder, target picking, motor policy, or authored unstick behavior.
- Do not edit `PLAN.md` or `README.md`; do not commit or publish. Run targeted checks, leave no background processes, and record every intermediate failure or skipped browser check in this spec.

## Verification log

Pass marks were fixed above before implementation and test runs.

- `node --test cmd/flyview/logic.test.js` — passed, 11 tests.
- `go test -count=1 ./cmd/flyview -run TestCellLayout -v` — passed with Firefox; DOM values and fallback passed at 1280x720 and 390x844, and geometry passed at 1280x720, 1600x900, 1024x768, and 390x844. No browser skip.
- `go test -count=1 ./cmd/flyview` — passed.
- `go test -race -count=1 ./cmd/flyview` — passed.
- `go vet ./cmd/flyview` — passed with no output.
- `gofmt -l cmd/flyview` — passed with no output.
- `git diff --check` — passed with no output.

No intermediate test failures or browser skips occurred. Browser geometry and DOM checks used made-up fixtures only; no live view, reset validation, correction detection, or scored result was tested.

- Lead review repeated the uncached Go test, race test, vet, gofmt, diff and all 11 Node tests successfully. The focused real-embedded-page Firefox test also passed at 1280x720, 1600x900, 1024x768 and 390x844, including pre-tick DOM values, post-tick values, fallback and text safety. No real recording, server, card or FlyWire data was used.
