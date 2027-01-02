# Task 60: resumable Evolver checkpoints

## What and why

Implement the open requirement to save state after every generation so a run can pause without changing its trajectory. Add atomic checkpoints and exact resume to the landed synthetic Evolver; do not start a scored training run or change selection, mutation, scoring, seeds, or stop rules.

## Allowed files

Edit only `evolve/` and append results to this spec. Read `flyarena/` and `body/` for types but do not edit them. Do not edit `flyview/`, `gpu/`, `cmd/gpucheck/`, `grow/`, `mind/`, `cmd/wiretest/`, any other package, PLAN.md, README.md, NEEDS.md, module files, go.sh, or .gitignore. Do not commit.

## Required implementation

- Save a complete checkpoint after every completed generation, including manifest/ancestor/inheritance identity, both arms' full candidates, parents, best settings, mutation logs, practice/unseen outcomes, curves, evaluation/runner counts, stop state, and the exact next populations needed to continue.
- Use bounded, validated JSON and atomic same-directory temporary-write/sync/rename publication with restrictive permissions. Reject corrupt, truncated, trailing, wrong-version, wrong-manifest, wrong-seed, invalid-genome, inconsistent-generation, and mismatched-arm checkpoints without replacing the last good checkpoint.
- Resume with a newly injected controller factory and reproduce the uninterrupted report exactly, including subsequent mutations, random-parent choices, scores, logs, stop reason, and evaluation/runner counts. Preserve the existing random streams; deterministic state reconstruction is allowed, but changing seeds or mutation order is not. Completed generations must not be evaluated again.
- Keep the existing `Run` behavior unchanged. A checkpointed uninterrupted synthetic run must match it. A failed checkpoint write must stop the run explicitly; no silent continuation without the required saved state.

## Done means — fixed before implementation/tests

1. Run exactly `env -u FLYCRAFT_BUNDLE go test -count=1 ./evolve`, `env -u FLYCRAFT_BUNDLE go test -race -count=1 ./evolve`, `env -u FLYCRAFT_BUNDLE go vet ./evolve`, `gofmt -l evolve`, `git diff --check`, and scoped tracked/untracked whitespace checks.
2. Fixed-seed made-up tests prove a checkpoint after every generation, complete saved settings/parents/mutations/outcomes for both arms, atomic failure handling, deep-copy/ownership behavior, and rejection of every corruption class above.
3. For several small fixed manifests, compare uninterrupted, checkpointed, and resumed reports field-by-field. Resume at intermediate generations and prove identical later children, random parents, curves, stop state, and counts with zero repeated completed-generation factory calls. Do not retry seeds or weaken equality after a mismatch.
4. Append exact files, commands, observed results, every intermediate failure, and limitations. State that no real training, real-Minecraft exam, improvement claim, GPU run, or Stage 6b/9 completion claim was produced. Do not tick PLAN.md.

## Rules

Go only, standard library and existing tracked dependencies. The brain decides and the body obeys; add no controller policy, planner, target picker, or unstick behavior. Use made-up fixtures only, with no real bundle, private data, external process, or background process.

## Implementation and verification record

- Changed files: `evolve/engine.go`, `evolve/checkpoint.go`, `evolve/checkpoint_test.go`, and this spec. No other package, module file, `PLAN.md`, `README.md`, or commit was changed.
- Added `RunWithCheckpoint`, `RunWithCheckpointUntil`, `ResumeFromCheckpoint`, `ResumeFromCheckpointFor`, `Engine.Resume`, `LoadCheckpoint`, and `SaveCheckpoint`. A checkpoint contains both complete arm reports, identity, stop state, and the already-bred next populations. JSON is capped at 64 MiB, strictly decoded with unknown-field rejection, and published by a 0600 same-directory temporary file followed by write/sync/close/rename.
- Resume reconstructs random streams 0, 1, and 2 by deterministic replay of initial population, parent choice, and breeding from the saved identity and generations. Loading and replay do not call the controller factory; the saved next populations are evaluated only when their generation is reached.
- Fixed-seed synthetic tests compare uninterrupted, checkpointed, intermediate-paused, and resumed reports with `reflect.DeepEqual`, including children, random parents, mutation logs, outcomes, curves, stop state, and counts. They cover generation-budget, linked-ancestor, flat-stop, varied-score/matched-early-stop, invalid-genome, and failed-controller fixtures, and compare factory-call multisets to prove no completed-generation reevaluation.
- Corruption tests cover corrupt, truncated, trailing data/whitespace, wrong-version, wrong-manifest, wrong-seed, invalid-genome, inconsistent-generation, mismatched-arm, unknown-field, and oversized JSON. Atomic tests inject create/chmod/write/sync/close/rename failures, verify temporary cleanup, and verify that a failed run write stops before the next generation while preserving the last good checkpoint. Deep-copy tests cover report, manifest, genome, mutation, outcome, and next-population ownership.
- Intermediate inspection failure: `go doc math/rand/v2.Rand.MarshalBinary` reported no such method because `math/rand/v2.Rand` has no binary-state marshal API; deterministic replay was used instead of changing RNG streams.
- Intermediate failure 1: `gofmt -w evolve/checkpoint_test.go && env -u FLYCRAFT_BUNDLE go test -count=1 ./evolve` failed with `outcome 0 has the wrong arm` in the new checkpoint tests because `RunOutcome.Arm` is `arm/genome-label`, not just the arm name. Validation was corrected; the complete package then passed.
- Intermediate failure 2: the same `gofmt -w evolve/checkpoint_test.go && env -u FLYCRAFT_BUNDLE go test -count=1 ./evolve` command failed `TestCheckpointWriteFailureStopsRunExplicitly` because the harness initially incorrectly rejected generation-2 factory calls even though generation 2 must be evaluated before its checkpoint write fails. The harness assertion was corrected to reject generation 3 and later; no seed, report-equality assertion, mutation order, or stop rule was changed.
- Final post-spec-update `env -u FLYCRAFT_BUNDLE go test -count=1 ./evolve` — PASS (`ok github.com/random-glitch/flycraft/evolve 1.870s`).
- Final post-spec-update `env -u FLYCRAFT_BUNDLE go test -race -count=1 ./evolve` — PASS (`ok github.com/random-glitch/flycraft/evolve 13.032s`).
- Final `env -u FLYCRAFT_BUNDLE go vet ./evolve` — PASS with no output.
- Final `gofmt -l evolve` — PASS with no output.
- Final `git diff --check` — PASS with no output. Scoped tracked `git diff --check -- evolve` — PASS with no output.
- Final scoped untracked-file whitespace check (including this spec) — PASS with no output: `failed=0; while IFS= read -r file; do output=$(git diff --no-index --check /dev/null "$file" 2>&1); code=$?; if [ -n "$output" ] || [ "$code" -gt 1 ]; then printf '%s\n' "$output"; failed=1; fi; done < <(git ls-files --others --exclude-standard -- evolve docs/tasks/60-evolver-checkpoints.md); exit "$failed"`.
- Limitations: checkpoints are limited to 64 MiB and deterministic replay costs CPU proportional to the saved history. Tests use made-up synthetic fixtures only. No real training, real-Minecraft exam, improvement claim, GPU run, real bundle/server/card, or Stage 6b/9 completion claim was produced; no background process was left running. `PLAN.md` was not ticked and no commit was made.

## Lead independent verification

- `env -u FLYCRAFT_BUNDLE go test -count=1 ./evolve` — PASS (`ok github.com/random-glitch/flycraft/evolve 1.324s`).
- `env -u FLYCRAFT_BUNDLE go test -race -count=1 ./evolve` — PASS (`ok github.com/random-glitch/flycraft/evolve 11.620s`).
- `env -u FLYCRAFT_BUNDLE go vet ./evolve`, `gofmt -l evolve`, and `git diff --check` — PASS with no output.
- An external made-up probe compared plain, checkpointed, paused/resumed, and terminal-resumed reports field-by-field for six fixed manifest/inheritance combinations (generation budgets 2, 3, and 4). Nine intermediate resumes reproduced the uninterrupted reports and exact per-label/per-world factory-call multisets with no repeated completed-generation calls; six terminal resumes made zero factory calls. It also verified 0600 permissions, trailing-data rejection without changing the last good checkpoint, and wrong-seed rejection before factory calls: `PASS checks=30 manifests=6 pause_resumes=9 terminal_resumes=6 corruption_and_identity=2`.
- Scope remains made-up synthetic fixtures and an external temporary probe. No real training, bundle, Minecraft server, card, GPU, improvement, or Stage 6b/9 completion claim was produced.
