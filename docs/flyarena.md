# flyarena

`CoinFlip` is a seeded, offline control source for `body.Input`. `NewCoinFlip` takes a `uint64` seed and a positive hold duration in ticks; `Next` takes no arguments and returns one complete input. Each fresh choice independently selects forward, left, jump, sprint, and yaw, and the complete input is held for the configured number of calls. `CoinFlip` is not safe for concurrent use.

This is an offline control source only; it is not connected to Minecraft or `flybody`. There is no arena, shuffled brain, matched worlds or scored runs yet. No survival or brain-versus-control claim is made. The source has no target selection, sensing, unstick behavior, pathfinding, or live-server input.

## Tests

Run these checks sequentially from the repository root:

```sh
go test -count=1 ./...
go test -race -count=1 ./flyarena
go vet ./...
gofmt -l flyarena
git diff --check
```

The deterministic fake-source tests cover output ranges, independent random-choice boundaries, exact holds, a repeated fresh choice, and rejection of hold durations 0 and -1. Fixed-seed tests use 7 and 7 for 1,000 identical calls and 7 and 8 for a different sequence. Compile-time API checks require `Next() body.Input` with no parameters.

## Intermediate failures

None. All required checks passed on the first run; `gofmt -l flyarena`, `go vet ./...`, and `git diff --check` produced no output.
