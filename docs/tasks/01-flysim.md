# Task 1: the software fly

Write the engine in `brain/brain.go`. The interface and the tests already exist. **Done means every test passes**,
including `TestWholeBrain`, which checks the real 138,639-neuron brain against the card project's recorded runs.

## Rules
- Only add or change Go files in `brain/`, and never `brain_test.go` or `testdata/`. Exported names and their
  documented behaviour stay as they are. Helper files and unexported names are fine.
- Standard library only. No floating point anywhere in the engine.
- No stubs, no special cases for tests. If a test looks wrong, stop and say so.
- Run Go with `./go.sh`, e.g. `./go.sh test ./brain -run TestMadeUp`.

## Files in a bundle (all little-endian)
`n` = number of neurons = entries in `csr_ptr.bin`.

| File | Contents |
|---|---|
| `csr_ptr.bin` | uint32 per neuron: bits 31-22 number of beats, bits 21-0 first beat |
| `ddr_edges.bin` | Beats of 16 uint32. Each word: bit 31 valid, bits 30-18 weight (signed 13-bit), bits 17-0 target neuron. Skip words with bit 31 clear |
| `stim_rows.bin` | For each 16 neurons, two uint32 (rounded up). First holds neurons 0-7, second 8-15, 3 bits each, lowest first: the group id |
| `pptr.bin` | uint32 per neuron: bits 31-15 number of learnable links, bits 14-0 index of the first |
| `pmeta.bin` | uint64 per learnable link: bit 55 approach, bit 54 negative, bits 53-36 shuffled memory cell, bits 35-18 memory cell, bits 17-0 target |
| `pw0.bin` | uint32 per learnable link: starting weight, already has 8 fractional bits |
| `dan.bin` | uint32 ids of the punishment cells |

`Load` returns an error, never panics, if a file is missing, sizes disagree, or any index is out of range. `dan.bin` must
hold exactly 12 ids.

## State
Per neuron: `v` and `g` (limits -8388608 to 8388607), `r` (rest countdown). All start at 0. Spikes arrive **18 steps**
after they happen. A learnable weight can change between runs while spikes are in flight; spikes use the weight at arrival.

## One step, in this order
`round(x, s)` means `(x + (1 << (s-1))) >> s`, with an arithmetic shift on int64.

1. **Arrive.** For every neuron that fired 18 steps ago, add to each target's `g`: `weight << 8` for ordinary links,
   plus or minus the current learnable weight (no shift) for learnable ones. After **all** additions, clamp `g` to the
   limits. `GSat` goes up by one for each neuron clamped.
2. **Voltage.** If `r == 0`: `v += round(((g << 4) - v) * 327, 16)`, then clamp `v`; `VSat` goes up by one for each neuron
   clamped. Remember whether `r` was 0; call that *awake*.
3. **Fade.** `g = round(g * 64238, 16)`, for every neuron.
4. **Fire.** A neuron in a group with a non-zero rate fires only when `rng24(seed, step, id) < rate`, awake or not. Any other
   neuron fires when it is awake and `v > 104262`.
5. **After.** Fired: `v = 0`, `g = 0`, `r = 21`. Otherwise `r` goes down by one, stopping at 0.

`step` counts from 0 at `Reset` and carries on across `Run` calls.

### rng24 (all uint32, wrapping)
```
h = seed + step*0x9E3779B1 + id*0x85EBCA77
twice: h ^= h>>16; h *= 0x85EBCA6B; h ^= h>>13; h *= 0xC2B2AE35; h ^= h>>16
return h >> 8
```

### Hash (all uint64, wrapping)
Starts at `0xCBF29CE484222325`. At each step, go through the neurons in blocks of 16, in order. For each block where
anything fired, let `mask` have bit `i` set if neuron `block*16+i` fired, then:
```
word = step<<32 | (block & 0x3FFF)<<16 | mask
t = h + (word ^ 0x9E3779B97F4A7C15)
h = (t<<13 | t>>51) ^ (t>>17)
```

## Learning
`dans` = sum of `Counts` over the punishment cells. For every learnable link, with `w0` its starting weight (int64):
1. If not `Lesion`, `dans > 0`, and the link is *approach*: `w -= round(count * dans * w0 * KDep, 30)`, where `count` is the
   memory cell's count (the shuffled one if `Shuffle`).
2. Clamp `w` to between `round(w0 * 6554, 16)` and `w0`.
3. `w += round((w0 - w) * Lam, 16)`.

## Speed
Get it right first. Then make `BenchmarkGameTick` as quick as you can without changing any answer: 50 ms is real time.
Worth trying: flat slices of int32, a loop over blocks that skips cells fully at rest, and splitting neurons across
goroutines with a fixed worker pool. Results must not depend on how many workers there are.

Report the benchmark's ms/tick and the full test output.
