# Task 56: implement the Stage 6b Evolver and practice-world scoring

## What and why

Implement the open Stage 6b unseen-world scoring/curve, random-parent control, and saved-generation-winner checkboxes as runnable Go code with tests. Include the fast Go practice-world runner and evolution engine. This is not a standalone document, a training result, or the real-Minecraft final exam; actual improvement over generations remains unmeasured.

## Allowed files

Add new Go files only in `evolve/` and edit only `docs/tasks/56-evolver-engine.md` to append the implementation/result record. Read `PLAN.md`, `docs/evolver.md`, `flyarena/`, and `body/` for context, but edit nothing else. Do not import or edit `grow/`, `mind/`, `cmd/wiretest/`, `motor/`, `player/`, `flybody/`, or any other uncommitted package. Use only the standard library and already tracked dependencies so `./evolve` tests independently of Tasks 7 and 55.

## Required implementation

Follow `docs/evolver.md` without changing its proposed values, controls, or PLAN.md stop rules:

- Implement the default manifest: 20 candidates, 4 distinct parents, 5 children per parent, 2,400-tick lives, 4 fixed practice worlds (seeds 1001–1004), 30 disjoint unseen worlds (9001–9030), at most 100 generations, and exactly 3 mutation events per child. Tests may use smaller explicit fixtures for speed while also validating these defaults.
- Use the tracked `flyarena` scenario/runner and an injected external controller factory for practice lives. Evolution supplies genomes/settings only; it must not choose targets, directions, paths, keys, unstick actions, or body policy. Test controllers are made-up fixtures, not a production motor policy.
- Limit genomes to normalized appetite, learning, forgetting/recovery, reward category/magnitude, permitted growth settings, and optional inherited grown-link integer strengths. Original wiring and body identity remain fixed. Implement the documented mutation ranges, clamping, nonzero grown-link deltas, invalid-child retention, and inherited-grown-links on/off behavior.
- Select four parents by practice mean with fixed candidate-label tie breaking, or uniformly without replacement for the matched random-parent arm. Never use unseen scores for parent selection. Keep population, mutation budget, generations, and evaluation compute matched.
- Score every candidate on practice worlds and each saved best on all unseen worlds. Failed/cut runs stay in denominators with primary score 0 and separate partial/failure data; deaths retain observed rung. Preserve ties and regressions. Save every generation's full best settings, parents, mutation log, and outcomes for both arms.
- Emit complete selection/random-parent unseen curves as CSV, including generation 1 and every later generation. Implement the strict flat-30-identical-score stop and matched-arm early-stop behavior. Provide the documented external integer/configuration mappings with explicit rounding/clamping tests.

## Done means — fixed before implementation/tests

1. Run exactly `env -u FLYCRAFT_BUNDLE go test -count=1 ./evolve`, `env -u FLYCRAFT_BUNDLE go test -race -count=1 ./evolve`, `env -u FLYCRAFT_BUNDLE go vet ./evolve`, and `gofmt -l evolve`; tests/vet pass and gofmt prints nothing. Run `git diff --check` and scoped untracked-file whitespace checks.
2. Tests prove default manifest sizes/seeds and practice/unseen disjointness, exact parent/child counts, deterministic selection and random-parent choice, label-order ties, three-event mutation/clamping, integer grown-link mutation, both inheritance modes, and fixed original/body boundaries.
3. Tests prove practice-only parent selection, all-world failure denominators, death/partial-score handling, saved winners and mutation/run logs, complete two-arm CSV curves, regressions/flat periods, flat-30 stopping, and matched evaluation counts.
4. A small fixed-seed offline test executes the real tracked practice-world runner through injected made-up controllers and verifies exact tick/score/readback behavior. It is not a real-brain or Minecraft result. Use no real bundle, FlyWire identifier/mapping, server, card, GPU, background process, or scored training run. Do not retry seeds or drop failures.
5. Append exact changed files, commands, observed results, every intermediate failure, and limitations to this spec. State plainly that no evolution training curve, real-Minecraft exam, monotonic-improvement claim, or Stage 6b done claim was produced; do not tick PLAN.md.

## Rules

Go only; no new module. The brain decides and the body obeys. No planner, pathfinder, target picking, authored unstick behavior, or production scripted motor policy. Do not edit PLAN.md, README.md, NEEDS.md, go.mod, go.sum, go.sh, .gitignore, or another worker's files. Do not commit. Leave no background process.

## Implementation/result record

### Changed files

- `evolve/manifest.go`
- `evolve/genome.go`
- `evolve/external.go`
- `evolve/mutate.go`
- `evolve/score.go`
- `evolve/engine.go`
- `evolve/csv.go`
- `evolve/evolve_test.go`
- `evolve/manifest_test.go`
- `evolve/external_test.go`
- `evolve/mutate_test.go`
- `evolve/score_test.go`
- `evolve/engine_test.go`
- `evolve/csv_test.go`
- `docs/tasks/56-evolver-engine.md` (this appended record only)

### Commands and observed results

- `gofmt -w evolve && env -u FLYCRAFT_BUNDLE go test -count=1 ./evolve` — initial compile passed: `? github.com/random-glitch/flycraft/evolve [no test files]`.
- The first full fixture run of that command failed in `TestEngineSavesMatchedGenerationsWinnersParentsAndLogs`. The test had compared a generation's newly selected parents with that same generation's already-created children. Exact failure output:

  ```text
  --- FAIL: TestEngineSavesMatchedGenerationsWinnersParentsAndLogs (0.00s)
      engine_test.go:126: selection generation 2 parent g002-c001 has 0 children
      engine_test.go:126: selection generation 2 parent g002-c002 has 0 children
      engine_test.go:126: selection generation 3 parent g003-c001 has 0 children
      engine_test.go:126: selection generation 3 parent g003-c002 has 0 children
      engine_test.go:126: random-parents generation 2 parent g002-c002 has 0 children
      engine_test.go:126: random-parents generation 2 parent g002-c004 has 0 children
      engine_test.go:126: random-parents generation 3 parent g003-c001 has 0 children
      engine_test.go:126: random-parents generation 3 parent g003-c003 has 0 children
  FAIL
  FAIL  github.com/random-glitch/flycraft/evolve 0.016s
  ```

  The assertion was corrected to compare the previous generation's saved parents with the current children, with an additional assertion that selected parents belong to the current population. No expected score, seed, or stop rule was changed.
- Final `env -u FLYCRAFT_BUNDLE go test -count=1 ./evolve` — pass: `ok github.com/random-glitch/flycraft/evolve 0.021s`.
- Final `env -u FLYCRAFT_BUNDLE go test -race -count=1 ./evolve` — pass: `ok github.com/random-glitch/flycraft/evolve 1.113s`.
- Final `env -u FLYCRAFT_BUNDLE go vet ./evolve` — pass, no output.
- Final `gofmt -l evolve` — pass, no output.
- `git diff --check` plus `git diff --no-index --check /dev/null` over every new `evolve/*.go` file and this spec — pass, no output.

The tests use only made-up synthetic worlds and controllers. They execute the tracked `flyarena` runner offline; their curves and scores are fixture checks, not a training result.

### Limitations

No evolution training curve, real-Minecraft exam, monotonic-improvement claim, or Stage 6b done claim was produced. No real bundle, FlyWire identifier/mapping, real brain adapter, Minecraft server, card, GPU, background process, or scored training run was used. The default manifest and external mappings are implemented as preregistered design values, not measured safe settings or evidence of improvement. Original wiring and body code were not changed or live-tested. `PLAN.md` was not edited or ticked, and no commit was made.

### Lead-review correction record

- This correction changed `evolve/mutate.go`, `evolve/genome.go`, `evolve/external.go`, `evolve/engine.go`, `evolve/evolve_test.go`, `evolve/mutate_test.go`, `evolve/external_test.go`, and `evolve/engine_test.go`; this spec was appended only.
- Intermediate failure from `env -u FLYCRAFT_BUNDLE go test -count=1 ./evolve` after the validation/RNG changes but before fixture correction:

  ```text
  --- FAIL: TestExternalSettingsNameDestinationsAndUseRawLinkUnits
      external_test.go:66: present new-link count 0 does not match 2 synthetic links
  --- FAIL: TestMutationExactlyThreeEventsClampsAndLogsNonzeroLinkDelta
  panic: scripted IntN value outside requested range [recovered, repanicked]
  ```

  The synthetic fixtures were given explicit endpoints and present/lifetime counts, and the scripted RNG sequence was updated for the separate uniform link choice. No expected score, seed, stop rule, or pass mark was changed.
- Final `gofmt -w evolve && env -u FLYCRAFT_BUNDLE go test -count=1 ./evolve` — pass: `ok github.com/random-glitch/flycraft/evolve 0.025s`.
- Final `env -u FLYCRAFT_BUNDLE go test -race -count=1 ./evolve` — pass: `ok github.com/random-glitch/flycraft/evolve 1.133s`.
- Final `env -u FLYCRAFT_BUNDLE go vet ./evolve` — pass, no output.
- Final `gofmt -l evolve` — pass, no output.
- Final `git diff --check` plus scoped `git diff --no-index --check /dev/null` over every `evolve/*.go` file and this spec — pass, no output.
- The regressions cover one grown-link mutation field with uniform link choice, exact per-cell degree and total-link boundaries, neuron lifetime/present caps and accounting, firing stop, invalid-parent retention without repair, and a valid-marked Stage 6-cap-invalid candidate becoming a failed run without calling the factory.
- These are synthetic offline tests only. No evolution training curve, real-Minecraft exam, monotonic-improvement claim, real bundle/server/card/GPU run, or Stage 6b done claim was produced; no commit was made.

### Focused validation correction record

- Changed files: `evolve/genome.go`, `evolve/evolve_test.go`, and this spec. `ValidateGenome` now treats `MaxAddedNeurons == 0` as a fixed zero limit rather than disabling the limit comparison. It also tracks directed `(Source, Destination)` pairs separately from link IDs and rejects duplicate pairs; reversed pairs remain distinct. The surrounding Stage 6 cap, accounting, and firing-stop checks were reviewed and left unchanged; no other zero-as-unlimited guard was found.
- Added regressions for zero, exact positive, and over-limit neuron limits, duplicate directed pairs with different IDs, distinct reversed pairs, and duplicate IDs. The existing multi-link `fixtureLink` helper now gives each synthetic link ID-specific endpoints so those existing fixtures remain valid under the new duplicate-pair rule. No existing test assertion, pass mark, numerical rule, mutation range, scoring rule, seed, or stop rule was removed or weakened.
- Intermediate failure from the first `env -u FLYCRAFT_BUNDLE go test -count=1 ./evolve` run after adding the regressions but before the validation patch:

  ```text
  --- FAIL: TestFixedAddedNeuronLimitBoundaries (0.00s)
      --- FAIL: TestFixedAddedNeuronLimitBoundaries/zero_limit_rejects_additions (0.00s)
          evolve_test.go:216: invalid fixed neuron boundary was accepted
  --- FAIL: TestStage6DuplicateDirectedEndpointPairs (0.00s)
      evolve_test.go:228: duplicate directed endpoint pair with different link IDs was accepted
  FAIL
  FAIL  github.com/random-glitch/flycraft/evolve 0.022s
  ```

- After the validation patch, `env -u FLYCRAFT_BUNDLE go test -count=1 ./evolve` — pass: `ok github.com/random-glitch/flycraft/evolve 0.018s`.
- `env -u FLYCRAFT_BUNDLE go test -race -count=1 ./evolve` — pass: `ok github.com/random-glitch/flycraft/evolve 1.121s`.
- `env -u FLYCRAFT_BUNDLE go vet ./evolve` — pass, no output.
- `gofmt -l evolve` — pass, no output.
- `git diff --check` — pass, no output.
- Scoped untracked-file whitespace check over `evolve/*.go` and this spec using `git diff --no-index --check /dev/null FILE` in a loop — pass, no output. A no-index status of 1 with empty output was treated as a clean diff, not a whitespace error.
- These corrections use only made-up synthetic fixtures. No real training, bundle, Minecraft server, card, GPU, background process, or Stage 6b done claim was produced. No evolution training curve, real-Minecraft exam, monotonic-improvement claim, or real-brain result was produced. `PLAN.md` was not edited or ticked, and no commit was made.
