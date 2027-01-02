# Task 26: verify whole-brain reference-arm semantics

## What and why

Task 24 warned that README's “learning off” description may not match the actual reference test arm. Verify the code semantics read-only so public wording does not mislabel lesion, learning, shuffle or reversal controls.

## Allowed files

Edit only this spec. Read landed `README.md`, `brain/brain.go`, `brain/brain_test.go`, `docs/tasks/01-flysim.md`, and `docs/flyd.md`. Do not edit other files, use a bundle/card/Minecraft/network, or run new whole-brain experiments.

## Required investigation

- For every arm in `TestWholeBrain`, identify the exact fixture, `LearnParams`, reset behavior, expected-answer source and compared fields. Explain what `Lesion`, `Shuffle`, learning depression and recovery actually do in `brain/brain.go`.
- State whether each arm is accurately described as learning on, learning off, shuffled, or reversed. Distinguish no depression/lesion from disabling all learning and recovery, and identify what “reversed” means in the fixture.
- Recommend exact README wording for the arm table and identify any claim that must remain “not independently rechecked” because no landed result log or new run exists.

## Done means

1. This spec contains an arm-by-arm table with code citations and exact recommended public wording; no arm is relabeled by assumption.
2. It states explicitly that code review is not a passing whole-brain result and closes no hardware or live-play item.
3. `git diff --check` passes and a privacy scan finds no FlyWire cell IDs, bundle contents, recordings, personal details, private addresses, keys, or machine paths.
4. No new measurement is claimed and no background process is left running.

## Rules

- Read-only except for this spec; no commit. Record intermediate failures exactly.

## Investigation report

### Scope and evidence limit

This was a read-only review of the landed `README.md`, `brain/brain.go`, `brain/brain_test.go`, `docs/tasks/01-flysim.md`, and `docs/flyd.md`, plus Git history. The whole-brain test and the initial landed version are in commit `cc419a0`; the later history reviewed does not add fixture metadata or a pass log. No bundle, card, Minecraft server, network, or new whole-brain run was used.

The trial values are in the bundle's `meta.json`, which was not read. Thus the exact per-trial tags, odour/US names, seeds, step counts, and per-trial `Lesion`/`Shuffle` values are not available from the permitted landed sources. The table below gives the exact fixture keys and parameter expressions, and does not guess those values or relabel an arm by assumption.

### Arm-by-arm semantics

All four arms use the same lifecycle: `base.Clone()` gives an independent brain at rest with the loaded starting weights (`brain/brain.go:544-560`; `brain/brain_test.go:215,228`). For each trial, groups 1 through 31 are cleared, the trial's odour group is set to probability 134218 and a non-empty US group to 167772; the group names are `dc2`, `d`, `da1`, `punish`, and `reward` (`brain/brain_test.go:216-217,229-236`). Group 0 is not explicitly cleared, although a newly loaded brain starts with zero rates. `Reset()` then clears living state, counts, in-flight spikes, statistics, step, and hash, but keeps rates and learned weights (`brain/brain.go:612-636`). There is no `ResetWeights()` call in `TestWholeBrain`, so weights carry from one trial to the next within an arm (`brain/brain_test.go:228-246`).

The run uses ordinary `Learn`, not `LearnWrapped`, after the expected `Stats` comparison and only when `tr.Us != ""` (`brain/brain_test.go:238-245`; `brain/brain.go:689-699`). Consequently, an arm's `Lesion` or `Shuffle` setting cannot change the just-completed trial's spikes; it can affect later trials through the retained weights. A trial with an empty US gets no learning update at all, including no recovery update.

| Arm | Exact fixture and expected-answer source | Exact `LearnParams` and comparison | Defensible public label |
|---|---|---|---|
| `learn` | `meta.Golden["learn_s0"].Trials`; expected `total_spikes`, `spike_hash`, `g_sat`, and `v_sat` (`brain/brain_test.go:198-214,221-224`) | `KDep=meta.KDepQ`, `Lam=meta.LamQ`, `Lesion=(tr.Lesion == "all")`, `Shuffle=tr.Shuffle`; exact `Stats` comparison of spikes, hash, GSat, and VSat (`brain/brain_test.go:239-245`) | **Learning on is not established by the arm name alone.** It requires the fixture metadata to show US-driven, non-lesioned depression with the intended memory cells. |
| `lesion` | `meta.Golden["lesion_s0"].Trials`; the same four recorded answer fields (`brain/brain_test.go:198-214,221-224`) | The same metadata-driven expression; `Lesion` is true only for the exact string `"all"` (`brain/brain_test.go:243-245`) | **Not “learning off” merely because it is called lesion.** If a trial has `Lesion == "all"`, it is no-depression with recovery/clamping still active. Without that metadata value, even the lesion label is not independently established. |
| `shuffle` | `meta.Golden["shuffle_s0"].Trials`; the same four recorded answer fields (`brain/brain_test.go:198-214,221-224`) | The same metadata-driven expression; `Shuffle` is copied directly from each trial (`brain/brain_test.go:243-245`) | **Not “shuffled wiring” merely because it is called shuffle.** If `tr.Shuffle` is true, it selects the shuffled memory cell for depression only; it does not rewire connections. |
| `reversed` | `meta.Golden["reversed_s0"].Trials`; the same four recorded answer fields (`brain/brain_test.go:198-214,221-224`) | The same metadata-driven expression; there is no arm-specific or `Reversed` parameter (`brain/brain_test.go:218,243-245`) | **Only a recorded fixture name is supported.** The Go code contains no reversal operation for this arm, so its exact reversed meaning is unresolved without the fixture metadata or external reference documentation. |

For every arm, the expected answers come from `meta.json`, not from the small made-up brains' `answers.json`. The whole-brain test compares only `Stats{Spikes, Hash, GSat, VSat}` (`brain/brain_test.go:207-211,239-242`; `brain/brain.go:36-42`). It does not compare per-cell counts, weights, `Step()`, or wall-clock timing. `testing.Short()` limits each arm to its first two trials (`brain/brain_test.go:225-227`).

### What learning, lesion, shuffle, and reversal actually do

- `LearnParams` has `KDep`, `Lam`, `Lesion`, and `Shuffle`; its own comment defines `Lesion` as “no depression, recovery only” and `Shuffle` as “use the shuffled memory cell for each link” (`brain/brain.go:44-49`).
- `dans` is the sum of current counts over the punishment cells. Depression is applied only when `!p.Lesion && dans > 0 && link.approach`. The count comes from `link.memory`, or from `link.shuffled` when `p.Shuffle` is true, and the update is `w -= round(count(cell)*dans*w0*p.KDep, 30)` (`brain/brain.go:701-722`; `docs/tasks/01-flysim.md:64-68`).
- After that conditional depression, every link is clamped to the range from `round(w0*6554, 16)` through `w0`, and then recovery is applied as `w += round((w0-w)*p.Lam, 16)` (`brain/brain.go:723-731`; `docs/tasks/01-flysim.md:68-70`). Thus `Lesion=true` does **not** disable `Lam`, recovery, clamping, or the `Learn` call. It is not equivalent to omitting `Learn`.
- `Shuffle` affects only the memory-cell count used in that depression branch. It does not shuffle edges, targets, weights, or input groups. If depression is disabled or cannot fire, `Shuffle` has no weight-update effect (`brain/brain.go:713-722`).
- There is no `Reversed` field or arm-name branch in `LearnParams` or `TestWholeBrain`. Plastic-link sign is a loaded per-link property applied when spikes arrive, not something set by the `reversed` subtest (`brain/brain.go:56-63,220-224,807-813`). Therefore “reversed” must not be presented as reversed learning, reversed wiring, or reversed sign without separate fixture evidence.

### Exact recommended README wording

Replace the current Engine results row at `README.md:133` with:

| Whole-brain reference fixtures (`learn_s0`, `lesion_s0`, `shuffle_s0`, `reversed_s0`) | Not independently rechecked; the test compares recorded spike count, spike hash, and input/voltage saturation counts, not wall-clock timing |

If a public arm table is wanted, use exactly:

| Reference fixture | Public description |
|---|---|
| `learn_s0` | Recorded reference trials; learning-on is not established by the fixture name alone. |
| `lesion_s0` | Recorded reference trials; if `Lesion == "all"`, depression is disabled while recovery remains, so this is not learning off. |
| `shuffle_s0` | Recorded reference trials; if `Shuffle` is true, the shuffled memory cell is used for depression, not shuffled connections. |
| `reversed_s0` | Recorded reference trials only; the Go test implements no reversal control, so no further reversal claim is made. |

For the separate future scored-run sentence at `README.md:85-87`, replace “a brain with learning switched off” with “a brain with all learning updates disabled” if that is the intended control. It must not be used as a synonym for the `lesion` reference arm.

### Claims that remain not independently rechecked

- The README's four recorded training runs and “Same spikes, same timing, same saturation counts” (`README.md:133`) remain **not independently rechecked**: no landed pass log was found in the permitted sources, and no whole-brain run was made here. The test also has no wall-clock timing comparison.
- The broader software-copy “matches the card's reference runs spike for spike” wording (`README.md:16`) remains not independently rechecked to the extent it relies on those same four arms. The separate service twin evidence in `docs/flyd.md:107-132` is not a result for these fixtures.
- No particular behavioral effect of `learn`, `lesion`, `shuffle`, or `reversed` is claimed without the fixture values and a result log.

This is code review, not a passing whole-brain result. It closes no hardware or live-play item.

### Checks

- `git diff --check`: **PASS**, no output. A separate `git diff --no-index --check /dev/null docs/tasks/26-reference-arm-semantics.md` check produced no whitespace diagnostics; the expected no-index diff status was accepted.
- Privacy scan of this spec only: **PASS**. Scoped searches found no absolute machine paths, IP addresses, URLs, private-key markers, cell/neuron identifiers, long hash literals, or recording-payload markers. Manual review found no FlyWire cell IDs, bundle values, recording contents, personal details, private addresses, key material, or machine paths. Field and file names are named only to identify the code interface, not to disclose fixture values.
- An initial search invocation with a file path was not scoped and returned unrelated documents. It was rerun with `include=26-reference-arm-semantics.md`; only the scoped results above were used.
- No tests or whole-brain runs were executed. No bundle, card, Minecraft, or network access was used. No background process was started or left running, and no commit was made.

### Lead verification and action

- Lead independently read `brain/brain_test.go:191-249` and `brain/brain.go:689-731`, confirming the four fixture keys, the compared `Stats` fields and absence of wall-clock timing, retention of recovery under `Lesion`, memory-cell-only `Shuffle`, and absence of a code-level reversed operation.
- The README reference row was corrected to fixture names and an explicit not-independently-rechecked result in the Task 24 documentation commit. This Task 26 commit records the detailed semantics report and PLAN status separately.
- No test, bundle, card, Minecraft or network run was made by the lead. `git diff --check` passed. No hardware, live-play, reference-pass or learning item was closed.
