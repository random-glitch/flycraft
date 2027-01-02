# Task 13: a seeded coin-flip key source

## What and why

Add the independent control arm needed by the later `flyarena`: a reproducible source of random `body.Input` keys. This is
only a control source, not a playable fly and not a scored result. The shuffled-brain work in task 7 and the live world/reset
work have not landed, so this task must not implement or imitate them.

## Required shape

Work only in a new root package `flyarena/`, plus `docs/flyarena.md` and this task file. Do not edit existing packages. In
particular, do not touch `player/`, `mind/`, `cmd/handcheck/`, `cmd/wiretest/`, `tools/blockdata/`, `go.sh` or `.gitignore`.

- Export a `CoinFlip` type constructed from a `uint64` seed and a positive hold duration in ticks.
- Export a parameterless `Next() body.Input` method. It must have no world, sensor, position, brain-response, target or yaw
  input. This API boundary is part of the fairness rule: the control cannot react to the fly or the world.
- On a fresh choice, independently choose `Forward` and `Left` from -1, 0 and 1, choose `Jump` and `Sprint` randomly, and
  choose `Yaw` uniformly in [0, 360). Hold the complete input for exactly the configured number of `Next` calls, then make a
  fresh choice. A fresh choice may coincide with the previous one by chance; tests must not assume otherwise.
- Reject a zero or negative hold duration at construction. Use only the Go standard library and existing modules. The type
  need not be safe for concurrent use; document that limitation.
- Do not add stuck detection, unstick behaviour, pathfinding, planning, target selection or scored survival logic.

## Done means

These pass marks are fixed before implementation and test runs:

1. `go test -count=1 ./...`, `go test -race -count=1 ./flyarena`, `go vet ./...`, the `gofmt` check and
   `git diff --check` all pass.
2. Tests use a deterministic fake random source to prove every output range, independent choice boundaries and exact hold
   duration, including a fresh choice that deliberately repeats the previous input. Construction rejects hold durations 0
   and -1.
3. Two instances with the same fixed seed produce identical sequences for at least 1,000 calls; the test uses fixed seeds
   7 and 7, not a seed chosen after seeing output. A separate fixed pair, 7 and 8, must produce different sequences.
4. A test or compile-time API check demonstrates that `Next` accepts no sensory or world state. No test may feed it a target,
   position, wall collision or brain response.
5. `docs/flyarena.md` states how to run the tests and says plainly: offline control source only; not connected to Minecraft
   or `flybody`; no arena, shuffled brain, matched worlds or scored runs yet; no survival or brain-versus-control claim.
6. Report every intermediate failure and its cause in this file. Do not change a pass mark, drop a case or select seeds after
   seeing results.

## Rules

- New code is Go, with no new dependencies and no code comments unless requested.
- Tests use made-up values only. No FlyWire data, real cell numbers, recordings, personal details, private addresses, keys or
  machine paths go in the repo.
- Do not commit or publish. Leave the work in the tree and report what changed, what ran and anything that failed.

## Verification log

- Coder reported no intermediate failures. Lead runs passed uncached `go test -count=1 ./...`,
  `go test -race -count=1 ./flyarena` (1.014 s), `go vet ./...`, the `gofmt` check and `git diff --check`.
- An additional external probe, not added to the repo, used fixed seed 99 chosen before the run. It passed 10,000 identical
  same-seed output pairs, valid ranges and observed coverage for every forward/left value and both jump/sprint values, plus
  100 exact 17-tick holds over 1,700 calls.
- This remains an offline key source. Minecraft, `flybody`, `flyd`, shuffled brains, matched worlds and scored survival were
  not tested.
