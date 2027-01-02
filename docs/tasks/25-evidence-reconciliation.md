# Task 25: reconcile landed flyd and engine evidence

## What and why

Task 24 found conflicting public numbers and claims without landed result logs. Reconcile the sources read-only before the lead edits public text. Do not choose a convenient number or turn a test definition into a measured result.

## Allowed files

Edit only this spec. Read landed `PLAN.md`, `README.md`, `docs/flyd.md`, `docs/tasks/01-flysim.md`, `docs/tasks/06-flyd.md`, `brain/` tests, `probes/twin/`, and read-only Git history. Do not edit any other file, use network/card/Minecraft/FlyWire data, or run a new benchmark. Uncommitted working-tree material is not landed evidence.

## Required investigation

- Reconcile `PLAN.md` Task 6's 12,900 ticks, 99% within 50 ms and worst 32.4 ms with `docs/flyd.md`'s 12,000-tick twin and remote speed proof, 100% within 50 ms, median 27.825 ms, p99 31.649 ms and worst 32.446 ms. Determine whether these were separate runs, a typo, or unresolved; quote exact local sources and do not silently merge different comparisons.
- State precisely what the twin comparison excludes and what budget the correctness and timing services used. Distinguish fixed recorded input from actual Minecraft game input and from the still-open Stage 2 item.
- Locate landed evidence for README's four whole-brain reference-run comparison and its 43–56 ms eight-worker i9-12900KF benchmark. Test code and expected answers are not a pass log. If no result log is found, say exactly that and recommend “not independently rechecked” wording rather than inventing a result.
- Check whether the 1.88x learning figure has a landed derivation or only a plan assertion. Keep estimates and measurements distinct.

## Done means

1. This spec contains a source-by-source reconciliation table, exact recommended public wording for each conflict, and an explicit unresolved list where evidence is insufficient.
2. No number is changed merely to make sources agree; separate runs remain separate and all exclusions/limits are retained.
3. `git diff --check` passes and a privacy scan of this spec finds no FlyWire cell IDs, bundle contents, recordings, personal details, private addresses, keys, or machine paths.
4. The report states that no new measurement was made and no open hardware/live-game item was closed.

## Rules

- Read-only investigation except for this spec; no commit and no background processes.
- Record any intermediate failure exactly.

## Reconciliation report

Evidence cutoff: landed HEAD `405bae8` (`Preregister evolution controls and scoring`). Uncommitted working-tree material was not used as evidence. No new measurement was made, and no open hardware or live-game item was closed.

### Source-by-source reconciliation

| Source | Exact landed statement or code | Reconciliation |
|---|---|---|
| `PLAN.md:139-152` | “1.88x real time with learning on, about 27 ms per game tick [M]”; “12,900 ticks with 0 mismatches; 100% within 50 ms at 20 a second from another machine, worst 32.4 ms”; “Done: zero mismatches, and 99% of ticks on time.” It also leaves “[ ] Card and `flysim` agree over 10 minutes of recorded game input” open. | The bullet says 100% while the Done line says 99%. The 12,900-tick count and its 0-mismatch claim have no corroborating landed result log. The 99% figure is also the Task 6 acceptance threshold, not a measured percentage. Worst 32.4 ms is consistent with rounding 32.446 ms to one decimal, but that does not establish that the runs were the same. A typo, stale text, or a separate unlogged run cannot be distinguished from these sources. |
| `docs/tasks/06-flyd.md:31-40` | The twin requirement is “the same 10 minutes of changing input (12,000 ticks of 500 steps)”, with learning every six ticks and forgets; the speed requirement is “12,000 ticks sent at 20 per second” and “At least 99% answer within 50 ms.” | This is a pass-mark specification, not a result log. It requires 12,000 ticks for each comparison and does not support publishing 99% as the observed result or 12,900 as the landed count. |
| `docs/flyd.md:95-117` | The twin proof uses “an external, fixed-seed JSONL recording: 12,000 ticks of 500 steps”. “The comparison includes every response field except `duration_ms`; the proof services use a one-hour tick budget”. “The separate speed proof sends the same 12,000-tick recording at 20 ticks per second from another machine.” The table records “Full card/software twin \| PASS: 12,000 ticks” and “12,000-tick remote speed proof \| PASS: 100% within 50 ms; median 27.825 ms, p99 31.649 ms, worst 32.446 ms; 0 late ticks”. | These are two separate proofs using the same recorded input. The landed result table supports 12,000 and 100%, not 12,900 and 99%. It does not log a 12,900-tick run. The exact worst latency is 32.446 ms; 32.4 ms is only a possible rounded presentation. The twin's one-hour budget is not the 50 ms timing pass mark. |
| `docs/flyd.md:119-132`; `probes/twin/client.py:15`; `probes/twin/compare.py:3-7` | The second, learning-focused check is “900 ticks of 500 steps, 0 mismatches, comparing every field except the timing ones”. The client removes `duration_ms`, `late`, and `late_ticks` before writing responses. | This 900-tick check is separate from the full 12,000-tick twin. Its timing-field exclusions must not be silently substituted for the full proof's stated `duration_ms`-only exclusion. |
| `brain/brain_test.go:191-249` | `TestWholeBrain` skips without `FLYCRAFT_BUNDLE`, reads external reference answers, and iterates over `learn`, `lesion`, `shuffle`, and `reversed`. It compares spike/hash and `GSat`/`VSat` stats. | The test defines a comparison; it is not a landed pass log. It contains no timing assertion or timing result. The generic Go-tests PASS at `docs/flyd.md:117` does not identify a whole-brain run or supply its output. Thus README's “Same spikes, same timing, same saturation counts” is not independently rechecked by the landed evidence. |
| `brain/brain_test.go:251-265`; `docs/tasks/01-flysim.md:71-76` | `BenchmarkGameTick` requires the external bundle, warms up with 1,000 steps, runs 500-step ticks, and reports `ms/tick`. Task 1 asks for the benchmark ms/tick and full test output. | The benchmark code exists, but no landed benchmark output was found. The code does not establish the README's eight-worker or i9-12900KF setup, and the 43–56 ms range has no landed result log. |
| `README.md:14,18,129-138` | The README asserts “1.88x real time while learning”, “12,000 game-speed ticks all inside 50 ms”, “Whole brain against four recorded training runs ... Same spikes, same timing, same saturation counts”, and “8 workers on an i9-12900KF \| 43 to 56 ms across runs”. | These are public claims, not independent result logs. The live-service row should say recorded input rather than imply actual Minecraft game input. The reference-run, CPU benchmark, and 1.88x claims require the “not independently rechecked” qualification below. |
| Git history `cc419a0`; validation instructions in `4d47545` (`NEEDS.md`) | The disputed strings originate in the initial `cc419a0` commit. The later validation instructions say “This run was not performed here” and that the external JSONL proof “is not a recording of live game input”. They specify `-tick-budget 1h` for correctness and `-tick-budget 50ms` for timing, and describe excluding `duration_ms`, `late`, and `late_ticks` for the replay check. | History search found no later landed derivation or result log for the four-run, 43–56 ms, or 1.88x claims. The validation instructions are not measurements. Their replay exclusion list is retained separately from the original `docs/flyd.md` twin description. |

### Twin and timing boundaries to retain

- The 12,000-tick twin and the 12,000-tick remote speed proof are separate runs, even though the speed proof uses the same recording. Do not merge their counts, percentages, or latency statistics.
- The original `docs/flyd.md` twin comparison excludes `duration_ms` and uses a one-hour service tick budget. The later replay validation instructions exclude `duration_ms`, `late`, and `late_ticks` and specify a one-hour correctness budget. The 900-tick probe also removes those three fields. These source-specific descriptions should remain explicit rather than being silently harmonized.
- The timing proof sends recorded input at 20 ticks/s and uses a 50 ms answer threshold; the validation instructions specify `-tick-budget 50ms` for the timing service. Remote answer latency is not a pure measurement of brain compute time.
- All of these inputs are fixed recorded input, not actual Minecraft game input. The open Stage 2 item—card/`flysim` agreement over 10 minutes of recorded game input—remains open.
- `docs/flyd.md:134-140` also records an exploratory dense-input run that was stopped, an earlier twin attempt stopped at tick 2274, and a corrected speed-client invocation followed by a rerun. The final PASS rows do not erase those limits.

### Exact recommended public wording

**PLAN Task 6 / Stage 2 and the README live-service row:**

> Landed `docs/flyd.md` reports two separate fixed-recorded-input checks: a 12,000-tick card/software twin PASS and a separate 12,000-tick remote replay at 20 ticks/s. The replay reported 100% within 50 ms, median 27.825 ms, p99 31.649 ms, worst 32.446 ms, and 0 late ticks. These were recorded-input checks, not actual Minecraft game-input runs; the 10-minute recorded-game-input comparison remains open. The `PLAN.md` 12,900-tick and 99% statements are not independently rechecked.

**The 99% acceptance mark versus the measured result:**

> Stage 2's timing acceptance mark is at least 99% of answers within 50 ms. The separate landed remote recorded-input proof measured 100% within 50 ms; 99% is not being substituted for that measurement.

**README's 1.88x row and PLAN's learning-speed claim:**

> Whole brain on the FPGA with learning on: reported 1.88x real time; not independently rechecked (no landed derivation or result log was found).

**README's four-reference-run row:**

> Whole-brain reference-run check: test code covers four arms against external recorded answers when the bundle is supplied; result not independently rechecked (no landed pass log or timing measurement was found).

**README's CPU benchmark row:**

> One 50 ms whole-brain game tick with one odour on: the stated eight-worker i9-12900KF 43–56 ms range is not independently rechecked (no landed benchmark result log was found).

### The 1.88x arithmetic check

No landed formula or raw timing derivation for 1.88x was found. As arithmetic only, 50 ms divided by the nearby rounded 27 ms gives about 1.85x, while 1.88x would correspond to about 26.6 ms per 50 ms tick. The separate remote median of 27.825 ms would give about 1.80x, but it includes remote replay latency and is not a valid substitute derivation. This check does not establish a new speed measurement.

### Unresolved items

1. Whether `PLAN.md`'s 12,900 ticks is a typo, stale text, or a separate unlogged run; its associated 0-mismatch claim is likewise uncorroborated.
2. Whether the `PLAN.md` 99% wording was intended as a threshold or a stale measured claim; the landed Task 6 text defines a threshold and `docs/flyd.md` reports 100%.
3. The provenance of 32.4 ms versus 32.446 ms. Rounding is consistent, but no landed text explicitly links them.
4. The actual four-reference-run pass result, including the README's “same timing” claim; only test code and external expected answers were found.
5. The actual eight-worker/i9-12900KF benchmark setup and 43–56 ms output; only benchmark code was found.
6. The derivation and underlying measurement for 1.88x; only plan/readme assertions were found.
7. The source-specific difference between the original twin's `duration_ms`-only exclusion and the later replay/probe exclusion of `duration_ms`, `late`, and `late_ticks`; public text should not collapse them.
8. Actual Minecraft game input and the Stage 2 hardware/live-game comparison remain untested here; no open hardware or live-game item was closed.

### Investigation verification

- No new benchmark, test run, network, card, Minecraft, or FlyWire-data access was performed.
- No commit was made.
- `git diff --check` passed; the no-index whitespace check also produced no errors.
- Privacy review and scan of this spec found no FlyWire cell IDs, bundle contents, recording data, personal details, private addresses, keys, or machine paths.
- Intermediate scan failures, with shell executable paths omitted for privacy: `rg: command not found`; then `grep: warning: ? at start of expression` from an unsupported ERE construct. The corrected `grep -E` scan found no private-value patterns.

### Lead verification and action

- Lead checked the cited `PLAN.md`, `docs/flyd.md`, task specification and benchmark/test sources. README and PLAN now keep the 12,000-tick twin and remote timing proof separate, state their fixed-recorded-input scope, and leave the actual-game-input comparison open.
- The 1.88x, 12,900-tick and 43–56 ms statements are marked not independently rechecked rather than silently replaced with new measurements. The Stage 2 wording now says “at least 99% of answers within 50 ms,” matching the pre-existing Task 6 acceptance mark; the threshold was not changed, and the separate measured remote result remains 100%.
- No test, benchmark, card, Minecraft or FlyWire run was made by the lead. `git diff --check` passed after the edits. No open hardware or live-game item was closed.
