# Task 4: join the real server

Write the functions in `player/player.go` and a command, `cmd/walkabout`. Names, comments and unit tests already exist.
**Done means `./go.sh test ./...`, `./go.sh test -race ./player` and `./go.sh vet ./...` pass, and a 2-minute
walkabout on the real server ends with 0 corrections and no kick.** The reviewer runs the 30-minute one.

## Rules
- Only add or change files in `player/` and `cmd/walkabout/`. Never change `player_test.go`, `world/` or `body/`.
- No new dependencies. No server address, host name or user name in any file.
- No stubs, no special cases for tests, and never hide or reset the correction count. If a test looks wrong, stop and say so.

## What to send each tick
Hold one mutex for the whole of `Tick`, and for the whole of `handle`, including the writes. `WritePacket` only queues.
1. Not Ready: send nothing. Ready means placed by the server since the last `spawn`, alive, and the column under the
   feet is loaded.
2. If `Sprint` changed since last sent: `ServerboundPlayerCommand` with entity id, 3 to start or 4 to stop, then 0 (three VarInts).
3. Move with `body.Mover.Tick`.
4. Add 1 to a counter. *Moved* means the squared distance from the last **sent** position is over (2e-4)², or the
   counter is 20 or more. *Turned* means yaw or pitch differs from the last sent.
5. Send at most one of these. Positions are Doubles (feet), angles Floats, `onGround` a Boolean and always last:

   | | Packet |
   |---|---|
   | Moved and turned | `ServerboundMovePlayerPosRot`: x, y, z, yaw, pitch, onGround |
   | Moved | `ServerboundMovePlayerPos`: x, y, z, onGround |
   | Turned | `ServerboundMovePlayerRot`: yaw, pitch, onGround |
   | Only onGround changed | `ServerboundMovePlayerStatusOnly`: onGround |

   Sending a position sets the counter to 0.

## What to do with each packet
- `ClientboundPlayerPosition`: flag bits 1, 2, 4 mean x, y, z are relative; 8 and 16 mean yaw, pitch. An absolute axis
  also sets that axis's velocity to 0. Answer `ServerboundAcceptTeleportation`, then `ServerboundMovePlayerPosRot` with
  the new place and `onGround` false. Count a correction, except for the first one after each `spawn`.
- `ClientboundSetEntityMotion`: for our entity only, velocity = the three Shorts / 8000.
- `ClientboundExplode`: x, y, z Double, power Float, a VarInt count, 3 Bytes per block, then a push of 3 Floats to add
  to our velocity. Ignore what follows. The blocks arrive separately.
- `ClientboundSetHealth`: health, food, saturation. At 0 or below, once per life: count a death and send
  `ServerboundClientCommand` with VarInt 0.
- `ClientboundBlockUpdate`: Position, VarInt state.
- `ClientboundSectionBlocksUpdate`: a Long (x 22 bits, z 22, y 20, each signed, in section units), then a VarInt count
  of VarLongs: `state<<12 | x<<8 | z<<4 | y`.
- `ClientboundLevelChunkWithLight`: read into `level.EmptyChunk(height/16)`, then `World.SetColumn`.
- `ClientboundForgetLevelChunk`: **z comes first, then x.** go-mc's own handler gets this wrong, so don't use `bot/world`.
- `ClientboundChunkBatchFinished`: answer `ServerboundChunkBatchReceived` with Float 20.
- `spawn` clears the world to the new `minY` and forgets the last placing, sprint state and velocity.

## Join and Run
- Use `basic.NewPlayer` for keepalives, pings and settings, with an empty `EventsListener`.
- Call `spawn` from your own handlers for `ClientboundLogin` and `ClientboundRespawn` at **priority -1**. go-mc's
  `GameStart` fires before `EID` and `DimensionType` are filled in. `minY` and height come from
  `client.Registries.DimensionType.GetByID(player.DimensionType)`. The entity id does not change on respawn.
- Packet data goes back to a pool after the handlers return, so never keep it.
- `Run` keeps a schedule of exact 50 ms steps, not a sleep after each tick. If it falls over 500 ms behind, it starts
  a new schedule. It returns the server's reason if it is disconnected, and leaves no goroutine running.

## cmd/walkabout
A test of the body, with no brain. `-for 2m` sets the length and `-seed` the random choices. The address comes from
`-server`, else the environment variable `FLYCRAFT_SERVER`, else the first line of `~/.config/flycraft/server`.
- Hold forward. Every 1 to 4 seconds pick a new yaw, and sprint or not. On `HitWall`, jump; still stuck after 20
  ticks, turn 90 to 180 degrees. If y drops for 10 ticks in a row, hold jump until it stops (that is how it gets out of water). Now and then, stand still for 2 seconds.
- Print a line for every correction, with the tick, our position before and the server's position, and the keys held.
- At the end print minutes, blocks walked, corrections, deaths, ticks run, and the latest any tick started.
- Exit 1 after any correction, kick or dropped connection.
