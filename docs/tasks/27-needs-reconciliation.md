# Task 27: reconcile owner needs with current evidence

## What and why

`NEEDS.md` still says no executable live-Minecraft recording adapter exists, while Task 16 has an uncommitted offline adapter and the environment now provides cards. Reconcile each owner request with landed evidence and clearly separated working-tree drafts so the lead does not publish stale or overstated needs.

## Allowed files

Edit only this spec. Read `NEEDS.md`, `PLAN.md`, landed `docs/flyd.md`, `docs/record.md`, and the Task 16/18/20 specs and documents. Distinguish tracked landed files from uncommitted working-tree material. Do not edit any other file, use cards/Minecraft/network/FlyWire data, or run new experiments.

## Required investigation

- For every request and command in `NEEDS.md`, mark it as still needed, satisfied by landed evidence, partially satisfied, or blocked by an unlanded dependency. Cite the exact local source.
- Identify statements made stale by the environment's available FPGA cards and by the uncommitted Task 16 adapter. Do not treat that adapter as landed or as proof of real-server recording.
- Check whether the requested recording must come from actual game input and from the card, and whether the documented `flyreplay check`/`pace` commands and pass marks match the landed implementations and open PLAN item.
- Recommend exact lead actions in order, including when `NEEDS.md` may be updated and which hardware/recording items must remain open.

## Done means

1. This spec contains a request-by-request status table, exact recommended wording/actions, and an explicit list of items that remain untested.
2. No uncommitted adapter, offline integration result, or fixed external recording is described as a qualifying live-game/card recording.
3. No pass mark is changed and no missed or unrun item is hidden.
4. `git diff --check` passes and a privacy scan finds no FlyWire cell IDs, bundle contents, recordings, personal details, private addresses, keys, or machine paths.
5. No new measurement is claimed and no background process is left running.

## Rules

- Read-only except for this spec; no commit. Record intermediate failures exactly.

## Reconciliation report

Evidence cutoff: landed HEAD `5e991f1`; the review began at `405bae8`, and concurrent landed changes were rechecked before finalizing. Tracked landed sources are cited as landed evidence. The Task 16/18 specs and documents, `cmd/flybody/`, `flybody/live*`, `mind/`, `motor/`, and `player/live*` are working-tree drafts, not landed evidence. Draft line references describe the copies read; they do not establish a landed or live result. No new measurement, test, build, server run, card run, network access, or FlyWire-data access was performed.

### Request-by-request status

| ID | NEEDS request or command | Status | Exact local evidence and reconciliation |
|---|---|---|---|
| N01 | “This run was not performed here”; no FPGA or home network; the external fixed-seed JSONL proof is not live game input and does not close the open PLAN item. | **Partially satisfied** | `NEEDS.md:5-6` records the historical limitation. `docs/flyd.md:107-116` confirms separate fixed-seed twin and remote speed proofs. `PLAN.md:143-160` records the separate fixed-recorded-input proofs and still leaves the recorded-game-input Stage 2 item open. The distinction remains valid; a blanket current statement that no FPGA is available is stale because Task 27's premise provides card access. No current run is claimed. |
| N02 | Linux host, loaded Phase 4 image, read/write BAR0 `resource0`; `flyd` does not program flash; non-Linux PCIe is unsupported. | **Partially satisfied** | `docs/flyd.md:5,20-22,141` documents the manual image-load boundary, PCIe transport, and unsupported non-Linux path; `PLAN.md:426` records Phase 4 completion. Current image loading, resource access, and Linux host suitability were not verified. Keep this hardware prerequisite open. |
| N03 | Packed wiring bundle on the service host, Go, and a second networked timing client. | **Partially satisfied** | Go services and remote listeners are landed (`docs/flyd.md:20-22,109`; `cmd/flyd/main.go:41-46`). Bundle availability on the service host and the second timing client were not verified here. `docs/flyd.md:22` and `cmd/flyd/main.go:21-37` describe a bundle path containing required files, so “bundle directory” is the accurate wording unless packing is separately established. No bundle contents were read. |
| N04 | One gzip `record/` `RECORDING`, made from actual game input, from the card, with 12,000 ticks of 500 steps, no lost ticks and no cut ending; keep artifacts outside the repo. | **Blocked by unlanded dependency** | No qualifying recording was supplied or produced in this reconciliation. `docs/flyd.md:107` describes an external fixed-seed JSONL input proof, not actual game input. The draft adapter is uncommitted and its only integration result is offline (`docs/flybody-live.md:46-50`). `docs/record.md:42-54` says structural validation does not prove real-game origin, real wiring, or Stage 2 results. The recording and its card/game provenance remain open. |
| N05 | “The current checkout has no executable live-Minecraft recording adapter”; the software adapter is still needed. | **Partially satisfied** | At landed HEAD, `cmd/flybody` is not tracked. The working tree does contain an uncommitted `cmd/flybody/main.go` and Task 16/18 dependencies. `docs/tasks/16-live-adapter.md:38-51` and `docs/flybody-live.md:46-50` record offline checks and explicitly untested live behavior. Thus the landed statement is stale for the working tree, but the draft is not a landed or qualifying adapter. Hardware alone still cannot produce `RECORDING` until the adapter is landed and validated. |
| N06 | Set `BUILD_DIR`, `BUNDLE`, `RESOURCE`, `SIM_LISTEN`, `CARD_LISTEN`, and `RECORDING` locally; make `CARD_LISTEN` reachable from the second machine; run from the checkout root on the service host. | **Partially satisfied** | `cmd/flyd/main.go:41-46` supports the bundle/resource environment inputs and listener flags; `docs/flyd.md:20` documents remote listeners. No values were set, no reachability test was performed, and no service-host run was performed for this reconciliation. Keep addresses and resource paths outside the repo. |
| N07 | `BUILD_DIR="$(mktemp -d)"` | **Still needed** | This is future run setup from `NEEDS.md:24`; no build directory was created in this reconciliation. |
| N08 | `go build -o "$BUILD_DIR/flyd" ./cmd/flyd` | **Partially satisfied** | The landed package and build instructions exist (`docs/flyd.md:9-18`; `cmd/flyd/main.go`). The literal NEEDS build command was not run here, so no new binary or build result is claimed. |
| N09 | `go build -o "$BUILD_DIR/flyreplay" ./cmd/flyreplay` | **Partially satisfied** | The landed replay package and commands exist (`docs/record.md:23-40`; `cmd/flyreplay/main.go`). The literal build was not run here and produces no qualifying recording by itself. |
| N10 | `"$BUILD_DIR/flyreplay" info "$RECORDING"` | **Blocked by unlanded dependency** | The command is landed (`cmd/flyreplay/main.go:80-121`; `docs/record.md:32`), but no qualifying `RECORDING` was supplied or produced here. It must be run after recording production; no `info` result is claimed. |
| N11 | `info` must print `ticks: 12000`, `time covered: 10m0s`, `cut: false`, and `lost ticks: 0`. | **Partially satisfied** | `cmd/flyreplay/main.go:85-121` prints all four labels and derives covered brain time from recorded steps. `flyclient/client.go:15-23` defines the steps-per-second conversion. No required recording output was observed. `info` reports cut/loss but does not itself reject them; use the structural gate below as well. |
| N12 | Start a fresh software service with the same wiring: `FLYCRAFT_BUNDLE="$BUNDLE" "$BUILD_DIR/flyd" -brain sim -listen "$SIM_LISTEN" -steps 500 -tick-budget 1h`; do not reuse an advanced life. | **Partially satisfied** | The flags and software backend are landed (`cmd/flyd/main.go:41-46,64-80`; `docs/flyd.md:12-20`). Fresh stateful-service use is documented at `docs/record.md:34,40`. No fresh service or comparison run was performed. |
| N13 | `"$BUILD_DIR/flyreplay" check "$RECORDING" -addr "$SIM_LISTEN"` | **Blocked by unlanded dependency** | The command is landed (`cmd/flyreplay/main.go:135-218`; `docs/record.md:34`), but neither a qualifying recording nor a fresh software service was supplied or started here. Run it only after N12; preserve any failure. |
| N14 | `check` passes with exit status 0 and `mismatches: 0`, excluding `duration_ms`, `late`, and `late_ticks` from response comparison. | **Partially satisfied** | The implementation returns 0 only for zero mismatches and removes exactly those three fields (`cmd/flyreplay/main.go:164-218,221-269`); `docs/record.md:34` agrees. The actual pass remains unrun. Keep this separate from the older twin description in `docs/flyd.md:107`, which names only `duration_ms` and uses a one-hour budget. |
| N15 | Stop the software service before the timing run so it does not add load. | **Still needed** | Fresh, separate stateful services are required by `docs/record.md:40`. No service was started here; the future lead run must stop and verify cleanup of the software service before card timing. |
| N16 | Start a fresh card service with the same wiring and fixed 50 ms budget: `FLYCRAFT_BUNDLE="$BUNDLE" FLYCRAFT_PCI_RESOURCE="$RESOURCE" "$BUILD_DIR/flyd" -brain card -listen "$CARD_LISTEN" -steps 500 -tick-budget 50ms`. | **Partially satisfied** | The card backend, resource environment, steps, listener, and budget flags are landed (`cmd/flyd/main.go:41-46,64-80`; `docs/flyd.md:15-22`). Current loaded-image/resource access and a fresh qualifying run remain unverified. `docs/record.md:40` says this `pace` path has not been run on the real card. |
| N17 | Copy `flyreplay` and the recording to the second machine using owner-local paths. | **Still needed** | This is a future transfer request at `NEEDS.md:66`; no copy or network transfer was made. Keep the recording and sensitive paths outside the repo (`docs/record.md:3`). |
| N18 | From the second machine, run `./flyreplay pace "$RECORDING" -addr "$CARD_LISTEN" -rate 20`; it takes 10 minutes and sends every request once, in order. | **Blocked by unlanded dependency** | The command and absolute schedule are landed (`cmd/flyreplay/pace.go:48-95,189-245`; `docs/record.md:36-40`), but neither a qualifying recording nor a fresh card service was supplied or started here. No 10-minute run was performed. |
| N19 | `pace` passes with exit 0, `ticks sent: 12000`, `requested rate: 20 ticks/s`, and at least 11880/12000 (99.000%) within 50 ms; report `median request latency`, `p99 request latency`, `worst request latency`, `server-reported late answers`, and `schedule overruns`, including misses; never retry seeds or discard a run. | **Partially satisfied** | The fixed 50 ms/99% constants, latency comparison, output fields, and no-tick-retry loop are in `cmd/flyreplay/pace.go:17-21,189-240,272-300`; the boundary is specified in `docs/tasks/14-paced-replay.md:33-45`. For a complete 12,000-answer run, 11880 is exactly 99%. `pace` does not itself enforce the 12,000-tick/500-step recording shape, so N10/N11 and the structural gate must establish it. Server-late answers and schedule overruns are reported, not hidden; the actual timing pass remains unrun. |
| N20 | Return `info`, `check`, and `pace` output and any failure; do not send or commit the recording, wiring bundle, real cell lists, private addresses, or machine paths. | **Still needed** | No qualifying outputs were produced in this reconciliation. The privacy rule is explicit in `NEEDS.md:77-78`, `docs/record.md:3`, and `docs/tasks/20-live-recording-check.md:29-33`. Future output must be sanitized; artifacts remain outside the repo and no commit is authorized by this task. |

### Draft-only adapter findings

- The uncommitted adapter has an offline fixed-seed, 20-tick integration using the real client/writer and small test bundle with fake game/entity fixtures (`docs/flybody-live.md:46-48`; `docs/tasks/16-live-adapter.md:44-49`). That is not a real-server, real-wiring, card, or 12,000-tick result.
- The draft explicitly leaves real Minecraft, real FlyWire wiring, card, smell drive, hands, live reset, live yaw, real `RunLive` behavior, configured motor values, live brain control, and scored live behavior untested (`docs/flybody-live.md:50`; `docs/motor.md:35-39`). Task 18's dependencies are also uncommitted (`docs/tasks/18-motor-yaw.md:47-57`).
- The draft writes `Brain: "live"` in its recording header (`cmd/flybody/main.go:175-180`), while the landed format describes `brain` as `software` or `card` (`docs/record.md:7`). The landed `livecheck` header checks do not validate that field (`cmd/flyreplay/livecheck.go:158-173`). This contract mismatch must be resolved by the owning Task 16/format work before the draft can produce a qualifying card-backed recording; a successful structural check cannot cure it.
- The recording must come from actual Minecraft input while the card service is running. `info`, `livecheck`, `check`, and `pace` do not establish that provenance. `docs/record.md:54` expressly limits `livecheck` to structure; the original run configuration, adapter result, and service provenance must be retained outside the repo as run evidence.

### Command and pass-mark reconciliation

1. `info` can print the requested labels, but it is a report, not a qualification gate. It does not reject a cut or lossy file. The landed `livecheck` command supports `-ticks 12000` and checks the recording/header/tick/extras contract (`docs/record.md:42-54`; `cmd/flyreplay/livecheck.go:78-155`). Use it as an additional offline gate without changing any existing pass mark.
2. `check` compares the recorded request/response lifecycle against a fresh software service and excludes exactly `duration_ms`, `late`, and `late_ticks` (`cmd/flyreplay/main.go:164-269`). It rejects lost recordings through `record.Read`/`Recording.Lost`, but does not reject `Cut` or enforce exactly 12,000 ticks of 500 steps (`cmd/flyreplay/main.go:164-175`; `record/record.go:378-437`). Therefore the `info`/`livecheck` gate is necessary before `check`.
3. `pace` rejects cut/lossy recordings, sends each recorded request once on an absolute schedule, and applies the fixed 50 ms/99% mark (`cmd/flyreplay/pace.go:98-117,189-240,272-300`; `docs/record.md:36-40`). It measures timing, not response correctness, and does not enforce the exact recording length. The separate external speed proof in `docs/flyd.md:109-116` is fixed recorded input and is not evidence that this `flyreplay pace` command has run on the real card.
4. The open Stage 2 item requires both correctness and timing over actual recorded game input: zero mismatches, and at least 99% of answers within 50 ms (`PLAN.md:158-160`). `check` alone ignores timing; `pace` alone does not compare responses. The earlier fixed-seed twin and speed proofs do not close that item (`docs/flyd.md:107-116`; `PLAN.md:158`). This quotes the current landed pass mark; Task 27 does not change it.

### Exact recommended NEEDS wording

The following is recommended for a separate lead edit of `NEEDS.md`; it was not applied here:

> This reconciliation does not include a new live-Minecraft run. The earlier external fixed-seed JSONL proofs in `docs/flyd.md` used recorded service input, not actual game input, and do not close the open `PLAN.md` Stage 2 item. The current environment provides FPGA-card access, but a qualifying run still requires a Linux card host with the Phase 4 image loaded and read/write BAR0 access, the owner-supplied bundle directory, and a second networked timing client.
>
> At landed HEAD there is no live-Minecraft recording adapter. The current working tree contains an uncommitted Task 16 `cmd/flybody` adapter and uncommitted Task 18 dependencies; its checks are offline and use fake game/entity fixtures and a small test bundle. It is not landed evidence and has not produced a qualifying real-server/card recording. The adapter, hardware prerequisites, and recording therefore remain open.
>
> The commands below remain the exact future run after a qualifying recording exists. They do not claim that the uncommitted `flybody` draft can currently produce that recording. `RECORDING` must be one gzip `record/` file made from actual Minecraft game input while the card service is running, with 12,000 ticks of 500 steps, no lost ticks and no cut ending. Keep the recording, bundle, cell lists, listener addresses and resource path outside the repo.

### Ordered lead actions

1. **Reconcile landing state first.** Confirm whether Task 7, Task 18, and Task 16 have landed in a clean tree. Route the draft header `brain` mismatch to the owning adapter/format work. Do not use uncommitted code or offline integration results as live evidence, and do not change any pass mark.
2. **Update `NEEDS.md` only as a status correction when the lead next edits it.** Apply the wording above to remove the stale blanket no-card/no-adapter statements while retaining every requirement and pass mark. Revisit adapter wording after landing; do not mark the recording run satisfied until actual outputs exist.
3. **Keep hardware and recording items open.** In a separately authorized run, verify the Linux card host, manually load the existing Phase 4 image, confirm read/write BAR0 access, supply the owner bundle directory, and confirm the second timing client. Do not use cards or network in this reconciliation.
4. **Produce the recording only with a landed/validated adapter.** Run actual Minecraft input through the card-backed service with the external configuration, retain and report the adapter's stop/error result, do not qualify an error-terminated or incomplete run, and require exactly 12,000 ticks of 500 steps with no lost ticks or cut ending. Keep the recording, bundle, cell lists, listener addresses, and resource path outside the repo.
5. **Run the future offline qualification gates.** From the checkout root, run:

   ```sh
   "$BUILD_DIR/flyreplay" livecheck "$RECORDING" -ticks 12000
   "$BUILD_DIR/flyreplay" info "$RECORDING"
   ```

   Require `live recording ticks: 12000`, `mismatches: 0`, and the four `info` values in N11. Treat structural success only as structure; retain separate game/card provenance evidence.
6. **Run correctness against a fresh software twin.** Use the N12 service command with `-steps 500 -tick-budget 1h`, then run the N13 `check` command. Require exit status 0 and `mismatches: 0`; stop and verify cleanup of that software service before timing. Do not reuse advanced state.
7. **Run timing against a fresh card service.** Use the N16 command with `-steps 500 -tick-budget 50ms`, make the owner-local copy to the second machine, and run the N18 `pace` command at rate 20. Require exit status 0, `ticks sent: 12000`, `requested rate: 20 ticks/s`, and at least 11880/12000 (99.000%) within 50 ms. Report `median request latency`, `p99 request latency`, `worst request latency`, `server-reported late answers`, `schedule overruns`, and every failure or miss; do not retry seeds or discard the run.
8. **Publish only the resulting evidence.** Return sanitized `info`, `check`, and `pace` outputs and failures. Only after those actual results may the lead update the Stage 2 status and the run status in `NEEDS.md`; until then the hardware, real-game recording, real-card timing, and Stage 2 comparison remain open.

### Items that remain untested or open

- No real Minecraft server connection, real server-reported yaw, real live `RunLive` pacing/cleanup, real configured motor values, live brain control, live movement/escape behavior, or live reset was tested by the draft adapter (`docs/flybody-live.md:50`; `docs/motor.md:37-39`).
- No real FlyWire bundle/wiring, real cell catalogue, smell drive, hands, or scored live behavior was tested. No FlyWire data was accessed for this reconciliation.
- No qualifying 12,000-tick actual-game-input/card recording was supplied or produced here; no real-recording `livecheck`, `info`, `check`, or `pace` result was obtained.
- The landed `flyreplay pace` command has not been run on the real card (`docs/record.md:40`; `docs/tasks/14-paced-replay.md:66-67`). The external fixed-seed speed proof in `docs/flyd.md:109-116` is a separate recorded-input result, not a substitute.
- Current Phase 4 image loading, BAR0 read/write access, bundle availability, second-machine reachability, and the full Stage 2 card/`flysim` recorded-game-input comparison remain unverified.
- The draft recording-header `brain` contract mismatch is unresolved. Task 16/18 dependencies are not landed evidence at the cutoff.

### Checks and final limitation

- Only `docs/tasks/27-needs-reconciliation.md` was edited; no commit was made.
- No card, Minecraft, network, FlyWire data, test, build, benchmark, or other experiment was run. No background process was started.
- `git diff --check`: PASS with no output. The no-index whitespace check for this untracked spec also produced no whitespace errors.
- Privacy review and scoped pattern scans of `27*.md` found no absolute machine paths or IPv4 addresses. Manual review found no FlyWire cell IDs, bundle contents, recording payloads, personal details, private addresses, sensitive key material, or machine paths.
- Intermediate scan scope issue: the first broad scan matched the phrase combining FPGA and home network in this draft and an IPv4 example in `docs/tasks/10-view.md` outside the target. Only this spec's phrase was changed to `FPGA or home network`; the final scoped scans returned no matches, and the unrelated file was not edited.
- No new measurement is claimed.

### Lead verification and action

- Lead reviewed the request/command table against the landed CLI and recording documentation. `NEEDS.md` now removes the stale blanket no-card statement, distinguishes landed code from offline drafts, names a bundle directory, and adds the existing `livecheck -ticks 12000` structural gate before `info`, `check`, and `pace`.
- The durability wording says the current landed checkout has no live adapter rather than publishing a transient statement about this lead's uncommitted working tree. It will need another status correction only if and when Task 16 actually lands.
- No recording, hardware, correctness, or timing pass mark was changed. The 12,000-tick/500-step shape, zero-mismatch requirement, and at-least-99% timing requirement remain intact. The draft brain-kind mismatch is routed to Task 29 and remains open.
- No test, build, card, Minecraft, network, or FlyWire run was made by the lead. `git diff --check` passed after the edits. No open hardware or Stage 2 item was closed.
