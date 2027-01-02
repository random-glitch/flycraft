# Task 33: sanitized audit of the handed-over legacy wiretest results

## What and why

Task 7 needs the completed legacy tests 1–5 combined with the still-running latch result. Task 31 found that latch JSON alone does not contain the legacy target verdict. Audit the handed-over legacy artifacts without rerunning seeds or copying restricted fly data into the repository.

## Allowed files

Edit only this task file.

Read only the Task 7 specification, the Task 31 review, the handover logical document, and the handover logical result artifacts `wiretest-results.json`, `wiretest-results.md`, and `decisions-current.md`. Landed source may be read only to interpret JSON field semantics.

Do not access restricted fly data, any cell list, current latch output, Minecraft, cards, or network services. Do not edit source, other specs, plan/readme/needs, or module files. Do not commit.

## Required investigation

1. Establish artifact provenance: these are handed-over measurements, not a new run by this reviewer. Record exact JSON settings, seed arrays/counts, steps, rounds, correction, and shuffle seeds actually present.
2. Recompute or independently check the real-brain target verdict from raw trial data and the frozen correction. Report left and right separately for every strength gap, with raw and corrected values and towards/total counts. Use the legacy `real_target_pass` field only as a cross-check.
3. Report every shuffled brain separately. Explicitly identify any apparent post-correction side pass produced by subtracting the +31.75 correction from near-zero raw steering; do not present that artifact as target selection.
4. Summarize tests 2–5 for the real brain and every shuffle, including failures and missing/not-run stages. Do not invent pass marks where Task 7 specifies none.
5. Verify equal-target calibration versus held-out behavior seed separation and retain raw equal-target means alongside corrected values.
6. Describe the legacy 80 Hz smell result separately: selection/confirmation coverage and failure. Do not treat it as the current latch result or hide its miss.
7. Compare JSON, Markdown, and draft claims. List every numerical or semantic discrepancy exactly; if none, say what was checked.
8. Keep the report sanitized: no FlyWire cell IDs, cell/type names, cell lists, bundle contents, destination-slot counts, recordings, private addresses, personal details, or machine paths. Refer to artifacts by their handover logical names only.

## Done means

1. This spec contains a sanitized requirement-by-requirement audit, real and per-shuffle results, exact coverage, discrepancies, and final-report instructions.
2. It preserves all fixed seeds, strengths, pass marks, raw/corrected metrics, and failure-disclosure rules. It does not infer latch results or claim Task 7 is complete.
3. No experiment, latch, server, card, network service, or bundle access occurs; no background process remains.
4. Scoped privacy review and `git diff --check` pass. Any inspection command failure is recorded exactly.
5. The report states that handed-over results were audited but not independently rerun and that this does not close Task 7 or Stage 2.

## Audit performed

### Scope, provenance, and exact settings

This was a read-only audit of the handed-over legacy measurements in `wiretest-results.json`, `wiretest-results.md`, and the legacy portions of `decisions-current.md`, using `HANDOVER.md` only for provenance context. The measurements were not independently rerun. No experiment, latch, server, card, network service, current latch result, or restricted fly data was accessed. This audit does not close Task 7 or Stage 2.

The JSON settings actually present are `seed_count=20`, `steps=3000`, and `left_pull_correction=31.75`. `rounds` is absent from the top-level JSON and from every selection matrix; no backend or smell-strength setting is recorded. Thus no rounds value is inferred from a source default or from the draft.

Each seed range below is inclusive and contiguous, and therefore exactly describes the array present in the JSON:

| Array | Exact values | Count |
|---|---|---:|
| `calibration_seeds` | 1000–1019 | 20 |
| `test_seeds` | 2000–2019 | 20 |
| `selection_seeds` | 3000–3019 | 20 |
| `confirmation_seeds` | 4000–4019 | 20 |
| `shuffle_seeds` | 7101–7110 | 10 |

The arrays are pairwise disjoint. The JSON contains the real brain and `shuffle-01` through `shuffle-10` (11 brains). Every brain has 120 target trials (6 cases × 20), 40 looming trials (2 × 20), 60 feeding trials (3 × 20), 40 walking trials (2 × 20), and 20 held-out equal-target trials. The real brain also has 20 calibration trials; shuffled brains have no calibration array. Each shuffled brain's recorded shuffle seed matches the corresponding value 7101–7110.

Top-level cross-check fields are `real_target_pass=true`, `confirmation_pass=false`, `selected_smells=null`, no `largest_passing` entry, and one failure string: `fewer than six smells passed selection`. The target boolean is used only as a cross-check; the verdict below is recomputed from raw trials. The false confirmation boolean is not a confirmation result because no confirmation matrix was run.

The fixed target stimuli are left/right 100/50, 100/25, and 100/10 Hz for the three left-stronger cases, and 50/100, 25/100, and 10/100 Hz for the mirrored right-stronger cases. Equal targets are 50/50 Hz. Looming is 100 Hz; sugar, bitter, and both are 100 Hz; walking uses walk drive 100 Hz and walk plus sugar 100/100 Hz. The JSON records 3000 steps per trial but does not record stage-level step counts or smell stimulus/round metadata. The landed source's walking split is 1500/1500 steps; this was not rerun or independently verified from the JSON.

The fixed target mark is at least 90% corrected towards the stronger target separately for left and right on the real brain when the ratio is at least two. Zero is not towards. Tests 2–4 and the held-out equal-target check have no additional fixed pass mark in Task 7. The smell mark remains own reduction at least 0.5 and cross-reduction to every other chosen smell at most 0.2, with at least six smells selected and confirmation on disjoint seeds.

### Raw/corrected method and seed checks

For every trial, raw turn is left steering minus right steering and corrected turn is raw turn minus the frozen `31.75` correction. Raw towards means positive raw turn for a left-stronger case or negative raw turn for a right-stronger case; corrected towards applies the same sign test after subtraction. All 3,100 stored trial records satisfy `turn = left - right`.

The real calibration trials have exactly the declared calibration seeds, sum to 635 raw turn, and have mean raw turn `635/20 = 31.75`, exactly matching the frozen correction. For every brain and simple-test case, the stored seed sequence matches the declared behavior seeds and case order. The calibration, behavior, selection, and confirmation arrays are disjoint; the shuffle seeds are also disjoint from them. Selection matrices declare 20 seeds, but the JSON stores aggregate smell matrices rather than per-seed smell trials, so actual per-seed smell execution cannot be independently reconstructed. Confirmation seeds are present as settings, but confirmation was not run.

### Target results

The real brain recomputes to left `60/60` and right `60/60` corrected towards, or 100% for each side, so the stored `real_target_pass=true` cross-check agrees. The table reports raw and corrected aggregate counts for every brain; shuffled brains are reported as measurements, not assigned a new pass mark.

| Brain | Raw left towards/total | Corrected left towards/total | Raw right towards/total | Corrected right towards/total |
|---|---:|---:|---:|---:|
| real | 60/60 | 60/60 | 60/60 | 60/60 |
| shuffle-01 | 0/60 | 0/60 | 0/60 | 60/60 |
| shuffle-02 | 0/60 | 0/60 | 0/60 | 60/60 |
| shuffle-03 | 0/60 | 0/60 | 0/60 | 60/60 |
| shuffle-04 | 10/60 | 0/60 | 0/60 | 60/60 |
| shuffle-05 | 0/60 | 0/60 | 0/60 | 60/60 |
| shuffle-06 | 0/60 | 0/60 | 6/60 | 60/60 |
| shuffle-07 | 0/60 | 0/60 | 8/60 | 60/60 |
| shuffle-08 | 51/60 | 0/60 | 0/60 | 60/60 |
| shuffle-09 | 21/60 | 0/60 | 0/60 | 60/60 |
| shuffle-10 | 0/60 | 0/60 | 0/60 | 60/60 |

The following table recomputes every strength gap separately. `Raw towards` is the uncorrected sign count and `Corrected towards` is the frozen-correction sign count.

| Brain | Case | Trials | Raw mean turn | Corrected mean turn | Raw towards/total | Corrected towards/total |
|---|---|---:|---:|---:|---:|---:|
| real | left_2x | 20 | 74.550 | 42.800 | 20/20 | 20/20 |
| real | left_4x | 20 | 71.950 | 40.200 | 20/20 | 20/20 |
| real | left_10x | 20 | 72.700 | 40.950 | 20/20 | 20/20 |
| real | right_2x | 20 | -12.050 | -43.800 | 20/20 | 20/20 |
| real | right_4x | 20 | -34.350 | -66.100 | 20/20 | 20/20 |
| real | right_10x | 20 | -35.350 | -67.100 | 20/20 | 20/20 |
| shuffle-01 | left_2x | 20 | 0.000 | -31.750 | 0/20 | 0/20 |
| shuffle-01 | left_4x | 20 | 0.000 | -31.750 | 0/20 | 0/20 |
| shuffle-01 | left_10x | 20 | 0.000 | -31.750 | 0/20 | 0/20 |
| shuffle-01 | right_2x | 20 | 0.000 | -31.750 | 0/20 | 20/20 |
| shuffle-01 | right_4x | 20 | 0.000 | -31.750 | 0/20 | 20/20 |
| shuffle-01 | right_10x | 20 | 0.000 | -31.750 | 0/20 | 20/20 |
| shuffle-02 | left_2x | 20 | 0.000 | -31.750 | 0/20 | 0/20 |
| shuffle-02 | left_4x | 20 | 0.000 | -31.750 | 0/20 | 0/20 |
| shuffle-02 | left_10x | 20 | 0.000 | -31.750 | 0/20 | 0/20 |
| shuffle-02 | right_2x | 20 | 0.000 | -31.750 | 0/20 | 20/20 |
| shuffle-02 | right_4x | 20 | 0.000 | -31.750 | 0/20 | 20/20 |
| shuffle-02 | right_10x | 20 | 0.000 | -31.750 | 0/20 | 20/20 |
| shuffle-03 | left_2x | 20 | 0.000 | -31.750 | 0/20 | 0/20 |
| shuffle-03 | left_4x | 20 | 0.000 | -31.750 | 0/20 | 0/20 |
| shuffle-03 | left_10x | 20 | 0.000 | -31.750 | 0/20 | 0/20 |
| shuffle-03 | right_2x | 20 | 0.000 | -31.750 | 0/20 | 20/20 |
| shuffle-03 | right_4x | 20 | 0.000 | -31.750 | 0/20 | 20/20 |
| shuffle-03 | right_10x | 20 | 0.000 | -31.750 | 0/20 | 20/20 |
| shuffle-04 | left_2x | 20 | 0.600 | -31.150 | 10/20 | 0/20 |
| shuffle-04 | left_4x | 20 | 0.000 | -31.750 | 0/20 | 0/20 |
| shuffle-04 | left_10x | 20 | 0.000 | -31.750 | 0/20 | 0/20 |
| shuffle-04 | right_2x | 20 | 4.150 | -27.600 | 0/20 | 20/20 |
| shuffle-04 | right_4x | 20 | 4.150 | -27.600 | 0/20 | 20/20 |
| shuffle-04 | right_10x | 20 | 4.150 | -27.600 | 0/20 | 20/20 |
| shuffle-05 | left_2x | 20 | 0.000 | -31.750 | 0/20 | 0/20 |
| shuffle-05 | left_4x | 20 | 0.000 | -31.750 | 0/20 | 0/20 |
| shuffle-05 | left_10x | 20 | 0.000 | -31.750 | 0/20 | 0/20 |
| shuffle-05 | right_2x | 20 | 0.050 | -31.700 | 0/20 | 20/20 |
| shuffle-05 | right_4x | 20 | 0.050 | -31.700 | 0/20 | 20/20 |
| shuffle-05 | right_10x | 20 | 0.050 | -31.700 | 0/20 | 20/20 |
| shuffle-06 | left_2x | 20 | 0.000 | -31.750 | 0/20 | 0/20 |
| shuffle-06 | left_4x | 20 | 0.000 | -31.750 | 0/20 | 0/20 |
| shuffle-06 | left_10x | 20 | 0.000 | -31.750 | 0/20 | 0/20 |
| shuffle-06 | right_2x | 20 | -0.100 | -31.850 | 2/20 | 20/20 |
| shuffle-06 | right_4x | 20 | -0.100 | -31.850 | 2/20 | 20/20 |
| shuffle-06 | right_10x | 20 | -0.100 | -31.850 | 2/20 | 20/20 |
| shuffle-07 | left_2x | 20 | -3.200 | -34.950 | 0/20 | 0/20 |
| shuffle-07 | left_4x | 20 | -3.300 | -35.050 | 0/20 | 0/20 |
| shuffle-07 | left_10x | 20 | -3.350 | -35.100 | 0/20 | 0/20 |
| shuffle-07 | right_2x | 20 | -0.400 | -32.150 | 8/20 | 20/20 |
| shuffle-07 | right_4x | 20 | 0.000 | -31.750 | 0/20 | 20/20 |
| shuffle-07 | right_10x | 20 | 0.000 | -31.750 | 0/20 | 20/20 |
| shuffle-08 | left_2x | 20 | 2.050 | -29.700 | 17/20 | 0/20 |
| shuffle-08 | left_4x | 20 | 2.050 | -29.700 | 17/20 | 0/20 |
| shuffle-08 | left_10x | 20 | 2.050 | -29.700 | 17/20 | 0/20 |
| shuffle-08 | right_2x | 20 | 0.150 | -31.600 | 0/20 | 20/20 |
| shuffle-08 | right_4x | 20 | 0.000 | -31.750 | 0/20 | 20/20 |
| shuffle-08 | right_10x | 20 | 0.000 | -31.750 | 0/20 | 20/20 |
| shuffle-09 | left_2x | 20 | 0.400 | -31.350 | 7/20 | 0/20 |
| shuffle-09 | left_4x | 20 | 0.400 | -31.350 | 7/20 | 0/20 |
| shuffle-09 | left_10x | 20 | 0.400 | -31.350 | 7/20 | 0/20 |
| shuffle-09 | right_2x | 20 | 0.000 | -31.750 | 0/20 | 20/20 |
| shuffle-09 | right_4x | 20 | 0.000 | -31.750 | 0/20 | 20/20 |
| shuffle-09 | right_10x | 20 | 0.000 | -31.750 | 0/20 | 20/20 |
| shuffle-10 | left_2x | 20 | 0.000 | -31.750 | 0/20 | 0/20 |
| shuffle-10 | left_4x | 20 | 0.000 | -31.750 | 0/20 | 0/20 |
| shuffle-10 | left_10x | 20 | 0.000 | -31.750 | 0/20 | 0/20 |
| shuffle-10 | right_2x | 20 | 0.000 | -31.750 | 0/20 | 20/20 |
| shuffle-10 | right_4x | 20 | 0.000 | -31.750 | 0/20 | 20/20 |
| shuffle-10 | right_10x | 20 | 0.000 | -31.750 | 0/20 | 20/20 |

### Correction artifact

Across the ten shuffled brains there are 600 left-stronger trials and 600 right-stronger trials. Raw towards counts are left `82/600` and right `14/600`; after subtracting `31.75`, the counts become left `0/600` and right `600/600`. In particular, every one of the 30 shuffled right-stronger case rows has corrected `20/20`, although only shuffle-06's three right cases have raw `2/20` and shuffle-07's right_2x case has raw `8/20`; the other right case rows have raw `0/20`. These are apparent post-correction side passes produced by subtracting the positive correction from near-zero raw steering. They are not evidence of target selection and must not be presented as such.

### Tests 2–5

All expected simple-test stages are present for the real brain and every shuffle, with the counts listed above; there are no missing looming, feeding, walking, or held-out equal-target stages. The following are measurements, not invented pass/fail marks. Every case in these tables has 20 trials.

#### Test 2: looming

| Brain | Side | Mean turn | Mean left | Mean right | Mean escape |
|---|---|---:|---:|---:|---:|
| real | left | -32.050 | 0.000 | 32.050 | 179.900 |
| real | right | 43.650 | 43.650 | 0.000 | 66.800 |
| shuffle-01 | left | 0.000 | 0.000 | 0.000 | 0.000 |
| shuffle-01 | right | 0.000 | 0.000 | 0.000 | 0.000 |
| shuffle-02 | left | 0.000 | 0.000 | 0.000 | 0.000 |
| shuffle-02 | right | 0.000 | 0.000 | 0.000 | 0.000 |
| shuffle-03 | left | 0.000 | 0.000 | 0.000 | 0.000 |
| shuffle-03 | right | 0.000 | 0.000 | 0.000 | 0.000 |
| shuffle-04 | left | -0.350 | 0.000 | 0.350 | 0.000 |
| shuffle-04 | right | 4.250 | 4.250 | 0.000 | 0.000 |
| shuffle-05 | left | 0.000 | 0.000 | 0.000 | 0.000 |
| shuffle-05 | right | 0.000 | 0.000 | 0.000 | 0.000 |
| shuffle-06 | left | -0.600 | 0.000 | 0.600 | 0.000 |
| shuffle-06 | right | 0.000 | 0.000 | 0.000 | 0.000 |
| shuffle-07 | left | 0.000 | 0.000 | 0.000 | 0.000 |
| shuffle-07 | right | 0.000 | 0.000 | 0.000 | 0.050 |
| shuffle-08 | left | 0.000 | 0.000 | 0.000 | 0.000 |
| shuffle-08 | right | 0.000 | 0.000 | 0.000 | 0.000 |
| shuffle-09 | left | 0.000 | 0.000 | 0.000 | 0.000 |
| shuffle-09 | right | 0.000 | 0.000 | 0.000 | 0.000 |
| shuffle-10 | left | 0.000 | 0.000 | 0.000 | 0.000 |
| shuffle-10 | right | 2.100 | 2.100 | 0.000 | 0.000 |

#### Test 3: feeding

| Brain | Sugar bite | Bitter bite | Both bite | Both/sugar |
|---|---:|---:|---:|---:|
| real | 51.550 | 0.000 | 1.800 | 0.035 |
| shuffle-01 | 0.000 | 0.000 | 0.000 | n/a |
| shuffle-02 | 0.000 | 0.000 | 0.000 | n/a |
| shuffle-03 | 0.000 | 0.000 | 0.000 | n/a |
| shuffle-04 | 0.700 | 0.000 | 0.650 | 0.929 |
| shuffle-05 | 0.000 | 0.000 | 0.000 | n/a |
| shuffle-06 | 0.000 | 0.000 | 0.000 | n/a |
| shuffle-07 | 0.000 | 0.000 | 0.000 | n/a |
| shuffle-08 | 0.000 | 0.000 | 0.000 | n/a |
| shuffle-09 | 0.000 | 0.000 | 0.000 | n/a |
| shuffle-10 | 0.000 | 0.000 | 0.000 | n/a |

#### Test 4: walking then sugar

| Brain | Control first | Control second | Sugar first | Sugar second | Sugar/control second |
|---|---:|---:|---:|---:|---:|
| real | 44.500 | 44.200 | 44.500 | 18.150 | 0.411 |
| shuffle-01 | 0.000 | 0.000 | 0.000 | 0.000 | n/a |
| shuffle-02 | 0.000 | 0.000 | 0.000 | 0.000 | n/a |
| shuffle-03 | 0.000 | 0.000 | 0.000 | 0.000 | n/a |
| shuffle-04 | 0.000 | 0.100 | 0.000 | 0.100 | 1.000 |
| shuffle-05 | 0.000 | 0.000 | 0.000 | 0.000 | n/a |
| shuffle-06 | 0.750 | 0.650 | 0.750 | 0.600 | 0.923 |
| shuffle-07 | 0.000 | 0.000 | 0.000 | 0.000 | n/a |
| shuffle-08 | 0.000 | 0.000 | 0.000 | 0.000 | n/a |
| shuffle-09 | 0.000 | 0.000 | 0.000 | 0.000 | n/a |
| shuffle-10 | 0.000 | 0.000 | 0.000 | 0.000 | n/a |

`n/a` means that the denominator mean is zero, so the ratio is undefined; it does not mean zero measured activity.

#### Test 5: equal-target calibration and held-out check

The correction is calibrated only on the real calibration seeds. The held-out equal-target rows below use the separate behavior seeds for every brain. Raw left/right means, raw mean turn, and corrected mean turn are retained. The final column is the count of raw-turn positive/negative/zero trials, not a mean and not a pass mark.

| Brain | Held-out trials | Mean left | Mean right | Raw mean turn | Corrected mean turn | Raw turn +/−/0 |
|---|---:|---:|---:|---:|---:|---:|
| real | 20 | 40.500 | 11.600 | 28.900 | -2.850 | 20/0/0 |
| shuffle-01 | 20 | 0.000 | 0.000 | 0.000 | -31.750 | 0/0/20 |
| shuffle-02 | 20 | 0.000 | 0.000 | 0.000 | -31.750 | 0/0/20 |
| shuffle-03 | 20 | 0.000 | 0.000 | 0.000 | -31.750 | 0/0/20 |
| shuffle-04 | 20 | 0.600 | 0.000 | 0.600 | -31.150 | 10/0/10 |
| shuffle-05 | 20 | 0.000 | 0.000 | 0.000 | -31.750 | 0/0/20 |
| shuffle-06 | 20 | 0.000 | 0.000 | 0.000 | -31.750 | 0/0/20 |
| shuffle-07 | 20 | 0.000 | 0.350 | -0.350 | -32.100 | 0/7/13 |
| shuffle-08 | 20 | 0.150 | 0.000 | 0.150 | -31.600 | 3/0/17 |
| shuffle-09 | 20 | 0.000 | 0.000 | 0.000 | -31.750 | 0/0/20 |
| shuffle-10 | 20 | 0.000 | 0.000 | 0.000 | -31.750 | 0/0/20 |

### Legacy smell coverage (draft-labelled 80 Hz)

The legacy selection matrices are present for the real brain and every shuffle. Each declares 20 selection seeds and 10 candidates, with complete 10-by-10 baseline, post-training, and reduction matrices. Recorded passing, valid-set, and largest-set counts are zero. Confirmation is absent for every brain. The independent fixed-rule enumeration from the aggregate matrices found no candidate meeting the own-reduction threshold and no valid set of any size from one through six.

| Brain | Selection | Declared seeds | Recorded passing / valid sets / largest | Confirmation | Fixed-rule valid sets, sizes 1–6 |
|---|---|---:|---|---|---|
| real | present | 20 | 0 / 0 / 0 | not run | 0, 0, 0, 0, 0, 0 |
| shuffle-01 | present | 20 | 0 / 0 / 0 | not run | 0, 0, 0, 0, 0, 0 |
| shuffle-02 | present | 20 | 0 / 0 / 0 | not run | 0, 0, 0, 0, 0, 0 |
| shuffle-03 | present | 20 | 0 / 0 / 0 | not run | 0, 0, 0, 0, 0, 0 |
| shuffle-04 | present | 20 | 0 / 0 / 0 | not run | 0, 0, 0, 0, 0, 0 |
| shuffle-05 | present | 20 | 0 / 0 / 0 | not run | 0, 0, 0, 0, 0, 0 |
| shuffle-06 | present | 20 | 0 / 0 / 0 | not run | 0, 0, 0, 0, 0, 0 |
| shuffle-07 | present | 20 | 0 / 0 / 0 | not run | 0, 0, 0, 0, 0, 0 |
| shuffle-08 | present | 20 | 0 / 0 / 0 | not run | 0, 0, 0, 0, 0, 0 |
| shuffle-09 | present | 20 | 0 / 0 / 0 | not run | 0, 0, 0, 0, 0, 0 |
| shuffle-10 | present | 20 | 0 / 0 / 0 | not run | 0, 0, 0, 0, 0, 0 |

The exact recorded failure is `fewer than six smells passed selection`. This is a selection failure, not a completed confirmation failure. The JSON does not contain per-seed smell trials, quiet/stuck telemetry, rounds, or smell-strength metadata, so it does not independently establish the handover's causal stuck-activity explanation or the draft's 80 Hz/one-round provenance. No current latch result is inferred from this legacy selection result.

### JSON, Markdown, and draft comparison

Exact checks performed:

- All 3,100 raw turn identities and all simple-test seed schedules matched; the calibration sum and correction matched exactly.
- All 11 Markdown summary rows matched recomputation when Markdown's zero-denominator ratio convention was used.
- All 11 draft target-summary rows matched recomputation.
- All 121 draft legacy detail rows checked (66 target, 22 looming, 11 feeding, 11 walking, and 11 equal-target rows) matched the JSON recomputation under the draft's displayed conventions.
- All 10 real-brain legacy smell rows matched the JSON to the displayed three-decimal precision; the largest absolute difference was below 0.0005 and was consistent with rounding. No candidate names are reproduced here.

Exact discrepancies and semantic qualifications:

1. **Undefined ratios:** the draft uses `n/a`, while `wiretest-results.md` uses `0.000`, when the denominator mean is zero. This affects both/sugar for shuffle-01, shuffle-02, shuffle-03, shuffle-05, shuffle-06, shuffle-07, shuffle-08, shuffle-09, and shuffle-10; and sugar/control second for shuffle-01, shuffle-02, shuffle-03, shuffle-05, shuffle-07, shuffle-08, shuffle-09, and shuffle-10. The raw means agree. A zero denominator does not establish a measured zero ratio; the draft's `n/a` is the clearer representation.
2. **Equal-target heading ambiguity:** the draft's `Raw left/right` values match positive/negative raw-turn trial counts with ties omitted (for example, real `20/0` and shuffle-07 `0/7`), not mean left/right steering. The heading does not define that convention. The table above supplies both the means and the sign counts explicitly.
3. **Draft-only shuffled failure claims:** the JSON failure list and Markdown failed-marks section contain only the smell-selection failure. The draft additionally lists ten shuffled stronger-target `pass mark missed` bullets. Their underlying corrected counts match (left `0/60`, right `60/60` for every shuffle), but Task 7 states the 90% mark for the real brain and asks for shuffled results to be reported with the same metric; this audit does not invent a separate shuffled pass/fail mark. The handover's aggregate statement that shuffles did not pass must not be read as both sides failing.
4. **Wrong protocol label:** all ten draft shuffled target-failure bullets prefix the target result with `80 Hz`. Those are stronger-target gap trials, not the 80 Hz smell protocol; the label is misplaced even though the counts are correct.
5. **Unsupported legacy metadata:** the draft calls the retained smell comparison 80 Hz and one-round, but the JSON has no rounds field at either level and no smell-strength field, and the Markdown omits both. Those claims, the historical selector rule, and the causal stuck-activity explanation are not independently established by the audited result artifacts. Later settling-strength protocol claims in the draft are outside this legacy audit and were not checked against current latch output.

No numerical mismatch was found in the legacy target, looming, feeding, walking, equal-target, or real-brain smell measurements after the stated rounding and ratio conventions. The handed-over results were audited but not independently rerun; Task 7 and Stage 2 remain open.

### Review checks and inspection failures

- The first full-file privacy scan found pre-existing absolute handover and external-data paths and a cell-list filename in the instruction lines. Those lines were sanitized. A subsequent pattern scan produced a false positive on a slash in a prose phrase; after rewording, the final rerun found no restricted candidate identifiers or names, cell-list filename, bundle-internal fields, destination counts, network addresses, or absolute machine paths. The trailing-whitespace scan found none, and the file ends with exactly one newline.
- Scoped `git diff --check` returned 0. The no-index whitespace check returned 1 because this untracked file is a new diff; it emitted no whitespace diagnostics. The independent whitespace scan passed.
- Initial provenance inspection failed with `TypeError: object of type 'NoneType' has no len()` when it called `len` on null `selected_smells`. The corrected null-safe script completed; the failed script made no edits.
- No experiment or test suite was run; no latch, server, card, or network service was accessed; no current latch output was accessed. No background process was started and no commit was made.
