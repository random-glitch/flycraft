# Task 23: preregister Stage 6b evolution controls

## What and why

PLAN.md Stage 6b requires unseen-world scoring, a random-parent control, saved generation winners and a real-Minecraft final exam. Write those rules before any evolution run so later curves cannot be made to look better by changing selection or evaluation afterward. This is documentation only and independent of Task 22's within-life growth rulebook.

## Allowed files

Create and edit only `docs/evolver.md` and this spec. Read `PLAN.md`, `docs/evolution.md`, `docs/flyarena.md`, and `docs/cell-papers.md` for context but do not edit them. Task 22 may be active; do not change its files. Do not touch any Go package, `README.md`, `PLAN.md`, `NEEDS.md`, `go.mod`, `go.sum`, `go.sh`, `.gitignore`, or another task's files.

## Required content

- Define one generation, parent selection, inheritance and mutation using PLAN.md: about 20 flies per short life, a fixed number of parents, small random changes, and saved winners. Appetites, learning/forgetting/reward settings and permitted growth settings may change; the original 15.1M connections and body code may not.
- Give explicit proposed numeric values for population, parent count, life length, mutation ranges, evaluation seeds/worlds and generation budget. Label all as design choices, not measurements. State that they must be frozen before results are seen and that later changes require a new preregistered run.
- Define the random-parent control with the same population, generations, mutation budget and evaluation compute. Define fixed unseen-world scoring separately from practice worlds, including how ties and failed/cut runs are counted rather than dropped.
- Require every generation's best and random-parent scores to be saved and plotted, including regressions and flat periods. Define the stop rule: flat unseen-world score for 30 generations means stop and publish the curve; practice-only improvement is not evidence of general improvement.
- Define the final real-Minecraft exam on the same 30 matched worlds as the other arms, with real brain, shuffled wiring, coin-flip and learning-off controls kept distinct. No live run is authorized by this document.
- Require inherited-grown-link runs with and without inheritance and label that shortcut as not biological inheritance of learning. Keep Stage 6 random-growth controls distinct from Stage 6b random-parent selection.
- State exactly what is not produced by this task: no evolution code, training, card/GPU run, scored result, survival claim, or evidence that later generations always improve.

## Done means

Pass marks fixed before drafting:

1. `test -s docs/evolver.md` and `git diff --check` pass. Every local markdown link resolves; no external URL is invented.
2. The document contains every Required content item, explicit numeric proposals with no TBD, separate random-parent and random-growth controls, and the unchanged PLAN.md stop/final-exam rules.
3. A privacy scan of the two allowed files finds no FlyWire cell IDs, bundle contents, recordings, personal details, private addresses, keys, or machine paths.
4. The document plainly labels all numerical choices as proposals and records that no experiment or scored run was performed. No pass mark is weakened and no result is claimed.

## Rules

- Documentation only; no training, scored runs, seeds, wiring changes, or background processes.
- Do not commit or publish. Record intermediate failures in this spec and return exact checks run.

## Completion record

- Created `docs/evolver.md` as documentation only and updated this spec with the completion record. No evolution code, training, card/GPU run, scored result, survival claim, seed execution, wiring change, or background process was produced.
- Lead-review correction (before commit): the earlier grown-link strength row used normalized floating-point values inconsistent with the local integer model. It was replaced with proposed nonnegative integer strength units `[0, 255]` and nonzero integer deltas `[-8, +8]`; Task 22's initial strength `1` is included and the values fit `int32`. The document now uses the local learnable-weight fixed-point convention, states that there is no hidden normalized floating-point mapping, and specifies pre-run external integer/configuration mappings for normalized appetite, learning, forgetting/recovery, reward, and growth settings. The earlier version is not claimed to have passed final review; this correction record supersedes that completion text.
- Fixed checks rerun after that correction from the repository root:
  - `test -s docs/evolver.md && git diff --check` — pass.
  - Inline Python validation over exactly `docs/evolver.md` and this spec — pass: local Markdown links resolve, no external URL was added, whitespace is clean, the new document has no unresolved placeholders, and the targeted privacy scan found no actual FlyWire cell IDs, bundle contents, recordings, personal details, private addresses, key material, or machine paths.
  - Required-content assertion check over `docs/evolver.md` — pass: explicit proposed numeric population, parent, life, mutation, evaluation, and generation values; integer grown-link range/delta and external mappings; separate random-parent/random-growth controls; retained stop and final-exam rules.
- Intermediate automated check failures: none. Lead review found the documentation inconsistency described above; it was corrected before the final checks.
- Limitations: no evolution code, training, card/GPU run, scored result, survival claim, or evidence that later generations always improve was produced. All proposed numerical choices are labeled as design choices to freeze before results; local integer-model conventions are cited as code evidence, not measurements of safe settings. No pass mark or PLAN.md stop rule was changed, and no Task 22 file was edited.
- Lead final review repeated the nonempty/diff and scoped privacy checks, resolved every local link, and verified the `int32` edge weight and eight-fractional-bit learnable-weight convention in `brain/brain.go` and `docs/tasks/01-flysim.md`. The `[0,255]` range, deltas and external mappings remain proposals, not measured or safe settings. Any ordinary-link versus learnable-link destination conversion must be explicit in the frozen pre-run manifest; no experiment is authorized by this document.
