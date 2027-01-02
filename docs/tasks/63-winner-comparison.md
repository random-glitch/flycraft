# Task 63: saved Evolver winner comparison

## What and why

Stage 6b requires every generation's best to remain inspectable so generation 1 can be shown beside generation 100. Add a bounded JSON export of the existing saved `Report` winners and a made-up, accessible flyview comparison. This is display/export code only: do not change evolution, scoring, checkpoint semantics, or the existing seven-column CSV.

## Allowed files

Edit only `evolve/`, `flyview/`, and this spec. Do not edit other packages, `PLAN.md`, `README.md`, `NEEDS.md`, module files, `go.sh`, or `.gitignore`. Do not commit.

## Required implementation

- Export both arms' every-generation `Best` records from an existing `Report`, including the complete synthetic `Genome`, parent label, complete mutation log, practice/unseen means, and practice/unseen outcome counts. Preserve generation numbers and arm identity. Do not export private bundle/FlyWire data or change the checkpoint format.
- Add strict Go and JavaScript readers for that versioned JSON. Reject unknown/missing fields, trailing data, non-finite or unsafe numbers, duplicate/misaligned generations, invalid genomes/mutation events, excessive bytes/rows/labels/links/events, and malformed outcome counts. Rejection must be atomic.
- Prove Go-to-JavaScript compatibility with JSON actually produced by the Go exporter, including a checkpoint save/load round trip. Do not hand-maintain a second incompatible schema.
- Add a made-up three-generation demonstration with generation selectors defaulting to first and latest. Show generation 1 beside generation 3, with selection and random-parent arms explicitly labeled, all genome scalar settings, grown-link details, parent labels, mutation events, means, and outcome counts. Use text/table semantics, not color alone, and label it clearly as made-up demonstration data rather than a training result.
- Preserve all existing live/growth/curve behavior and APIs. No server, real training run, browser claim, planner, target picker, or motor policy.

## Done means — fixed before implementation/tests

1. Run exactly `env -u FLYCRAFT_BUNDLE go test -count=1 ./evolve ./flyview`, `env -u FLYCRAFT_BUNDLE go test -race -count=1 ./evolve ./flyview`, `env -u FLYCRAFT_BUNDLE go vet ./evolve ./flyview`, `gofmt -l evolve flyview`, `node --test flyview/*.test.js`, `git diff --check`, and scoped whitespace checks for every new untracked file in the allowed paths.
2. Unit tests prove exact export of generation 1 and generation 3 for both arms from a synthetic report, including full genomes, parent labels, mutation logs, means, and outcome counts; a checkpoint save/load round trip must produce identical winner JSON. Existing checkpoint and CSV tests must remain unchanged and passing.
3. Go and Node tests prove actual exporter/reader compatibility and atomic rejection of malformed, unknown, duplicate, non-finite, overflowing, and over-limit inputs. Fixed demonstration data must contain three generations and default to comparing generations 1 and 3.
4. Append exact commands, complete outputs, files changed, every intermediate failure, and limitations to this spec. Scan all changed/new text for private identifiers, bundle metadata, credentials, machine paths, and AI-tool/model mentions. No real evolution/training/browser result or Stage 6b completion claim; do not tick `PLAN.md`.

## Rules

Go plus existing plain JavaScript/CSS/HTML; no new dependency and no code comments unless needed for an existing embed directive. Synthetic made-up data only. The brain decides and the body obeys. Leave no background process or temporary artifact and do not commit.

## Verification record

### Files changed

- Modified: `flyview/assets.go`, `flyview/http.go`, `flyview/page.css`, `flyview/page.html`, `flyview/page.js`.
- Added or updated in the allowed scope: `docs/tasks/63-winner-comparison.md`, `evolve/winners.go`, `evolve/winners_parse.go`, `evolve/winners_test.go`, `flyview/winners.js`, `flyview/winners.test.js`, `flyview/winners_demo.json`, `flyview/winners_test.go`.
- Existing checkpoint and CSV tests were not edited. Unrelated pre-existing worktree changes were left untouched.
- The temporary fixture generator was removed. No server, background process, real training run, or browser session was started.

### Final commands and complete outputs

1. `env -u FLYCRAFT_BUNDLE go test -count=1 ./evolve ./flyview`

   ```text
   ok  	github.com/random-glitch/flycraft/evolve	1.843s
   ok  	github.com/random-glitch/flycraft/flyview	0.241s
   ```

2. `env -u FLYCRAFT_BUNDLE go test -race -count=1 ./evolve ./flyview`

   ```text
   ok  	github.com/random-glitch/flycraft/evolve	13.777s
   ok  	github.com/random-glitch/flycraft/flyview	1.292s
   ```

3. `env -u FLYCRAFT_BUNDLE go vet ./evolve ./flyview`

   ```text
   (no output)
   ```

4. `gofmt -l evolve flyview`

   ```text
   (no output)
   ```

5. `node --test flyview/*.test.js`

   ```text
   TAP version 13
   # Subtest: curve page includes an accessible made-up pane without changing existing panes
   ok 1 - curve page includes an accessible made-up pane without changing existing panes
     ---
     duration_ms: 1.269378
     type: 'test'
   ...
   # Subtest: fixed made-up generations preserve both arms, ties, and regressions
   ok 2 - fixed made-up generations preserve both arms, ties, and regressions
     ---
     duration_ms: 1.62509
     type: 'test'
   ...
   # Subtest: SVG axes, four labelled styles, markers, and exact table readback are rendered
   ok 3 - SVG axes, four labelled styles, markers, and exact table readback are rendered
     ---
     duration_ms: 3.599273
     type: 'test'
   ...
   # Subtest: quoted existing CSV labels remain text and read back exactly
   ok 4 - quoted existing CSV labels remain text and read back exactly
     ---
     duration_ms: 0.450261
     type: 'test'
   ...
   # Subtest: malformed input is rejected atomically and preserves the last good pane
   ok 5 - malformed input is rejected atomically and preserves the last good pane
     ---
     duration_ms: 16.553504
     type: 'test'
   ...
   # Subtest: row bound is enforced independently of the input byte bound
   ok 6 - row bound is enforced independently of the input byte bound
     ---
     duration_ms: 15.006449
     type: 'test'
   ...
   # Subtest: valid model updates replace the pane while malformed updates do not
   ok 7 - valid model updates replace the pane while malformed updates do not
     ---
     duration_ms: 0.693715
     type: 'test'
   ...
   # Subtest: growth page, stream, classes, and explicit labels are present
   ok 8 - growth page, stream, classes, and explicit labels are present
     ---
     duration_ms: 0.784618
     type: 'test'
   ...
   # Subtest: added/removed and neuron/link events have distinct classes and text labels
   ok 9 - added/removed and neuron/link events have distinct classes and text labels
     ---
     duration_ms: 1.818828
     type: 'test'
   ...
   # Subtest: growth IDs, endpoints, and reasons render as escaped text
   ok 10 - growth IDs, endpoints, and reasons render as escaped text
     ---
     duration_ms: 0.284602
     type: 'test'
   ...
   # Subtest: malformed, duplicate, and older growth events preserve the last good state
   ok 11 - malformed, duplicate, and older growth events preserve the last good state
     ---
     duration_ms: 0.870274
     type: 'test'
   ...
   # Subtest: growth snapshot replay rejects duplicates and accepts a bounded current-life replay
   ok 12 - growth snapshot replay rejects duplicates and accepts a bounded current-life replay
     ---
     duration_ms: 0.236092
     type: 'test'
   ...
   # Subtest: growth new life clears old events and reset prevents old-life replay
   ok 13 - growth new life clears old events and reset prevents old-life replay
     ---
     duration_ms: 0.424092
     type: 'test'
   ...
   # Subtest: growth sequence and generation safe-integer boundaries are enforced
   ok 14 - growth sequence and generation safe-integer boundaries are enforced
     ---
     duration_ms: 0.336256
     type: 'test'
   ...
   # Subtest: lead regression HISTORY_REWRITE_ACCEPTED is rejected without mutation
   ok 15 - lead regression HISTORY_REWRITE_ACCEPTED is rejected without mutation
     ---
     duration_ms: 0.282326
     type: 'test'
   ...
   # Subtest: lead regression SAME_GENERATION_LIFE_ACCEPTED is rejected without mutation
   ok 16 - lead regression SAME_GENERATION_LIFE_ACCEPTED is rejected without mutation
     ---
     duration_ms: 0.486248
     type: 'test'
   ...
   # Subtest: lead regression CONFLICTING_LATEST_ACCEPTED is rejected without mutation
   ok 17 - lead regression CONFLICTING_LATEST_ACCEPTED is rejected without mutation
     ---
     duration_ms: 0.33432
     type: 'test'
   ...
   # Subtest: lead regression NONZERO_EMPTY_ACCEPTED is rejected without mutation
   ok 18 - lead regression NONZERO_EMPTY_ACCEPTED is rejected without mutation
     ---
     duration_ms: 0.160747
     type: 'test'
   ...
   # Subtest: valid bounded-tail, identical, and initial-life snapshots remain accepted
   ok 19 - valid bounded-tail, identical, and initial-life snapshots remain accepted
     ---
     duration_ms: 0.493269
     type: 'test'
   ...
   # Subtest: page has separate game and brain panes and dependency-free scripts
   ok 20 - page has separate game and brain panes and dependency-free scripts
     ---
     duration_ms: 2.634033
     type: 'test'
   ...
   # Subtest: brain rendering keeps counts separate and escapes HTML as text
   ok 21 - brain rendering keeps counts separate and escapes HTML as text
     ---
     duration_ms: 1.41384
     type: 'test'
   ...
   # Subtest: escape flashes only for active escape cell AND explicit post jump
   ok 22 - escape flashes only for active escape cell AND explicit post jump
     ---
     duration_ms: 1.3324
     type: 'test'
   ...
   # Subtest: counts and flashing use cell IDs rather than slice positions
   ok 23 - counts and flashing use cell IDs rather than slice positions
     ---
     duration_ms: 0.256206
     type: 'test'
   ...
   # Subtest: new life clears the old frame and reset rejects old-life replay
   ok 24 - new life clears the old frame and reset rejects old-life replay
     ---
     duration_ms: 1.08576
     type: 'test'
   ...
   # Subtest: malformed events and catalogue mismatches preserve the last good tick
   ok 25 - malformed events and catalogue mismatches preserve the last good tick
     ---
     duration_ms: 0.900049
     type: 'test'
   ...
   # Subtest: snapshot followed by replay rejects duplicate and older sequences
   ok 26 - snapshot followed by replay rejects duplicate and older sequences
     ---
     duration_ms: 0.468806
     type: 'test'
   ...
   # Subtest: new-life snapshots and atomic failures cannot restore an old frame
   ok 27 - new-life snapshots and atomic failures cannot restore an old frame
     ---
     duration_ms: 0.433827
     type: 'test'
   ...
   # Subtest: frame images and all rendered text reject injected markup
   ok 28 - frame images and all rendered text reject injected markup
     ---
     duration_ms: 0.627647
     type: 'test'
   ...
   # Subtest: sequences above the JavaScript safe-integer boundary are rejected
   ok 29 - sequences above the JavaScript safe-integer boundary are rejected
     ---
     duration_ms: 0.582075
     type: 'test'
   ...
   # Subtest: fresh generation-zero snapshot accepts first tick and frame but rejects stale or invalid empty snapshots
   ok 30 - fresh generation-zero snapshot accepts first tick and frame but rejects stale or invalid empty snapshots
     ---
     duration_ms: 0.679808
     type: 'test'
   ...
   # Subtest: same-generation new_life is rejected with frame-only and mixed prior state
   ok 31 - same-generation new_life is rejected with frame-only and mixed prior state
     ---
     duration_ms: 0.324629
     type: 'test'
   ...
   # Subtest: winner page integrates the canonical demo and accessible generation selectors
   ok 32 - winner page integrates the canonical demo and accessible generation selectors
     ---
     duration_ms: 1.472879
     type: 'test'
   ...
   # Subtest: fixed demo has three generations and defaults to generations one and three
   ok 33 - fixed demo has three generations and defaults to generations one and three
     ---
     duration_ms: 16.240925
     type: 'test'
   ...
   # Subtest: aligned generation gaps retain their explicit numbers
   ok 34 - aligned generation gaps retain their explicit numbers
     ---
     duration_ms: 1.120671
     type: 'test'
   ...
   # Subtest: all four comparison columns pair the correct arm and generation
   ok 35 - all four comparison columns pair the correct arm and generation
     ---
     duration_ms: 3.996048
     type: 'test'
   ...
   # Subtest: invalid saved genomes remain readable after a Go export
   ok 36 - invalid saved genomes remain readable after a Go export
     ---
     duration_ms: 2.097777
     type: 'test'
   ...
   # Subtest: unpaired Unicode surrogates are rejected
   ok 37 - unpaired Unicode surrogates are rejected
     ---
     duration_ms: 0.455763
     type: 'test'
   ...
   # Subtest: cut outcomes cannot exceed failed outcomes and rejection is atomic
   ok 38 - cut outcomes cannot exceed failed outcomes and rejection is atomic
     ---
     duration_ms: 5.897138
     type: 'test'
   ...
   # Subtest: mutation deltas are internally consistent and clamped events remain valid
   ok 39 - mutation deltas are internally consistent and clamped events remain valid
     ---
     duration_ms: 3.587477
     type: 'test'
   ...
   # Subtest: JavaScript reader applies the same numeric safety boundaries
   ok 40 - JavaScript reader applies the same numeric safety boundaries
     ---
     duration_ms: 6.475708
     type: 'test'
   ...
   # Subtest: strict JavaScript reader rejects malformed and over-limit inputs atomically
   ok 41 - strict JavaScript reader rejects malformed and over-limit inputs atomically
     ---
     duration_ms: 57.046622
     type: 'test'
   ...
   # Subtest: malformed updates preserve the last good comparison DOM
   ok 42 - malformed updates preserve the last good comparison DOM
     ---
     duration_ms: 4.430395
     type: 'test'
   ...
   1..42
   # tests 42
   # suites 0
   # pass 42
   # fail 0
   # cancelled 0
   # skipped 0
   # todo 0
   # duration_ms 177.337709
   ```

6. `git diff --check`

   ```text
   (no output)
   ```

7. Scoped whitespace checks for every new untracked file in the allowed paths:

   ```sh
   for file in docs/tasks/63-winner-comparison.md evolve/winners.go evolve/winners_parse.go evolve/winners_test.go flyview/winners.js flyview/winners.test.js flyview/winners_demo.json flyview/winners_test.go; do git diff --no-index --check /dev/null "$file" || status=$?; if [ "${status:-0}" -gt 1 ]; then exit "$status"; fi; unset status; done
   ```

   ```text
   (no output)
   ```

### Intermediate failures and corrections

- An initial read attempt for `flyview/growth_test.js` returned `File not found` (the absolute path was redacted here); no test was run from that attempt.
- The first targeted Go regression run, `env -u FLYCRAFT_BUNDLE go test -count=1 ./evolve -run 'TestGoExporterInvalidSavedBestReadByJavaScript|TestWinnerJSONRejectsUnpairedSurrogate|TestWinnerOutcomeCutCannotExceedFailed|TestWinnerMutationConsistencyAndClamping'`, exposed these failures before the fixes:

  ```text
  --- FAIL: TestGoExporterInvalidSavedBestReadByJavaScript
      JavaScript reader failed: exit status 1: Error: arm selection generation 1: invalid genome: appetite is outside normalized [0,1]
  --- FAIL: TestWinnerOutcomeCutCannotExceedFailed
      accepted cut outcomes exceeding failed outcomes
  --- FAIL: TestWinnerMutationConsistencyAndClamping
      accepted inconsistent mutation event
  ```

  The mutation subtests were `scalar applied delta`, `zero requested delta`, `out-of-range requested delta`, and `applied delta mismatch`. One test fixture initially used an applied integer delta of `1`, which was valid; it was corrected to `0` so the malformed case was actually malformed.
- The first Node winner-test run found missing winner pane/selector IDs, and the renderer returned `made-up-g001-random_parents` in the fourth column instead of `made-up-g003-random_parents`. The fake-DOM table helper also initially counted the caption as a header row; the helper was corrected to use the actual `thead` and `tbody` children.
- An exploratory JavaScript numeric probe printed `9007199254740991.1 ACCEPT`, `9007199254740991.0000000000000001 ACCEPT`, and `1e-4000 ACCEPT`, showing that JavaScript was less strict than Go. The `1e400` probe printed `REJECT winner JSON field practice_mean is null` because the probe itself serialized `Infinity` as `null`. Both readers were then aligned and the numeric boundary tests were added.
- The targeted tests were rerun after each correction and passed before the final full finish-line run above.

### Limitations and privacy disposition

- The demonstration is synthetic made-up data. No real evolution or training result, real browser result, or Stage 6b completion is claimed. Compatibility evidence is the Go exporter/JavaScript reader tests and the synthetic checkpoint save/load round trip; the page was checked with Go rendering and fake-DOM Node tests, not a real browser.
- No real FlyWire or bundle data was accessed. Scoped review of the changed and new text found no private identifiers, bundle metadata values, credentials, absolute machine paths, or external tool/model mentions. The required environment-variable name appears only in the mandated commands; no bundle path or value was copied. Absolute paths in historical failure notes were redacted.
- Post-record `git diff --check` and scoped untracked-file whitespace checks produced no output.

### Lead review fixes

- Pre-fix lead probes were recorded before these changes:
  - An initial probe accidentally supplied an existing empty temporary checkpoint and returned `existing checkpoint is invalid: invalid checkpoint JSON: EOF`.
  - With a valid temporary path, a one-generation invalid saved best (`Valid=false`, a reason, `Appetite=2`, and negative boundary counts) completed `RunWithCheckpoint` (`checkpoint run error: <nil>`), but export failed with `arm selection generation 1: invalid genome: genome contains an unsafe or negative integer`.
  - Replacing the first made-up scalar `"delta":0` with `"delta":999` returned `parsed=true error=<nil>`.
- The exporter and both readers now retain structural UTF-8, numeric, collection, and byte bounds for invalid saved genomes while applying normalized scalar, boundary, category, endpoint, and degree rules only to valid genomes. Mutation validation now uses the saved genome validity context so real invalid-parent `Mutate` logs retain invalid `Before`/`CategoryBefore` values and safe signed link IDs.
- Scalar requested deltas are checked against appetite `[-0.05,0.05]` and the other scalar fields `[-0.01,0.01]`. Applied-delta relations and nonzero grown-link requested deltas remain enforced.
- Added regressions using actual `RunWithCheckpoint` output, actual `Mutate` logs for valid and invalid parents, negative link IDs, invalid categories/boundaries, and every scalar delta boundary in Go and JavaScript. No checkpoint or CSV implementation/test file was changed.
- No new failing command occurred after these fixes. The targeted Go run `env -u FLYCRAFT_BUNDLE go test -count=1 ./evolve -run 'TestWinnerJSONInvalidEngineGenomeCheckpointRoundTrip|TestWinnerMutationLogsFromValidAndInvalidParents|TestWinnerMutationRequestedScalarDeltaBounds|TestGoExporterInvalidSavedBestReadByJavaScript'` produced:

  ```text
  ok  	github.com/random-glitch/flycraft/evolve	0.258s
  ```

- The targeted Node run `node --test flyview/winners.test.js` produced 12 tests, 12 passed, 0 failed, with duration `129.871963` ms.

### Final verification after lead review

1. `env -u FLYCRAFT_BUNDLE go test -count=1 ./evolve ./flyview`

   ```text
   ok  	github.com/random-glitch/flycraft/evolve	2.013s
   ok  	github.com/random-glitch/flycraft/flyview	0.245s
   ```

2. `env -u FLYCRAFT_BUNDLE go test -race -count=1 ./evolve ./flyview`

   ```text
   ok  	github.com/random-glitch/flycraft/evolve	14.436s
   ok  	github.com/random-glitch/flycraft/flyview	1.291s
   ```

3. `env -u FLYCRAFT_BUNDLE go vet ./evolve ./flyview`

   ```text
   (no output)
   ```

4. `gofmt -l evolve flyview`

   ```text
   (no output)
   ```

5. `node --test flyview/*.test.js`

   ```text
   TAP version 13
   # Subtest: curve page includes an accessible made-up pane without changing existing panes
   ok 1 - curve page includes an accessible made-up pane without changing existing panes
     ---
     duration_ms: 0.992685
     type: 'test'
     ...
   # Subtest: fixed made-up generations preserve both arms, ties, and regressions
   ok 2 - fixed made-up generations preserve both arms, ties, and regressions
     ---
     duration_ms: 1.328656
     type: 'test'
     ...
   # Subtest: SVG axes, four labelled styles, markers, and exact table readback are rendered
   ok 3 - SVG axes, four labelled styles, markers, and exact table readback are rendered
     ---
     duration_ms: 2.726813
     type: 'test'
     ...
   # Subtest: quoted existing CSV labels remain text and read back exactly
   ok 4 - quoted existing CSV labels remain text and read back exactly
     ---
     duration_ms: 0.36328
     type: 'test'
     ...
   # Subtest: malformed input is rejected atomically and preserves the last good pane
   ok 5 - malformed input is rejected atomically and preserves the last good pane
     ---
     duration_ms: 7.271147
     type: 'test'
     ...
   # Subtest: row bound is enforced independently of the input byte bound
   ok 6 - row bound is enforced independently of the input byte bound
     ---
     duration_ms: 16.176522
     type: 'test'
     ...
   # Subtest: valid model updates replace the pane while malformed updates do not
   ok 7 - valid model updates replace the pane while malformed updates do not
     ---
     duration_ms: 0.552947
     type: 'test'
     ...
   # Subtest: growth page, stream, classes, and explicit labels are present
   ok 8 - growth page, stream, classes, and explicit labels are present
     ---
     duration_ms: 1.060311
     type: 'test'
     ...
   # Subtest: added/removed and neuron/link events have distinct classes and text labels
   ok 9 - added/removed and neuron/link events have distinct classes and text labels
     ---
     duration_ms: 1.945875
     type: 'test'
     ...
   # Subtest: growth IDs, endpoints, and reasons render as escaped text
   ok 10 - growth IDs, endpoints, and reasons render as escaped text
     ---
     duration_ms: 0.327013
     type: 'test'
     ...
   # Subtest: malformed, duplicate, and older growth events preserve the last good state
   ok 11 - malformed, duplicate, and older growth events preserve the last good state
     ---
     duration_ms: 1.055437
     type: 'test'
     ...
   # Subtest: growth snapshot replay rejects duplicates and accepts a bounded current-life replay
   ok 12 - growth snapshot replay rejects duplicates and accepts a bounded current-life replay
     ---
     duration_ms: 0.273526
     type: 'test'
     ...
   # Subtest: growth new life clears old events and reset prevents old-life replay
   ok 13 - growth new life clears old events and reset prevents old-life replay
     ---
     duration_ms: 0.568305
     type: 'test'
     ...
   # Subtest: growth sequence and generation safe-integer boundaries are enforced
   ok 14 - growth sequence and generation safe-integer boundaries are enforced
     ---
     duration_ms: 0.276161
     type: 'test'
     ...
   # Subtest: lead regression HISTORY_REWRITE_ACCEPTED is rejected without mutation
   ok 15 - lead regression HISTORY_REWRITE_ACCEPTED is rejected without mutation
     ---
     duration_ms: 0.234654
     type: 'test'
     ...
   # Subtest: lead regression SAME_GENERATION_LIFE_ACCEPTED is rejected without mutation
   ok 16 - lead regression SAME_GENERATION_LIFE_ACCEPTED is rejected without mutation
     ---
     duration_ms: 0.361658
     type: 'test'
     ...
   # Subtest: lead regression CONFLICTING_LATEST_ACCEPTED is rejected without mutation
   ok 17 - lead regression CONFLICTING_LATEST_ACCEPTED is rejected without mutation
     ---
     duration_ms: 0.421461
     type: 'test'
     ...
   # Subtest: lead regression NONZERO_EMPTY_ACCEPTED is rejected without mutation
   ok 18 - lead regression NONZERO_EMPTY_ACCEPTED is rejected without mutation
     ---
     duration_ms: 0.191737
     type: 'test'
     ...
   # Subtest: valid bounded-tail, identical, and initial-life snapshots remain accepted
   ok 19 - valid bounded-tail, identical, and initial-life snapshots remain accepted
     ---
     duration_ms: 0.473105
     type: 'test'
     ...
   # Subtest: page has separate game and brain panes and dependency-free scripts
   ok 20 - page has separate game and brain panes and dependency-free scripts
     ---
     duration_ms: 0.949831
     type: 'test'
     ...
   # Subtest: brain rendering keeps counts separate and escapes HTML as text
   ok 21 - brain rendering keeps counts separate and escapes HTML as text
     ---
     duration_ms: 1.021689
     type: 'test'
     ...
   # Subtest: escape flashes only for active escape cell AND explicit post jump
   ok 22 - escape flashes only for active escape cell AND explicit post jump
     ---
     duration_ms: 1.325697
     type: 'test'
     ...
   # Subtest: counts and flashing use cell IDs rather than slice positions
   ok 23 - counts and flashing use cell IDs rather than slice positions
     ---
     duration_ms: 0.215075
     type: 'test'
     ...
   # Subtest: new life clears the old frame and reset rejects old-life replay
   ok 24 - new life clears the old frame and reset rejects old-life replay
     ---
     duration_ms: 0.82007
     type: 'test'
     ...
   # Subtest: malformed events and catalogue mismatches preserve the last good tick
   ok 25 - malformed events and catalogue mismatches preserve the last good tick
     ---
     duration_ms: 0.593092
     type: 'test'
     ...
   # Subtest: snapshot followed by replay rejects duplicate and older sequences
   ok 26 - snapshot followed by replay rejects duplicate and older sequences
     ---
     duration_ms: 0.30859
     type: 'test'
     ...
   # Subtest: new-life snapshots and atomic failures cannot restore an old frame
   ok 27 - new-life snapshots and atomic failures cannot restore an old frame
     ---
     duration_ms: 0.303852
     type: 'test'
     ...
   # Subtest: frame images and all rendered text reject injected markup
   ok 28 - frame images and all rendered text reject injected markup
     ---
     duration_ms: 0.499319
     type: 'test'
     ...
   # Subtest: sequences above the JavaScript safe-integer boundary are rejected
   ok 29 - sequences above the JavaScript safe-integer boundary are rejected
     ---
     duration_ms: 0.443227
     type: 'test'
     ...
   # Subtest: fresh generation-zero snapshot accepts first tick and frame but rejects stale or invalid empty snapshots
   ok 30 - fresh generation-zero snapshot accepts first tick and frame but rejects stale or invalid empty snapshots
     ---
     duration_ms: 0.511253
     type: 'test'
     ...
   # Subtest: same-generation new_life is rejected with frame-only and mixed prior state
   ok 31 - same-generation new_life is rejected with frame-only and mixed prior state
     ---
     duration_ms: 0.246101
     type: 'test'
     ...
   # Subtest: winner page integrates the canonical demo and accessible generation selectors
   ok 32 - winner page integrates the canonical demo and accessible generation selectors
     ---
     duration_ms: 1.565289
     type: 'test'
     ...
   # Subtest: fixed demo has three generations and defaults to generations one and three
   ok 33 - fixed demo has three generations and defaults to generations one and three
     ---
     duration_ms: 16.832887
     type: 'test'
     ...
   # Subtest: aligned generation gaps retain their explicit numbers
   ok 34 - aligned generation gaps retain their explicit numbers
     ---
     duration_ms: 1.249004
     type: 'test'
     ...
   # Subtest: all four comparison columns pair the correct arm and generation
   ok 35 - all four comparison columns pair the correct arm and generation
     ---
     duration_ms: 5.155409
     type: 'test'
     ...
   # Subtest: invalid saved genomes remain readable after a Go export
   ok 36 - invalid saved genomes remain readable after a Go export
     ---
     duration_ms: 1.606495
     type: 'test'
     ...
   # Subtest: unpaired Unicode surrogates are rejected
   ok 37 - unpaired Unicode surrogates are rejected
     ---
     duration_ms: 0.6237
     type: 'test'
     ...
   # Subtest: cut outcomes cannot exceed failed outcomes and rejection is atomic
   ok 38 - cut outcomes cannot exceed failed outcomes and rejection is atomic
     ---
     duration_ms: 18.494664
     type: 'test'
     ...
   # Subtest: mutation deltas are internally consistent and clamped events remain valid
   ok 39 - mutation deltas are internally consistent and clamped events remain valid
     ---
     duration_ms: 3.357173
     type: 'test'
     ...
   # Subtest: mutation requested scalar deltas use the Mutate bounds
   ok 40 - mutation requested scalar deltas use the Mutate bounds
     ---
     duration_ms: 15.131319
     type: 'test'
     ...
   # Subtest: JavaScript reader applies the same numeric safety boundaries
   ok 41 - JavaScript reader applies the same numeric safety boundaries
     ---
     duration_ms: 6.561658
     type: 'test'
     ...
   # Subtest: strict JavaScript reader rejects malformed and over-limit inputs atomically
   ok 42 - strict JavaScript reader rejects malformed and over-limit inputs atomically
     ---
     duration_ms: 69.735098
     type: 'test'
     ...
   # Subtest: malformed updates preserve the last good comparison DOM
   ok 43 - malformed updates preserve the last good comparison DOM
     ---
     duration_ms: 4.384083
     type: 'test'
     ...
   1..43
   # tests 43
   # suites 0
   # pass 43
   # fail 0
   # cancelled 0
   # skipped 0
   # todo 0
   # duration_ms 219.178744
   ```

6. `git diff --check`

   ```text
   (no output)
   ```

7. Scoped whitespace checks for every new untracked file in the allowed paths:

   ```sh
   for file in docs/tasks/63-winner-comparison.md evolve/winners.go evolve/winners_parse.go evolve/winners_test.go flyview/winners.js flyview/winners.test.js flyview/winners_demo.json flyview/winners_test.go; do git diff --no-index --check /dev/null "$file" || status=$?; if [ "${status:-0}" -gt 1 ]; then exit "$status"; fi; unset status; done
   ```

   ```text
   (no output)
   ```

- Final limitations are unchanged: the evidence is synthetic engine/checkpoint and `Mutate` fixture testing plus Go/fake-DOM JavaScript tests, not a real training run or browser session. No real FlyWire/bundle data, credentials, private identifiers, or machine paths were added; no commit or background process was left.

### Independent lead verification

- `env -u FLYCRAFT_BUNDLE go test -count=1 ./evolve ./flyview` passed: `evolve 1.979s`, `flyview 0.245s`.
- `env -u FLYCRAFT_BUNDLE go test -race -count=1 ./evolve ./flyview` passed: `evolve 14.370s`, `flyview 1.298s`.
- `env -u FLYCRAFT_BUNDLE go vet ./evolve ./flyview`, `gofmt -l evolve flyview`, `git diff --check`, and the scoped tracked/untracked whitespace checks produced no output. Scoped privacy scans produced no matches.
- `node --test flyview/*.test.js` passed all 43 tests, with 0 failed and duration `192.26502` ms. The engine-backed regressions cover the invalid-checkpoint and impossible-delta probes recorded above. No real training, browser, or Stage 6b completion claim was added.
