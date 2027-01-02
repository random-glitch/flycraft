# Task 5: hands

Give the player in `player/` hands: dig, hit, eat, place and craft, and let it know what is around it.
You choose the design and write the tests. Like the rest of `player/`, it carries out orders and never decides what to do.

**Done means all of these pass:**
- `./go.sh test ./...`, `./go.sh test -race ./player` and `./go.sh vet ./...`
- `./go.sh run ./cmd/handcheck` on the real server, three times in a row
- `./go.sh run ./cmd/walkabout -for 2m` still ends with 0 corrections
- Handcheck restores every block it changes and removes only entities it created; it must not issue global item/cow kills or leave its test platform behind. It checks the restored blocks through server messages before exiting.

## What it must do
| Order | Result |
|---|---|
| Look at | Turns to a point, block or entity |
| Dig | Breaks a block in the time the game allows for the tool in hand, and can be stopped part way |
| Hit | One attack on an entity in reach, no faster than the weapon recharges |
| Eat | Eats the held food until the server says it is eaten, and can be stopped |
| Hold | Selects a hotbar slot, moving an item there first if needed |
| Place | Puts the held block against a block face |
| Craft | Makes a named item in the 2x2 grid, or the 3x3 grid of a crafting table in reach |

It also keeps the inventory, and a list of nearby entities: id, kind, position, velocity, and the item for dropped items.
Orders take many ticks, and walking carries on during them. An order that can't be done returns an error saying why.

## cmd/handcheck
Joins as `flycheck`, which is an operator on the test server, so it can set up with `/give`, `/summon`, `/setblock`,
`/effect` and `/clear`. It uses the same server setting as `walkabout`. In order:
1. Dig dirt by hand, and pick it up.
2. Dig stone with a wooden pickaxe, and end up holding cobblestone.
3. Hit a cow until it dies.
4. Get hungry, eat bread, and see the food level rise.
5. From logs alone: planks, a crafting table, place it, sticks, then a wooden pickaxe.
6. Dig a block, stop half way, and see that it is still there.

Every result is judged by what the **server** says (its block, inventory, entity and food messages), never by our own
guess. Print one line per step, and exit 1 if any step fails or the server kicks us or corrects our position.
Clean up what it placed or summoned.

## Useful facts
These come from memory of protocol 767, so trust the server over this list.
- Finish digging no earlier than the vanilla time. Per tick, damage = tool speed / hardness / 30, or / 100 when the tool
  can't harvest the block. It is 5 times slower in the air or with the head under water.
- Digging, placing and using items carry a sequence number that the server acknowledges.
- Items use the 1.20.5+ format, with components. A used tool carries a damage component, so the reader must cope with it.
- The server may ignore a recipe-book request for a recipe the player hasn't unlocked. Plain clicks always work.
- Hardness and tools are in the same pinned minecraft-data files that `tools/blockshapes` uses.

## Rules
- Change only `player/`, `cmd/`, `tools/` and new packages you need. Leave `body/`, `brain/`, `world/` and the existing
  tests alone. If one of them is wrong, say so.
- No new dependencies. No server address or personal names in any file.
- No stubs, and no check that passes without doing the thing.
- Don't commit or publish. Finish with the last lines of each command.

## Verification log

- 2027-01-02, lead review before cleanup fix: unit, race and vet passed; three consecutive Handchecks passed all six steps. The following required `FLYCRAFT_NAME=flylead ./go.sh run ./cmd/walkabout -for 2m` **failed** at tick 43 with 1 correction, 49 ticks and 134.585 blocks walked. The reported before/server position was the same (`-100.8115674024609 46.02442409975252 -24.975985816759163`), but Task 4 requires counting every post-spawn correction, so this is not waived. The walk used the default random seed, which the program did not print. This failed run stays in the record; a later pass must not erase it.
- Review found that Handcheck changed a 9x9x3 region with `fill`, killed all item entities and gave slowness to all cows, but removed only some test blocks. This could contaminate the following walk and other players. Cleanup and isolation must be fixed before Task 5 can land.
- 2027-01-02, reported walkabout misses not previously logged: seed 1798866551024899332 **failed** at tick 2 with 1 correction over 8 ticks; seed 1798866715236256890 **failed** at tick 1 with 1 correction over 7 ticks, before/server position `[-100.83054113151873 45.789224096700764 -24.98090085548128]`. Both failed runs stay in the record.
- 2027-01-02, earlier cleanup development: one Handcheck setup **failed** because backup region `[-2 67 -59]` was unloaded, followed by seven passing Handchecks. The setup failure stays in the record; the passes do not erase it.
- 2027-01-02, server reset before diagnostics: with no players online, temporary clients joined as `flylead` and `flycheck` and the server teleported each to `-2246.5 64 -2135.5`, a verified dry grass block in a force-loaded chunk. Both clients were disconnected; no blocks or force-loaded chunks were changed.
- 2027-01-02, second reset before packet tracing: `flylead` was teleported again to `-2246.5 64 -2135.5` and disconnected immediately; no world blocks or force-loaded chunks were changed.
- 2027-01-02, third reset for chunk-packet tracing: `flylead` was teleported to `-2246.5 64 -2135.5` and disconnected immediately; no world blocks or force-loaded chunks were changed.
- 2027-01-02, reset before Handchecks: `flycheck` was teleported to `-2246.5 64 -2135.5` and disconnected immediately; no world blocks or force-loaded chunks were changed.
- 2027-01-02, required Handcheck 1 **failed** during setup: `verify backup clone: server did not report expected blocks in region starting at [-2251 79 -2140]`. Cleanup then **failed** with `backup does not match the verified clone; refusing to restore from it` and left the test region and backup intact. This run is not waived; the contaminated regions must be inspected and restored before another Handcheck.
- 2027-01-02, read-only block inspection joined `flycheck` at `-2246.5 64 -2135.5` with 0 corrections. The source region was still at its original terrain state; the backup had 74 source/translated-state differences, including missing short grass and vines and changed leaf properties. No world command was issued by this inspection.
- 2027-01-02, disposable one-block clone probes used verified-air positions `-2247 100 -2136` and `-2251 100 -2140`. The server reported `Successfully cloned 1 block(s)`; the short grass remained after two seconds, and each probe position was set back to air and verified air. No lasting probe block remains.
- 2027-01-02, diagnostic re-clone of the existing backup reported `Successfully cloned 324 block(s)`, but its minimum again became air after two seconds; the source region remained unchanged. The backup region `[-2251 79 -2140]..[-2243 82 -2132]` was then filled to air (93 blocks changed) and a diagnostic `masked` clone was issued. It cloned 149 non-air blocks, but 62 translated-state differences remained, including leaf decay from `distance=3` to `distance=7`; the source region remained unchanged.
- 2027-01-02, recovery: the remaining diagnostic backup region `[-2251 79 -2140]..[-2243 82 -2132]` is being cleared to air. The original source test region is not modified; every backup position will be checked through a fresh client before another Handcheck.
- 2027-01-02, recovery verification: a fresh client reported `ready=true non_air=0 unloaded=0 corrections=0` for all 324 backup positions. A temporary verifier initially exited 1 because it checked `Ready` after cancelling; correcting that diagnostic check produced the passing result.
- 2027-01-02, required Handcheck 2 after exact-state restoration reported all six steps `ok` and `cleanup: ok`, but an independent fresh snapshot found two new `wheat_seeds` item entities near the test region. It is **not counted as a verified cleanup pass**. A later fresh snapshot and console checks found no item or cow entities; UUID-based owned-drop cleanup has been added for subsequent runs.
- 2027-01-02, reset before the next Handcheck: `flycheck` was teleported to `-2246.5 64 -2135.5` and disconnected immediately; no world blocks or force-loaded chunks were changed.
- 2027-01-02, required Handcheck 3 **failed**: step 3 (`hit a cow until it dies`) reported `cow still alive after 30 hits`; the other five steps passed. Cleanup also **failed** with `verify summoned cow removal: entity 1848 still exists`. This run is not waived or counted toward the three consecutive passes.
- 2027-01-02, Handcheck 3 diagnosis: the server rejected `@e[uuid=...]` with `Unknown option 'uuid'`. The leftover cow had a unique test tag and was killed by that exact tag. A temporary cow was then summoned at verified air, selected and killed successfully with its exact NBT UUID; a final query reported `No entity was found`.
- 2027-01-02, required Handcheck 4: all six steps passed, including the cow, after replacing the unsupported selectors. Cleanup **failed**: `server corrected our position 1 times during cleanup`. This run is not waived or counted toward the three consecutive passes.
- 2027-01-02, Handcheck 4 independent check: the fresh before/after block snapshots had **0 differences**, and the after snapshot had no item or cow entities. The cleanup correction remains recorded as a failure; the blanket air-fill restoration was replaced with exact per-block, floor-first restoration for the next checked run.
- 2027-01-02, required Handcheck 5 passed all six steps and `cleanup: ok` with the exact per-block restoration and tag/NBT selectors. Independent before/after snapshots showed **0 block differences**, no entities before or after, and no inventory items before or after. This is the first clean run on the current code; two more consecutive clean runs are required.
- 2027-01-02, targeted checks on the current code: `go test -race -count=1 ./player` passed and `go vet ./player ./cmd/handcheck ./cmd/walkabout ./tools/blockdata` passed.
- 2027-01-02, required Handcheck 6 passed all six steps and `cleanup: ok`. Independent before/after snapshots showed **0 block differences**, no entities, and no inventory items. Two consecutive clean runs are now recorded; one more is required.
- 2027-01-02, required Handcheck 7 passed all six steps and `cleanup: ok`. Independent before/after snapshots showed **0 block differences**, no entities, and no inventory items. Handchecks 5, 6 and 7 are three consecutive clean runs on the current code.
- 2027-01-02, reset before the final walkabout: `flylead` was teleported to `-2246.5 64 -2135.5` and disconnected immediately; no world blocks or force-loaded chunks were changed.
- 2027-01-02, final two-minute walkabout passed with printed seed `1798868003029600742`: 1.998 minutes, 3539.821 blocks walked, **0 corrections**, 0 deaths, 2398 ticks.
- 2027-01-02, repository finish line passed: `./go.sh test ./...`, `./go.sh test -race ./player`, and `./go.sh vet ./...` all exited successfully.
- 2027-01-02, handoff reset: `flylead` was teleported back to `-2246.5 64 -2135.5` and disconnected immediately after the walkabout; no world blocks or force-loaded chunks were changed. No commit was made.
- 2027-01-02, lead verification: uncached `./go.sh test -count=1 ./...`, `./go.sh test -count=1 -race ./player`, and `./go.sh vet ./...` passed. Temporary machine paths were removed from this log without changing any result.
- 2027-01-02, lead required Handchecks 1, 2 and 3: each passed all six steps and reported `cleanup: ok`. These are three consecutive clean runs on the submitted code.
- 2027-01-02, additional lead Handcheck 4 with independent fresh-client snapshots: all six steps and cleanup passed. All 324 compared block states were identical before and after; neither snapshot contained entity or inventory lines. Both clients reported 0 corrections. The only diff was a small settling difference in the standing position.
- 2027-01-02, lead required two-minute walkabout: printed seed `1798870729189172462`, 1.998 minutes, 6578.986 blocks walked, **0 corrections**, **1 death**, 2398 ticks; latest any-tick start delay 52.916499 ms. The fixed 0-correction pass mark was met. The death is retained in the record; no zero-death claim is made and the run was not repeated to seek a different result.
