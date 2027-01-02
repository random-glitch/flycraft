# Task 17: audit cell-role claims against existing paper citations

## What and why

`PLAN.md` and `docs/wiring-probe.md` assign roles to classes of cells. Audit those claims against the paper links already present in `README.md` before public documentation repeats them. This is a source audit, not a new wiring experiment.

## Allowed files

Work only in `docs/cell-papers.md` and this spec. Read other files but do not edit them, especially `PLAN.md`, `README.md`, `docs/wiring-probe.md`, `mind/`, `cmd/wiretest/`, `player/`, `flybody/`, `flyarena/`, and command packages.

## Required shape

- Use only these URLs already supplied by `README.md`; do not invent or search for new URLs:
  - `https://www.nature.com/articles/s41586-024-07763-9`
  - `https://www.nature.com/articles/s41586-024-07558-y`
  - `https://www.nature.com/articles/s41586-024-07686-5`
- Audit the role claims for target choice, looming/escape, sugar/feeding, bitter suppression, walking, smell memory/approach/avoidance, punishment learning, steering, and the stated left/right organization.
- For each claim, mark it supported, partly supported, unsupported, or not verifiable from the accessible text. Give the exact existing source URL and a precise section/figure/table reference when available. Distinguish direct evidence from inference and from our own measurements.
- Do not copy FlyWire cell identifiers, cell-number lists, annotations, bundle contents, private addresses, personal details, or machine paths into either file. Refer to roles and published cell classes only where necessary.
- Record fetch failures and paywalls plainly. Do not turn an inaccessible paper into support for a claim.

## Done means

1. Every role claim listed above has an explicit verdict and source reference, or a clear not-verifiable result.
2. The report separates published evidence, our measurements, and design choices we wrote ourselves.
3. No claim is upgraded beyond the accessible source text, and no new URL or fly data is introduced.
4. `git diff --check` passes. There are no code tests for this documentation-only task.

## Rules

- Documentation only; do not commit or publish. Do not edit `PLAN.md` or `README.md`; the lead will decide what wording changes are justified.
- Record every intermediate failure or inaccessible source in this spec.

## Audit log

- Created `docs/cell-papers.md` with explicit verdicts for all nine requested claim areas, including the supported biological parts and the unsupported project-specific mappings.
- All three supplied Nature URLs were fetched successfully and marked open access. No paywall or HTTP fetch failure was encountered.
- Some fetched article displays and broad searches were truncated by tool output limits. Only passages actually read were used as evidence; truncated text was not treated as support.
- Three earlier shell searches failed because `rg` was unavailable (`rg: command not found`). Targeted dedicated content searches were used instead.
- The initial read of `docs/cell-papers.md` returned file not found; the report was created during this audit.
- No FlyWire cell identifiers, cell-number lists, bundle contents, private details, or machine paths were copied into the report or this spec.
