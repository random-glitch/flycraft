# Task 29: fix live-recording brain-kind contract

## What and why

Task 27 found that the uncommitted `cmd/flybody` producer writes `record.Header.Brain` as `live`, while the landed format allows `software` or `card`; `livecheck` does not reject that mismatch. Fix the draft producer and structural validator offline before Task 16 can land. Do not claim that a header proves real game or card provenance.

## Allowed files

Edit only `cmd/flybody/`, `cmd/flyreplay/livecheck.go`, `cmd/flyreplay/livecheck_test.go`, `docs/flybody-live.md`, `docs/record.md`, `docs/tasks/16-live-adapter.md`, and this spec. Read other packages but do not edit them. In particular, do not touch `flybody/`, `mind/`, `motor/`, `player/`, `cmd/wiretest/`, `PLAN.md`, `README.md`, `NEEDS.md`, `go.mod`, `go.sum`, `go.sh`, or `.gitignore`.

## Required shape

- Add an explicit required brain-kind option to `cmd/flybody`, by flag and environment, accepting exactly `software` or `card`. Missing, empty, `live`, and all other values must be rejected before any brain connection, recording creation, or player join. Use the validated value in `record.Header.Brain`; do not infer backend provenance from a listener address.
- Extend `validateLiveHeader` so `livecheck` accepts exactly `software` and `card` and reports every other value, including empty and `live`, as a header validation mismatch. Preserve all existing structural checks, exit codes, tick checks, and pass marks.
- Update made-up command/validator fixtures and documentation. Existing valid fixtures may use their actual intended `software` or `card` kind; do not drop a failing case or relabel a real run. Header validation remains structural and does not prove which backend actually served the ticks.

## Done means

Pass marks fixed before implementation and test runs:

1. Made-up option tests prove flag/environment parsing, required-kind rejection before side effects, exact `software`/`card` acceptance, and the header value captured by the producer fake.
2. Made-up `livecheck` tests prove both valid kinds pass and empty/`live`/unknown kinds fail with a header mismatch and exit 1; all prior valid/rejection cases remain represented.
3. `go test -count=1 ./cmd/flybody ./cmd/flyreplay`, `go test -race -count=1 ./cmd/flybody ./cmd/flyreplay`, `go vet ./cmd/flybody ./cmd/flyreplay`, `gofmt -l cmd/flybody cmd/flyreplay` with no output, and `git diff --check` all pass.
4. Run `go test -count=1 ./flybody -run '^TestLiveRealFlydOfflineLoop$' -v` once as a regression check and record its actual result. It remains a small-bundle, made-up-fixture offline integration, not a live result.
5. `docs/record.md` and `docs/flybody-live.md` state the explicit kind contract and its provenance limit. Append the Task 27 finding, every intermediate failure, and final checks to `docs/tasks/16-live-adapter.md` without changing its original pass marks.

## Rules

- Go only, existing modules only. No real FlyWire data/cell IDs, recordings, private addresses, personal details, or machine paths in the repo.
- No Minecraft server, FPGA card, network service outside made-up local tests, or real bundle. Do not edit `PLAN.md`, `README.md`, or `NEEDS.md`; do not commit or publish.
- Run only the targeted checks above, leave no background processes, and record every intermediate failure exactly.

## Verification and landing scope

- Worker results: the required command normal/race tests, vet, formatting and diff checks passed; the one-shot offline integration regression passed with `ticks=20 lost=0 input/response/extras/request mismatches=0/0/0/0 replay=0`. No intermediate Task 29 failure occurred. Full results are also appended to `docs/tasks/16-live-adapter.md`.
- Lead review inspected the producer option, side-effect rejection, header capture, validator and made-up tests. With `FLYCRAFT_BUNDLE` unset, lead repeated `go test -count=1 ./cmd/flybody ./cmd/flyreplay`, the corresponding race tests, vet, formatting and diff checks; all passed. The one-shot integration was not rerun by the lead.
- Landing is deliberately split because the producer package imports unlanded Task 7/16/18 code. This Task 29 commit contains only the independent `livecheck` validator, its tests, format documentation, this report and the explicit PLAN validator entry. The `cmd/flybody` producer option, `docs/flybody-live.md` and Task 16 log remain uncommitted for the later Task 16 commit; they are not claimed as landed here.
- No real recording, Minecraft server, card, external network service or FlyWire bundle was used. An accepted header value remains structural metadata, not backend or real-game provenance, and no Stage 2 item was closed.
