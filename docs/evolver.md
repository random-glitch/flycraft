# Stage 6b evolver preregistration

## Status and evidence boundary

This document preregisters the Stage 6b evolution controls before any evolution run. It is **documentation only**. **No evolution code, training, card or GPU run, scored result, survival claim, or evidence that later generations always improve was produced by this task.** No live run is authorized by this document.

Except for values explicitly identified as PLAN.md requirements or hard caps, every numerical value below is a **proposed design choice**, not a measurement or a published biological fact. The proposed values must be frozen before any scored results are seen. Any later change requires a new preregistered run; results from the old values must not be silently relabeled as results for the new values. The numeric seeds and world labels below are proposed dummy values only; no seed was executed.

Evidence is limited to existing local [PLAN.md](../PLAN.md), [evolution.md](evolution.md), [flyarena.md](flyarena.md), [cell-papers.md](cell-papers.md), and [brain/brain.go](../brain/brain.go). The paper audit supports only the general pathways it describes; it does not validate this project's selected cells, game mappings, target choice, looming or escape, punishment learning, growth, or adult neurogenesis. No new literature search or external evidence is used. Examples use made-up labels such as `demo-memory-01`, `demo-steer-left`, `demo-smell-a`, and `demo-neuron-01`; real cell identities, wiring data, bundle contents, and recordings stay outside this repository.

## Fixed brain and body boundaries

The brain decides and the body obeys. Evolution must not introduce target selection, pathfinding, a planner, an authored unstick rule, or any body-policy change. The body code may not change.

The original **15.1M connections** are a PLAN.md hard boundary, not an evolvable genotype. Their original connection set and topology stay fixed. Only the explicitly permitted appetite, learning/forgetting/reward settings, and Stage 6 growth settings and links grown by parents may vary, and only within the existing Stage 6 limits. No arbitrary rewiring, new original connection, or body-code change is allowed. The Stage 6 hard cap of **625 added neurons** and all Stage 6 caps and firing-stop rules remain unchanged.

The Stage 6 random-growth controls and the Stage 6b random-parent control are different experiments. Random growth changes where or when growth occurs within a life; random parents changes which candidates reproduce across generations. Neither control may be substituted for the other.

## Proposed frozen run design

All values in this section are proposed design choices unless a PLAN.md requirement is stated explicitly.

| Quantity | Proposed value | Exact rule |
|---|---|---|
| Population | **20 flies per generation** | Exactly 20 candidates per generation, matching PLAN.md's "about 20" description. |
| Parent count | **4 distinct parents** | Select 4 parents from the preceding generation's 20 candidates; the same count is used by the random-parent control. |
| Life length | **120 seconds = 2,400 ticks at 50 ms per tick** | Each practice or evaluation life has this fixed tick limit. This is a short-life design choice, not a measured speed. |
| Practice worlds | **4 fixed worlds**: `demo-practice-01` through `demo-practice-04`, proposed seeds `1001` through `1004` | Used only for training and parent selection. Every candidate in an arm receives the same four-world practice schedule. |
| Unseen evaluation worlds | **30 fixed matched worlds**: `demo-unseen-01` through `demo-unseen-30`, proposed seeds `9001` through `9030` | Disjoint from the practice worlds and never used to choose parents or train. This is the common matched manifest for Stage 6b and the other arms; every evaluation arm and the final exam use these same 30 definitions and schedules. |
| Generation budget | **100 generations maximum** | Stop earlier only under the preregistered stop rule below. Generation 1 and generation 100, if reached, must both be saved. |
| Mutation budget | **Exactly 3 mutation events per child** | Each event chooses one allowed mutable field and applies one small random change from the ranges below. The random-parent control uses the same budget. |
| Parent contribution | **5 children per parent** | The 20 children are assigned evenly across the 4 selected parents in a fixed order. |
| Evaluation compute | **One practice suite per candidate; one unseen suite per saved best candidate** | The selected and random-parent arms have the same population, practice runs, unseen runs, life lengths, and tick limits. |

Generation 1 starts from the same common starting wiring and the same fixed initial candidate schedule in every arm. Generation 1 candidates are made by applying the same proposed mutation rule to that common ancestor; this is a design choice, not an observed initial population.

### One generation

1. Run all 20 candidates through the fixed practice suite. Record every run, including failures and partial results.
2. For the selection arm, rank candidates by mean practice score, highest first. For the random-parent control, choose 4 distinct candidates uniformly without replacement using the fixed preregistered random source, independently of practice score.
3. Produce the next generation's 20 children from the 4 chosen parents, with 5 children per parent. Each child copies its parent's allowed mutable settings and applies exactly 3 mutation events.
4. Save the best practice candidate and its full settings, parent choices, mutation log, and run outcomes. Evaluate that saved best candidate on the fixed unseen suite. Do the same for the random-parent arm's saved best candidate.
5. Save and plot both the selection arm's best unseen score and the random-parent arm's best unseen score for every generation. Regressions, flat periods, ties, and failures remain in the curves.

Unseen scores are never used to select parents. Practice-only improvement is not evidence of general improvement.

### Inheritance and allowed mutation

The mutable fields are limited to normalized appetite values, learning and forgetting/recovery rates, reward category and magnitude, permitted growth probability and rate settings, and strengths of links grown by parents. Enabling or disabling a mechanism is a fixed arm setting, not a hidden mutation target. No original connection or body parameter is mutable.

| Mutable field | Proposed range | Proposed mutation delta |
|---|---|---|
| Appetite value | Normalized `[0, 1]` | Uniform additive change in `[-0.05, +0.05]`, rounded to `0.01` |
| Learning rate | Normalized `[0, 1]` | Uniform additive change in `[-0.01, +0.01]`, rounded to `0.001` |
| Forgetting/recovery rate | Normalized `[0, 1]` | Uniform additive change in `[-0.01, +0.01]`, rounded to `0.001` |
| Reward magnitude | Normalized `[0, 1]` | Uniform additive change in `[-0.01, +0.01]`, rounded to `0.001` |
| Growth probability | Normalized `[0, 1]` | Uniform additive change in `[-0.01, +0.01]`, rounded to `0.001` |
| Growth rate | Normalized `[0, 1]` | Uniform additive change in `[-0.01, +0.01]`, rounded to `0.001` |
| Reward category | Fixed made-up choices: `demo-reward-a`, `demo-reward-b`, `demo-reward-c` | Choose one different category uniformly per mutation event |
| Grown-link strength | Nonnegative integer strength units `[0, 255]` | Uniformly choose one of the 16 nonzero integers in `[-8, +8]` strength units |

Numeric values are clamped to the stated range. A clamped event still counts toward the three-event budget and is logged; no extra mutation is added to compensate. Reward category is not clamped. A growth mutation may not exceed a Stage 6 cap or disable a Stage 6 firing stop. A child that would violate those rules is marked invalid and retained as a failed candidate rather than silently repaired.

### Grown-link integer units

The local [brain/brain.go](../brain/brain.go) stores `edge.weight` as `int32` and exposes learnable weights as `int32` with eight fractional bits; [tasks/01-flysim.md](tasks/01-flysim.md) records the fixed-point convention for `pw0` and distinguishes ordinary-link shifting from learnable-weight arrival. For this preregistration, the proposed external representation is one raw learnable-weight unit per strength unit, using that eight-fractional-bit convention. The proposed `[0, 255]` range is therefore a small nonnegative fixed-point interval, includes Task 22's initial strength `1`, and the nonzero integer deltas in `[-8, +8]` also fit `int32` with margin. The particular range and delta are design choices, not measured or safe strengths. **There is no hidden normalized floating-point mapping:** grown-link values use integer units directly, and any different raw-weight adapter must state its conversion explicitly in the frozen manifest.

### External integer/configuration mapping — freeze before a run

Normalized genotype values are not silently interpreted as external values. Before a run, the manifest must freeze the following proposed mappings and name each destination field. In these formulas, `round` means nearest integer with half values rounded upward, and `clamp` limits the result to the stated interval. All mappings are design choices, not measurements or safe settings.

| Normalized setting | External integer/configuration value |
|---|---|
| Appetite `x` | `A = clamp(round(1000*x), 0, 1000)`, integer milli-appetite units. The manifest stores `A`; if the existing body configuration requires its current float64 appetite field, the manifest explicitly records `A/1000` for that field. |
| Learning `x` | `KDep = clamp(round(4971*x), 1, 4971)`, the existing fixed-point integer learning-depression field. |
| Forgetting/recovery `x` | `Lam = clamp(round(655*x), 1, 655)`, the existing fixed-point integer recovery field. |
| Reward magnitude `x` | `R = clamp(round(1000*x), 0, 1000)`, integer milli-reward units in the external reward configuration. |
| Growth probability `x` | `G = clamp(round(1000000*x), 0, 1000000)`, integer millionths in the external growth-probability configuration. |
| Growth rate `x` | `P = clamp(round(16777215*x), 0, 16777215)`, integer 24-bit rate units in the external growth-rate configuration, following the local `1/2^24` rate convention. |

Reward category maps to fixed external enum IDs `1`, `2`, and `3` for `demo-reward-a`, `demo-reward-b`, and `demo-reward-c`, respectively. A zero normalized learning or forgetting value maps to the minimum valid integer `1`; learning-off remains a separate fixed arm setting. Grown-link strength does not use any of these normalized mappings. These mappings affect only permitted external settings and do not change body code, motor policy, input groups, or original wiring.

Two inheritance conditions are required, each with its own matched random-parent control:

- **Inherited-grown links:** the child copies the parent's grown-link set and grown-link strengths before mutation. Only those grown links may be mutated; original links remain fixed.
- **No inherited grown links:** the child does not copy the parent's grown-link set. It starts without inherited grown links while retaining the same permitted growth settings and within-life Stage 6 rules.

Copying links acquired by a parent is a **shortcut and is not biological inheritance of learning**. It must be reported as such, never as evidence that acquired learning is inherited biologically.

## Fixed scoring and incomplete runs

Practice scoring and unseen scoring are separate. Practice scores are used only for parent selection. The Stage 6b unseen score is the mean per-world rung score over all 30 unseen worlds, with rung values from **0 through 6** as a proposed scoring design choice. Stage 6's separate requirement to score rung reached and learning speed across its 30 matched worlds is not replaced or weakened.

For a completed practice or unseen run, the per-world score is the highest explicitly observed rung. An observed death is a completed run and retains that rung score. A controller failure, world/reset failure, or cut run is included in the relevant world denominator with a primary score of **0**; its partial rung, executed ticks, and failure flag are saved separately and are not described as a completed survival score. No failed or cut run is dropped. Practice failures therefore remain in the practice mean used for selection, and unseen failures remain in the 30-world unseen mean.

Equal per-world scores and equal aggregate scores remain ties. Parent-selection ties are broken only by the fixed candidate label order, never by an unseen score. A later generation is said to beat another line only when its unseen mean is strictly greater; a tie is not a win. All tied and failed results are published.

## Random-parent control

The random-parent control uses the same **20-fly population, 4-parent count, 120-second life length, 3-event mutation budget, 100-generation budget, practice worlds, unseen worlds, and evaluation compute** as the selection arm. Only parent selection changes: parents are chosen at random rather than by practice performance. It has its own saved best fly and unseen curve for every generation.

For each inheritance condition, the random-parent control is matched to the corresponding selection arm. Both arms execute the same number of generations, including any preregistered early stop, with no extra or fewer evaluations. Stage 6 random-growth arms remain separate and retain their own same-amount-of-growth rules.

## Stop rule and publication

The PLAN.md stop rule is unchanged: **if the unseen-world score is flat for 30 generations, stop and publish the curve.** For this preregistration, "flat" means that all 30 consecutive generation-best unseen mean scores are identical, so their maximum-minus-minimum range is **0 rung points**. That operational definition is a proposed design choice and must be frozen before results are seen; it is deliberately strict and does not replace or weaken the PLAN.md rule.

If the unseen score only improves in the practice world, that is practice-world learning, not general improvement. PLAN.md requires fixing that world or training in the real game; this document does not authorize a real-game training run. Publish the complete curves, including regressions and flat periods, and publish losses. Do not promise that later generations always improve.

## Final real-Minecraft exam

A separate, explicitly authorized future run must hold a final exam in real Minecraft on **the same 30 matched worlds as the other arms**, with the same world definitions, schedules, and scoring. The common manifest identified above is used for this exam; if another arm has a different manifest, it must be reconciled before scoring rather than silently substituting a new convenience set. The real brain, shuffled wiring, coin-flip body, and learning-off controls must remain distinct arms; Stage 6 random-growth and Stage 6b random-parent controls also remain distinct.

The exam must compare the saved generation-1 winner with the best saved later winner and the random-parent counterpart. A gain must appear on those unseen matched worlds and in real Minecraft before the corresponding PLAN.md Stage 6b done condition can be claimed. **No live run, card run, or GPU run is authorized by this document.**

## PLAN.md controls retained

This rulebook does not amend any PLAN.md pass mark, control, scoring rule, seed rule, or stop rule. In particular:

- Stage 5's learning requirements and Stage 6's need for the reward signal from Stage 5b remain unchanged; Stage 6 is tried in `flysim` first and goes on the card only if it helps.
- Stage 6 retains its matched 30-world comparison, rung and learning-speed scoring, growth-off and random-growth controls, and requirement that Rewirer and Grower receive the same total number of new links.
- If growth does not beat random growth in `flysim`, it stays off the card and the finale uses three Learners with different histories.
- Every score uses the same 30 matched worlds with real brain, shuffled wiring, coin-flip body, learning-off, random-growth, and random-parent arms kept distinct. Losses are published; if the coin-flip body does as well, that is the headline.
- Stage 6b is done only if later generations beat generation 1 and the random-parents line on worlds they never trained on, and the gain appears in real Minecraft. The flat-30-generations and practice-only stop rules above remain in force.

## Lead-readable checklist

The checked items mean “covered in this preregistration,” not “implemented or tested.”

- [x] Generation, four-parent selection, inheritance, three-event mutation ranges, saved winners, fixed original-wiring/body boundaries, integer grown-link strengths, and explicit pre-run integer/configuration mappings are specified.
- [x] Population, parent count, life length, mutation ranges, evaluation seeds/worlds, and generation budget have explicit proposed numeric values.
- [x] Grown-link strength uses nonnegative integer units `[0, 255]` with nonzero integer deltas `[-8, +8]`; Task 22's initial `1` is included, the values fit `int32`, and no hidden normalized floating-point weight mapping exists.
- [x] Random-parent and Stage 6 random-growth controls are separate; inherited-grown-link runs with and without inheritance are required and labeled as a shortcut.
- [x] Practice and unseen scoring are separate; ties and failed or cut runs are counted and retained.
- [x] Every generation's best and random-parent scores must be saved and plotted, including regressions and flat periods.
- [x] The PLAN.md flat-30-generations stop rule and real-Minecraft final exam on the same 30 matched worlds are retained; no live run is authorized.
- [x] No evolution code, training, card/GPU run, scored result, survival claim, or claim of monotonic improvement was produced.
- [ ] Freeze the proposed values before seeing scored results; any later change requires a new preregistered run. Implementation and experiments are separate future work.
