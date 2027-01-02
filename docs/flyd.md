# flyd: the live brain service

`flyd` exposes one living brain over a small newline-delimited JSON/TCP protocol. The same service and wire format work with the software brain (`-brain sim`) and the directly accessed PCIe card (`-brain card`). The software brain is the reference for the twin comparison.

The service does not program the card's flash. Loading the chip image is a separate manual operation. A wiring bundle can be loaded by `flyd`; if it is not supplied and the card does not already have usable tables, startup names the missing files.

## Build and run

```sh
./go.sh build -o flyd ./cmd/flyd

# Software twin. A bundle is required.
FLYCRAFT_BUNDLE="$BUNDLE" ./flyd -brain sim -listen "$LISTEN"

# Real card. The resource can be discovered when it is omitted.
FLYCRAFT_BUNDLE="$BUNDLE" FLYCRAFT_PCI_RESOURCE="$RESOURCE" \
  ./flyd -brain card -listen "$LISTEN"
```

`-listen` defaults to a loopback-only, ephemeral listener. Set it explicitly when a client on another machine must connect. `-steps` sets the default number of brain steps per tick (500), and `-tick-budget` sets the duration reported as late (50 ms by default). `-k-dep` and `-lam` override the learning constants; otherwise they are read from bundle metadata when available.

The card transport is pure Go: it opens and maps the PCIe `resource0` BAR directly. It does not use cgo, a C helper, or `fly_pcie4`. The required bundle files are `csr_ptr.bin`, `ddr_edges.bin`, `stim_rows.bin`, `pptr.bin`, `pmeta.bin`, `pw0.bin`, and `dan.bin`. `stim_rows_hi.bin` is optional for old bundles; when present it carries the high two bits of all 32 group IDs. The connect handshake can also assign all 32 groups explicitly.

## Protocol

Messages are JSON objects separated by newlines. A connection must first send a connect message. The accepted connect aliases are `connect`, `hello`, `configure`, and `init`; tick aliases are `tick`, `run`, and `step`.

### Connect

```json
{
  "type": "connect",
  "seed": 9,
  "groups": [[0], [1, 2], [], [], [], [], [], [], [], [], [], [], [], [], [], [], [], [], [], [], [], [], [], [], [], [], [], [], [], [], [31]],
  "readout": [0, 1, 2]
}
```

- `seed` is the uint32 random seed used by subsequent runs.
- `groups` contains at most 32 arrays of cell IDs. An object keyed by decimal group number is also accepted. Omitted lists are empty; cells omitted from every list remain in group 0. A cell may occur in only one list, and every ID must be in range.

  **Leave the first list (group 0) empty and its strength at 0.** Every cell you don't list belongs to group 0, so any strength there drives the whole brain: a "left target" put there by mistake fired all 138,639 neurons, about 1 million spikes a tick instead of about 1,100.
- `readout` (or `cells`) contains at most 64 cell IDs to read each tick.
- The connected response includes `ok`, the brain size `n`, the seed, and the readout list.

A type-less connect is recognized when its `inputs` value has the group shape (an array of arrays or an object whose values are arrays). Object-form rates are distinguished from object-form groups by their value types.

### Tick

```json
{
  "type": "tick",
  "inputs": [0, 16777215, 0, 0],
  "steps": 500,
  "learn": true,
  "forget": false,
  "new_life": false
}
```

- `inputs` (also `rates` or `strengths`) contains at most 32 probabilities in units of `1/2^24` per brain step. An object keyed by group number is accepted. Each value must be in `0..16777215`; `16777216` is rejected rather than wrapped.
- `steps` defaults to the service's `-steps` value. A tick with a non-empty readout is limited to 65,535 steps so the 16-bit counter delta is unambiguous.
- `learn` (or `learn_now`) performs one learning update after the run. The service then clears the per-cell counts without resetting the living state, telemetry, or absolute step.
- `forget` restores the initial plastic weights before the run; it does not reset the living state.
- `new_life` (or `reset`) starts a new living state and clears counts and telemetry. Learned weights are retained; use `forget` when those should also be restored.

The service executes ticks synchronously. It does not drop a tick because the previous one was slow or because a client disconnected. A second simultaneous connection receives an error saying that another client is already connected.

### Tick response

A successful response contains:

| Field | Meaning |
|---|---|
| `counts` | Per-tick spike counts for the requested cells, in `cell_ids` order |
| `cell_ids` | The requested cell IDs |
| `spikes` | Cumulative spikes in the current service life |
| `tick_spikes` | Spikes during this tick |
| `hash`, `fingerprint` | The current spike fingerprint |
| `step` | Absolute step in the current life |
| `steps_done` | Steps completed by this run command |
| `g_sat`, `v_sat` | Cumulative input/voltage saturation counters |
| `tick_g_sat`, `tick_v_sat` | Saturation deltas for this tick |
| `duration_ms` | Wall time spent serving the tick |
| `late` | Whether the duration exceeded the budget or a completed run was short |
| `late_ticks` | Cumulative number of late ticks |
| `tick`, `learn`, `forget`, `new_life` | Echo of the request's sequence and operations |

Counts are obtained by reading the selected 16-bit counters before and after the run and subtracting with wrapping uint16 arithmetic. This remains correct when a counter wraps. Learning and clearing counts happen after the response counts have been captured.

If the client disappears, the service stops issuing runs. It does not reset, forget, or advance the brain while disconnected. Reconnecting with the same configuration continues the same life; an unchanged group table is not rewritten.

Errors are JSON objects with `type: "error"`, `ok: false`, and an `error` string. Tick errors also include the available sequence, duration, late, and step-completion fields.

## Validation

The following checks are run with `./go.sh`:

```sh
./go.sh test ./...
./go.sh test -race -timeout=30m ./brain ./card ./cmd/flyd
./go.sh vet ./...
```

The live-card smoke test is opt-in and requires both `FLYCRAFT_LIVE_CARD=1` and `FLYCRAFT_PCI_RESOURCE`. It resets the live brain, never writes flash, and is not run concurrently with another card measurement.

The twin proof uses an external, fixed-seed JSONL recording: 12,000 ticks of 500 steps, changing inputs, learning every six ticks, periodic forgets, and a new life on the first tick. Its SHA-256 is `56ab55e3db22c39e23b75fd53f050318c6f06ad0ed15bf3413664be678561b2f`. The recording is intentionally kept outside the repository. The comparison includes every response field except `duration_ms`; the proof services use a one-hour tick budget so timing-only late flags do not conceal a mismatch. The midpoint disconnect/reconnect check also requires the absolute step, service tick, and cumulative spikes to continue.

The separate speed proof sends the same 12,000-tick recording at 20 ticks per second from another machine. It reports the percentage of answers within 50 ms, median, 99th percentile, worst latency, and server-reported late ticks.

| Check | Result |
|---|---|
| Full card/software twin | PASS: 12,000 ticks; canonical SHA-256 `0ef64b3320b07ac3e9567598a05cb610afb74a3453f7dd280e8de9990dfcd056` |
| Midpoint reconnect continuation | PASS: reconnect before tick 6001; absolute step, service tick, and cumulative spikes continued |
| Real-card smoke test | PASS |
| 12,000-tick remote speed proof | PASS: 100% within 50 ms; median 27.825 ms, p99 31.649 ms, worst 32.446 ms; 0 late ticks |
| Go tests, race tests, and vet | PASS: uncached full suite, full race suite, and vet |

### A harder twin, with learning at work

The 12,000-tick recording drives one arbitrary cell per input, so it says little about learning. A second, independent
check aims at the learning circuit: 130 cells with learnable links on each of 29 inputs, the 12 reward cells on the other
two, and a readout that includes the cells those links feed. Learning runs every 6 ticks, with two forgets, a second life
and a dropped client. The scripts are in `probes/twin`.

| Check | Result |
|---|---|
| Card against software | 900 ticks of 500 steps, 0 mismatches, comparing every field except the timing ones |
| Activity | 2,579 spikes per tick on average, 4,473 at most; 55 of 64 readout cells fired |
| Learning changes the answers | 893 of 900 ticks read out differently from the same run with learning off |
| Card time per tick, client on the same machine | median 27.0 ms, worst 31.0 ms |
| Software time per tick, 16-core desktop, two copies running | median 55.8 ms, worst 101.2 ms |

## Failures and limits

- An exploratory dense-input twin run exceeded ten minutes in the software twin at tick 6. It was stopped as a performance issue, not accepted as a comparison pass. The final recording uses the fixed sparse changing-input pattern described above.
- The first full race invocation hit Go's default ten-minute test timeout while the whole-brain tests were still running; it was rerun with an explicit 30-minute timeout.
- Early PCIe register accesses using locked atomic instructions did not update this FPGA BAR. The transport now uses plain MMIO loads and stores, with the card methods serializing access. The live smoke and twin runs verify the corrected path.
- One full twin attempt stopped at tick 2274 when a clear-count command timed out after a stale done indication. The wait loop now requires fresh busy/done evidence, and clear-count is idempotently retried once after a timeout; a stale-done regression test covers the wait logic.
- The first speed-client invocation stopped before sending ticks because the external client encoded an already-binary input line. The client was corrected and the measurement was rerun; this was not a card or service failure.
- Chip-image programming and flash writes were not performed. Non-Linux PCIe access returns an unsupported-platform error; it has not been hardware-tested.
