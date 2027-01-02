package senses

import (
	"math"
	"math/rand"
	"sort"
	"testing"
)

func randomScene(t *testing.T, rng *rand.Rand, yaw float64) (*testWorld, Input) {
	t.Helper()
	w := newTestWorld()
	states := []int{
		blockState(t, "stone"),
		blockState(t, "oak_log"),
		blockState(t, "coal_ore"),
		blockState(t, "iron_ore"),
		blockState(t, "diamond_ore"),
		blockState(t, "lava"),
	}
	for range 45 {
		p := [3]int{rng.Intn(15) - 7, rng.Intn(10) - 3, rng.Intn(20) - 10}
		w.states[p] = states[rng.Intn(len(states))]
	}
	for range rng.Intn(4) {
		x := rng.Intn(9) - 4
		z := rng.Intn(9) - 4
		w.unloaded[[2]int{x, z}] = true
	}
	in := Input{
		Feet:      [3]float64{0, rng.Float64() * 2, 0},
		EyeHeight: 1.2 + rng.Float64()*0.6,
		Yaw:       yaw,
	}
	kinds := []string{"minecraft:zombie", "minecraft:creeper", "minecraft:cow", "minecraft:item"}
	items := []string{"minecraft:diamond", "minecraft:apple", "minecraft:stick"}
	for i := range rng.Intn(7) {
		kind := kinds[rng.Intn(len(kinds))]
		entity := Entity{
			ID:       int64(i + 1),
			Kind:     kind,
			Position: [3]float64{rng.Float64()*12 - 6, rng.Float64() * 3, rng.Float64()*18 - 8},
		}
		if kind == "minecraft:item" {
			entity.Item = items[rng.Intn(len(items))]
		}
		in.Entities = append(in.Entities, entity)
	}
	w.revision++
	return w, in
}

func mirrorScene(w *testWorld, in Input) (*testWorld, Input) {
	mirrored := newTestWorld()
	for p, state := range w.states {
		mirrored.states[[3]int{-p[0] - 1, p[1], p[2]}] = state
	}
	for column, unloaded := range w.unloaded {
		mirrored.unloaded[[2]int{-column[0] - 1, column[1]}] = unloaded
	}
	mirrored.revision = w.revision
	in.Entities = append([]Entity(nil), in.Entities...)
	in.Feet[0] = -in.Feet[0]
	in.Yaw = -in.Yaw
	for i := range in.Entities {
		in.Entities[i].Position[0] = -in.Entities[i].Position[0]
	}
	return mirrored, in
}

func turnScene(w *testWorld, in Input) (*testWorld, Input) {
	turned := newTestWorld()
	for p, state := range w.states {
		turned.states[[3]int{-p[2] - 1, p[1], p[0]}] = state
	}
	for column, unloaded := range w.unloaded {
		turned.unloaded[[2]int{-column[1] - 1, column[0]}] = unloaded
	}
	turned.revision = w.revision
	in.Entities = append([]Entity(nil), in.Entities...)
	in.Feet[0], in.Feet[2] = -in.Feet[2], in.Feet[0]
	in.Yaw += 90
	for i := range in.Entities {
		p := in.Entities[i].Position
		in.Entities[i].Position[0], in.Entities[i].Position[2] = -p[2], p[0]
	}
	return turned, in
}

func TestMirrorRandomScenesExactly(t *testing.T) {
	rng := rand.New(rand.NewSource(8))
	for scene := range 250 {
		w, in := randomScene(t, rng, 0)
		mirrored, mirroredInput := mirrorScene(w, in)
		a := New().Tick(w, in)
		b := New().Tick(mirrored, mirroredInput)
		for kind := Kind(0); kind < KindCount; kind++ {
			if a.Left[kind] != b.Right[kind] || a.Right[kind] != b.Left[kind] {
				t.Fatalf("scene %d kind %s did not mirror exactly: left %+v right %+v; mirrored left %+v right %+v", scene, kind, a.Left[kind], a.Right[kind], b.Left[kind], b.Right[kind])
			}
		}
		if len(a.Things) != len(b.Things) {
			t.Fatalf("scene %d has %d things, mirror has %d", scene, len(a.Things), len(b.Things))
		}
	}
}

type relativeThing struct {
	kind         Kind
	distance     float64
	angle        float64
	closingSpeed float64
}

func relativeThings(reading Reading) []relativeThing {
	things := make([]relativeThing, len(reading.Things))
	for i, thing := range reading.Things {
		things[i] = relativeThing{kind: thing.Kind, distance: float64(thing.Distance), angle: float64(thing.Angle), closingSpeed: float64(thing.ClosingSpeed)}
	}
	sort.Slice(things, func(i, j int) bool {
		if things[i].kind != things[j].kind {
			return things[i].kind < things[j].kind
		}
		if things[i].distance != things[j].distance {
			return things[i].distance < things[j].distance
		}
		if things[i].angle != things[j].angle {
			return things[i].angle < things[j].angle
		}
		return things[i].closingSpeed < things[j].closingSpeed
	})
	return things
}

func closeEnough(a, b float64) bool {
	return math.Abs(a-b) <= 1e-9*math.Max(1, math.Max(math.Abs(a), math.Abs(b)))
}

func TestTurnRandomScenesTogether(t *testing.T) {
	rng := rand.New(rand.NewSource(9))
	yaws := []float64{0, 30, 90, 217.5, -45, 725}
	for scene := range 250 {
		yaw := yaws[scene%len(yaws)] + float64(rng.Intn(5)-2)*360
		w, in := randomScene(t, rng, yaw)
		turned, turnedInput := turnScene(w, in)
		a := New().Tick(w, in)
		b := New().Tick(turned, turnedInput)
		for kind := Kind(0); kind < KindCount; kind++ {
			for side := range 2 {
				x := [][KindCount]Signal{a.Left, a.Right}[side][kind]
				y := [][KindCount]Signal{b.Left, b.Right}[side][kind]
				if x.Touch != y.Touch || !closeEnough(x.Sight, y.Sight) || !closeEnough(x.Smell, y.Smell) || !closeEnough(x.Looming, y.Looming) {
					t.Fatalf("scene %d yaw %v kind %s side %d changed: %+v became %+v", scene, yaw, kind, side, x, y)
				}
			}
		}
		x := relativeThings(a)
		y := relativeThings(b)
		if len(x) != len(y) {
			t.Fatalf("scene %d has %d things, turned scene has %d", scene, len(x), len(y))
		}
		used := make([]bool, len(y))
		for i, original := range x {
			match := -1
			for j, turned := range y {
				angleDifference := math.Abs(original.angle - turned.angle)
				if angleDifference > 180 {
					angleDifference = 360 - angleDifference
				}
				if !used[j] && original.kind == turned.kind && closeEnough(original.distance, turned.distance) && angleDifference <= 1e-7 && closeEnough(original.closingSpeed, turned.closingSpeed) {
					match = j
					break
				}
			}
			if match < 0 {
				t.Fatalf("scene %d thing %d has no turned match: %+v", scene, i, original)
			}
			used[match] = true
		}
	}
}
