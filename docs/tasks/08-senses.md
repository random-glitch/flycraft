# Task 8: senses

Turn the Minecraft world around the player into what a fly could sense: what is near, on which side, how far, and how fast it
is closing in. How you build it is up to you. Work in Go, in a new folder `senses/`. Read `PLAN.md` if it is there, `README.md`,
`world/` and `body/` first. Other people are working in `player/`, `mind/`, `cmd/handcheck/`, `cmd/wiretest/` and
`tools/blockdata/`: don't create or change anything there.

## The one rule that matters
Senses report. They never choose. Nothing in the output may say which thing is best, nearest, or the target, and nothing may
depend on hunger, tools or goals. The fly's brain picks; if this code picks, the whole demo is fake.

## In, once per game tick (20 a second)
- The player's feet position, eye height and yaw (Minecraft's convention: 0 faces +Z, 90 faces -X).
- A world that answers `State(x, y, z int) (state int, ok bool)`, as `world.World` does. `ok` is false where nothing is loaded.
- A list of nearby creatures and dropped items: id, kind name such as `minecraft:zombie`, feet position, and for dropped items
  the item name. Define your own small type for this.

## Out
For each **kind**, and for the left and right side separately:

| Signal | Meaning |
|---|---|
| Sight | 0 to 1. Rises with how big things of that kind look. Only counts what isn't hidden behind solid blocks |
| Smell | 0 to 1. Falls with distance, goes through walls. This is how the fly finds ore underground, and we say so openly |
| Looming | 0 to 1. How fast dangerous creatures are growing in view. 0 when they stand still or move away |
| Touch | Whether something of that kind is close enough to use, 4.5 blocks from the eye for blocks and 3 for creatures |

Kinds: wood, food (animals, crops, dropped food), stone, coal, iron, diamond, dropped useful item, danger (hostile creatures),
hazard (lava, fire, cactus, deep drops). Keep the table of names in one file, easy to read and extend. Check every block name
exists in the go-mc block list, in a test.

Many things on one side add up and level off below 1; say how in a comment. Something dead ahead counts equally on both sides,
and moving it sideways shifts the balance smoothly with no jump. Something directly behind is smelled but not seen.

Also give a plain list of everything sensed (kind, position, distance, angle, closing speed), for the display page only.
Say in its comment that the brain must never be fed from it.

## Done means all of these pass
- `go test ./...`, `go test -race ./senses`, `go vet ./...`, and `gofmt -l senses` prints nothing.
- **Mirror test:** reflect a random scene left to right, and left and right swap exactly. Hundreds of random scenes.
- **Turn test:** rotate the player and the scene together by 90 degrees, and nothing changes.
- Tests for: hidden behind a wall (smelled, not seen), creeper walking in, standing still and walking away, two things on
  opposite sides, unloaded chunks, standing next to a thing, the world's top and bottom, and yaw well outside 0 to 360.
- **Speed:** with a 24-block smell range and a real-looking world full of trees and ore, average under 1 ms a tick and worst
  under 5 ms, in a benchmark. The player moves and blocks change, so what you keep between ticks must stay right: prove it by
  comparing with a slow full scan over a few thousand random ticks.
- `docs/senses.md`: one page saying what each number means, and what we made up rather than took from flies.

## Rules
- No new dependencies. Don't commit. No names, addresses or personal details in files.
- Don't weaken a test to make it pass. If part of this can't be done as written, say so and why.
- When finished, or stuck on one thing for 30 minutes, stop and say which with the test output.
