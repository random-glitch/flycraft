package senses

import (
	"math/rand"
	"reflect"
	"sort"
	"testing"

	"github.com/Tnze/go-mc/level"
	worldpkg "github.com/random-glitch/flycraft/world"
)

const (
	denseWidth  = 96
	denseMinY   = -32
	denseHeight = 96
)

type denseWorld struct {
	states   []int
	unloaded map[[2]int]bool
	revision uint64
}

func newDenseWorld() *denseWorld {
	return &denseWorld{states: make([]int, denseWidth*denseHeight*denseWidth), unloaded: make(map[[2]int]bool)}
}

func denseIndex(x, y, z int) (int, bool) {
	x += denseWidth / 2
	z += denseWidth / 2
	y -= denseMinY
	if x < 0 || x >= denseWidth || z < 0 || z >= denseWidth || y < 0 || y >= denseHeight {
		return 0, false
	}
	return y*denseWidth*denseWidth + z*denseWidth + x, true
}

func (w *denseWorld) State(x, y, z int) (int, bool) {
	if w.unloaded[[2]int{x >> 4, z >> 4}] {
		return 0, false
	}
	index, ok := denseIndex(x, y, z)
	if !ok {
		return 0, true
	}
	return w.states[index], true
}

func (w *denseWorld) Revision() uint64 { return w.revision }

func (w *denseWorld) set(x, y, z, state int) {
	if index, ok := denseIndex(x, y, z); ok {
		w.states[index] = state
	}
	w.revision++
}

func sortedThingCopies(reading Reading) []Thing {
	things := append([]Thing(nil), reading.Things...)
	sort.Slice(things, func(i, j int) bool {
		a, b := things[i], things[j]
		if a.Kind != b.Kind {
			return a.Kind < b.Kind
		}
		for axis := range 3 {
			if a.Position[axis] != b.Position[axis] {
				return a.Position[axis] < b.Position[axis]
			}
		}
		if a.Distance != b.Distance {
			return a.Distance < b.Distance
		}
		if a.Angle != b.Angle {
			return a.Angle < b.Angle
		}
		return a.ClosingSpeed < b.ClosingSpeed
	})
	return things
}

func TestCacheMatchesSlowFullScan(t *testing.T) {
	rng := rand.New(rand.NewSource(10))
	w := newDenseWorld()
	states := []int{0, blockState(t, "stone"), blockState(t, "coal_ore"), blockState(t, "oak_log"), blockState(t, "lava")}
	kinds := []string{"minecraft:zombie", "minecraft:cow", "minecraft:creeper"}
	entities := []Entity{
		{ID: 1, Kind: kinds[0], Position: [3]float64{2, 0, 5}},
		{ID: 2, Kind: kinds[1], Position: [3]float64{-3, 0, 4}},
		{ID: 3, Kind: kinds[2], Position: [3]float64{1, 0, -4}},
	}
	cached := New()
	full := New()
	in := Input{Feet: [3]float64{0, 2, 0}, EyeHeight: 1.62, Yaw: 0}
	for tick := range 2200 {
		in.Feet[0] += rng.Float64()*0.7 - 0.35
		in.Feet[2] += rng.Float64()*0.7 - 0.35
		in.Feet[1] += rng.Float64()*0.2 - 0.1
		if in.Feet[1] < -5 {
			in.Feet[1] = -5
		}
		if in.Feet[1] > 8 {
			in.Feet[1] = 8
		}
		in.Yaw += rng.Float64()*40 - 20
		if tick%4 == 0 {
			for range 3 {
				x := int(in.Feet[0]) + rng.Intn(17) - 8
				y := int(in.Feet[1]) + rng.Intn(9) - 4
				z := int(in.Feet[2]) + rng.Intn(17) - 8
				w.set(x, y, z, states[rng.Intn(len(states))])
			}
		}
		if tick%29 == 0 {
			column := [2]int{int(in.Feet[0]) >> 4, int(in.Feet[2]) >> 4}
			w.unloaded[column] = !w.unloaded[column]
			w.revision++
		}
		for i := range entities {
			entities[i].Position[0] += rng.Float64()*0.3 - 0.15
			entities[i].Position[2] += rng.Float64()*0.3 - 0.15
		}
		in.Entities = append(in.Entities[:0], entities...)
		if tick%11 == 0 {
			in.Entities = append(in.Entities, Entity{ID: 99, Kind: "minecraft:item", Item: "minecraft:diamond", Position: [3]float64{1, 0, 3}})
		}
		got := cached.Tick(w, in)
		gotSignals := [2][KindCount]Signal{got.Left, got.Right}
		gotThings := sortedThingCopies(got)
		want := full.tick(w, in, false)
		wantSignals := [2][KindCount]Signal{want.Left, want.Right}
		if gotSignals != wantSignals {
			t.Fatalf("tick %d cached signals differ from full scan\ngot  %+v\nwant %+v", tick, gotSignals, wantSignals)
		}
		wantThings := sortedThingCopies(want)
		if !reflect.DeepEqual(gotThings, wantThings) {
			t.Fatalf("tick %d cached things differ from full scan\ngot  %+v\nwant %+v", tick, gotThings, wantThings)
		}
	}
}

func TestRealWorldFarChangesDoNotFullScan(t *testing.T) {
	w := worldpkg.New(-64)
	w.SetColumn(0, 0, level.EmptyChunk(24))
	w.SetColumn(8, 8, level.EmptyChunk(24))
	sensor := New()
	in := testInput()
	sensor.Tick(w, in)
	fullScans := sensor.cache.fullScans
	coal := blockState(t, "coal_ore")
	w.SetState(136, -60, 136, coal)
	sensor.Tick(w, in)
	w.SetColumn(8, 8, level.EmptyChunk(24))
	sensor.Tick(w, in)
	if sensor.cache.fullScans != fullScans {
		t.Fatalf("far changes caused a full scan: %d -> %d", fullScans, sensor.cache.fullScans)
	}
	w.SetState(0, 0, 5, coal)
	reading := sensor.Tick(w, in)
	if sensor.cache.fullScans != fullScans || reading.Left[Coal].Smell+reading.Right[Coal].Smell == 0 {
		t.Fatalf("near edit was not patched incrementally: scans %d, reading %+v", sensor.cache.fullScans, reading.Left[Coal])
	}
	w.SetColumn(0, 0, level.EmptyChunk(24))
	reading = sensor.Tick(w, in)
	if sensor.cache.fullScans != fullScans || reading.Left[Coal].Smell+reading.Right[Coal].Smell != 0 {
		t.Fatalf("near column replacement was not patched incrementally: scans %d, reading %+v", sensor.cache.fullScans, reading.Left[Coal])
	}
}

func TestRealWorldCacheMatchesSlowFullScan(t *testing.T) {
	rng := rand.New(rand.NewSource(12))
	w := worldpkg.New(-64)
	for x := -4; x <= 4; x++ {
		for z := -4; z <= 4; z++ {
			w.SetColumn(x, z, level.EmptyChunk(24))
		}
	}
	w.SetColumn(8, 8, level.EmptyChunk(24))
	states := []int{0, blockState(t, "stone"), blockState(t, "coal_ore"), blockState(t, "oak_log"), blockState(t, "lava")}
	for range 3000 {
		w.SetState(rng.Intn(144)-64, rng.Intn(17)-8, rng.Intn(144)-64, states[rng.Intn(len(states))])
	}
	entities := []Entity{
		{ID: 1, Kind: "minecraft:zombie", Position: [3]float64{2, 0, 5}},
		{ID: 2, Kind: "minecraft:cow", Position: [3]float64{-3, 0, 4}},
		{ID: 3, Kind: "minecraft:creeper", Position: [3]float64{1, 0, -4}},
	}
	cached := New()
	full := New()
	in := Input{Feet: [3]float64{0, 2, 0}, EyeHeight: 1.62, Yaw: 0}
	for tick := range 2200 {
		in.Feet[0] += rng.Float64()*0.7 - 0.35
		in.Feet[2] += rng.Float64()*0.7 - 0.35
		in.Feet[1] += rng.Float64()*0.2 - 0.1
		if in.Feet[1] < -5 {
			in.Feet[1] = -5
		}
		if in.Feet[1] > 8 {
			in.Feet[1] = 8
		}
		in.Yaw += rng.Float64()*40 - 20
		if tick%4 == 0 {
			for range 3 {
				x := int(in.Feet[0]) + rng.Intn(17) - 8
				y := int(in.Feet[1]) + rng.Intn(9) - 4
				z := int(in.Feet[2]) + rng.Intn(17) - 8
				w.SetState(x, y, z, states[rng.Intn(len(states))])
			}
		}
		if tick%37 == 0 {
			state := 0
			if (tick/37)%2 == 0 {
				state = states[2]
			}
			w.SetState(136, -60, 136, state)
		}
		if tick%29 == 0 {
			x := int(in.Feet[0]) >> 4
			z := int(in.Feet[2]) >> 4
			if tick%58 == 0 {
				w.DropColumn(x, z)
			} else {
				w.SetColumn(x, z, level.EmptyChunk(24))
			}
		}
		for i := range entities {
			entities[i].Position[0] += rng.Float64()*0.3 - 0.15
			entities[i].Position[2] += rng.Float64()*0.3 - 0.15
		}
		in.Entities = append(in.Entities[:0], entities...)
		if tick%11 == 0 {
			in.Entities = append(in.Entities, Entity{ID: 99, Kind: "minecraft:item", Item: "minecraft:diamond", Position: [3]float64{1, 0, 3}})
		}
		got := cached.Tick(w, in)
		gotSignals := [2][KindCount]Signal{got.Left, got.Right}
		gotThings := sortedThingCopies(got)
		want := full.tick(w, in, false)
		wantSignals := [2][KindCount]Signal{want.Left, want.Right}
		if gotSignals != wantSignals {
			t.Fatalf("tick %d cached signals differ from full scan\ngot  %+v\nwant %+v", tick, gotSignals, wantSignals)
		}
		wantThings := sortedThingCopies(want)
		if !reflect.DeepEqual(gotThings, wantThings) {
			t.Fatalf("tick %d cached things differ from full scan\ngot  %+v\nwant %+v", tick, gotThings, wantThings)
		}
	}
}

type plainWorld struct{ states map[[3]int]int }

func (w plainWorld) State(x, y, z int) (int, bool) {
	return w.states[[3]int{x, y, z}], true
}

func TestUnversionedWorldIsAlwaysRescanned(t *testing.T) {
	w := plainWorld{states: make(map[[3]int]int)}
	sensor := New()
	in := testInput()
	if reading := sensor.Tick(w, in); reading.Left[Coal].Smell != 0 {
		t.Fatal("empty world produced coal")
	}
	w.states[[3]int{0, 0, 5}] = blockState(t, "coal_ore")
	if reading := sensor.Tick(w, in); reading.Left[Coal].Smell == 0 {
		t.Fatal("unversioned world change was hidden by a cache")
	}
	delete(w.states, [3]int{0, 0, 5})
	if reading := sensor.Tick(w, in); reading.Left[Coal].Smell != 0 {
		t.Fatal("unversioned world removal was hidden by a cache")
	}
}
