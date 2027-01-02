# flycraft

Can the wiring of a fruit fly's brain get from empty hands to a diamond in Minecraft?

A spiking simulation of a whole adult fruit-fly brain (138,639 neurons, 15.1 million connections) is intended to
control a normal Minecraft survival player. The brain model has run on an FPGA card, but no brain is attached to the
player yet. The design has no planner, language model or pathfinder: in the intended live loop, the brain rather than
the body would pick what to go for, when to bite and when to run.

> **Status: early build. It does not play Minecraft yet.** Commanded player actions and an offline integration loop
> have been checked; live brain control has not. The brain model is in
> [fly-brain-fpga](https://github.com/random-glitch/fly-brain-fpga), and this repo is building its body.

| Stage | State |
|---|---|
| Whole brain on the FPGA with learning on | Reported 1.88x real time; not independently rechecked because no landed derivation or result log was found |
| Tests of which real circuits could drive a player | Short CPU probes done; repeated Go tests and player-driving checks in progress |
| Software copy of the brain in Go | Implemented; fixed-service twin checked, four whole-brain reference fixtures not independently rechecked |
| Minecraft player in Go | In progress: final commanded digging, hitting, eating, placing and crafting checks passed on the real server; the final required walk had 0 corrections and 1 death; earlier failures remain logged; no brain is attached |
| Card/software service twin | PASS on 12,000 fixed recorded-input ticks; the original comparison excludes `duration_ms` and uses a one-hour correctness budget ([docs/flyd.md](docs/flyd.md)) |
| Remote service timing | Separate 12,000-tick recorded-input replay at 20 ticks/s: 100% within 50 ms, median 27.825 ms, p99 31.649 ms, worst 32.446 ms, 0 late ticks |
| Repeat the wiring tests with more seeds and 10 shuffled brains | In progress |
| Connect the brain to the player | After that |
| Matched-world arena | Synthetic offline harness checked; no real-brain or Minecraft survival comparison yet |
| Survive, climb the tool ladder, learn from damage | After that |
| Let one brain grow links and another grow links and neurons, then compare | Planned |
| Evolve a brain over many sped-up generations | Planned |
| Three cards, three flies, one world | Finale |
| "Frankenstein": evolve extra brain onto the fly's wiring, as big as one 12 GB GPU can hold | Stretch goal |

Neither service proof used actual Minecraft game input; the 10-minute recorded-game-input comparison remains open.
Remote answer latency is not a pure brain-compute measurement.

## Appetites, not orders

This is the planned control design, not a live result. The brain is never told "mine that tree". The game only changes
how strongly things smell and taste. With no tools, wood smells good. When hungry, food does.

```mermaid
flowchart LR
    G[Minecraft server] -->|nearby things, threats, damage| S[Senses]
    A[Appetite: hunger, missing tools] --> S
    S -->|drives sensory neurons| B[Planned fly brain: FPGA card or Go copy]
    B -->|steering, walking, feeding and escape neurons| K[Planned key presses]
    K --> G
```

| Planned game event | Hand-written sensory mapping | Own probe result or design expectation |
|---|---|---|
| Something useful to one side | Small-target cells on that side | CPU probe: turns towards the stronger one |
| A mob closing in | Looming cells on that side | CPU probe: escape cells fire, turns away |
| Something useful within reach | Sugar taste | CPU probe: stops walking, feeding cell fires |
| Lava, poison or the wrong tool | Bitter taste | CPU probe: feeding drops; not every hazard or concentration was tested |

In the planned body mapping, "feeding cell fires" means use whatever is in front, so the same signal would eat food,
chop a tree and mine ore. That mapping is hand-written and has not been demonstrated with a live brain.

## What the wiring does so far

Firing rates in Hz over 300 ms of brain time, 3 or 4 noise seeds, in a floating-point simulation on a CPU. Except for
the shuffle row, these probes used the modified learning wiring described in `docs/wiring-probe.md`. They are not card
integer-maths or live-player results. Turn is left minus right steering cells, so positive means left.

| Test | Result |
|---|---|
| Target on the left at 100, right at 50 | Turn +59 to +68, towards the stronger |
| Target on the left at 20, right at 100 | Turn -26 to -29, towards the stronger |
| Looming on the left | Escape cells 158 to 160, turn -22 to -25, away |
| Sugar | Feeding cell at 72 to 90 |
| Sugar and bitter together | Feeding cell drops to 2 to 18 |
| Sugar while walking | Walking cells fall from 24-26 to 4-10 |
| Same test, one shuffled copy | Steering and escape cells almost silent |

Some things did not work, and they shaped the design:

- **Zeroing approach links barely changed movement.** This probe changed the memory cells, but it was not a complete learned-smell behaviour test.
- **The light-sensor probe did not reach movement cells.** This does not rule out every biological pathway.
- **The no-input probe was silent**, so the planned wandering drive is an added, hand-written input.
- **Equal targets pulled left.** A correction has not been measured or frozen.
- **Strong smells can leave memory cells firing after input stops.** Several smells together are untested, so a safe strength is still being sought.

Full results and limits: [docs/wiring-probe.md](docs/wiring-probe.md).

## What is fly, and what is written by hand

| Observed in our wiring probes | Written by hand or adapted for the game |
|---|---|
| Target and threat responses in short CPU probes | Turning game events into sensory input |
| Walking, stopping and feeding responses in short CPU probes | Turning motor cells into key presses |
| Memory-cell responses to selected smells | The appetite table |
| | The link from memory to appetite |
| | The learning rule, adapted from the credited project |
| | Automatic crafting, and smelling ore through rock |

These probe observations are not biological roles verified by the cited papers. In brain-driven play, the body code
must not choose a target or a direction; the random-walk and coin-flip programs are separate test controls that
intentionally choose inputs. Planned scored runs will use the same worlds for the real brain, shuffled connections,
coin flips and a brain with all learning updates disabled. If the coin flips do as well, that will be the headline.

## The Go engine

`brain/` is a software implementation of the FPGA design, so the small-brain tests can run without a card. It uses only
whole-number maths and the Go standard library, and is intended to match the FPGA project's reference model spike for
spike.

| Design choice | Reason |
|---|---|
| Whole numbers only | Integer rules for reproducible software/card comparisons |
| A hash of every spike | Makes spike mismatches visible in reference comparisons |
| Random numbers from seed, step and neuron number | Results don't depend on thread order |
| Small made-up brains in the test data | Anyone can test it without the FlyWire data |

Exact rules: [docs/tasks/01-flysim.md](docs/tasks/01-flysim.md).

## Try it

Needs Go 1.27 or newer. The small-brain tests need no card, Minecraft or FlyWire data. On a Unix-like shell:

```bash
git clone https://github.com/random-glitch/flycraft
cd flycraft
env -u FLYCRAFT_BUNDLE go test -count=1 ./brain
```

This checks only the engine against small made-up brains. The whole-brain test and benchmark skip themselves unless
`FLYCRAFT_BUNDLE` points to a directory containing the required bundle files.

| Path | Contents |
|---|---|
| `brain/` | The engine, its tests and test data |
| `body/` | The Minecraft player, starting with how it moves |
| `world/` | The blocks around the player: shape, grip and water |
| `player/` | Joins a Minecraft server and carries out key presses |
| `cmd/walkabout/` | A random walk that tests the player with no brain attached |
| `cmd/handcheck/` | Real-server checks of commanded hands and cleanup |
| `docs/` | Engine and movement rules, and wiring test results |
| `probes/` | Python scripts behind the wiring tests |
| `tools/` | Makes the test data |
| `go.sh` | Optional: runs Go on another machine over ssh |

## Engine results

| Check | Result |
|---|---|
| Whole-brain reference fixtures (`learn_s0`, `lesion_s0`, `shuffle_s0`, `reversed_s0`) | Not independently rechecked; the test compares recorded spike count, spike hash, and input/voltage saturation counts, not wall-clock timing |
| Small made-up brains, run in chunks of 1, 7, 50 and 1,000 steps | Same result every time |
| Go race detector | Full-suite pass recorded in `docs/flyd.md`; not rerun for the README audit |
| One 50 ms whole-brain game tick with one odour on | The stated eight-worker i9-12900KF 43 to 56 ms range is not independently rechecked; no landed benchmark result log was found |

Recorded comparisons have shown software running more slowly than the card. They do not establish a general live-play
CPU conclusion.

## Limits

- This is a simplified model of the wiring. It has no body chemistry, and it is not a copy of a living fly.
- The wiring tests are short, and use one shuffled brain. They will be repeated with more seeds and shuffles in Go.
- A first audit of the nine role-claim areas against the three cited papers is in [docs/cell-papers.md](docs/cell-papers.md).
  Some general biological roles are partly supported, but target choice, looming/escape and punishment learning are not
  verifiable from those accessible texts. The audit does not verify our selected cells, game mappings or behavioural thresholds.
- Diamond is the goal, not a promise. Whatever it reaches gets published.

## Credits

- Brain model: [Shiu et al. 2024](https://www.nature.com/articles/s41586-024-07763-9), [code](https://github.com/philshiu/Drosophila_brain_model) (MIT)
- Wiring: [FlyWire](https://flywire.ai), [Dorkenwald et al. 2024](https://www.nature.com/articles/s41586-024-07558-y)
- Cell types: [Schlegel et al. 2024](https://www.nature.com/articles/s41586-024-07686-5)
- Learning: adapted from [neuroplasticfly](https://github.com/AllMites/neuroplasticfly) (MIT)
- Minecraft protocol: [go-mc](https://github.com/Tnze/go-mc) (MIT)
- Block shapes: [minecraft-data](https://github.com/PrismarineJS/minecraft-data) (MIT)

Code here is MIT. FlyWire data is CC BY-NC 4.0, and is not included.
