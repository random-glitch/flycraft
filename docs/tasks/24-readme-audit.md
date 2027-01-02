# Task 24: audit public README claims and no-card instructions

## What and why

The public page must distinguish measured results, estimates and unrun work. Audit the current `README.md` against landed local evidence and test its no-card instruction without accessing FlyWire data. Do not edit the README; return a lead-actionable report.

## Allowed files

Edit only this spec. Read `README.md`, `PLAN.md`, and landed files under `docs/` and `brain/`. Uncommitted Task 7/16/18/20+ working-tree files are not evidence for public claims. Do not edit any other file, especially `README.md`, `PLAN.md`, `NEEDS.md`, Go packages, `go.mod`, `go.sum`, `go.sh`, or `.gitignore`.

## Required audit

- Check every README stage/status row, quantitative result, “what is fly / written by hand” row, engine result and limit against an existing landed source. Mark each as supported, partly supported, contradicted, or not independently rechecked; give the local source and exact limitation.
- Flag present-tense claims that could imply live Minecraft play or brain control when the status says no brain is attached. Check that failures, one-death walks, synthetic-only arena results and unaudited cell mappings are not overstated.
- Run exactly `env -u FLYCRAFT_BUNDLE go test -count=1 ./brain` from the repo root and record the Go version, exit status, pass/skip behavior and whether the command supports the README's no-card/no-FlyWire instruction. Do not set a bundle, use a card, join Minecraft, access the network, or copy any FlyWire content.
- Check the clone/test commands and Go-version statement for internal consistency. Do not invent or fetch new URLs. Existing credits may be checked only against local text.

## Done means

Pass marks fixed before auditing:

1. The command above is run once and its actual result is recorded, whether pass or fail; no retry or environment change is used to seek a different result.
2. This spec contains a complete claim-by-claim table and a short prioritized list of README corrections for the lead. Every correction cites a local source and says whether it is wording, evidence, or an unrun-test limitation.
3. `git diff --check` passes. A privacy scan of this spec finds no FlyWire cell IDs, bundle contents, recordings, personal details, private addresses, keys, or machine paths.
4. The report states plainly that documentation review and the small-brain test do not prove live play, real wiring behavior, card timing, survival, or learning.

## Rules

- Read-only audit except for this spec; no code or public-page edits and no commit.
- Record intermediate failures exactly. Leave no background processes.

## Audit report

### Evidence scope and verdicts

The audit used `README.md` and tracked/landed local evidence. Uncommitted Task 7/16/18/20+ working-tree material was excluded, including its code, documents, and claimed results. `PLAN.md` is evidence for planned status only, not proof of a measurement. No network, card, Minecraft server, or FlyWire data was used.

- **Supported**: the exact claim is supported within the stated scope.
- **Partly supported**: some parts are supported, but the scope or wording is too broad.
- **Contradicted**: landed evidence conflicts with the present-tense claim.
- **Not independently rechecked**: no landed result was found, or the relevant test was not run.

### Required no-card test: actual result

- Go version command and output: `go version` -> `go version go1.27.3 linux/amd64`.
- Required command, run exactly once from the repository root: `env -u FLYCRAFT_BUNDLE go test -count=1 ./brain`.
- Exit status: **0**.
- Actual output:

  ```text
  ok   github.com/random-glitch/flycraft/brain	0.368s
  ```

- Pass/skip behavior: the package passed with no failure. `TestWholeBrain` skips when the bundle variable is empty (`brain/brain_test.go:191-197`); this non-verbose invocation did not print individual skip lines. The whole-brain reference checks did not run and the benchmark was not executed. The made-up `small` and `hot` chunk tests ran (`brain/brain_test.go:121-127`).
- This supports the README's limited no-card/no-Minecraft/no-FlyWire instruction for the small made-up `brain` tests only. It does not prove a whole-brain run without data, live play, real wiring behavior, card timing, survival, or learning.

### Claim-by-claim audit

#### Opening and stage/status rows

| ID | README claim | Verdict | Landed source and exact limitation |
|---|---|---|---|
| O1 | Empty-hands-to-diamond is the goal | Supported as a goal only | `PLAN.md:1-16`; no landed empty-hands-to-diamond result. |
| O2 | Whole adult brain simulation has 138,639 neurons and 15.1 million connections | Supported for the model description | `docs/wiring-probe.md:3-5`; this is model/probe scope, not live play. |
| O3 | The simulation “plays as a normal survival player” | Contradicted | `README.md:9-10`, `PLAN.md:3`, and `docs/flybody.md:26-28` say no Minecraft play/live control; the offline loop is not a playable fly. |
| O4 | It runs in real time on a retired datacentre FPGA card | Partly supported | `PLAN.md:8,140-143` and `docs/flyd.md:111-132` record card/timing claims; the exact 1.88x figure and the hardware description were not independently rechecked. |
| O5 | No planner, language model, or pathfinder; the brain picks actions | Partly supported as design; contradicted as present-tense live control | `PLAN.md:29-62` states the design boundary; `docs/flybody.md:28` says live brain control was not tested. |
| S0 | Early build; it does not play Minecraft yet | Supported | `PLAN.md:3` and `docs/flybody.md:26-28`; retain this status prominently. |
| S1 | Whole brain on FPGA at 1.88x real time while learning is Done | Partly supported | `PLAN.md:140-143` asserts 1.88x; `docs/flyd.md:119-132` has a learning twin with card timing, but not an independent 1.88x measurement. The external project was not fetched. |
| S2 | Tests of which real circuits could drive a player are Done | Partly supported | `docs/wiring-probe.md:3-5,62-66` describes short floating-point CPU probes, one shuffle, and no player; `docs/tasks/07-decisions.md:3-7,20-39` leaves the proper repeat unfinished. |
| S3 | Go software copy matches the card reference runs spike for spike | Partly supported | `brain/brain.go:1-2` states the twin requirement and `docs/flyd.md:107-116` records a fixed service twin proof; the specific whole-brain reference test was skipped in the required run (`brain/brain_test.go:191-249`). |
| S4a | Commanded digging, hitting, eating, placing, and crafting pass real-server checks | Supported for final logged checks, with history | `docs/tasks/05-hands.md:78-89` records final passing Handchecks; earlier failures remain at `docs/tasks/05-hands.md:58-77` and must not be erased. |
| S4b | Walking passes real-server checks without qualification | Partly supported | `docs/tasks/05-hands.md:58-89` records earlier correction failures; the final two-minute walk met the zero-correction check but had one death. No zero-death or survival claim is supported. |
| S4c | No brain is attached | Supported for landed evidence | `docs/flybody.md:26-28`; uncommitted live-adapter material was excluded. |
| S5 | Live brain service has identical answers and 12,000 game-speed ticks all inside 50 ms | Partly supported | `docs/flyd.md:107-116` records a fixed 12,000-tick twin proof and a remote speed proof with 100% within 50 ms; the twin comparison excludes `duration_ms` and uses a one-hour budget so timing-only late flags do not hide mismatches, and this is not Minecraft. `PLAN.md:142-143` instead says 12,900 ticks and 99%, so the exact numbers need reconciliation. |
| S6 | More seeds and 10 shuffled brains are In progress | Supported as status only | `docs/tasks/07-decisions.md:20-39` and `PLAN.md:114-116`; no landed completion or result exists, and uncommitted Task 7 material was excluded. |
| S7 | Connect the brain to the player is After that | Supported as planned status | `PLAN.md:139-165` and `docs/flybody.md:26-28`; the landed integration is offline, not a live connection. |
| S8 | Matched-world arena is a checked synthetic offline harness; no real-brain or Minecraft survival comparison yet | Supported | `docs/flyarena.md:36-60` and `docs/tasks/15-arena-harness.md:36-51`: 30 made-up worlds and 90 arms, made-up shuffles only, no real brain, Minecraft, card, or scored survival comparison. |
| S9 | Survive, climb the tool ladder, and learn from damage are After that | Supported as planned status | `PLAN.md:155-187`; no real survival, ladder, or damage-learning result exists. Arena events are synthetic (`docs/flyarena.md:22,58-60`). |
| S10 | Grow links/neurons in different brains, then compare: Planned | Supported as planned status | `PLAN.md:189-217`; untracked evolution documents were excluded and no measured comparison exists. |
| S11 | Evolve a brain over many sped-up generations: Planned | Supported as planned status | `PLAN.md:219-250`; no evolution run or result exists. |
| S12 | Three cards, three flies, one world: Finale | Supported as a future label | `PLAN.md:252-260`; no three-card run exists. |
| S13 | Frankenstein can grow as big as one 12 GB GPU can hold: Stretch goal | Partly supported as an estimate | `PLAN.md:275-296,332-356` gives capacity and speed estimates, not a measured capacity or evolution result. |

#### Appetites and wiring results

| ID | README claim | Verdict | Landed source and exact limitation |
|---|---|---|---|
| A1 | Appetites, not orders: tools and hunger change smell/taste | Partly supported as hand-written design | `PLAN.md:29-55` and `docs/cell-papers.md:31-33`; this is not a measured live brain policy. |
| A2 | Mermaid flow from Minecraft through senses and brain to game input | Contradicted if read as current architecture | `docs/flybody.md:26-28`; label it planned or offline integration, not live control. |
| A3 | Useful thing on one side drives small-target cells and turns toward the stronger one | Partly supported | `docs/wiring-probe.md:17-18` is our floating-point probe; `docs/cell-papers.md:17,27-33` says the target rule and game mapping are not verifiable from the cited texts. |
| A4 | A closing mob drives looming cells, escape cells, and turn-away | Partly supported | `docs/wiring-probe.md:16` is our probe; `docs/cell-papers.md:18,27-33` says the biological looming/escape claim is not verifiable from the accessible texts. |
| A5 | Useful thing within reach drives sugar taste, stops walking, and feeds | Partly supported | `docs/wiring-probe.md:19,21`; `docs/cell-papers.md:19,21` gives only partial general support and does not validate selected cells or the Minecraft mapping. |
| A6 | Lava, poison, or wrong tool drives bitter taste and drops feeding | Partly supported | `docs/wiring-probe.md:20`; `docs/cell-papers.md:20` supports general bitter suppression only, not every listed hazard or concentration. |
| A7 | Feeding cell firing means use whatever is in front, including eating, chopping, and mining | Partly supported as design | `PLAN.md:43` and `docs/cell-papers.md:19,33`; the mapping is hand-written and no live brain-controlled demonstration was tested. |
| W0 | Rates are Hz over 300 ms, averaged over 3 or 4 seeds on a floating-point CPU; turn is left minus right | Supported | `docs/wiring-probe.md:3-5`; the main probe uses modified learning wiring except for the shuffle (`docs/wiring-probe.md:11-12`), not card integer maths. |
| W1 | Left target 100, right 50 gives turn +59 to +68 | Supported as a probe measurement | `docs/wiring-probe.md:17`; 3 or 4 seeds, floating point, and no published verification of the target rule (`docs/cell-papers.md:17`). |
| W2 | Left target 20, right 100 gives turn -26 to -29 | Supported as a probe measurement | `docs/wiring-probe.md:18`; same probe and biological-mapping limits. |
| W3 | Left looming gives escape cells 158 to 160 and turn -22 to -25 | Supported as a probe measurement | `docs/wiring-probe.md:16`; own probe only, not paper-verified looming/escape behavior (`docs/cell-papers.md:18`). |
| W4 | Sugar gives feeding cell 72 to 90 | Supported as a probe measurement | `docs/wiring-probe.md:19`; selected cell and Minecraft mapping remain unverified (`docs/cell-papers.md:19`). |
| W5 | Sugar plus bitter lowers feeding to 2 to 18 | Supported as a probe measurement | `docs/wiring-probe.md:20`; not a universal concentration rule (`docs/cell-papers.md:20`). |
| W6 | Sugar while walking lowers walking cells from 24-26 to 4-10 | Supported as a probe measurement | `docs/wiring-probe.md:21`; selected walking cells and threshold are only partly supported (`docs/cell-papers.md:21`). |
| W7 | Shuffled connections leave steering and escape cells almost silent | Partly supported | `docs/wiring-probe.md:22,62-66`: exactly one shuffle of unmodified wiring, not 10 shuffles or a real-brain result. |
| F1 | A fully learned smell changes memory cells but barely changes movement | Partly supported | `docs/wiring-probe.md:31-45`: “fully learned” is defined as zeroing approach links, not a complete learned-smell behavior test. |
| F2 | Driving light-sensor cells never reaches movement cells | Supported as probe-specific | `docs/wiring-probe.md:28`; do not generalize this to every biological pathway. |
| F3 | No input is silent, so wandering needs an added background drive | Supported as probe-specific | `docs/wiring-probe.md:27`; the background drive is hand-written (`PLAN.md:55`). |
| F4 | Equal targets pull left and need one fixed correction | Partly supported | `docs/wiring-probe.md:29` measures left pull; no landed measured/frozen correction exists. `docs/cell-papers.md:25,33` identifies the correction as a design choice. |
| F5 | The failure/limit list omits strong-smell persistence | Partly supported; material omission | `docs/wiring-probe.md:47-60`: strong smells can leave memory cells firing after input stops, and several smells together are untested. Add this limit. |

#### What is fly and what is written by hand

| ID | README row | Verdict | Landed source and exact limitation |
|---|---|---|---|
| H1 | From real wiring: which target to turn towards | Partly supported | `docs/cell-papers.md:17,27-33`; only our probe supports the behavior, and the biological target-selection claim is not verifiable from the cited texts. |
| H2 | From real wiring: walking, stopping, and feeding | Partly supported | `docs/cell-papers.md:19-21`; general roles are partly supported, but selected cells, thresholds, and game mappings are not verified. |
| H3 | From real wiring: escaping from threats | Partly supported | `docs/cell-papers.md:18`; own floating-point probe only; the biological claim is not verifiable from the accessible texts. |
| H4 | From real wiring: which smells memory cells respond to | Partly supported | `docs/cell-papers.md:22`; general memory circuitry is partly supported, but per-smell assignments are unverified. Strong-smell persistence is also a limit (`docs/wiring-probe.md:47-60`). |
| H5 | Written by hand: game events to sensory input | Supported as design disclosure | `PLAN.md:50`, `docs/cell-papers.md:33`, and `docs/senses.md:35-37`; it is a game-specific mapping, not a published fly measurement. |
| H6 | Written by hand: motor cells to key presses | Supported as design disclosure | `PLAN.md:50`, `docs/tasks/12-flybody-loop.md:20-24`, and `docs/flybody.md:26-28`; the landed translator is test scaffolding, not live control. |
| H7 | Written by hand: appetite table | Supported as design disclosure | `PLAN.md:52` and `docs/cell-papers.md:31-33`. |
| H8 | Written by hand: memory-to-appetite link and the learning rule | Partly supported | The link is a design choice (`PLAN.md:52`, `docs/cell-papers.md:23,33`), but the learning rule is implemented in `brain/brain.go:44-49,64-73` and the README credit says adapted. Do not call the whole rule simply hand-written. |
| H9 | Written by hand: automatic crafting and smelling ore through rock | Supported as disclosed design | `PLAN.md:53-54` and `docs/senses.md:37`; current hands are commanded actions (`docs/tasks/05-hands.md:3-5`), not autonomous play. |
| H10 | The body code must never choose a target or direction | Partly supported; absolute wording needs qualification | The mover obeys supplied keys (`docs/tasks/02-movement.md:14`), but the random walk intentionally chooses yaw/stuck turns (`docs/tasks/04-join.md:57-64`) and coin-flip controls choose inputs (`docs/tasks/13-coin-flip.md:14-22`). Qualify the rule for brain-driven play and identify separate test controls. |
| H11 | Scored runs will compare real, shuffled, coin-flip, and learning-off players in the same worlds | Supported as a future plan only | `PLAN.md:365-378`; `docs/flyarena.md:58-60` says no real or scored survival comparison was tested. |

#### Go engine, design choices, results, and limits

| ID | README claim | Verdict | Landed source and exact limitation |
|---|---|---|---|
| E1 | `brain/` is a software copy that can run without a card | Supported for small engine tests | `brain/brain.go:1-2` and `brain/brain_test.go:121-127`; the required no-bundle run passed. This is not a whole-brain or live-play result. |
| E2 | The engine uses only whole-number maths and the Go standard library | Supported for the `brain/` package | `brain/brain.go:5-15` and `docs/tasks/01-flysim.md:9`; do not broaden this package statement to every project dependency. |
| E3 | The engine has to match the FPGA reference model spike for spike | Partly supported; result not independently rechecked | `brain/brain.go:1-2` and `docs/tasks/01-flysim.md:3-4` state the requirement; `docs/flyd.md:107-116` supports a specific twin proof, while the whole-brain test was skipped here. |
| D1 | Whole numbers give the same answer on every machine and on the card | Partly supported | Integer rules are in `brain/brain.go:22-49,751-762`; `docs/flyd.md:107-116` covers a fixed twin proof, not every machine or condition. |
| D2 | A hash of every spike makes one wrong spike in 138,639 neurons fail the test | Partly supported; not independently rechecked | Hashing is in `brain/brain.go:853-867` and the whole-brain check is in `brain/brain_test.go:191-249`; that check was skipped without the bundle. |
| D3 | Random numbers come from seed, step, and neuron number, so thread order does not matter | Partly supported | RNG is in `brain/brain.go:751-762` and chunk tests are in `brain/brain_test.go:79-127`; the required command did not establish a separate thread-order or race result. |
| D4 | Small made-up brains allow testing without FlyWire data | Supported | `brain/brain_test.go:121-127` and `brain/testdata/`; the required command passed with the bundle variable unset. |
| R1 | Whole brain against four recorded training runs (learning, learning off, shuffled, reversed) has same spikes, timing, and saturation counts | Not independently rechecked | `brain/brain_test.go:191-249` defines the arms and Stats comparisons, but no landed pass log for these exact runs was found; the required run skipped the test without the bundle. The `Lesion` path disables depression but retains recovery (`brain/brain.go:713-730`), so “learning off” and standalone “same timing” need separate evidence. Test existence is not a result. |
| R2 | Small made-up brains run in chunks of 1, 7, 50, and 1,000 steps give the same result | Supported for those fixtures | `brain/brain_test.go:79-127`; the required command passed. Scope is the small/hot fixtures, not every possible brain. |
| R3 | Go race detector short tests are clean | Partly supported | `docs/flyd.md:97-103,117` records a full race-suite pass; the required command was not a race run and did not specifically establish the README's “short tests” scope. Not rerun. |
| R4 | One 50 ms whole-brain tick with one odour and eight workers on the stated desktop CPU takes 43 to 56 ms | Not independently rechecked | `brain/brain_test.go:251-266` defines a bundle-dependent benchmark; no landed quantitative log for the stated CPU and range was found, and the benchmark was not run. |
| R5 | Software is borderline for live play on a fast desktop CPU; the card gives headroom | Partly supported as a cautious inference | `docs/flyd.md:128-132` shows software slower than card in one learning comparison, and `docs/tasks/06-flyd.md:34-38` says software may be slower; no live play or general CPU conclusion was tested, and R4 lacks evidence. |
| L1 | Simplified model, no body chemistry, not a copy of a living fly | Supported as a scope limitation | `brain/brain.go:1-2`, `docs/wiring-probe.md:3-5,62-66`, and `docs/cell-papers.md:27-33`; the evidence is model/probe only, not living-fly or body-chemistry equivalence. |
| L2 | Wiring tests are short, use one shuffle, and will be repeated with more seeds and shuffles in Go | Supported | `docs/wiring-probe.md:62-66` and `docs/tasks/07-decisions.md:20-39`; the later Go smell-persistence check has only 4 seeds and does not complete that repeat (`docs/wiring-probe.md:47-60`). |
| L3 | First audit of nine role areas against three papers; some roles partly supported, target choice/looming/escape/punishment not verifiable, and selected cells/game mappings/thresholds unverified | Supported | `docs/cell-papers.md:5-33` and `docs/tasks/17-cell-papers.md:17-19,34-41`; retain this limitation and apply it to earlier README sections too. |
| L4 | Diamond is a goal, not a promise; whatever is reached will be published | Supported as a goal/honesty rule | `PLAN.md:12-16,165-177`; no diamond or middle-rung result is landed. |

#### Try it, repository layout, and credits

| ID | README claim | Verdict | Landed source and exact limitation |
|---|---|---|---|
| T1 | Needs Go 1.27 or newer | Supported and internally consistent | `go.mod:3` declares Go 1.27; the installed version was 1.27.3 and the required test passed. |
| T2 | No card, Minecraft, or FlyWire data is required | Supported only for the documented small `brain` test command | The required command passed without those resources; `brain/brain_test.go:191-197,251-266` shows the whole-brain test and benchmark need the bundle. It is not a no-data whole-brain claim. |
| T3 | Clone, change-directory, and `go test ./brain` commands | Partly supported; internally consistent syntax | README lines 107-111 and `go.mod:1` use the same module path. Clone reachability was not tested because network access was prohibited; the README command also lacks the required uncached, bundle-unset invocation. |
| T4 | Whole-brain test skips unless `FLYCRAFT_BUNDLE` points to a packed copy | Partly supported | Skip behavior is correct (`brain/brain_test.go:193-197`), but the code expects a directory containing metadata and bundle files (`brain/brain_test.go:198-215`), not necessarily a packed archive. Change “packed copy” to “directory containing the required bundle files.” |
| P1 | `brain/` contains the engine, tests, and test data | Supported | Tracked `brain/` files and `brain/brain_test.go:121-127`. |
| P2 | `body/` is the Minecraft player, starting with movement | Supported as a scoped description | Tracked `body/` files and `docs/tasks/02-movement.md:3-15`; movement obeys supplied keys. |
| P3 | `world/` contains block shape, grip, and water rules | Supported | Tracked `world/` files and `docs/tasks/03-world.md:12-39`. |
| P4 | `player/` joins a server and carries out key presses | Supported with no-brain scope | Tracked `player/` files and `docs/tasks/04-join.md:48-64`; no live brain control is implied. |
| P5 | `cmd/walkabout/` is a random walk with no brain attached | Supported with an explicit control exception | `docs/tasks/04-join.md:57-64`; it intentionally chooses random yaw and stuck-turn behavior. |
| P6 | `cmd/handcheck/` performs real-server checks and cleanup | Supported with failure history | `docs/tasks/05-hands.md:26-38,56-89`; final passes do not erase earlier cleanup or correction failures. |
| P7 | `docs/` contains engine, movement, and wiring rules/results | Supported | `docs/tasks/01-flysim.md`, `docs/tasks/02-movement.md`, and `docs/wiring-probe.md`. |
| P8 | `probes/` contains Python scripts behind the wiring tests | Supported as probe provenance | `docs/wiring-probe.md:65` names the scripts; the probes are described as throwaway/floating-point work, not card results. |
| P9 | `tools/` makes the test data | Supported for the made-up brain generator | `tools/make_testdata.py:1-5` states that purpose and that it uses random made-up wiring; the generator was not run in this audit. |
| P10 | `go.sh` optionally runs Go on another machine over ssh | Supported as a wrapper description only | `go.sh:1-5`; no remote operation was run or used as evidence. |
| C1 | Credits, citations, and licenses | Not independently rechecked externally | Local text consistently lists the three paper citations (`docs/cell-papers.md:5-11`) and go-mc/minecraft-data provenance (`docs/tasks/03-world.md:8-15,28`; `go.mod:5`). No URLs were fetched, so external bibliographic and license claims were not independently verified. |
| C2 | Code is MIT, FlyWire data is CC BY-NC, and FlyWire data is not included | Partly supported as local scope only | `PLAN.md:423` states the FlyWire terms and no-data-publication rule; no FlyWire data was accessed. License terms and every repository file were not independently audited beyond the permitted sources. |

### Prioritized README corrections for the lead

1. **Wording:** Change the opening present-tense “plays”, “runs”, and “brain picks” language and the mermaid flow to planned/offline status. Landed evidence explicitly says no Minecraft play or live brain control (`README.md:9-10`, `PLAN.md:3`, `docs/flybody.md:26-28`).
2. **Evidence + wording:** Narrow the Minecraft-player row to final commanded-hand checks and disclose the walking history: earlier correction failures and a final walk with zero corrections but one death (`docs/tasks/05-hands.md:58-89`). Do not imply survival or an unqualified walking pass.
3. **Wording + evidence:** Relabel “From the real wiring” and the appetite rows as own-probe measurements and hand-written game mappings. Target choice, looming/escape, punishment learning, selected cells, and game mappings are not verified by the cited texts (`docs/cell-papers.md:17-25,27-33`).
4. **Wording + evidence:** Correct the failure section: “fully learned” was an approach-link zeroing probe, the left-pull correction is not measured/frozen, and the shuffle is one copy. Add strong-smell persistence and untested multiple-smell behavior (`docs/wiring-probe.md:29-60,62-66`; `docs/tasks/07-decisions.md:20-39`).
5. **Unrun-test limitation + evidence:** Mark the four whole-brain reference runs and the 43-56 ms benchmark as not independently rechecked unless landed result logs are supplied. The required command skipped the whole-brain test and did not run the benchmark (`brain/brain_test.go:191-266`); do not present test definitions as measurements.
6. **Evidence + wording:** Use the exact `docs/flyd.md:107-116` proof scope for the live-service row: fixed 12,000-tick twin proof, `duration_ms` excluded with the documented timing-only late-flag budget, and 100% within 50 ms in the documented remote speed proof. Reconcile the conflicting 12,900/99% figures in `PLAN.md:142-143`; do not imply Minecraft play.
7. **Wording + unrun-test limitation:** In “Try it”, say the no-data command checks only small made-up brains, and describe `FLYCRAFT_BUNDLE` as a directory containing required files rather than a “packed copy” (`brain/brain_test.go:191-215`). Keep the whole-brain skip explicit.
8. **Wording:** Qualify “the body code must never choose a target or a direction” so the intentional random-walk and coin-flip test controllers are not misrepresented (`docs/tasks/02-movement.md:14`, `docs/tasks/04-join.md:57-64`, `docs/tasks/13-coin-flip.md:14-22`). Keep synthetic arena and future-stage labels explicit (`docs/flyarena.md:58-60`; `PLAN.md:189-296`).

### Checks and final limitation

- Required test: run exactly once as shown above; exit 0; no retry or environment change.
- `git diff --check`: PASS (no output; run after the audit report was written).
- Privacy scan of this spec: PASS; scoped pattern scans found no absolute machine paths, private/network addresses, URLs, or listed cell identifiers; manual review found no bundle contents, recording payloads, personal details, or key material.
- No network, card, Minecraft, or FlyWire data was used; no background process was left running.
- Documentation review and the small-brain test do not prove live play, real wiring behavior, card timing, survival, or learning.

### Lead verification and action

- Lead reviewed the claim table against the landed sources and applied the README scope corrections for planned live control, commanded-hand history, hand-written mappings, own-probe limits, strong-smell persistence, control exceptions, and the no-data small-brain command. The required test command was not rerun or retried by the lead.
- Task 26 independently verified that the old reference-arm labels were misleading; the README now uses fixture names and marks the result not independently rechecked. Task 25 separately owns the remaining numerical reconciliation and PLAN corrections.
- `git diff --check` passed after the lead edits. The Stage 8 stranger-run README item remains unchecked: this audit and the small-brain command do not prove that a stranger can run the whole software fly, and no live-play, card-timing, survival, or learning item was closed.
