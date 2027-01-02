# Task 55: implement the Stage 6 growth engine and controls

## What and why

Implement the open Stage 6 growth-control, memory-to-appetite ablation, and append-only audit checkboxes as runnable Go code with tests. This is an engine implementation task, not a standalone document or a claim that the 30-world Stage 6 comparison passed. Stage 6 still needs the Stage 5b reward signal and a separate matched-world experiment.

## Allowed files

Add new Go files only in `grow/` and edit only `docs/tasks/55-growth-engine.md` to append the implementation/result record. Read `PLAN.md`, `docs/evolution.md`, and tracked packages for context, but edit nothing else. Do not import or edit `mind/`, `cmd/wiretest/`, `motor/`, `player/`, `flybody/`, `evolve/`, or any other uncommitted package. Use only the standard library and already tracked dependencies so `./grow` tests independently of Task 7.

## Required implementation

Follow `docs/evolution.md` without changing its proposed values or any PLAN.md mark:

- Provide deterministic Learner, Rewirer, and Grower arms over an explicit synthetic graph/event model. Learner changes only permitted link strengths; Rewirer also grows/prunes links; Grower also adds/removes memory neurons, capped at 625. Original neurons and links are never pruned.
- Inject the random source and fixed eligible endpoint/smell lists. Reward-triggered links require both endpoints active in the preceding 300 ms and start at integer strength 1. Grower neuron addition requires no memory-cell activity in that window and creates 3 random smell inputs plus 2 weak outputs. No target, direction, path, body action, or appetite endpoint is selected.
- Enforce the rulebook's per-cell/total link caps, neuron cap, two-consecutive-window firing stop, activity/use windows, minimum ages, and pruning checks. Reject invalid operations rather than retrying with different limits.
- Implement growth-off, same-amount random-link growth, same-link-and-neuron random growth, and the hand-written memory-to-appetite ablation. Rewirer/Grower fair matching includes neuron-initialization links; if equal totals cannot be reached, return an explicit incomplete comparison.
- Keep an append-only audit with sequence, tick/generation, event type, reason/trigger, synthetic endpoints or neuron identity, origin, strengths, and creation identity for removals. Removal tombstones remain visible and records are never mutated.

## Done means — fixed before implementation/tests

1. Run exactly `env -u FLYCRAFT_BUNDLE go test -count=1 ./grow`, `env -u FLYCRAFT_BUNDLE go test -race -count=1 ./grow`, `env -u FLYCRAFT_BUNDLE go vet ./grow`, and `gofmt -l grow`; tests/vet pass and gofmt prints nothing. Run `git diff --check` and scoped untracked-file whitespace checks.
2. Made-up-graph tests prove all three arm modes, original-wiring preservation, endpoint/activity rules, initialization counts/strengths, every cap and firing-stop boundary, pruning windows, deterministic random choices, and rejection without silent retry.
3. Tests prove zero-growth Learner, equal-amount random controls, explicit incomplete fair matching, appetite-link ablation without body-policy changes, and append-only add/remove audit tombstones with monotonic sequence numbers.
4. Tests use only synthetic labels/IDs and fixed seeds. No real bundle, FlyWire identifier/mapping, Minecraft server, card, GPU, background process, or scored experiment is used. Do not retry seeds or drop failures.
5. Append exact changed files, commands, observed results, every intermediate failure, and limitations to this spec. State plainly that no real-brain adapter, 30-world score, survival/learning result, or card decision was produced; do not tick PLAN.md.

## Rules

Go only; no new module. The brain decides and the body obeys. No planner, pathfinder, target picking, authored unstick behavior, or live motor policy. Do not edit PLAN.md, README.md, NEEDS.md, go.mod, go.sum, go.sh, .gitignore, or another worker's files. Do not commit. Leave no background process.

## Implementation/result record

- Changed files: `grow/engine.go`, `grow/engine_test.go`, `grow/controls_test.go`, `grow/events_test.go`, `grow/atomic_test.go`, and this spec. The engine uses only the Go standard library and made-up synthetic graph/event fixtures.
- Intermediate failure 1: the first compile-only `gofmt -w grow/engine.go && env -u FLYCRAFT_BUNDLE go test -count=1 ./grow` run failed with `grow/engine.go:1006:2: declared and not used: sequence` and `FAIL github.com/random-glitch/flycraft/grow [build failed]`. Neuron removal metadata was added; the next compile-only run passed with `[no test files]`.
- Intermediate failure 2: the first full fixture run failed `TestAppetiteAblationLeavesGrowthAndPolicyInputsUntouched` with `invalid synthetic fixture: appetite ablation requires exactly one hand-written appetite link`. The fixture's appetite marker was corrected; subsequent fixture runs passed. No failure was dropped or retried with a different seed.
- Final checks run from the repository root:
  - `env -u FLYCRAFT_BUNDLE go test -count=1 ./grow` — pass: `ok github.com/random-glitch/flycraft/grow 0.006s`.
  - `env -u FLYCRAFT_BUNDLE go test -race -count=1 ./grow` — pass: `ok github.com/random-glitch/flycraft/grow 1.015s`.
  - `env -u FLYCRAFT_BUNDLE go vet ./grow` — pass, no output.
  - `gofmt -l grow` — pass, no output.
  - `git diff --check` — pass, no output.
  - Scoped untracked-file whitespace check over `grow/*.go` and this spec using `git diff --no-index --check /dev/null FILE` — pass, no output. A no-index status of 1 with empty output was treated as a clean diff, not a whitespace error.
- The tests cover Learner/Rewirer/Grower permissions, original-wiring preservation, reward and punishment triggers, activity and use windows, initialization counts and strengths, per-cell/total/neuron caps, firing-stop boundaries and persistence, pruning and cascade tombstones, deterministic injected randomness, rejection without retry, budgets, random controls, fair-match incompleteness, appetite ablation, and append-only audit snapshots.
- Per-cell caps count currently present grown links, so pruning frees those slots; lifetime link and neuron addition budgets are not refunded. Firing windows are anchored at zero and evaluated when complete; activity/use ranges are half-open. Optional control budgets stop at matched totals, and insufficient opportunities produce an incomplete comparison.
- Limitations: this is a synthetic engine, not a real-brain adapter. `LearnLink` is a fixture strength operation, not the real brain learning rule, and no body-policy adapter was changed. No real bundle, Minecraft server, card, GPU, background process, or scored experiment was used. No real-brain adapter, 30-world score, survival/learning result, or card decision was produced; `PLAN.md` was not ticked. The proposed numerical limits remain design choices, not measurements or biological validation.

## Lead review corrections

- Lead-found correction: neuron pruning no longer uses cumulative `neuron.Spikes != 0` as a lifetime veto. It now evaluates the existing spike event stream with `hasSpikesInTrailingWindow`, using the same trailing 2,000 ms half-open window as qualifying use, after the unchanged 4,000 ms minimum age. The cumulative spike snapshot remains available but is not a pruning predicate; audit trigger text now names the trailing-window spike condition.
- The existing fired-neuron fixture now places its spike at 4,000 ms inside the 2,500–4,500 ms trailing window. `TestNeuronPruningUsesTrailingSpikeWindow` separately proves that a recent spike blocks removal and an older spike outside that window permits removal.
- Control correction: `CompareGrowthOff` requires both the Learner arm and `ControlGrowthOff`. `CompareRandomControl` now requires Rewirer/`ControlExperimental` paired with Rewirer/`ControlRandomLinks` for random-link comparisons, and Grower/`ControlExperimental` paired with Grower/`ControlRandomGrower` for random-Grower comparisons. It requires nonzero added links and, when `matchNeurons=true`, nonzero added neurons on both arms; `MatchEngines` lifetime link/neuron accounting and explicit incomplete results are unchanged.
- Added regressions for a zero-growth experimental Learner, mismatched random-link and random-Grower control pairings and arms, and matched nonzero links with zero added neurons. No numerical rule or pass mark was changed.
- Correction commands run from `/work`:
  - `gofmt -w grow/engine.go grow/engine_test.go grow/controls_test.go` — pass, no output.
  - `env -u FLYCRAFT_BUNDLE go test -count=1 ./grow` — pass: `ok github.com/random-glitch/flycraft/grow 0.004s`.
  - `env -u FLYCRAFT_BUNDLE go test -race -count=1 ./grow` — pass: `ok github.com/random-glitch/flycraft/grow 1.016s`.
  - `env -u FLYCRAFT_BUNDLE go vet ./grow` — pass, no output.
  - `gofmt -l grow` — pass, no output.
  - `git diff --check` — pass, no output.
  - Scoped untracked-file whitespace check over `grow/*.go` and this spec using `git diff --no-index --check /dev/null FILE` in a loop — pass, no output. A no-index status of 1 with empty output was treated as a clean diff, not a whitespace error.
- New failures after the lead review corrections: none. The earlier implementation failures remain recorded above; no run was dropped and no seed was retried.
- Scope and limitations: this correction touched only `grow/` and this spec. Synthetic fixtures only; no real bundle, Minecraft server, card, GPU, scored experiment, background process, or Stage 6 done claim.
- Final post-record repeat of the exact finish line: `env -u FLYCRAFT_BUNDLE go test -count=1 ./grow` passed with `ok github.com/random-glitch/flycraft/grow 0.005s`; `env -u FLYCRAFT_BUNDLE go test -race -count=1 ./grow` passed with `ok github.com/random-glitch/flycraft/grow 1.016s`; `env -u FLYCRAFT_BUNDLE go vet ./grow`, `gofmt -l grow`, `git diff --check`, and the scoped untracked whitespace loop all passed with no output. No failures occurred.

### Fair-comparison control-identity correction

- Changed files: `grow/engine.go`, `grow/controls_test.go`, and this spec. `CompareFair` now requires both the Rewirer/Grower arms and `ControlExperimental` on both engines before calling `MatchEngines`; invalid controls return the existing failure `fair comparison requires Rewirer and Grower arms`. No numerical rule, fixed pass mark, prior result, or existing test was changed.
- Added synthetic regressions with matched one-link totals for random/random, random-Rewirer/experimental-Grower, and experimental-Rewirer/random-Grower pairings. Each must be incomplete with the existing failure; the normal experimental/experimental pair must remain complete. The fixtures use only made-up labels and fixed synthetic operations.
- Adjacent validation was checked without broadening scope: `CompareRandomControl` still requires its explicit experimental/control arm pairs, and `CompareGrowthOff` still requires Learner plus `ControlGrowthOff`. `MatchEngines` remains the generic totals matcher and was not given unrelated control policy.
- Intermediate failure before the production fix: `gofmt -w grow/controls_test.go && env -u FLYCRAFT_BUNDLE go test -count=1 ./grow -run '^TestFairComparisonRequiresExperimentalControls$'` failed because all three invalid pairings returned complete matches:

  ```text
  --- FAIL: TestFairComparisonRequiresExperimentalControls (0.00s)
      --- FAIL: TestFairComparisonRequiresExperimentalControls/random_controls (0.00s)
          controls_test.go:168: fair control comparison = {Complete:true Reason: Left:{AddedLinks:1 AddedNeurons:0 InitializationLinks:0 PresentGrownLinks:1 PresentGrownNeurons:0} Right:{AddedLinks:1 AddedNeurons:0 InitializationLinks:0 PresentGrownLinks:1 PresentGrownNeurons:0}}
      --- FAIL: TestFairComparisonRequiresExperimentalControls/random_rewirer_experimental_grower (0.00s)
          controls_test.go:168: fair control comparison = {Complete:true Reason: Left:{AddedLinks:1 AddedNeurons:0 InitializationLinks:0 PresentGrownLinks:1 PresentGrownNeurons:0} Right:{AddedLinks:1 AddedNeurons:0 InitializationLinks:0 PresentGrownLinks:1 PresentGrownNeurons:0}}
      --- FAIL: TestFairComparisonRequiresExperimentalControls/experimental_rewirer_random_grower (0.00s)
          controls_test.go:168: fair control comparison = {Complete:true Reason: Left:{AddedLinks:1 AddedNeurons:0 InitializationLinks:0 PresentGrownLinks:1 PresentGrownNeurons:0} Right:{AddedLinks:1 AddedNeurons:0 InitializationLinks:0 PresentGrownLinks:1 PresentGrownNeurons:0}}
  FAIL
  FAIL	github.com/random-glitch/flycraft/grow	0.003s
  FAIL
  ```

  The regression fixture and expected failure were not changed to hide this result; the production identity guard was then corrected.
- After the fix, `gofmt -w grow/engine.go grow/controls_test.go && env -u FLYCRAFT_BUNDLE go test -count=1 ./grow -run '^TestFairComparisonRequiresExperimentalControls$'` passed. The targeted test returned `ok github.com/random-glitch/flycraft/grow 0.002s`; a separate synthetic comparison probe returned `Complete:false` with the existing arm-mismatch reason.
- Final required checks run from `/work` after the Go changes:
  - `env -u FLYCRAFT_BUNDLE go test -count=1 ./grow` — pass: `ok github.com/random-glitch/flycraft/grow 0.008s`.
  - `env -u FLYCRAFT_BUNDLE go test -race -count=1 ./grow` — pass: `ok github.com/random-glitch/flycraft/grow 1.022s`.
  - `env -u FLYCRAFT_BUNDLE go vet ./grow` — pass, no output.
  - `gofmt -l grow` — pass, no output.
  - `git diff --check` — pass, no output.
  - Scoped untracked-file whitespace loop over `grow/*.go` and this spec using `git diff --no-index --check /dev/null FILE` — pass, no output. A no-index status of 1 with empty output was treated as a clean diff, not a whitespace error.
- Limitations: this is only a synthetic comparison-validation correction. No real brain, bundle, Minecraft server, card, GPU, background process, or scored experiment was used. No real-brain adapter, 30-world score, survival/learning result, card decision, or real Stage 6 done claim was produced. `PLAN.md`, `README.md`, module files, and other packages were not edited, and no commit was made.
