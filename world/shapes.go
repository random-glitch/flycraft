package world

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"reflect"
	"strings"
	"sync"

	"github.com/Tnze/go-mc/level/block"
	"github.com/random-glitch/flycraft/body"
)

// shapesSource identifies the exact collision data and its license.
const shapesSource = "https://github.com/PrismarineJS/minecraft-data (MIT), commit 0472b895985a7be903a86dfd8ce814c1edb8d8d2; 1.20.5/blockCollisionShapes.json SHA-256 fac384f740f14ab24b7c422a30a5fbb742e715433a07cae726ef8f9bfbde8036; 1.21.1/blocks.json SHA-256 7d1d95c4e0255f9f269293e8077c7923c9ec0ff902a9a475ed131da8b26bc654"

//go:embed shapes.json.gz
var embeddedShapes []byte

var (
	tableOnce  sync.Once
	blockTable []body.Block

	unloadedBlock = body.Block{Boxes: []body.Box{{
		Min: [3]float64{0, 0, 0},
		Max: [3]float64{1, 1, 1},
	}}}
)

type encodedShapes struct {
	Shapes      [][][6]float64 `json:"shapes"`
	StateShapes []int          `json:"stateShapes"`
}

func blockOf(state int) body.Block {
	tableOnce.Do(buildBlockTable)
	if state < 0 || state >= len(blockTable) {
		return body.Block{}
	}
	return blockTable[state]
}

func buildBlockTable() {
	zr, err := gzip.NewReader(bytes.NewReader(embeddedShapes))
	if err != nil {
		panic(fmt.Sprintf("world: open embedded shapes: %v", err))
	}
	data, err := io.ReadAll(zr)
	if err != nil {
		panic(fmt.Sprintf("world: read embedded shapes: %v", err))
	}
	if err := zr.Close(); err != nil {
		panic(fmt.Sprintf("world: close embedded shapes: %v", err))
	}
	var encoded encodedShapes
	if err := json.Unmarshal(data, &encoded); err != nil {
		panic(fmt.Sprintf("world: parse embedded shapes: %v", err))
	}
	if len(encoded.StateShapes) != len(block.StateList) {
		panic(fmt.Sprintf("world: %d shape states for %d library states", len(encoded.StateShapes), len(block.StateList)))
	}
	shapes := make([][]body.Box, len(encoded.Shapes))
	for i, boxes := range encoded.Shapes {
		shapes[i] = make([]body.Box, len(boxes))
		for j, box := range boxes {
			shapes[i][j] = body.Box{
				Min: [3]float64{box[0], box[1], box[2]},
				Max: [3]float64{box[3], box[4], box[5]},
			}
		}
	}
	blockTable = make([]body.Block, len(block.StateList))
	for i, state := range block.StateList {
		index := encoded.StateShapes[i]
		if index < 0 || index >= len(shapes) {
			panic(fmt.Sprintf("world: state %d has invalid shape index %d", i, index))
		}
		blockTable[i] = body.Block{
			Boxes:    shapes[index],
			Friction: frictionFor(state.ID()),
			Water:    waterFor(state),
		}
	}
}

func frictionFor(id string) float64 {
	switch strings.TrimPrefix(id, "minecraft:") {
	case "ice", "packed_ice", "frosted_ice":
		return 0.98
	case "blue_ice":
		return 0.989
	case "slime_block":
		return 0.8
	default:
		return 0
	}
}

func waterFor(state block.Block) float64 {
	id := strings.TrimPrefix(state.ID(), "minecraft:")
	if id == "water" {
		level, ok := integerProperty(state, "Level")
		if !ok || level < 0 || level > 15 {
			panic(fmt.Sprintf("world: water state %v has invalid level", state.ID()))
		}
		if level == 0 || level >= 8 {
			return 8.0 / 9
		}
		return float64(8-level) / 9
	}
	switch id {
	case "kelp", "kelp_plant", "seagrass", "tall_seagrass", "bubble_column":
		return 8.0 / 9
	}
	if booleanProperty(state, "Waterlogged") {
		return 8.0 / 9
	}
	return 0
}

func integerProperty(state block.Block, name string) (int, bool) {
	field := blockField(state, name)
	if !field.IsValid() {
		return 0, false
	}
	switch field.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return int(field.Int()), true
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return int(field.Uint()), true
	default:
		return 0, false
	}
}

func booleanProperty(state block.Block, name string) bool {
	field := blockField(state, name)
	return field.IsValid() && field.Kind() == reflect.Bool && field.Bool()
}

func blockField(state block.Block, name string) reflect.Value {
	value := reflect.ValueOf(state)
	if value.Kind() == reflect.Pointer {
		value = value.Elem()
	}
	if value.Kind() != reflect.Struct {
		return reflect.Value{}
	}
	return value.FieldByName(name)
}
