# Senses

`senses.New().Tick(world, input)` converts one game tick into independent left and right signals for wood, food, stone, coal, iron, diamond, dropped useful items, danger, and hazard. It never selects a best, nearest, or target thing, and it has no hunger, tool, or goal input. Names and dimensions are extensible tables in `senses/names.go`; unknown names are ignored.

Wood means logs, planks, and their stripped log/wood/stem/hyphae variants, not leaves. Stone means only stone, cobblestone, deepslate, cobbled deepslate, and blackstone. Food animals are limited to species that drop food when killed; cats, wolves, horses, parrots, bees, dolphins, frogs, turtles, and similar non-food animals are excluded.

## Numbers

Distances and closing speeds use Minecraft blocks and blocks per game tick. Positions are measured from the eye to a block centre or an entity's centre. `forward` and `left` are horizontal coordinates in the yaw frame: Minecraft yaw 0 faces +Z and yaw 90 faces -X. Display angle is `atan2(left, forward)` in degrees: 0 ahead, positive left, negative right, and 180 behind.

For each contribution, side weights are `0.5 ± 0.5*abs(left)/distance`, assigned to the corresponding side. Thus something ahead splits equally and sideways movement changes the balance continuously. `front = max(forward/distance, 0)`.

| Output | Meaning and calculation |
|---|---|
| **Sight** | Blocks use an 8-block limit; entities use 24 blocks. Sight is also zero behind the eye or behind solid voxels. A visible contribution is `2*atan(size/distance)/pi * front * sideWeight`. Block size is `sqrt(3)/2`; entity size is half its width/height diagonal. |
| **Smell** | `max(1-distance/24, 0) * sideWeight`. It deliberately passes through walls and also reports things behind the fly, including underground ore. |
| **Looming** | For a visible danger entity whose eye-to-entity distance is decreasing: `8*closing*size/max(distance²+size², 1e-9) * front * sideWeight`. Constant or increasing distance gives zero, and other kinds never accumulate looming. A still creature gives zero only when the player is still too; walking toward it also makes it loom. |
| **Touch** | True when distance to the thing's oriented box is at most 4.5 blocks for a block or 3 for an entity, on the applicable side. Touch does not require visibility. The small `1e-12` side-weight deadband keeps exact ahead contact on both sides. |
| **Thing row** | One display row per sensed kind: kind, position, distance, angle, and closing speed. Entity closing is previous eye-to-entity distance minus current distance. For static blocks it is the radial approximation from eye movement. |

Each sight, smell, and looming contribution is rounded to a fixed-point unit of `1e-9`. For each kind and signal, the raw side sums are `L` and `R`, with total `T=L+R`. Both sides share one level `1-exp(-T)`, capped just below 1: left receives `level*L/T`, right receives `level*R/T`, and two zero sums give zero. Thus the total levels off without erasing the left/right ratio, including when the same directions contain ten times as many blocks. This is a made-up saturation rule, not a measured fly response.

`Reading.Things` is **display-only; the brain must never be fed from it**. Its position components are float32; its measurements remain float64. The sensor reuses the slice on the next tick, so a display that retains rows must copy them.

## World and cache rules

`World.State` returning `ok=false` means unloaded. Unloaded voxels block sight, do not create block rows, and suppress deep-drop guesses. Smell still works through loaded solid voxels.

A world implementing `RevisionedWorld` must increment `Revision()` after every mutation. The real `world.World` also provides `Changes`: a bounded revision-ordered ring protected by the same RWMutex as its chunks, safe for one writer and many readers. Every sensor has an independent cursor. Nearby block events patch occlusion cells and sensed rows, distant events are ignored, and column events rescan only their intersection with the 27-block cache. Walking applies pending events and scans only the new shell, discarding cells outside the new sphere. A reset, unknown event, different world, oversized cache, or overwritten cursor history causes a full scan; no change is silently dropped. A revisioned world without `Changes` retains the full-scan-on-revision fallback, and an unversioned world is fully rescanned within 26 blocks every tick.

`BenchmarkRealWorldTick` uses the real world with chunk terrain, trees and ore, a walking player, about three block edits per second spread across the loaded area, and one populated column arrival per second. Measured ticks must avoid full scans, average under 1 ms, and stay below 5 ms worst-case.

Hazard also includes an invented deep-drop warning: within 6 horizontal blocks, an open vertical drop of at least 4 blocks below the feet is reported after scanning up to 8 blocks. Unknown columns are not reported.

## Fly inspiration versus invention

Separate left/right channels and the categories sight, smell, looming, and touch are inspired by fly behavior. The 24-block smell range, 8-block block-sight range, 24-block entity-sight range, reaches, entity dimensions, side-weight curve, apparent-size formula, looming gain of 8, saturation scale, and deep-drop rule are game-specific inventions. They are not measurements from flies, and smelling ore through rock is an explicit gameplay simplification.
