# Task 22: write Stage 6 growth rules and limits before any scored run

## What and why

PLAN.md Stage 6 requires the growth rule and limits to be written down before any scored run. Draft that standalone rulebook now, without implementing growth, changing wiring, or running a scored experiment. This is independent documentation work while the decision, live-adapter and flyview tasks remain disjoint.

## Allowed files

Create and edit only `docs/evolution.md` and this spec. Read `PLAN.md`, `docs/cell-papers.md`, `docs/flyarena.md`, and `docs/wiring-probe.md` for context, but do not edit them. Do not touch any Go package, `README.md`, `PLAN.md`, `NEEDS.md`, `go.mod`, `go.sum`, `go.sh`, `.gitignore`, or another task's files.

## Required content

- Define Learner, Rewirer and Grower exactly as PLAN.md does: link-strength learning; optional link growth/pruning; and optional memory-neuron growth capped at 625. State that original wiring stays fixed except for the explicitly allowed learnable/grown links.
- Specify allowed new-link endpoints: memory cells to memory output cells and an external fixed list of steering, walking and feeding cells. No target selection, pathfinding, planner, authored unstick rule, or body-policy change is allowed.
- Specify when a memory neuron may be added or removed, its random smell inputs and initially weak outputs. Label every numerical choice as a proposed design choice, not a measurement or published biological fact.
- Before any scored run, give explicit initial numeric values and evaluation windows for maximum new links per cell, total new links, total new neurons (at most 625), the overall-firing growth stop threshold, and the unused-link/neuron removal criteria. Explain that these values must be frozen before seeing scored results and that changing them afterward requires a new preregistered run.
- Require Rewirer and Grower to receive the same total number of new links in their fair comparison. Define growth-off and random-growth controls with the same amount of growth, plus the hand-written memory-to-appetite-link ablation. Keep Stage 6b random-parent selection separate rather than silently mixing it into Stage 6.
- Define an append-only audit record for every added/removed link and neuron, including tick or generation, reason, endpoints or neuron identity, initial strength, and the applicable cap/trigger. Real cell identities and wiring data stay outside the repo; examples must use made-up labels. State how flyview can distinguish additions from original wiring.
- Preserve the PLAN.md scoring and stop rules: matched unseen worlds, publish losses, and if growth does not beat random growth in flysim it stays off the card. Do not claim that growth works, that adult flies grow many neurons, or that random smell inputs are biologically validated. Identify what the accessible papers do and do not support using only existing local evidence.

## Done means

Pass marks fixed before drafting:

1. `test -s docs/evolution.md` and `git diff --check` pass. Every local markdown link in the new document resolves to an existing file; no external URL is invented.
2. Lead-readable checklists in the document cover every item under Required content, including all numeric limits/windows and all controls. No numerical limit is left as TBD and none is described as measured.
3. The document explicitly says no growth code, card image, wiring bundle, scored run, survival result, or learning result was produced or tested by this task.
4. Privacy scan of the two allowed files finds no FlyWire cell IDs, bundle contents, recordings, personal details, private addresses, keys, or machine paths. No pass mark or PLAN.md stop rule is weakened.

## Rules

- Documentation only; no scored runs, seeds, wiring changes, or background processes.
- Do not commit or publish. Record any intermediate failure in this spec and return the exact checks run.

## Completion record

- Created `docs/evolution.md` as documentation only. No growth code, card image, wiring bundle, scored run, survival result, learning result, seed, wiring change, or background process was produced or tested.
- Fixed checks run from the repository root:
  - `test -s docs/evolution.md` — pass.
  - `git diff --check` — pass.
  - Local Markdown link resolution — pass; `../PLAN.md`, `cell-papers.md`, `flyarena.md`, and `wiring-probe.md` all exist.
  - Privacy scan of `docs/evolution.md` and this spec — pass; no actual FlyWire cell IDs, bundle contents, recordings, personal details, private addresses, keys, or machine paths found. Examples use made-up labels.
  - Whitespace and unresolved-placeholder scan — pass; no trailing whitespace or unresolved placeholders in the new document.
- Intermediate failure: an initial privacy scan was scoped too broadly and returned unrelated existing files. That out-of-scope output was not used as evidence; the required scan restricted to the two allowed files was then run and passed. No pass mark or PLAN.md stop rule was changed.
- Intermediate design correction: the first draft's same-opportunity Rewirer matching could conflict with the no-active-memory neuron trigger; the final rule uses later eligible reward events and marks unmatched comparisons incomplete.
- Limitations: no growth code or scored experiment was run. All proposed numerical limits and windows are design choices, not measurements or biological validation. No card, survival, or learning result is claimed.
- Lead review read the complete rulebook, repeated the nonempty/diff and scoped privacy checks, and resolved all four local links. The numerical values remain proposals to freeze before any experiment, not measured or approved experimental results. The broad out-of-scope scan was not counted as a passed or failed required check.
