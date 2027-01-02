# Stage 6 growth rules and limits

## Status and evidence boundary

This is a preregistered design rulebook, not a result. **No growth code, card image, wiring bundle, scored run, survival result, or learning result was produced or tested by this task.** No growth implementation, wiring change, seed, scored run, or background process is part of this task.

All numerical values in the proposed rules and limits below are **proposed design choices**, not measurements and not published biological facts. Any numerical value elsewhere in this document that is not explicitly identified as a PLAN.md requirement or hard cap is likewise a proposed design choice. They are initial values to freeze before any scored run, not claims that growth works or that a limit is biologically correct. The only numerical values carried over directly from the plan are identified as plan requirements or hard caps.

The existing local evidence is limited to [PLAN.md](../PLAN.md), the local paper audit in [cell-papers.md](cell-papers.md), the synthetic harness description in [flyarena.md](flyarena.md), and the local probe observations in [wiring-probe.md](wiring-probe.md). No new literature search or external evidence is used here. The local paper audit supports general olfactory input to mushroom-body circuitry and some general feeding, walking, and memory-related pathways. It does not verify this project's selected cells or game mappings, target choice, looming/escape, punishment learning, Stage 6 growth, random smell inputs, or adult neurogenesis. The local probes describe short tests of existing wiring; they do not validate growth or its proposed thresholds.

Adult flies grow few if any new brain cells. Grower is therefore a what-if experiment, not a claim that adult flies grow many neurons. Random smell inputs are a design choice, not a biologically validated rule.

## Learner, Rewirer, and Grower

The definitions are exactly those in [PLAN.md](../PLAN.md):

| Brain | Changes link strength | Grows and prunes links | Grows neurons |
|---|---|---|---|
| **Learner** | Yes | No | No |
| **Rewirer** | Yes | Yes | No |
| **Grower** | Yes | Yes | Yes, extra memory neurons only, up to 625 (PLAN.md hard cap) |

Link-strength learning applies to the explicitly learnable original links and to grown links. Link growth and pruning are optional for Rewirer and Grower. Memory-neuron growth is optional for Grower only. Original wiring stays fixed except for the explicitly allowed learnable/grown links. Growth pruning removes only grown links and grown neurons; it never removes any original link or original neuron. Original learnable links may change strength only.

The brain decides; the body obeys. Growth must not introduce target selection, pathfinding, a planner, an authored unstick rule, or any body-policy change. It cannot choose a target or direction, press a key, or tell the body to perform an action.

## Link and neuron rules

### Reward-triggered links

A reward or punishment event is required for a reward-triggered link addition. In the immediately preceding **300 ms brain-time window** (proposed design choice), both the memory source cell and the eligible output destination cell must have fired at least once. “Active” means at least one spike in that window; the window ends immediately before the reward or punishment event.

An eligible addition fills an empty slot with a weak link whose initial strength is **1 integer strength unit** (proposed design choice). Subsequent useful links can strengthen through the existing learning rule. Unused grown links are subject to the pruning rule below; original wiring is not pruned by growth.

The allowed reward-triggered new-link endpoints are only:

- source: a memory cell;
- destination: a memory output cell, or a cell in the external fixed list of steering, walking, and feeding cells.

The fixed list must be fixed before the run and must not be selected from the current target, route, or desired body action. No other reward-triggered endpoints are allowed.

### New memory neurons

A new neuron may be added only by Grower, only as an extra memory neuron, and only at a reward or punishment event when **no original or grown memory cell fired in the immediately preceding 300 ms brain-time window** (proposed design choice). This operationalizes “something matters but no memory cell stands out for it” without selecting a target or direction. The overall-firing stop and all caps must also permit the addition.

Each new neuron receives **3 random smell inputs** from the fixed external smell list and **2 initially weak outputs** to the allowed memory-output/steering/walking/feeding destinations. Each of those links starts at strength **1 integer strength unit** (all proposed design choices). Random selection uses the run's preregistered random source; it is not target selection. These neuron-initialization links are the explicit exception to the reward-triggered source/destination rule, and every one counts toward the per-cell and total new-link limits.

A grown neuron is removed only under the unused-neuron rule below. Removing a grown neuron also removes its grown links, with a separate audit record for every removed link.

## Proposed limits and evaluation windows — freeze before scoring

The following are the initial numeric values and windows for the rulebook. **Every value in this section is a proposed design choice, not a measurement or published biological fact.** The value 625 is also the hard cap stated in PLAN.md; that hard cap is not a biological measurement. These values must be frozen before seeing scored results. Changing any value afterward requires a new preregistered run; results from the old values must not be silently relabeled as results for the new values.

| Quantity | Initial value and exact rule | Evaluation window or trigger |
|---|---|---|
| Maximum new links per cell | **8 new links per cell**, counting incoming and outgoing links added by any growth mechanism, including neuron-initialization links. Original and learnable-original links do not count as new links. | Check before every addition and at each **500 ms** brain-time checkpoint; reject an addition that would exceed 8. |
| Total new links | **4,096 added links per arm per life**, counting reward-triggered links, neuron-initialization links, and control-arm links. Removals do not refund this lifetime budget; consequently no more than 4,096 grown links can be present at once in that arm. | Check before every addition and at each **500 ms** brain-time checkpoint. |
| Total new neurons | **At most 625 added neurons per life and at most 625 grown neurons present at once**, for Grower only. Removals do not refund the lifetime addition budget. The 625 hard cap comes from PLAN.md; the per-life accounting is a proposed design choice. | Check before every neuron addition and at each **500 ms** brain-time checkpoint. |
| Overall-firing growth stop | Stop all new-link and new-neuron additions when whole-brain firing is **greater than 5,000 spikes in a 50 ms game-tick window** for **two consecutive 50 ms windows** (equivalently, greater than 100,000 spikes/s). This is a proposed design choice, not a measured safe threshold. | Evaluate at each game tick using the trailing 50 ms window. Once triggered, additions remain stopped for the rest of that life; there is no automatic reset. Existing link-strength learning and the specified pruning checks continue. |
| Reward-triggered activity window | Both endpoint cells must fire at least once in the window. | **300 ms** immediately before the reward or punishment event; proposed design choice. |
| New-neuron trigger window | No original or grown memory cell may fire in the window. | **300 ms** immediately before the reward or punishment event; proposed design choice. |
| New-neuron initialization | **3 random smell inputs and 2 outputs**, each at initial strength **1**. | At the permitted neuron-addition event; proposed design choice. |
| Unused grown-link removal | After minimum age **2,000 ms**, remove a grown link if it has no qualifying use in the trailing **2,000 ms** window. A qualifying use means its source and destination each fire at least once in the same **50 ms** brain-time window. Original links are never removed by this rule. | Check every **500 ms** of brain time; all values are proposed design choices. |
| Unused grown-neuron removal | After minimum age **4,000 ms**, remove a grown neuron only if it has fired zero spikes and none of its grown outgoing links has a qualifying use in the trailing **2,000 ms** window. A qualifying use has the same 50 ms source/destination definition as above. Remove its grown links as separate audited removals; never remove an original neuron. | Check every **500 ms** of brain time; all values are proposed design choices. |

A link's strength alone is not a qualifying use. A neuron's age, firing, and link use are evaluated from the brain's own event stream, not from a chosen target or a body-policy decision. If a cap, stop threshold, or malformed audit record prevents an operation, the operation is rejected and recorded; it is not silently retried with different limits.

## Fair comparison and controls

Rewirer and Grower must receive the **same total number of added new links** in their fair comparison. Match the lifetime total, including links used to initialize Grower's neurons. The 5-link matching example below is a proposed design choice derived from the proposed 3-input/2-output initialization rule. If Grower uses 5 initialization links for a new neuron (3 inputs plus 2 outputs), Rewirer receives 5 additional eligible reward-triggered links at later reward/punishment opportunities where both endpoints are active; it is not forced to make an ineligible addition at the neuron event. If the caps or eligible endpoints cannot provide the same total, mark that comparison incomplete rather than silently giving the arms different amounts.

The controls are:

| Control | Required growth amount and purpose |
|---|---|
| **Growth off (Learner)** | Same initial wiring, learning/reward settings, and matched world schedule as the corresponding growth arm, with growth disabled: **0 added links and 0 added neurons**. This is the no-growth baseline. |
| **Random-growth Rewirer** | Same lifetime total of added new links as Rewirer, with random eligible endpoints and no added neurons. It uses the same caps and overall-firing stop. |
| **Random-growth Grower** | Same lifetime total of added new links and the same number of added neurons as Grower, with random eligible endpoints and random spare memory-neuron slots/initial smell choices. It uses the same caps and overall-firing stop. |

Thus the growth-off control is matched to Learner at zero growth, while each random-growth control receives the same nonzero amount of growth as its corresponding experimental arm. Random growth changes where growth occurs, not how much growth occurs. It does not change the body or the original wiring. If a control cannot reach its matched budget before its stop or the life ends, record the comparison as incomplete rather than silently shortening or lengthening growth.

A separate **hand-written memory-to-appetite-link ablation** switches off that existing hand-written link from the start of a Grower run and leaves the growth rules and caps unchanged. Compare it with the non-ablated Grower on the same matched unseen worlds. Record whether the allowed grown links replace the lost memory-to-appetite function in the prespecified readout and learning scores. Do not add an appetite endpoint or change body policy to force a replacement; publish a negative replacement result if none occurs.

Stage 6b random-parent selection is a separate evolution control. It must not be silently mixed into Stage 6 link/neuron growth or its random-growth controls.

## Append-only audit and flyview

Every added or removed link and every added or removed neuron requires an append-only audit record. Records are never edited or deleted; a correction is a new record. Each record includes:

- sequence number and tick or generation;
- event type (`link_added`, `link_removed`, `neuron_added`, or `neuron_removed`);
- reason and the applicable cap or trigger;
- link endpoints or neuron identity;
- origin (`original`, `learned_original`, or `grown`);
- initial strength and strength at the event for links; for a neuron, initial strength is `not_applicable`, and the initial strengths of its initialization links are recorded in their own link records;
- for removals, the corresponding creation identity and the removal reason.

Examples use only made-up labels such as `demo-memory-01`, `demo-steer-left`, `demo-smell-a`, and `demo-neuron-01`. Real cell identities, wiring data, recordings, and audit payloads containing them stay outside the repository.

flyview can distinguish additions from original wiring through the audit `origin` and sequence fields: grown links and neurons use a different colour from original wiring, and removal tombstones remain visible in the audit. This is a display requirement, not evidence that growth works.

## Scoring, stop rules, and claims retained

This rulebook does not amend any PLAN.md pass mark, scoring rule, seed rule, or stop rule. In particular:

- Stage 6 needs the reward signal from Stage 5b and must be tried in `flysim` first. It goes on the card only if it helps.
- The Stage 6 comparison remains across **30 matched worlds**, scored on rung reached and on how fast each brain learns a new good or bad thing. The scored worlds must be unseen by training. Each brain is compared with the one above it and with random growth. The 30-world count is a PLAN.md requirement, not a new measurement. Publish the result even if Learner wins, and publish losses.
- **If growth does not beat random growth in `flysim`, it stays off the card, and the finale uses three Learners with different histories.** This is the PLAN.md Stage 6 stop rule.
- Stage 6b retains its separate unseen-world and random-parent controls. Its stop rules remain unchanged: if the unseen-world score is flat for **30 generations**, stop and publish the curve; if it only improves in the practice world, fix that world or train in the real game. Those are plan requirements, not new measurements from this task.
- Do not claim that growth works, that adult flies grow many neurons, or that random smell inputs are biologically validated. Do not claim a survival or learning result from this documentation task.

## Lead-readable checklist

The checked items below mean “covered in this rulebook,” not “implemented or tested.”

- [x] Learner, Rewirer, and Grower definitions and the fixed-original-wiring boundary are stated.
- [x] New-link endpoints and the new-neuron initialization exception are restricted; no target selection, pathfinding, planner, authored unstick rule, or body-policy change is allowed.
- [x] Neuron addition/removal, random smell inputs, weak initial outputs, and every proposed numerical limit/window are specified.
- [x] Rewirer/Grower link matching, growth-off, random-growth, memory-to-appetite ablation, and Stage 6b separation are specified.
- [x] Append-only audit fields, made-up examples, privacy boundary, and flyview distinction are specified.
- [x] Matched unseen-world scoring, publication of losses, and the flysim/random-growth card stop rule are retained.
- [ ] Freeze the proposed values before seeing scored results; any later change requires a new preregistered run.
- [ ] Implement and test growth separately; this document supplies no implementation or result.
