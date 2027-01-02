# Task 11: make flyview's cell labels readable

## What and why

In the wide `cmd/flyview` layout, memory-cell names and their spike counts overlap, and long names are cut off (for example,
`approa...`). Fix the readout layout and use the space already available in the brain panel. This is a display-only fix: the
recorded values, names-file meaning, playback behaviour, and read-only server must not change.

## Files

Work only in `cmd/flyview/` and `docs/flyview.md`. The expected changes are `page.css`, `page.js` or `page.html` if needed, and
focused tests. Do not change recordings, `record/`, `flyclient/`, `cmd/flyd/`, or any other package.

## Rules

- Keep the existing Go, HTML, CSS and plain JavaScript approach. No new dependencies and no external assets or network requests.
- Do not solve this by making the text smaller, hiding counts, or truncating names. Names may wrap; counts must remain visible.
- Let the readout groups and cells use the available width. In particular, do not leave a large empty grid area while memory
  cells are squeezed into narrow columns.
- Keep the wide desktop layout compact and keep the phone layout usable with normal page scrolling. No horizontal page overflow.
- Preserve text-safe rendering, reduced-motion behaviour, and all existing playback and server tests.
- Use only made-up cell IDs and names in test fixtures. Real recordings, real cell names and real cell numbers stay out of the repo.
- Don't commit. Don't weaken an existing test. Report any check that could not be run.

## Done means

Write these pass marks before running the checks; a failure is a result, not something to redefine after seeing it.

1. `go test ./...`, `go test -race ./cmd/flyview`, and `go vet ./...` all pass; `gofmt -l cmd/flyview` prints nothing.
2. `node --test cmd/flyview/logic.test.js` passes.
3. `go test ./cmd/flyview -run TestCellLayout -v` passes. This test must render the real embedded page in headless Firefox when
   Firefox is available, using a generated recording with 64 made-up readout cells, a memory-heavy distribution, long memory
   names, and counts including 0, single digits and at least five digits. It must check the actual DOM geometry at 1280x720,
   1600x900 and 390x844:
   - every full cell name is visible, with no ellipsis or clipped text;
   - no name rectangle intersects its count rectangle, and every count is inside its cell;
   - the document has no horizontal overflow;
   - at the two wide sizes, the memory cells use the available brain-panel width rather than being confined to narrow fixed
     columns while adjacent grid space is empty.
   If Firefox is unavailable, the test must skip with an explicit reason and the report must say that browser geometry was not
   checked; do not replace it with a claim based only on CSS text.
4. Inspect headless Firefox screenshots at 1280x720 and 390x844 with the same generated fixture. At 1280x720 the readout is
   readable without overlapping or cut-off labels; at 390x844 it remains readable with vertical scrolling if needed. Save
   screenshots only outside the repo and report what was actually inspected.
5. `docs/flyview.md` briefly describes the responsive readout behaviour and how to run the layout check. The report states the
   tested viewport sizes and fixture, and distinguishes automated geometry checks from visual inspection.

## Verification log

- Final lead runs passed uncached `go test -count=1 ./...`, `go test -race -count=1 ./cmd/flyview` (5.063 s total), `go vet ./...`,
  the `gofmt` check and all 7 Node tests.
- Firefox DOM geometry passed at 1280x720, 1600x900, 1024x768 and 390x844 with 64 made-up cells (48 memory), recorded game
  extras, an unbroken name and a six-digit count. Screenshots at 1280x720 and 390x844 were also visually inspected. No real
  cell names or IDs were used.
- Earlier runs missed the unchanged 2 s preparation mark under race at 2.515 s and 2.033285571 s. Those runs are retained as
  failures, not redefined as passes. Decoding only the response fields flyview displays removed unnecessary raw-response
  copies; the final lead race run above passed with the same mark.
