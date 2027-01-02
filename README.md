# flycraft

Can the wiring of a fruit fly's brain get from empty hands to a diamond in Minecraft?

A spiking simulation of a whole adult fruit-fly brain (138,639 neurons, 15.1 million connections) plays as a normal
survival player. It runs in real time on a retired datacentre FPGA card. There is no planner, language model or
pathfinder: the brain picks what to go for, when to bite and when to run.

> **Status: early build. It does not play Minecraft yet.** The brain already runs on the card in
> [fly-brain-fpga](https://github.com/random-glitch/fly-brain-fpga). This repo is the part that gives it a body.

| Stage | State |
|---|---|
| Whole brain on the FPGA, 1.88x real time while learning | Done, in `fly-brain-fpga` |
| Tests of which real circuits could drive a player | Done, results below |
| Software copy of the brain in Go | Done, matches the card's reference runs spike for spike |
| Minecraft player in Go | In progress: walking and commanded digging, hitting, eating, placing and crafting pass real-server checks; no brain is attached |
| Live brain service, on the card or in software | Done: identical answers, and 12,000 game-speed ticks all inside 50 ms ([docs/flyd.md](docs/flyd.md)) |
| Repeat the wiring tests with more seeds and 10 shuffled brains | In progress |
| Connect the brain to the player | After that |
| Matched-world arena | Synthetic offline harness checked; no real-brain or Minecraft survival comparison yet |
| Survive, climb the tool ladder, learn from damage | After that |
| Let one brain grow links and another grow links and neurons, then compare | Planned |
| Evolve a brain over many sped-up generations | Planned |
| Three cards, three flies, one world | Finale |
| "Frankenstein": evolve extra brain onto the fly's wiring, as big as one 12 GB GPU can hold | Stretch goal |

## Appetites, not orders

The brain is never told "mine that tree". The game only changes how strongly things smell and taste. With no tools, wood
smells good. When hungry, food does.

```mermaid
flowchart LR
    G[Minecraft server] -->|nearby things, threats, damage| S[Senses]
    A[Appetite: hunger, missing tools] --> S
    S -->|drives sensory neurons| B[Fly brain: FPGA card or Go copy]
    B -->|steering, walking, feeding and escape neurons| K[Key presses]
    K --> G
```

| In the game | Neurons driven | What the wiring does |
|---|---|---|
| Something useful to one side | Small-target cells on that side | Turns towards the stronger one |
| A mob closing in | Looming cells on that side | Escape cells fire, turns away |
| Something useful within reach | Sugar taste | Stops walking, feeding cell fires |
| Lava, poison or the wrong tool | Bitter taste | Feeding drops |

"Feeding cell fires" means use whatever is in front, so the same signal eats food, chops a tree and mines ore.

## What the wiring does so far

Firing rates in Hz over 300 ms of brain time, 3 or 4 noise seeds, in a floating-point simulation on a CPU. Turn is left
minus right steering cells, so positive means left.

| Test | Result |
|---|---|
| Target on the left at 100, right at 50 | Turn +59 to +68, towards the stronger |
| Target on the left at 20, right at 100 | Turn -26 to -29, towards the stronger |
| Looming on the left | Escape cells 158 to 160, turn -22 to -25, away |
| Sugar | Feeding cell at 72 to 90 |
| Sugar and bitter together | Feeding cell drops to 2 to 18 |
| Sugar while walking | Walking cells fall from 24-26 to 4-10 |
| Same test, connections shuffled | Steering and escape cells almost silent |

Some things did not work, and they shaped the design:

- **Learning does not reach the legs.** A fully learned smell clearly changes the memory cells but barely changes movement.
- **It can't see pixels.** Driving the light-sensor cells never reaches the movement cells.
- **It is silent with no input**, so wandering needs an added background drive.
- **It pulls left** when two targets are equal, so it needs one fixed correction.

Full results and limits: [docs/wiring-probe.md](docs/wiring-probe.md).

## What is fly, and what is written by hand

| From the real wiring | Written by hand |
|---|---|
| Which target to turn towards | Turning game events into sensory input |
| Walking, stopping and feeding | Turning motor cells into key presses |
| Escaping from threats | The appetite table |
| Which smells the memory cells respond to | The link from memory to appetite, and the learning rule |
| | Automatic crafting, and smelling ore through rock |

The body code must never choose a target or a direction. Scored runs will use the same worlds for four players: the real
brain, a brain with shuffled connections, a body driven by coin flips, and a brain with learning switched off. If the
coin flips do as well, that will be the headline.

## The Go engine

`brain/` is a software copy of the FPGA design, so the project can run without a card. It uses only whole-number maths
and the Go standard library, and has to match the FPGA project's reference model spike for spike.

| Design choice | Reason |
|---|---|
| Whole numbers only | The same answer on every machine, and on the card |
| A hash of every spike | One wrong spike in 138,639 neurons fails the test |
| Random numbers from seed, step and neuron number | Results don't depend on thread order |
| Small made-up brains in the test data | Anyone can test it without the FlyWire data |

Exact rules: [docs/tasks/01-flysim.md](docs/tasks/01-flysim.md).

## Try it

Needs Go 1.27 or newer. No card, Minecraft or FlyWire data required.

```bash
git clone https://github.com/random-glitch/flycraft
cd flycraft
go test ./brain
```

This checks the engine against the small made-up brains. The whole-brain test skips itself unless `FLYCRAFT_BUNDLE`
points to a packed copy of the FlyWire data.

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
| Whole brain against four recorded training runs (learning, learning off, shuffled, reversed) | Same spikes, same timing, same saturation counts |
| Small made-up brains, run in chunks of 1, 7, 50 and 1,000 steps | Same result every time |
| Go race detector, short tests | Clean |
| One 50 ms game tick of the whole brain, one odour on, 8 workers on an i9-12900KF | 43 to 56 ms across runs |

So the software copy is borderline for live play on a fast desktop CPU. The card is what gives it headroom.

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
