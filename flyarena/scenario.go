package flyarena

import (
	"encoding/binary"
	"fmt"
	"hash"
	"hash/fnv"
	"math"
	"sort"

	"github.com/random-glitch/flycraft/body"
)

type EventKind uint8

const (
	EventDeath EventKind = iota + 1
	EventRung
)

type WorldEvent struct {
	Tick int
	Kind EventKind
	Rung int
}

type BlockState struct {
	X, Y, Z int
	Block   body.Block
}

type Scenario struct {
	Seed      uint64
	TickLimit int
	Start     body.Mover
	Blocks    []BlockState
	Events    []WorldEvent
}

type SyntheticWorld struct {
	blocks map[[3]int]body.Block
}

func NewSyntheticScenario(seed uint64) Scenario {
	blocks := make([]BlockState, 0, 50)
	for x := -3; x <= 3; x++ {
		for z := -3; z <= 3; z++ {
			blocks = append(blocks, BlockState{X: x, Y: -1, Z: z, Block: syntheticSolidBlock()})
		}
	}
	blocks = append(blocks, BlockState{
		X:     8 + int(seed%3),
		Y:     0,
		Z:     8 + int((seed/3)%3),
		Block: syntheticSolidBlock(),
	})
	events := []WorldEvent{
		{Tick: 2 + int(seed%2), Kind: EventRung, Rung: 1 + int(seed%3)},
		{Tick: 5 + int(seed%2), Kind: EventRung, Rung: 1 + int((seed/3)%3)},
	}
	if seed%4 != 0 {
		events = append(events, WorldEvent{Tick: 8 + int(seed%5), Kind: EventDeath})
	}
	return Scenario{
		Seed:      seed,
		TickLimit: 16,
		Start: body.Mover{
			Pos:      [3]float64{0.5, 0, 0.5},
			OnGround: true,
		},
		Blocks: blocks,
		Events: events,
	}
}

func syntheticSolidBlock() body.Block {
	return body.Block{
		Boxes: []body.Box{{
			Min: [3]float64{0, 0, 0},
			Max: [3]float64{1, 1, 1},
		}},
		Friction: 0.6,
	}
}

func (s Scenario) Clone() Scenario {
	out := s
	if s.Blocks != nil {
		out.Blocks = make([]BlockState, len(s.Blocks))
		for i, block := range s.Blocks {
			out.Blocks[i] = block
			out.Blocks[i].Block = cloneBlock(block.Block)
		}
	}
	if s.Events != nil {
		out.Events = make([]WorldEvent, len(s.Events))
		copy(out.Events, s.Events)
	}
	return out
}

func (s Scenario) Validate() error {
	if s.TickLimit <= 0 {
		return fmt.Errorf("tick limit must be positive, got %d", s.TickLimit)
	}
	if !finiteVector(s.Start.Pos) || !finiteVector(s.Start.Vel) {
		return fmt.Errorf("initial body state must be finite")
	}
	seen := make(map[[3]int]struct{}, len(s.Blocks))
	for i, block := range s.Blocks {
		key := [3]int{block.X, block.Y, block.Z}
		if _, exists := seen[key]; exists {
			return fmt.Errorf("duplicate block at %v", key)
		}
		seen[key] = struct{}{}
		if err := validateBlock(block.Block); err != nil {
			return fmt.Errorf("block %d: %w", i, err)
		}
	}
	for i, event := range s.Events {
		if event.Tick <= 0 {
			return fmt.Errorf("event %d has non-positive tick %d", i, event.Tick)
		}
		if event.Rung < 0 {
			return fmt.Errorf("event %d has negative rung %d", i, event.Rung)
		}
		switch event.Kind {
		case EventDeath:
			if event.Rung != 0 {
				return fmt.Errorf("death event %d has a rung", i)
			}
		case EventRung:
		default:
			return fmt.Errorf("event %d has unknown kind %d", i, event.Kind)
		}
	}
	return nil
}

func NewSyntheticWorld(s Scenario) (*SyntheticWorld, error) {
	if err := s.Validate(); err != nil {
		return nil, err
	}
	world := &SyntheticWorld{blocks: make(map[[3]int]body.Block, len(s.Blocks))}
	for _, block := range s.Blocks {
		world.blocks[[3]int{block.X, block.Y, block.Z}] = cloneBlock(block.Block)
	}
	return world, nil
}

func (w *SyntheticWorld) At(x, y, z int) body.Block {
	if w == nil {
		return body.Block{}
	}
	return w.blocks[[3]int{x, y, z}]
}

func (s Scenario) InitialHash() (uint64, error) {
	world, err := NewSyntheticWorld(s)
	if err != nil {
		return 0, err
	}
	h := fnv.New64a()
	writeHashString(h, "flyarena/initial/v1")
	writeHashUint64(h, s.Seed)
	for _, value := range s.Start.Pos {
		writeHashFloat(h, value)
	}
	for _, value := range s.Start.Vel {
		writeHashFloat(h, value)
	}
	writeHashBool(h, s.Start.OnGround)
	writeHashBool(h, s.Start.HitWall)
	keys := make([][3]int, 0, len(world.blocks))
	for key := range world.blocks {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		for axis := range 3 {
			if keys[i][axis] != keys[j][axis] {
				return keys[i][axis] < keys[j][axis]
			}
		}
		return false
	})
	writeHashUint64(h, uint64(len(keys)))
	for _, key := range keys {
		for _, coordinate := range key {
			writeHashInt64(h, int64(coordinate))
		}
		writeHashBlock(h, world.blocks[key])
	}
	return h.Sum64(), nil
}

func (s Scenario) ScheduleHash() (uint64, error) {
	if err := s.Validate(); err != nil {
		return 0, err
	}
	h := fnv.New64a()
	writeHashString(h, "flyarena/schedule/v1")
	writeHashUint64(h, s.Seed)
	writeHashUint64(h, uint64(s.TickLimit))
	writeHashUint64(h, uint64(len(s.Events)))
	for _, event := range s.Events {
		writeHashInt64(h, int64(event.Tick))
		writeHashUint64(h, uint64(event.Kind))
		writeHashInt64(h, int64(event.Rung))
	}
	return h.Sum64(), nil
}

func cloneBlock(in body.Block) body.Block {
	out := in
	if in.Boxes != nil {
		out.Boxes = make([]body.Box, len(in.Boxes))
		copy(out.Boxes, in.Boxes)
	}
	return out
}

func validateBlock(block body.Block) error {
	if !finite(block.Friction) || !finite(block.Water) {
		return fmt.Errorf("block values must be finite")
	}
	for i, box := range block.Boxes {
		if !finiteVector(box.Min) || !finiteVector(box.Max) {
			return fmt.Errorf("box %d must be finite", i)
		}
	}
	return nil
}

func finiteVector(values [3]float64) bool {
	for _, value := range values {
		if !finite(value) {
			return false
		}
	}
	return true
}

func finite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

func writeHashString(h hash.Hash64, value string) {
	writeHashUint64(h, uint64(len(value)))
	_, _ = h.Write([]byte(value))
}

func writeHashUint64(h hash.Hash64, value uint64) {
	var encoded [8]byte
	binary.LittleEndian.PutUint64(encoded[:], value)
	_, _ = h.Write(encoded[:])
}

func writeHashInt64(h hash.Hash64, value int64) {
	writeHashUint64(h, uint64(value))
}

func writeHashFloat(h hash.Hash64, value float64) {
	writeHashUint64(h, math.Float64bits(value))
}

func writeHashBool(h hash.Hash64, value bool) {
	if value {
		writeHashUint64(h, 1)
		return
	}
	writeHashUint64(h, 0)
}

func writeHashBlock(h hash.Hash64, block body.Block) {
	writeHashFloat(h, block.Friction)
	writeHashFloat(h, block.Water)
	writeHashUint64(h, uint64(len(block.Boxes)))
	for _, box := range block.Boxes {
		for _, value := range box.Min {
			writeHashFloat(h, value)
		}
		for _, value := range box.Max {
			writeHashFloat(h, value)
		}
	}
}
