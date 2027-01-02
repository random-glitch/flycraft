# Task 6: flyd, the live brain service

The card can now keep one brain alive, take 32 inputs, learn while it lives and read out chosen cells
(`fly-brain-fpga`, `docs/live-brain-results.md`). This task gives the Minecraft body one simple way to use it, with the
software brain as a drop-in twin. How you build it is up to you. Work in Go, in `brain/`, a new `card/` and `cmd/flyd/`.
Another session is working in `player/`, `cmd/handcheck/` and `tools/blockdata/`: leave those alone.

## What it does
`flyd` runs on the machine with the card. A client on another machine on the network connects and, once per game tick:

1. sends the 32 input strengths, and optionally "learn now", "forget" or "start a new life"
2. gets back the spike counts of up to 64 chosen cells for that tick, plus total spikes, fingerprint, step number, any
   cells that hit a limit, and how long the tick took

At connect, the client chooses the seed, which cells belong to each of the 32 inputs, and which cells to read.

| Part | Needs |
|---|---|
| Brain choice | `-brain card` or `-brain sim`. Same protocol, same answers |
| `brain/` (software) | Grow it from 8 input groups to 32. Old recorded runs must still match exactly |
| `card/` (hardware) | Go over PCIe, no C and no calling `fly_pcie4`. It must wait for idle properly: see the bugs listed in `docs/phase4-learning.md` |
| Counts | Per tick, not since birth, and right even if a cell's 16-bit counter wraps |
| Late ticks | Counted and reported. Never skipped or hidden |
| Lost client | The brain pauses. It does not run on, reset or forget. Reconnecting carries on the same life |
| One client | A second one is refused with a clear message |
| Access | Only listens where told to with `-listen`; defaults to this machine only. No addresses in the repo |

If the card's wiring tables aren't loaded, `flyd` loads them, or says exactly what is missing. Loading the chip image
itself stays a separate manual step. Never write the card's flash.

## Done means
- `go test ./...`, `go test -race ./brain ./card ./cmd/flyd` and `go vet ./...` pass on a machine with no card. Tests that
  need the card or the fly data skip with a clear reason.
- **Twin test on the real card:** the same 10 minutes of changing input (12,000 ticks of 500 steps), with learning every
  6 ticks and some forgets, gives identical answers from `-brain card` and `-brain sim`. Every tick, every field except
  time. Record the input with a fixed seed so it can be repeated. The software brain may run slower than real time.
- **Speed on the real card, client on another machine:** 12,000 ticks sent at 20 per second. At least 99% answer within
  50 ms. Report the median, 99th percentile and worst.
- A dropped client in the middle of the twin test, then a reconnect, still gives identical answers.
- Results are in `docs/flyd.md`, including anything that failed or wasn't tested.

## Rules
- The software model is the reference. Never loosen a comparison to make a check pass.
- No names, addresses, home folders, fly data or chip images in the repo.
- Don't commit or publish. Leave the work in the tree and say when it's done, or if you're stuck on one thing for more
  than about 30 minutes.
