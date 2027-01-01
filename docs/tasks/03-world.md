# Task 3: the world the player walks in

Write the functions in `world/world.go`. Names, comments and tests already exist. **Done means
`./go.sh test ./...`, `./go.sh test -race ./world` and `./go.sh vet ./...` all pass.** No server in this task.

## Rules
- Only add or change files in `world/`, `tools/blockshapes/`, `go.mod` and `go.sum`. Never change `world_test.go` or `body/`.
- The only new dependency is `github.com/Tnze/go-mc`, pinned:
  `./go.sh get github.com/Tnze/go-mc@539b4a3a7f030332eb58b8a946116ae7907630d2`. Then `./go.sh mod tidy`.
- No stubs and no special cases for tests. If a test looks wrong, stop and say so.

## Block shapes
go-mc knows every block state but not its collision shape. The shapes come from PrismarineJS/minecraft-data (MIT).
1. `tools/blockshapes/main.go` downloads two files and refuses to continue if a SHA-256 is wrong. Base address:
   `https://raw.githubusercontent.com/PrismarineJS/minecraft-data/0472b895985a7be903a86dfd8ce814c1edb8d8d2/data/pc/`

   | File | SHA-256 |
   |---|---|
   | `1.20.5/blockCollisionShapes.json` | `fac384f740f14ab24b7c422a30a5fbb742e715433a07cae726ef8f9bfbde8036` |
   | `1.21.1/blocks.json` | `7d1d95c4e0255f9f269293e8077c7923c9ec0ff902a9a475ed131da8b26bc654` |

   1.21.1 has no shape file of its own; its block numbering was checked and is identical to 1.20.5.
2. In the shape file, `blocks[name]` is one shape number for every state of that block, or a list with one per state
   starting at the block's `minStateId` (from `blocks.json`). `shapes[number]` is a list of boxes
   `[x0, y0, z0, x1, y1, z1]`.
3. It writes one small file, `world/shapes.json.gz`: the distinct shapes, and one shape index per state. Running it
   twice must give identical bytes. `world` embeds that file and builds its table once.
4. `const shapesSource` in `world` names the repository, commit and both hashes, and that the data is MIT licensed.

## Water and friction
- `water` level 0 is 8/9 high. Levels 1 to 7 are `(8 - level) / 9`. Levels 8 to 15 are falling water, 8/9.
- Any block with `Waterlogged` true holds 8/9, and so do kelp, kelp_plant, seagrass, tall_seagrass and bubble_column,
  which have no such property. Reading `Waterlogged` by reflection while building the table is fine.
- Friction: ice, packed_ice and frosted_ice 0.98; blue_ice 0.989; slime_block 0.8; everything else 0.

## Columns
- `level.Chunk.Sections[i]` covers 16 blocks of height starting at `minY + 16*i`. Inside a section the index is
  `y<<8 | z<<4 | x`. Coordinates can be negative, so use `>>` and `&`, not `/` and `%`.
- Reads happen hundreds of times per tick and must not allocate. Use one `sync.RWMutex`.
