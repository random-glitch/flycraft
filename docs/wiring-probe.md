# What the wiring does before we build anything

Run 2027-01-01 on a desktop CPU, **not on the card**. Floating-point copy of the Shiu 2024 model, FlyWire v783
(138,639 neurons, 15.1M connections). Each test is 300 ms of brain time, averaged over 3 or 4 noise seeds.
Numbers are firing rates in Hz. "Turn" is left minus right steering cells (DNa01, DNa02, DNae002), so positive is left.

Cell names and their jobs come from the annotations and general knowledge of the literature. **Check each one against
a paper before the README claims it.**

## It works
Measured on the wiring the card uses for learning (44 smell cells sign-flipped, 8x gain into memory cells), except the
shuffle test, which used the unmodified wiring.

| Test | Result |
|---|---|
| Looming on the left | Escape cells 158-160, turn -22 to -25 (**away**) |
| Target left 100, right 50 | Turn +59 to +68 (**towards the stronger**) |
| Target left 20, right 100 | Turn -26 to -29 (**towards the stronger**) |
| Sugar 100 | Feeding cell MN9 at 72-90 |
| Sugar 100 + bitter 100 | MN9 falls to 2-18 (**bitter stops feeding**) |
| Walk drive, then add sugar | Walk cells 24-26, falling to 4-10 (**stops to eat**) |
| Shuffled connections (one shuffle) | Steering and escape cells almost silent |

## It doesn't work
| Test | Result | So |
|---|---|---|
| No input | Zero spikes anywhere | Wandering needs a background drive we add |
| Light-sensor cells | Nothing reaches the movement cells | We can't feed it pixels |
| Equal targets, 50 and 50 | Turn +18 to +38, not 0 | It pulls left; needs one measured correction |
| Egg-laying cells (oviDN) | Silent in every test | No natural "place block" action |
| **A fully learned smell** | See below | **Learning doesn't reach movement by itself** |

### Learning changes the memory cells, not the behaviour
"Learned" here means every memory-cell link to the approach cells was set to zero, which is the most that
punishment learning could do.

| Smell DC2 | Before | After |
|---|---|---|
| Approach cells | 27-29 | 5-7 |
| Avoid cells | 1 | 7-9 |
| Walk cells | 12-13 | 10 |
| Turn | 21-26 | 15-24 |
| Feeding, with sugar | 38-52 | 47-75 |

The memory signal is clear, but legs and mouth barely notice. The plan adds a link for this and discloses it.

## A strong smell never switches off

2027-01-02, Go brain with the card's integer rules and learning wiring, 4 seeds each. Smell DC2 for 0.3 s, then 1.2 s
with no input at all. Whole-brain spikes per 50 ms:

| Smell strength | While on | 1.2 s after it stops |
|---|---|---|
| 10, 25, 50 Hz | 65-2,300 | 0 on every seed |
| 100 Hz | 2,875-21,663 | 0 on two seeds, about 26,500 on the other two |
| 150 Hz | 15,079-22,866 | about 26,500 on every seed |

Above some strength the memory cells keep each other firing, and nothing we tried in the run stops it. Targets, looming,
sugar and walking all settle to zero. A fly living one long life would be stuck this way, so smells need a proven
upper limit. Several smells at once are not tested yet.

## Limits
One shuffle only. Short runs. Floating point, not the card's integer maths. Repeat in the Go twin with more seeds.

Scripts: `probe.py` (base), `ctl.py` (shuffle), `mbon.py`, `app.py` (choice, feeding), `live.py` (learning wiring).
Set `FLYWIRE_DIR` to your own copy of the data.

## How many neurons are busy at once

`probes/hot.py` and `probes/cap.py`, using the card's integer update rules. Averages per 0.1 ms step, of 138,639 neurons:

| | Walking | Smell | Everything at once |
|---|---|---|---|
| Spike | 3 | 86 | 130 |
| Could fire without new input | 324 | 7,394 | 7,858 |
| Receive input | 1,402 | 12,001 | 16,047 |
| Received input in the last 10 ms | 39,098 | 78,751 | 94,767 |

Few neurons are close to firing, but input spreads widely. A brain of 262,000 with 170,000 kept on the chip would need
the slower memory for under 1% of inputs, if it behaves like the fly. One random seed per situation.

## How big a brain one GPU can run

`probes/gpu/` tiles the fly's wiring into a bigger brain and rewires links between the copies. RTX 3060, busiest stimulus, no
learning. At the fly's own size the spike counts match the integer model exactly.

| Neurons | Links | Links random | 90% of links local |
|---|---|---|---|
| 138,639 | 15M | 9.3x real time | |
| 1.11 million | 121M | 0.99x | 1.42x |
| 2.08 million | 226M | 0.42x | 0.74x |
| 4.02 million | 438M | | 0.38x |
| 12.5 million | 1,358M | | 0.12x |
