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
```

`info` reports tick count, brain time covered, late ticks, slowest service tick, total spikes, learning steps, new lives, whether the file was cut, and known lost ticks.

`check` connects with the header's seed and wiring, sends each recorded wire request in order, and compares every response field except `duration_ms`, `late`, and `late_ticks`. Use a fresh service with the same wiring for a life replay. It prints the first mismatching tick in full and the total mismatch count. A recording with lost ticks is rejected immediately, before connecting, with the lost count and a non-zero exit. Mismatches exit non-zero; connection, protocol, and replay errors also exit non-zero. The client never automatically resends a tick whose outcome is uncertain.
