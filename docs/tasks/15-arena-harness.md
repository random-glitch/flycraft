# Task 15: matched-world arena harness

## What and why

Build the deterministic offline harness that will later compare the real wiring, at least 10 shuffled wirings and the seeded coin-flip body in identical worlds. This task builds and validates the harness only. It does not claim a Stage 3 survival result: the live world/reset adapter and the real Task 7 brain adapter are not available yet.

## Allowed files

Work only in `flyarena/`, `cmd/flyarena/`, `docs/flyarena.md` and this file. Read other packages but do not edit them. In particular, do not touch `mind/`, `cmd/wiretest/`, `player/`, `cmd/handcheck/`, `cmd/walkabout/`, `flybody/`, `brain/`, `world/`, `body/`, `PLAN.md`, `README.md`, `go.mod`, `go.sum`, `go.sh` or `.gitignore`.

## Required shape

- Define a made-up scenario and a fresh-world run API using the existing Go body/world types where practical. A matched run must give every arm the same scenario seed, initial world hash, tick limit and scheduled world events. Record the initial hash and prove in tests that every arm starts identically.
- Define a controller boundary that can later accept real and shuffled brain adapters without putting planning in the arena. The arena executes the returned `body.Input`; it never chooses a target, direction, path or unstick action. The existing `CoinFlip` must be adapted without giving it sensory or world state.
- Add a deterministic made-up link-shuffling primitive for later bundle adapters. For each source cell it must preserve the number of outgoing links and the multiset of their strengths while changing destinations. Provide 10 fixed shuffle seeds, 0 through 9, chosen now. Tests use made-up links only and verify those invariants for every seed.
- Score only observed facts: ticks survived, death tick and the highest tool-ladder rung explicitly reported by world/item events. Do not infer a rung from position or choose actions from the score. A match result must identify the scenario seed, arm, initial hash and score so runs can be audited.
- Add `cmd/flyarena selfcheck`, an explicitly labelled synthetic harness check over 30 made-up matched worlds with fixed scenario seeds 1 through 30, also chosen now. Scripted controllers and hazards must have exact expected scores. It must print `synthetic harness check; not a fly result` and exit nonzero on any mismatch. It must not load FlyWire data or claim to run a real brain.

## Done means

Pass marks fixed before implementation and test runs:

1. `go test -count=1 ./flyarena ./cmd/flyarena`, `go test -race -count=1 ./flyarena`, `go vet ./flyarena ./cmd/flyarena`, `gofmt -l flyarena cmd/flyarena` with no output, and `git diff --check` all pass.
2. `go run ./cmd/flyarena selfcheck` completes all 30 fixed synthetic worlds, prints the required non-claim line and exits 0. Repeating it produces identical scores and hashes.
3. Tests prove identical initial hashes and event schedules across arms, exact death/rung scoring, all 10 shuffle invariants, and that the coin-flip adapter has no sensory/world input.
4. `docs/flyarena.md` explains the APIs and commands and states plainly what was not tested: no real wiring, no real shuffled bundle, no Minecraft, no live reset and no real 30-world survival comparison.
5. The future Stage 3 pass mark remains unchanged and was not run: the real brain must outlive both the shuffled brains and coin-flip body across 30 matched real worlds. Do not tune the fixed seeds or drop a failed case. Record every intermediate failure in this file.

## Rules

- Go only, existing modules only, no FlyWire data/cell IDs, recordings, private addresses, personal details or machine paths in the repo.
- The brain decides and the body obeys. No pathfinder, planner, target picking or authored unstick behavior.
- Do not edit `PLAN.md` or `README.md`; the lead will do that after verification. Do not commit or publish.
- Run only targeted tests for the allowed packages. Leave no background processes.

## Verification log

- The pass marks above were fixed before implementation and test runs. No pass mark, fixed seed, expectation, or test case was changed or dropped.
- No intermediate test or check failures occurred. A new non-finite-strength fixture was corrected before the first test run to use `math.Inf(1)`; this was a fixture correction, not a changed expectation.
- `go test -count=1 ./flyarena ./cmd/flyarena`: passed (`flyarena` and `cmd/flyarena`).
- `go test -race -count=1 ./flyarena`: passed.
- `go vet ./flyarena ./cmd/flyarena`: passed with no output.
- `gofmt -l flyarena cmd/flyarena`: no output; `git diff --check`: passed with no output.
- `go run ./cmd/flyarena selfcheck`: exit 0, 30 fixed synthetic worlds and 90 arm results, `mismatches=0`, with the required `synthetic harness check; not a fly result` line. A second run exited 0 and produced byte-identical output, including scores and hashes.
- Tests passed for identical initial hashes and exact event schedules across arms, fresh world storage, execution of returned inputs, exact death/rung/survival scores, all ten fixed shuffle seeds and their per-source invariants, the parameterless coin-flip adapter, deterministic repetition, and nonzero exit on an injected score mismatch.
- Not tested: real wiring, a real brain adapter, a real FlyWire bundle or real shuffled bundle, Minecraft, live reset, FPGA cards, and a real 30-world survival comparison. No Stage 3 survival result is claimed.
- The future Stage 3 pass mark remains unchanged and was not run: the real brain must outlive both the shuffled brains and coin-flip body across 30 matched real worlds.
- Lead verification independently passed `go test -count=1 ./flyarena ./cmd/flyarena`, `go test -race -count=1 ./flyarena`, `go vet ./flyarena ./cmd/flyarena`, `gofmt`, and `git diff --check`.
- Lead ran `go run ./cmd/flyarena selfcheck` twice and compared the outputs byte for byte: identical scores and hashes, 30 worlds, 90 arms, `mismatches=0`, with the required synthetic non-claim line.
- An additional lead `go test -count=10 ./flyarena ./cmd/flyarena` passed. Review confirmed that the shuffle fixtures use different strength multisets per source and that the command imports neither `mind` nor a real bundle adapter.
- No real wiring, real shuffled brain, Minecraft, live reset, FPGA card, or Stage 3 survival comparison was run.
