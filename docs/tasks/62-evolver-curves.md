# Task 62: plot Evolver curves in flyview

## What and why

Add the missing display side of the Stage 6b requirement to plot every generation's fixed unseen-world score and matched random-parent control. Consume the existing seven-column Evolver CSV format through a bounded parser and render made-up curves; do not change evolution, scoring, seeds, or stop rules and do not claim a training result.

## Allowed files

Edit only `flyview/` and append results to this spec. Read `evolve/csv.go` and `evolve/csv_test.go` for the format but do not edit or import `evolve/`. Do not edit `evolve/`, `gpu/`, `cmd/gpucheck/`, `grow/`, `mind/`, `cmd/wiretest/`, `motor/`, `player/`, `flybody/`, any other package, PLAN.md, README.md, NEEDS.md, module files, go.sh, or .gitignore. Do not commit.

## Required implementation

- Strictly parse the existing header and rows: `generation`, both unseen means, both practice means, and both best labels. Require positive JavaScript-safe consecutive generations starting at 1, finite scores, exact column counts, bounded input/rows/label lengths, and no trailing records. Reject malformed input without changing the last good model.
- Add a dependency-free browser curve pane showing generation on the x-axis and score on the y-axis, with distinct selection/random-parent unseen lines and separate practice-series identification. Include axes, a text/table readout, explicit series labels, and visible point markers or line styles so meaning does not depend on colour alone. Render best labels as text, never HTML.
- Preserve all existing tick/frame/growth/live behavior and tests. Use only made-up numeric values and labels.

## Done means — fixed before implementation/tests

1. Run exactly `env -u FLYCRAFT_BUNDLE go test -count=1 ./flyview`, `env -u FLYCRAFT_BUNDLE go test -race -count=1 ./flyview`, `env -u FLYCRAFT_BUNDLE go vet ./flyview`, `gofmt -l flyview`, `node --test flyview/*.test.js`, `git diff --check`, and scoped tracked/untracked whitespace checks.
2. Fixed made-up CSV fixtures with generations 1, 2, and 3 prove both arms' unseen and practice values, a tie and a regression, consecutive-generation validation, bounded input, exact rendering/readback, and text-only best-label handling.
3. Malformed headers, columns, numbers, generations, trailing data, oversized input, and HTML-like labels are rejected atomically; valid existing flyview fixtures remain unchanged.
4. Append exact files, commands, observed results, every intermediate failure, and limitations. State that no real training, real-Minecraft exam, improvement claim, browser run, or Stage 6b/8 completion claim was produced. Do not tick PLAN.md.

## Rules

Go and dependency-free JavaScript only, using existing tracked dependencies. The brain decides and the body obeys; add no controller policy, planner, target picker, or unstick behavior. Use made-up fixtures only, with no real bundle, private data, external process, or background process.

## Implementation and verification record

- Changed files: `flyview/curves.go`, `flyview/curves.js`, `flyview/curves_test.go`, `flyview/curves.test.js`, `flyview/assets.go`, `flyview/http.go`, `flyview/page.html`, `flyview/page.css`, `flyview/page.js`, and this spec. No other file was edited, no commit was made, and `PLAN.md` was not ticked.
- Added bounded strict parsing in Go and dependency-free JavaScript for the exact seven-column header, finite decimal scores, positive JavaScript-safe consecutive generations from 1, exact column counts, quoted CSV labels, bounded input (1 MiB), rows (4096), and labels (256 UTF-8 bytes), and rejection of blank/trailing records and HTML-like labels. Both models parse into temporary state before publication; `Points`/`points` return copies and `updateCurves` leaves the prior model and pane untouched on parse failure.
- Added an accessible SVG curve pane with generation and score axes, four explicitly labelled unseen/practice series, distinct dash styles and circle/square/triangle/diamond markers, a text legend, and a seven-column table readout. Best labels are assigned with `textContent`, never HTML. The page displays only the fixed made-up generations 1, 2, and 3; existing game, brain, growth, tick, frame, and live-source paths remain present and their tests pass.
- Fixed fixtures prove both arms' unseen and practice values, generation-one ties, selection unseen and practice regressions, consecutive-generation validation, input/row/label bounds, exact SVG/table readback, quoted-label text handling, and atomic rejection of malformed headers, columns, numbers, generations, trailing data, oversized inputs, and HTML-like labels. Existing game, brain, and growth fixture values and tests remain unchanged; only page/assets were extended.
- Formatting command: `gofmt -w flyview/curves.go flyview/curves_test.go` — PASS with no output.
- `env -u FLYCRAFT_BUNDLE go test -count=1 ./flyview` — PASS: `ok github.com/random-glitch/flycraft/flyview 0.235s`.
- `env -u FLYCRAFT_BUNDLE go test -race -count=1 ./flyview` — PASS: `ok github.com/random-glitch/flycraft/flyview 1.272s`.
- `env -u FLYCRAFT_BUNDLE go vet ./flyview` — PASS with no output.
- `gofmt -l flyview` — PASS with no output.
- `node --test flyview/*.test.js` — PASS: 31 tests, 31 passed, 0 failed, 0 skipped.
- `git diff --check` — PASS with no output.
- Scoped tracked check `git diff --check -- flyview docs/tasks/62-evolver-curves.md` — PASS with no output.
- Scoped untracked check — PASS with no output: `failed=0; while IFS= read -r file; do output=$(git diff --no-index --check /dev/null "$file" 2>&1); code=$?; if [ -n "$output" ] || [ "$code" -gt 1 ]; then printf '%s\n' "$output"; failed=1; fi; done < <(git ls-files --others --exclude-standard -- flyview docs/tasks/62-evolver-curves.md); exit "$failed"`.
- Final post-append `git diff --check`, scoped tracked `git diff --check -- flyview docs/tasks/62-evolver-curves.md`, and scoped untracked whitespace check — PASS with no output.
- Intermediate failures: the first spec-append edit failed because its `oldString` incorrectly included a bullet prefix not present on the Rules line; it changed nothing. The retry with the exact line succeeded. No required test, race, vet, formatting, JavaScript, or whitespace check failed.
- Limitations: only made-up numeric fixtures and labels were used. No real training, real-Minecraft exam, improvement claim, browser run, real bundle/server/card/GPU run, or Stage 6b/8 completion claim was produced. No external process or background process was left running. No commit was made.

## Lead independent verification

- `env -u FLYCRAFT_BUNDLE go test -count=1 ./flyview` — PASS (`ok github.com/random-glitch/flycraft/flyview 0.234s`).
- `env -u FLYCRAFT_BUNDLE go test -race -count=1 ./flyview` — PASS (`ok github.com/random-glitch/flycraft/flyview 1.273s`).
- `env -u FLYCRAFT_BUNDLE go vet ./flyview`, `gofmt -l flyview`, and `git diff --check` — PASS with no output.
- `node --test flyview/*.test.js` — PASS: 31 tests, 31 passed, 0 failed, 0 skipped.
- An external probe generated CSV with the real `evolve.Report.WriteCSV`, including three generations, tied/regressed scores, and a quoted comma/quote label. Both `flyview.ParseEvolverCSV` and the JavaScript parser reproduced every field exactly; trailing-blank rejection preserved each last good model. Results: `PASS actual Evolver CSV rows=3 quoted_labels=1 atomic_rejection=1` and `PASS JavaScript actual Evolver CSV rows=3 atomic_rejection=1`.
- Scope remains made-up display data and temporary external probes. No real training, improvement, browser, bundle, Minecraft, card, GPU, or Stage 6b/8 completion claim was produced.
