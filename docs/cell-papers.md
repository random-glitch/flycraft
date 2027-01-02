# Cell-role claim audit

## Scope and sources

This audit checks the role claims in `PLAN.md` and `docs/wiring-probe.md` against only the three Nature citations already listed in `README.md`. A verdict applies to the exact claim in the row; a related pathway or citation title is not treated as proof of a selected cell, a game mapping, or a measured behaviour.

- **Shiu**: https://www.nature.com/articles/s41586-024-07763-9
- **Dorkenwald**: https://www.nature.com/articles/s41586-024-07558-y
- **Schlegel**: https://www.nature.com/articles/s41586-024-07686-5

All three pages were marked open access and were readable in the saved text. No paywall or HTTP fetch failure was encountered. Tool-display truncation is recorded in the task spec; truncated text was not used as evidence.

## Verdicts

| Claim | Verdict | Published evidence and boundary |
|---|---|---|
| Target choice: one-sided small-target input, appetite scaling, and turning towards the stronger target | **Not verifiable from the accessible text.** | Shiu, Fig. 1b–c, supports directional proboscis extension after unilateral sugar, not comparison of two targets or stronger-target turning. Dorkenwald, “Analysis of information flow,” Fig. 6, supports sensory-to-motor pathways, not this target-selection rule. Appetite scaling and the game target mapping are design choices; the probe result is our measurement. |
| Looming/escape: one-sided looming input fires escape cells and turns away | **Not verifiable from the accessible text.** | Schlegel, “Cell types are highly stereotyped,” mentions a looming-related citation but does not demonstrate the proposed escape or turn-away response. Dorkenwald, “Ocellar circuit, from inputs to outputs,” Fig. 7, concerns ocellar and descending pathways, not this looming claim. The probe's escape and turn result is our measurement. |
| Sugar/feeding: sugar taste activates feeding motor output | **Partly supported.** | Shiu, Fig. 1 and Fig. 2, directly supports sugar-driven proboscis extension and feeding motor output, including experimental checks of model predictions. It does not validate the Minecraft mapping “feeding cell fires = use what's in front,” or the claim that this selected feeding signal must stop walking. Those mappings are design choices, with only our probe measurements behind them. |
| Bitter suppression: bitter taste suppresses feeding | **Partly supported.** | Shiu, Fig. 3, directly supports bitter-driven inhibition of proboscis extension motor activity and suppression of feeding motor output when bitter is added to sugar. It does not establish a universal zero-feeding rule for every concentration or the Minecraft mapping from lava, poison, or a wrong tool to a stopped action. |
| Walking: the selected walking cells drive walking and sugar makes them stop | **Partly supported.** | Shiu, “Connectome models,” discusses prior work identifying walking regulators and says sugar-sensing neurons are known to inhibit locomotion. It does not validate the project's selected walking cells or its measured stop threshold. The walk-drive and sugar-walking results in `docs/wiring-probe.md` are our own desktop-CPU measurements. |
| Smell memory/approach/avoidance: each smell has its own memory cells and approach/avoid readout | **Partly supported.** | Dorkenwald, “Analysis of information flow,” Fig. 6, and Schlegel, “Variability in the mushroom body,” Fig. 5, support olfactory input to mushroom-body circuitry and published mushroom-body cell classes involved in memory. They do not verify the project's per-smell assignments or approach/avoid readout. The memory-to-appetite link is our design choice; our learning probe is our measurement. |
| Punishment learning: damage-driven punishment cells weaken the memory link for a smell | **Not verifiable from the accessible text.** | Dorkenwald's discussion of olfactory learning and memory, and Schlegel's mushroom-body classes in Fig. 5, provide general background only. The accessible text does not demonstrate damage-driven punishment cells weakening a particular smell's memory link. The punishment rule and memory-to-appetite rule are our design choices; our learning probe is our measurement. |
| Steering: selected left/right steering cells implement turning, with left-minus-right as the turn readout | **Partly supported.** | Dorkenwald, “Hemispheric organization,” Fig. 4, describes ipsilateral, bilateral, and contralateral organization; Fig. 7 describes visual input to descending motor pathways and a signal-difference hypothesis. Shiu, Fig. 1b–c, supports directional feeding output. None verifies the project's selected steering cells or its left-minus-right locomotor readout. |
| Stated left/right organization | **Partly supported.** | Schlegel, Methods, “FAFB laterality,” and Dorkenwald, Methods, “Correction of left–right inversion,” directly support the dataset inversion and corrected biological side labels. Shiu, Fig. 1b–c, supports a directional feeding response. They do not support a universal same-side steering rule or our measured left-pull correction; that correction is our design choice. |

## Our measurements are not published evidence

`docs/wiring-probe.md` reports our own floating-point desktop-CPU runs, including target, looming, sugar, bitter, walking, and learning observations. The later Go integer-rules smell-persistence runs are also our measurements. They show what this project's wiring did under those test conditions; they are not experiments reported by the three papers.

## Design choices we wrote ourselves

The game-event-to-cell mappings, appetite table, feeding-to-use mapping, memory-to-appetite link, punishment rule, background drive, left-pull correction, and body key mappings are our design choices. The papers do not validate those choices. In particular, corrected dataset left/right labels must not be confused with a behavioural left/right steering rule.
