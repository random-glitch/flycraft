# Task 5: hands

Give the player in `player/` hands: dig, hit, eat, place and craft, and let it know what is around it.
You choose the design and write the tests. Like the rest of `player/`, it carries out orders and never decides what to do.

**Done means all of these pass:**
- `./go.sh test ./...`, `./go.sh test -race ./player` and `./go.sh vet ./...`
- `./go.sh run ./cmd/handcheck` on the real server, three times in a row
- `./go.sh run ./cmd/walkabout -for 2m` still ends with 0 corrections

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
