# Needs from the owner

## Card and `flysim` over 10 minutes of recorded game input

This run was not performed here. This machine has no FPGA card or home network. The existing external fixed-seed JSONL proof
in `docs/flyd.md` is not a recording of live game input and does not close the open `PLAN.md` item.

### Required hardware and inputs

- A Linux host with the Phase 4 `fly-brain` chip image already loaded and read/write access to its PCIe BAR0 `resource0`.
  `flyd` does not program flash. Non-Linux PCIe access is unsupported.
- The packed wiring bundle on the service host, Go, and a second networked machine for the timing client.
- `RECORDING`: one gzip `record/` file made from actual game input, from the card, with 12,000 ticks of 500 steps, no lost
  ticks and no cut ending. Keep the recording, bundle, cell lists, listener addresses and resource path outside the repo.

The current checkout has no executable live-Minecraft recording adapter, so hardware alone cannot produce `RECORDING`. That
software adapter is still needed. The commands below are the exact run once a qualifying recording exists; they do not claim
that the recording can currently be produced by `flybody`.

Set `BUILD_DIR`, `BUNDLE`, `RESOURCE`, `SIM_LISTEN`, `CARD_LISTEN` and `RECORDING` locally. `CARD_LISTEN` must be reachable
from the second machine. Run these commands from the checkout root on the service host:

```sh
BUILD_DIR="$(mktemp -d)"
go build -o "$BUILD_DIR/flyd" ./cmd/flyd
go build -o "$BUILD_DIR/flyreplay" ./cmd/flyreplay
"$BUILD_DIR/flyreplay" info "$RECORDING"
```

The `info` output must include:

```text
ticks: 12000
time covered: 10m0s
cut: false
lost ticks: 0
```

### Correctness against the software twin

Start a fresh software service with the same wiring. Do not reuse a service that has already advanced this life:

```sh
FLYCRAFT_BUNDLE="$BUNDLE" \
  "$BUILD_DIR/flyd" -brain sim -listen "$SIM_LISTEN" -steps 500 -tick-budget 1h
```

Run the correctness replay against that fresh service:

```sh
"$BUILD_DIR/flyreplay" check "$RECORDING" -addr "$SIM_LISTEN"
```

Pass means exit status 0 and `mismatches: 0`. The comparison includes every response field except `duration_ms`, `late` and
`late_ticks`. Stop this software service before the timing run so it does not add load.

### Remote card timing at 20 ticks per second

Start a fresh card service with the same wiring and the fixed 50 ms budget:

```sh
FLYCRAFT_BUNDLE="$BUNDLE" FLYCRAFT_PCI_RESOURCE="$RESOURCE" \
  "$BUILD_DIR/flyd" -brain card -listen "$CARD_LISTEN" -steps 500 -tick-budget 50ms
```

Copy `flyreplay` and the recording to the second machine using owner-local paths. From that second machine, run:

```sh
./flyreplay pace "$RECORDING" -addr "$CARD_LISTEN" -rate 20
```

This takes 10 minutes and sends every request once, in order. Pass means exit status 0, `ticks sent: 12000`, `requested rate:
20 ticks/s`, and at least `11880/12000 (99.000%)` within the fixed 50 ms budget. Report the printed median, p99 and worst
request latency, server-reported late answers and schedule overruns, including any miss. Do not retry seeds or discard a run
after seeing its result.

Return the `info`, `check` and `pace` output and any failure. Do not send or commit the recording, wiring bundle, real cell
lists, private addresses or machine paths.
