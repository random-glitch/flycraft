# Task 45: independently recheck Task 7 source privacy

## What and why

Task 43 initially flagged standard anatomy vocabulary conservatively, then recorded the lead's approved disposition. Independently verify that disposition against the actual 18 source/test files. Do not reproduce any prohibited value in the report.

## Allowed files

Edit only `docs/tasks/45-task7-privacy-review.md`. Read Task 43 and all 18 files listed there. You may inspect the tracked public baseline with read-only Git commands to establish whether a label was already public. Do not edit source/other specs/PLAN/README/NEEDS/module files or commit.

## Governing disposition

- Standard published Drosophila anatomy/cell-type names, including `ORN_*` and `MBON` labels, are expressly allowed in source, tests, and docs.
- Generic neuron-model constants such as `KDepQ`/`LamQ` are expressly allowed.
- The lead approved grandfathering vocabulary already present in the tracked public baseline.
- Actual root cell IDs, cell-ID mapping tables, annotation/bundle contents, non-public bundle metadata values, restricted result values, recordings, credentials, private addresses, and machine paths remain prohibited.

## Required review

1. Check every Task 7 source/test file for actual root IDs, mapping tables, embedded annotation/bundle data, non-public metadata values, restricted results, private absolute paths, credentials, keys, and external addresses.
2. Classify the Task 43 vocabulary/constant findings as allowed or prohibited under the rules above. Do not flag standard anatomy labels merely because they came from annotations.
3. Distinguish invented synthetic root IDs/fixtures from real identifiers. Report any prohibited finding by file/line with the value redacted and a minimal required disposition.
4. State whether any source-privacy blocker remains. Repeat that final staged reports and latch outputs require a separate sanitized review; this source review does not approve those outputs.

## Done means

1. Exact file coverage and explicit allowed/prohibited reasoning are recorded, with no prohibited value reproduced.
2. Any blocker is concrete and redacted; otherwise state that no source-privacy blocker remains under the approved disposition.
3. Scoped whitespace and manual privacy checks pass. No tests, experiments, bundle/cell data, current/handover latch outputs, external systems, or background processes are used.
4. No behavioral verdict or Task 7/Stage 2 closure is claimed.

## Independent review result

### Scope and method

Task 43 and all 18 source/test files listed in its exact file set were manually reviewed. This was a static source review only: no tests, experiments, bundle/cell data, current or handover latch outputs, external systems, or background processes were used. No prohibited value is reproduced in this report.

### Exact file coverage

| File | Disposition and reasoning |
|---|---|
| `mind/mind.go` | Allowed. It contains dynamic cell-index fields and generic stimulus/readout logic, not embedded root IDs or cell data. |
| `mind/mind_test.go` | Allowed. Small numeric indices and placeholder smell labels are invented test fixtures; no real identifier or mapping is embedded. |
| `cmd/wiretest/bundle.go` | Allowed. External bundle names and schema fields are referenced without embedding bundle contents; the fallback constants at lines 36-41 are expressly allowed generic model constants. |
| `cmd/wiretest/bundle_test.go` | Allowed. The binary and metadata fixture is invented synthetic data, not real bundle contents or non-public metadata. |
| `cmd/wiretest/cells.go` | Allowed. External annotation/bundle data is read at runtime rather than embedded. Standard anatomy/cell-type names and generic role/subclass selectors at lines 237-270 are allowed; no root ID or mapping table literal is present. |
| `cmd/wiretest/cells_test.go` | Allowed. Lines 29-43 use short invented placeholder root IDs and synthetic annotation/bundle fixtures. Allowed anatomy and invented fixture labels do not constitute a real annotation mapping. |
| `cmd/wiretest/engine.go` | Allowed. Addresses and cell indices are dynamic, and bundle filenames are relative; no private identifier, metadata, or result value is embedded. |
| `cmd/wiretest/engine_test.go` | Allowed. The bundle and small numeric readout fixtures are synthetic. |
| `cmd/wiretest/experiments.go` | Allowed. Standard `ORN_*` labels at lines 29-32 are expressly allowed. The file contains schemas and experiment logic, not actual root IDs or restricted result tables. |
| `cmd/wiretest/experiments_test.go` | Allowed. Cells, bundles, and result fixtures are synthetic; no restricted result values are embedded. |
| `cmd/wiretest/flyd_test.go` | Allowed. Loopback fake-listener addresses and synthetic protocol data are allowed; no external address, credential, key, or real identifier is present. |
| `cmd/wiretest/integration_test.go` | Allowed. Addresses and data locations come from environment variables; the standard `ORN_*` stimulus label at line 99 is allowed. No external data or result value is embedded. |
| `cmd/wiretest/latch.go` | Allowed. It defines result schemas, defaults, and dynamic external-data handling, but embeds no actual root IDs, mapping tables, non-public metadata, or restricted results. |
| `cmd/wiretest/latch_test.go` | Allowed. Lines 60-69 use standard `ORN_*` labels and invented trial fixtures; no real identifier or restricted result is present. |
| `cmd/wiretest/main.go` | Allowed. CLI flags, environment-variable names, and relative path handling contain no actual private path, address, or credential. |
| `cmd/wiretest/parallel.go` | Allowed. Concurrency logic contains no privacy-sensitive data. |
| `cmd/wiretest/smell_sets.go` | Allowed. Generic set-selection logic and thresholds contain no privacy-sensitive data. |
| `cmd/wiretest/smell_sets_test.go` | Allowed. Generic placeholder labels and invented numeric fixtures only. |

### Task 43 finding reclassification

| File and lines | Final classification |
|---|---|
| `cmd/wiretest/cells.go:237-270` | Allowed: standard published anatomy/cell-type names and generic selectors, not root IDs or a cell-ID mapping table. |
| `cmd/wiretest/experiments.go:29-32` | Allowed: standard `ORN_*` anatomy labels. |
| `cmd/wiretest/integration_test.go:99` | Allowed: a standard `ORN_*` stimulus label. |
| `cmd/wiretest/cells_test.go:29-43` | Allowed: invented synthetic root IDs/fixtures and allowed anatomy or invented fixture labels, not a real annotation mapping. |
| `cmd/wiretest/latch_test.go:60-69` | Allowed: standard `ORN_*` labels and synthetic trial cases. |
| `cmd/wiretest/bundle.go:36-41` | Allowed: generic `KDepQ`/`LamQ` model constants, not transcribed non-public bundle metadata results. |

The express allowances for standard Drosophila anatomy/cell-type names, `ORN_*`/`MBON` labels, and generic model constants resolve all six Task 43 findings. The lead's tracked-baseline disposition additionally grandfathers vocabulary already present in that baseline; it does not authorize any prohibited value.

### Prohibited-item check

- Actual root cell IDs: none found. The placeholder IDs in the synthetic fixture are invented, not real identifiers.
- Cell-ID mappings, annotation rows, and bundle contents/metadata: no real embedded instances found; only runtime readers, schema names, and invented synthetic fixtures are present.
- Restricted results: none found; test result fixtures are synthetic.
- Private absolute machine paths, credentials, keys, and external addresses: none found. Relative external-data filenames, environment/schema names, and loopback fake-listener addresses are allowed.
- Prohibited findings requiring redaction: none. Consequently, no prohibited value appears in this report.

### Final source-privacy gate

No source-privacy blocker remains under the approved disposition. Final staged reports and latch outputs require a separate sanitized review; this source review does not approve those outputs. No behavioral verdict is made, and Task 7 and Stage 2 are not closed by this report.

Manual privacy checks and the scoped whitespace check pass. No tests, experiments, bundle/cell data, current or handover latch outputs, external systems, staging, commits, or background processes were used.
