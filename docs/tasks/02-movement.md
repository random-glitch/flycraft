# Task 2: how the player moves

Write `Mover.Tick` in `body/movement.go`. The interface and tests already exist. **Done means
`./go.sh test ./...` and `./go.sh vet ./...` both pass.** No network and no Minecraft library in this task.

The real server rejects a player that moves differently from the normal game, so these are Minecraft 1.21.1's own rules.
`tools/make_movement_testdata.py` is a working reference (class `Sim`). Read it; where this page is unclear, it decides.

## Rules
- Only change or add Go files in `body/`, and never `movement_test.go` or `testdata/`. Exported names and their
  documented behaviour stay as they are. Helper files and unexported names are fine.
- Standard library only. `float64` throughout. No memory allocation per tick.
- No stubs, no special cases for tests. If a test looks wrong, stop and say so.
- `Tick` must not choose a direction or a target. It only carries out the keys it is given.

## The body
0.6 wide, 1.8 tall, `Pos` at the middle of the feet. It steps up 0.6 without jumping.

## One tick, in this order
1. If the jump delay is above 0, lower it by 1. Set any velocity component smaller than 0.003 to 0.
2. **Water depth:** how far water reaches above the bottom of the body box shrunk by 0.001 on all sides. Water with
   water directly above it fills its whole block.
3. **Jump key.** Not held: jump delay = 0. Held: on dry ground with no delay, *leap*. In water deeper than 0.4, or in
   any water while off the ground, follow `Sim.tick`.
   *Leap*: vertical velocity becomes at least 0.42; if sprinting add 0.2 in the facing direction; jump delay = 10.
4. Multiply both movement keys by 0.98.
5. **In water:** push 0.02, move, then multiply sideways velocity by 0.8 (0.9 sprinting) and vertical by 0.8, then
   subtract 0.005 from vertical unless sprinting. If it hit a wall and the spot 0.6 higher is free and dry, vertical = 0.3.
6. **Otherwise:** friction comes from the block at `floor(y - 0.500001)`, 0.6 if air.
   On the ground: push `0.1 * 0.216 / friction^3` (0.13 sprinting), and drag is `friction * 0.91`.
   In the air: push 0.02 (0.026 sprinting), and drag is 0.91. Ground or air is decided **before** moving.
   Move, multiply sideways velocity by drag, and vertical = `(vertical - 0.08) * 0.98`.

**Push:** if the keys' combined length is above 1, scale it to 1. Turn by yaw, times the push, add to velocity.

## Moving and hitting things
- Move on Y first, then the larger of X and Z, then the other. Each axis stops at the nearest box in its way. Ignore
  overlaps and distances under 1e-7.
- **Step up:** if it was on the ground or has just landed, and X or Z was blocked, try each box top or bottom edge up to
  0.6 above the feet, lowest first. Take the first that gets further sideways. See `Sim.collide`.
- Velocity becomes 0 on each axis that was blocked. `OnGround` means blocked while moving down. `HitWall` means
  X or Z was blocked.
- Blocks can stick out of their own space (a fence is 1.5 tall), so also look one block further out and two below.
