# Recording and replay

`record` writes one gzip-compressed JSON Lines file per life. The first decompressed line is the header; every following line is one tick, except for an optional final loss footer. A recording is data, not a repository artifact. `Create` refuses to overwrite an existing path.

## Header

The header has `format` (`flycraft-record`), `version` (currently `1`), `start_time`, `seed`, `brain` (`software` or `card`), `steps_per_tick`, `input_groups`, `readout_cells`, `groups`, `readout`, and optional free-text `notes`. `input_groups` and `readout_cells` are counts. `groups` is the actual list of cell-ID lists and `readout` is the actual cell-ID list, so a replay can recreate the connection.

## Ticks

Each tick contains:

- `input`: the strengths in spikes per second, the effective steps used for the request, and the learn, forget, and new-life flags.
- `request`: the exact wire request sent to `flyd`, including `inputs` in service units.
- `response`: the complete JSON response from `flyd`, including fields unknown to this version of the client.
- `extras`: optional named game values such as health, position, or keys pressed.
- `lost_ticks`: optional cumulative count of ticks dropped before this recorded tick.

A strength `hz` is converted as `floor(hz * 2^24 / 10000)`, because one brain step is 0.1 ms. Valid service inputs are `0..16777215`; negative, non-finite, excessive, and more than 32 input values are errors rather than clipped values.

The writer flushes every tick and a background ticker syncs every 250 ms, including while ticks are idle. Queued ticks are not discarded because of their age; normal queueing drops and counts a tick only when the 1024-entry queue is full. Write failures are also counted and returned to the caller. `Lost` and `Close` report the loss, and `Close` appends a final `{"lost_ticks": N}` footer when any ticks were lost so the final count survives in the file. `Read` returns all complete records before a truncated gzip/JSONL ending and marks the recording `Cut`.

## Commands

```sh
flyreplay info FILE
flyreplay check FILE -addr HOST:PORT
flyreplay pace FILE -addr HOST:PORT [-rate TICKS_PER_SECOND]
flyreplay livecheck FILE [-ticks N]
```

`info` reports tick count, brain time covered, late ticks, slowest service tick, total spikes, learning steps, new lives, whether the file was cut, and known lost ticks.

`check` connects with the header's seed and wiring, sends each recorded wire request in order, and compares every response field except `duration_ms`, `late`, and `late_ticks`. Use a fresh service with the same wiring for a life replay. It prints the first mismatching tick in full and the total mismatch count. A recording with lost ticks is rejected immediately, before connecting, with the lost count and a non-zero exit. Mismatches exit non-zero; connection, protocol, and replay errors also exit non-zero. The client never automatically resends a tick whose outcome is uncertain.

`pace` measures client-side request latency without comparing responses. It defaults to 20 ticks/s; `-rate` accepts a finite positive ticks/s value and rejects zero, negative, NaN, and infinite values. The latency budget is fixed at 50 ms and the pass threshold is fixed at 99%. Cut and lossy recordings are rejected before connecting. The command connects with the header's seed, groups, readout, and steps, then sends every recorded wire request exactly once and in order, without dropping or automatically retrying a tick.

The common start is immediately before the first request. Request N is scheduled at `(N-1)/rate` from that start, using an absolute schedule rather than a sleep after the previous response. The first request is sent immediately. If the client is behind schedule, it sends the next request immediately, counts a schedule overrun, and continues without dropping ticks. Schedule waiting is not included in request latency. An answer counts within budget when its measured request latency is less than or equal to 50 ms. The report includes ticks sent, requested rate, within-budget count and percentage, median, p99, and worst request latency, server-reported late answers, and schedule overruns. Median and p99 use sorted nearest-rank percentiles: index `ceil(p*N)-1`, with `p=0.50` and `p=0.99` respectively.

`pace` exits 0 only after all ticks are sent and at least 99% of answers are within 50 ms. It exits 1 for a timing miss after printing the measured result. Usage, recording, connection, and protocol errors exit 2. Use fresh stateful services with the same wiring for separate `check` and `pace` runs; each replay advances service state. `pace` has not been run on the real card, so its real-card correctness and timing remain untested.

## Offline live-recording validation

`livecheck` validates a recording without opening a listener or contacting Minecraft, a card, a bundle, or the network. `FILE` is the gzip JSON Lines recording. `-ticks N` is optional and must be a positive integer; when present, the file must contain exactly N ticks. Without it, any positive tick count is accepted. An empty recording is rejected.

A valid file exits 0 and prints `live recording ticks: N` and `mismatches: 0`. Validation mismatches exit 1, identify the header, recording, or failing tick and field, and print `mismatches: N`. Each failed tick contributes one mismatch regardless of how many defects it has; each header or recording-level failure contributes one. Bad arguments and failures reading or decoding the recording container exit 2. An invalid or undecodable tick response is reported as a tick response validation mismatch. The command never retries or rewrites a recording.

The header must have `brain` exactly `software` or `card`; empty, `live`, and all other values are header validation mismatches and exit 1. It must also have exactly 32 input groups (both the count and actual group list), an empty group 0 cell list, positive `steps_per_tick`, and a `readout_cells` count equal to the actual readout list length. The recording must not be cut, empty, or lossy, including a nonzero `lost_ticks` footer or tick value.

Every tick must have exactly 32 finite, nonnegative input strengths with group 0 at zero; positive input steps equal to the header steps; and a stored request exactly equal to `flyclient.NewRequest(input)`. Its response must decode successfully, be successful, and have an empty error. `steps_done` must equal the input steps exactly; zero is never treated as an unspecified fallback. Response cell IDs must equal the header readout in the same order, with exactly one count per cell ID.

The current live-adapter extras contract is required: post-tick `position` is three finite numbers, and `health`, `hunger`, and `keys` are present. Pre-tick `pre_tick` contains `position` (three finite numbers), `health`, `hunger`, and `yaw`. `keys` contains finite numeric `forward`, `left`, `yaw`, and `pitch`, boolean `jump` and `sprint`, and `forward` and `left` in the inclusive range [-1,1]. Missing fields and wrongly typed fields are mismatches. The checker does not infer targets, corrections, death, or behavior from positions.

Structural validation, including an accepted `brain` value, does not prove which backend actually served the ticks, real-game origin, an error-free adapter exit, absence of server corrections, real wiring, or Stage 2 timing/correctness; those still require the adapter result and the separate replay/card runs.
