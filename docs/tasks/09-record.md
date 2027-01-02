# Task 9: record and replay the brain

The live brain service `flyd` (`docs/flyd.md`, `cmd/flyd/`) has no Go client yet, and nothing saves what happened in a life.
Build both. Work in Go, in new folders `flyclient/`, `record/` and `cmd/flyreplay/`. Other people are working in `player/`,
`mind/`, `senses/`, `cmd/handcheck/`, `cmd/wiretest/` and `tools/blockdata/`: don't create or change anything there. Don't change
`cmd/flyd/`, `brain/` or `card/` either.

## flyclient/
A client for `flyd`'s protocol: connect with a seed, up to 32 input groups and up to 64 readout cells, then one call per tick
that sends the input strengths and the learn, forget and new-life flags, and returns the answer.
- Clear errors for: refused because another client is connected, a tick the service rejected, a dropped connection, a timeout.
- It can reconnect and carry on the same life. It never resends a tick that may already have run: it returns an error that says
  so, and after reconnecting the caller can compare step numbers.
- Strengths go in as spikes per second and are converted to the service's units (probability per 0.1 ms step, times 2^24).
  Out-of-range values are an error, not clipped quietly.

## record/
One file per life: a header line, then one JSON line per tick, gzip compressed.
- **Header:** format version, start time, seed, brain kind (card or software), steps per tick, input groups, readout cells,
  and free text notes.
- **Each tick:** everything sent, everything `flyd` answered, and optional extras the game side can add as named values, such as
  health, position and keys pressed.
- A crash must not lose more than the last second. A file cut off half way still reads up to the cut, and says it was cut.
- Writing must not hold up the game: under 1 ms on average. If the disk can't keep up, count and report what was lost.

## cmd/flyreplay
- `flyreplay info FILE`: ticks, time covered, late ticks, slowest tick, total spikes, learning steps, new lives, whether it was cut.
- `flyreplay check FILE -addr HOST:PORT`: sends the recorded inputs to a running `flyd` and compares every field except the
  timing ones (`duration_ms`, `late`, `late_ticks`). It prints the first mismatch in full, a count of mismatches, and exits
  non-zero if there are any. This is how we prove the card and the software brain lived the same life.

## Done means all of these pass
- `go test ./...`, `go test -race ./flyclient ./record ./cmd/flyreplay`, `go vet ./...`, and `gofmt -l flyclient record cmd/flyreplay`
  prints nothing.
- A test that builds and starts the real `flyd -brain sim` on the small test wiring in `brain/testdata`, records 200 ticks with
  learning, one forget and one new life, then replays them with 0 mismatches. If `flyd` can't load that test wiring, say exactly
  why, and use a test server that speaks the real protocol.
- A test that changes one number in a recording and shows `check` finds it, at the right tick.
- Tests for: a cut-off file, a refused second client, a dropped connection, a service that never answers.
- `docs/record.md`: one page on the file format and both commands.

## Rules
- No new dependencies. Don't commit. No names, addresses or personal details in files.
- Recordings never go in the repo.
- Don't weaken a test to make it pass. If part of this can't be done as written, say so and why.
- When finished, or stuck on one thing for 30 minutes, stop and say which with the test output.
