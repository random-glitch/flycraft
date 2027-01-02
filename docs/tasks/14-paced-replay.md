# Task 14: paced recorded-input replay

## What and why

Add the missing client-side timing proof for the open Stage 2 card/software item. The existing `flyreplay check` compares
answers as fast as possible and deliberately ignores timing fields; it cannot show that a remote client receives at least 99%
of answers within 50 ms at 20 ticks per second. Add a separate `flyreplay pace` command so correctness replay remains
unchanged. No FPGA is available here: real-card correctness and timing remain untested and must not be claimed.

## Required shape

Work only in `cmd/flyreplay/`, `docs/record.md` and this task file. Do not edit other packages, `PLAN.md`, `player/`, `mind/`,
`flybody/`, `flyarena/`, `cmd/handcheck/`, `cmd/wiretest/`, `tools/blockdata/`, `go.sh` or `.gitignore`.

- Add `flyreplay pace FILE -addr HOST:PORT [-rate TICKS_PER_SECOND]`. The default and required owner-run rate is 20; reject
  zero, negative, NaN and infinite rates. Keep the timing budget fixed at 50 ms; do not add a flag that can move the pass mark.
- Read the existing gzip `record/` format. Reject a cut or lossy recording before connecting. Connect with the header's seed,
  groups, readout and steps, then send every recorded wire request exactly once, in order. Never drop or automatically retry
  a tick. This command measures timing; it does not replace `check`'s response comparison.
- Start the first request immediately and schedule request N at `(N-1)/rate` from the common start. Use an absolute schedule,
  not response time plus a sleep. If the client falls behind, send immediately, count a schedule overrun and continue; never
  silently catch up by dropping ticks. Measure request latency separately from schedule waiting.
- Count an answer within budget when measured latency is less than or equal to 50 ms. Report ticks sent, requested rate,
  within-budget count and percentage, median, p99 and worst request latency, server-reported late answers and schedule
  overruns. Use sorted nearest-rank percentiles: index `ceil(p*N)-1`, with p=0.50 for median and p=0.99 for p99.
- Exit 0 only after every tick is sent and at least 99% of answers are within 50 ms. Exit 1 for a timing miss, and 2 for usage,
  recording, connection or protocol errors. Print the measured result on a timing miss; never hide or retry it.
- Keep existing `info` and `check` behavior and assertions intact. Production timing must use the real clock and real
  `flyclient`; tests may inject a fake clock, sleeper and client so the 10-minute schedule runs instantly and deterministically.

## Done means

These pass marks are fixed before implementation and test runs:

1. `go test -count=1 ./...`, `go test -race -count=1 ./cmd/flyreplay`, `go vet ./...`, the `gofmt` check on `cmd/flyreplay`
   and `git diff --check` all pass.
2. Fake-clock tests prove the 20 ticks/s absolute schedule, immediate first request, exact request order, one call per tick,
   no drops/retries, and counted continuation after a schedule overrun. Invalid rates and cut/lossy recordings are rejected
   before any connection.
3. A deterministic 12,000-answer boundary test passes at exactly 11,880 answers within 50 ms (99%) and fails at 11,879. An
   answer at exactly 50 ms counts; one at 50 ms + 1 ns does not. Tests also verify the stated nearest-rank median and p99.
4. A real-protocol smoke test starts `flyd -brain sim` on `brain/testdata/small`, replays five made-up one-step ticks at
   1,000 ticks/s through the real client, and passes the unchanged 50 ms mark. It uses group 0 empty and no real cell data.
5. `docs/record.md` documents the command, schedule, latency and percentile definitions, exit codes, output fields, and the
   need to use fresh stateful services for separate `check` and `pace` runs. It states that no real-card run was performed.
6. Report every intermediate failure and its cause in this file. Do not change a pass mark, drop a case, hide a timing miss or
   select fixtures after seeing results.

## Rules

- New code is Go, with no new dependencies and no code comments unless requested.
- Tests use made-up values and the existing small test bundle only. No FlyWire data, real cell numbers, recordings, personal
  details, private addresses, keys or machine paths go in the repo.
- Do not commit or publish. Leave the work in the tree and report what changed, what ran and anything that failed.

## Verification log

- Coder reported no intermediate failures. Lead runs passed uncached `go test -count=1 ./...`,
  `go test -race -count=1 ./cmd/flyreplay` (3.848 s), `go vet ./...`, the `gofmt` check and `git diff --check`.
- The real-protocol smoke passed five made-up one-step ticks through `flyd -brain sim` on the small bundle at 1,000 ticks/s,
  with group 0 empty and 5/5 answers within 50 ms.
- An additional external end-to-end probe, fixed before running, built the actual CLI and used a fresh fake protocol server
  for each case. Five 60 ms answers exited 1 and printed 0/5 within budget and 5 server-late answers; five immediate answers
  exited 0 and printed 5/5. Each server received exactly five ordered requests. The real-clock probe reported 4 schedule
  overruns in each case; these are retained as measured output, not hidden or retried.
- No real-card run, real FlyWire wiring or live-game recording was tested. The open Stage 2 hardware comparison remains
  unfinished.
