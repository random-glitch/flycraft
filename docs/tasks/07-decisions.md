# Task 7: does the fly's wiring really decide?

The plan rests on one claim: the real wiring picks the stronger target, runs from danger and stops to eat, and a scrambled
brain doesn't. So far that comes from 3 or 4 seeds, one shuffle and a throwaway floating-point copy
(`docs/wiring-probe.md`, `probes/`). This task repeats it properly with our Go brain, using the card's integer rules, and
turns it into code the Minecraft body can use. How you build it is up to you. Work in Go in new folders: `mind/` and
`cmd/wiretest/`. Another session is working in `player/`, `cmd/handcheck/` and `tools/blockdata/`: leave those alone.

## What to build
| Part | Needs |
|---|---|
| Cell lists | A tool that reads the FlyWire annotations (`FLYWIRE_DIR`, as the probes do) and writes `cells.json` beside the bundle: targets left and right, looming left and right, sugar, bitter, walk drive, punishment, each smell, steering left and right, escape, feeding, walking, approach and avoid cells. `probes/` shows which cell types were used |
| `mind/` | Two plain functions. **In:** strengths (target, looming, each smell, sugar, bitter, punishment, walk drive) to the 32 input groups and rates. **Out:** spike counts of at most 64 chosen cells to turn, walk, escape, bite and like/dislike. It works the same through `flyd` or straight on `brain/` |
| `cmd/wiretest` | Runs the tests below and writes a results table. Same seeds, same answers |
| Shuffled brains | At least 10. Keep each cell's number of outgoing links and their strengths, and shuffle where they go. Say exactly how in the results |

`mind/` only translates. It must not compare targets, remember anything or pick a side. Add a test that fails if swapping left
and right inputs changes anything except which cells are driven.

## What to test
At least 20 seeds each, on the real brain and every shuffled one:
1. Two targets, one stronger, both ways round, at several strength gaps. Which way does it turn?
2. Looming on each side. Does it turn away and do the escape cells fire?
3. Sugar, bitter, and both. Does it feed, and does bitter stop it?
4. Walking, then sugar. Does it slow down?
5. **Left pull:** with equal targets it turns left. Measure one fixed correction, freeze it, then check it on new seeds.
6. **Smells:** find 6 or more where punishing one leaves the others mostly alone. Use the real learning rule, not weights set
   to zero. Training dc2 was mostly clean; training d moved da1 just as much. Choose on one set of seeds and confirm on
   another.

## Done means
- **The pass mark, set now:** after the fixed correction, the real brain turns towards the stronger target in at least 90% of
  trials, for each side separately, when one is at least twice the other. Report the shuffled brains the same way.
- For the 6 smells: punishing one cuts its own approach signal by at least half, and no other chosen smell by more than 20%.
- Results are in `docs/decisions.md`: every test, every seed count, the shuffles one by one, and anything that failed.
- `go test ./...`, `go test -race ./mind ./cmd/wiretest` and `go vet ./...` pass without the fly data. Tests that need it skip
  with a clear reason.

**If it misses a pass mark, that's a result.** Report it and stop. Don't change the mark, drop seeds or tune on the test seeds.

## Rules
- Don't change how `brain/` computes. It is proven against the card.
- No fly data, cell ID lists, names, addresses or home folders in the repo.
- Run long jobs with `nice -n 10`. The desktop is shared.
- Don't commit or publish. Leave the work in the tree and say when it's done, or if you're stuck on one thing for more than
  about 30 minutes.
