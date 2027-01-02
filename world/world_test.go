package world

import (
	"math"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/Tnze/go-mc/level"
	"github.com/Tnze/go-mc/level/block"
	"github.com/random-glitch/flycraft/body"
)

var _ body.World = (*World)(nil)

// find gives the first state of a block that match accepts.
func find(t testing.TB, name string, match func(block.Block) bool) int {
	t.Helper()
	for i, b := range block.StateList {
		if b.ID() == "minecraft:"+name && (match == nil || match(b)) {
			return i
		}
	}
	t.Fatalf("no such state of %s", name)
	return 0
}

// volume of the boxes, which never overlap in the source data.
func volume(b body.Block) (v float64) {
	for _, x := range b.Boxes {
		v += (x.Max[0] - x.Min[0]) * (x.Max[1] - x.Min[1]) * (x.Max[2] - x.Min[2])
	}
	return v
}

func top(b body.Block) (h float64) {
	for _, x := range b.Boxes {
		h = math.Max(h, x.Max[1])
	}
	return h
}

func TestShapes(t *testing.T) {
	for _, c := range []struct {
		name        string
		match       func(block.Block) bool
		volume, top float64
	}{
		{"air", nil, 0, 0},
		{"stone", nil, 1, 1},
		{"grass_block", nil, 1, 1},
		{"oak_log", nil, 1, 1},
		{"oak_leaves", nil, 1, 1},
		{"short_grass", nil, 0, 0},
		{"poppy", nil, 0, 0},
		{"torch", nil, 0, 0},
		{"water", nil, 0, 0},
		{"dirt_path", nil, 0.9375, 0.9375},
		{"snow", func(b block.Block) bool { return b.(block.Snow).Layers == 1 }, 0, 0},
		{"snow", func(b block.Block) bool { return b.(block.Snow).Layers == 3 }, 0.25, 0.25},
		{"oak_stairs", nil, 0.75, 1},
		{"oak_slab", nil, 0.5, 1}, // the first state is the top half
		{"oak_fence", func(b block.Block) bool {
			f := b.(block.OakFence)
			return !bool(f.North) && !bool(f.South) && !bool(f.East) && !bool(f.West)
		}, 0.25 * 0.25 * 1.5, 1.5},
	} {
		b := BlockOf(find(t, c.name, c.match))
		if math.Abs(volume(b)-c.volume) > 1e-9 || math.Abs(top(b)-c.top) > 1e-9 {
			t.Errorf("%s: volume %v top %v, want %v and %v", c.name, volume(b), top(b), c.volume, c.top)
		}
	}
}

func TestEveryStateIsSane(t *testing.T) {
	if len(block.StateList) != 26684 {
		t.Fatalf("library has %d states, want 26684 for 1.21.1", len(block.StateList))
	}
	solid := 0
	for i, s := range block.StateList {
		b := BlockOf(i)
		if len(b.Boxes) > 0 {
			solid++
		}
		for _, x := range b.Boxes {
			for a := range 3 {
				if !(x.Min[a] < x.Max[a] && x.Min[a] >= -0.5 && x.Max[a] <= 1.5) {
					t.Fatalf("%s state %d has box %v", s.ID(), i, x)
				}
			}
		}
		if b.Water < 0 || b.Water > 1 || b.Friction < 0 || b.Friction >= 1 {
			t.Fatalf("%s state %d: %+v", s.ID(), i, b)
		}
	}
	if solid < 20000 {
		t.Errorf("only %d states are solid", solid)
	}
	for _, bad := range []int{-1, 26684, 1 << 30} {
		if b := BlockOf(bad); len(b.Boxes) != 0 || b.Water != 0 {
			t.Errorf("state %d should be air, got %+v", bad, b)
		}
	}
}

func TestFriction(t *testing.T) {
	for name, want := range map[string]float64{"ice": 0.98, "packed_ice": 0.98, "frosted_ice": 0.98, "blue_ice": 0.989, "slime_block": 0.8} {
		if got := BlockOf(find(t, name, nil)).Friction; got != want {
			t.Errorf("%s friction %v, want %v", name, got, want)
		}
	}
	if f := BlockOf(find(t, "stone", nil)).Friction; f != 0 && f != 0.6 {
		t.Errorf("stone friction %v", f)
	}
}

func TestWater(t *testing.T) {
	first := find(t, "water", nil)
	for level, want := range []float64{8. / 9, 7. / 9, 6. / 9, 5. / 9, 4. / 9, 3. / 9, 2. / 9, 1. / 9, 8. / 9, 8. / 9, 8. / 9, 8. / 9, 8. / 9, 8. / 9, 8. / 9, 8. / 9} {
		if got := BlockOf(first + level).Water; math.Abs(got-want) > 1e-9 {
			t.Errorf("water level %d is %v high, want %v", level, got, want)
		}
	}
	for _, name := range []string{"kelp", "kelp_plant", "seagrass", "tall_seagrass", "bubble_column"} {
		if got := BlockOf(find(t, name, nil)).Water; math.Abs(got-8./9) > 1e-9 {
			t.Errorf("%s has water %v, want 8/9", name, got)
		}
	}
	for _, name := range []string{"lava", "stone", "air", "oak_leaves"} {
		dry := func(b block.Block) bool {
			l, ok := b.(block.OakLeaves)
			return !ok || !bool(l.Waterlogged)
		}
		if got := BlockOf(find(t, name, dry)).Water; got != 0 {
			t.Errorf("%s has water %v", name, got)
		}
	}
	wet := BlockOf(find(t, "oak_stairs", func(b block.Block) bool { return bool(b.(block.OakStairs).Waterlogged) }))
	dry := BlockOf(find(t, "oak_stairs", func(b block.Block) bool { return !bool(b.(block.OakStairs).Waterlogged) }))
	if math.Abs(wet.Water-8./9) > 1e-9 || dry.Water != 0 || len(wet.Boxes) == 0 {
		t.Errorf("waterlogged stairs %+v, dry stairs %+v", wet, dry)
	}
}

func TestColumns(t *testing.T) {
	stone, ice := find(t, "stone", nil), find(t, "ice", nil)
	w := New(-64)
	if _, ok := w.State(5, 70, 5); ok {
		t.Error("nothing is loaded yet")
	}
	if len(w.At(5, 70, 5).Boxes) == 0 {
		t.Error("an unloaded place must be solid")
	}
	w.SetState(5, 70, 5, stone) // must not crash
	w.SetColumn(-1, 2, level.EmptyChunk(24))
	for _, p := range [][3]int{{-1, -64, 32}, {-16, 319, 47}, {-7, 0, 40}, {-8, 15, 33}, {-9, 16, 34}} {
		if s, ok := w.State(p[0], p[1], p[2]); !ok || s != 0 {
			t.Errorf("%v: state %d %v, want air", p, s, ok)
		}
		w.SetState(p[0], p[1], p[2], stone)
		if s, ok := w.State(p[0], p[1], p[2]); !ok || s != stone {
			t.Errorf("%v: state %d %v after setting stone", p, s, ok)
		}
		if len(w.At(p[0], p[1], p[2]).Boxes) != 1 {
			t.Errorf("%v: should be solid", p)
		}
	}
	if s, _ := w.State(-7, 1, 40); s != 0 {
		t.Error("setting one block changed the one above")
	}
	for _, y := range []int{-65, 320, 5000, -5000} {
		w.SetState(-7, y, 40, stone)
		if s, ok := w.State(-7, y, 40); !ok || s != 0 || len(w.At(-7, y, 40).Boxes) != 0 {
			t.Errorf("y %d is outside the column, so it is air: got %d %v", y, s, ok)
		}
	}
	if _, ok := w.State(0, 0, 32); ok {
		t.Error("the next column is not loaded")
	}
	// The library's own layout must agree: y, then z, then x.
	c := level.EmptyChunk(24)
	c.Sections[4].SetBlock(3<<8|2<<4|1, level.BlocksState(ice))
	w.SetColumn(0, 0, c)
	if s, _ := w.State(1, 3, 2); s != ice {
		t.Errorf("state at 1,3,2 is %d, want ice", s)
	}
	w.DropColumn(0, 0)
	w.DropColumn(0, 0)
	if _, ok := w.State(1, 3, 2); ok {
		t.Error("the column was dropped")
	}
	w.Clear(0)
	w.SetColumn(-1, 2, level.EmptyChunk(16))
	w.SetState(-1, 0, 32, stone)
	if s, _ := w.State(-1, 0, 32); s != stone {
		t.Error("lowest block after Clear(0) should be y 0")
	}
	if s, ok := w.State(-1, -1, 32); !ok || s != 0 {
		t.Error("below the new lowest block is air")
	}
}

func TestChangeLog(t *testing.T) {
	w := New(-64)
	stone := find(t, "stone", nil)
	w.SetColumn(0, 0, level.EmptyChunk(24))
	firstRevision := w.Revision()
	current, first, complete := w.Changes(0, nil)
	if !complete || current != firstRevision || len(first) != 1 || first[0].Kind != ChangeColumn || first[0].X != 0 || first[0].Z != 0 {
		t.Fatalf("first changes: current %d, %+v, complete %v", current, first, complete)
	}
	_, independent, complete := w.Changes(0, nil)
	if !complete || !reflect.DeepEqual(first, independent) {
		t.Fatalf("independent reader got %+v, want %+v", independent, first)
	}
	w.SetState(1, -60, 2, stone)
	secondRevision := w.Revision()
	w.SetState(1, -60, 2, stone)
	w.DropColumn(9, 9)
	if w.Revision() != secondRevision {
		t.Fatal("no-op writes advanced the revision")
	}
	current, blocks, complete := w.Changes(firstRevision, nil)
	want := Change{Kind: ChangeBlock, X: 1, Y: -60, Z: 2, State: stone}
	if !complete || current != secondRevision || len(blocks) != 1 || blocks[0] != want {
		t.Fatalf("block changes: current %d, %+v, complete %v; want %+v", current, blocks, complete, want)
	}
	w.DropColumn(0, 0)
	w.Clear(0)
	current, all, complete := w.Changes(0, nil)
	if !complete || current != w.Revision() || len(all) != 4 || all[2].Kind != ChangeColumn || all[3].Kind != ChangeReset {
		t.Fatalf("all changes: current %d, %+v, complete %v", current, all, complete)
	}
	if _, _, complete := w.Changes(current+1, nil); complete {
		t.Fatal("a cursor beyond the current revision was accepted")
	}
}

func TestChangeLogOverflowRequiresFullScan(t *testing.T) {
	w := New(-64)
	w.SetColumn(0, 0, level.EmptyChunk(24))
	cursor := w.Revision()
	stone := find(t, "stone", nil)
	for i := 0; i <= changeLogCapacity; i++ {
		state := 0
		if i%2 == 0 {
			state = stone
		}
		w.SetState(0, -64, 0, state)
	}
	current, _, complete := w.Changes(cursor, nil)
	if complete || current != w.Revision() {
		t.Fatalf("overflow returned current %d complete %v", current, complete)
	}
	_, recent, complete := w.Changes(current-10, nil)
	if !complete || len(recent) != 10 || recent[9].Kind != ChangeBlock {
		t.Fatalf("retained history returned %+v, complete %v", recent, complete)
	}
	if _, _, complete := w.Changes(current, nil); !complete {
		t.Fatal("a current cursor should need no history")
	}
}

// Run with -race: the network writes while the body reads.
func TestReadWhileWriting(t *testing.T) {
	w := New(-64)
	w.SetColumn(0, 0, level.EmptyChunk(24))
	var wg sync.WaitGroup
	wg.Go(func() {
		for i := range 20000 {
			w.SetState(i&15, i%300-60, i>>4&15, i%200)
			if i%1000 == 0 {
				w.SetColumn(1, 0, level.EmptyChunk(24))
				w.DropColumn(1, 0)
			}
		}
	})
	for i := range 4 {
		wg.Go(func() {
			var cursor uint64
			var pending []Change
			for n := range 20000 {
				w.At(n&31, n%300-60, i)
				w.State(n&31, n%300-60, i)
				w.Revision()
				current, changes, complete := w.Changes(cursor, pending[:0])
				pending = changes
				if !complete {
					pending = pending[:0]
				}
				cursor = current
			}
		})
	}
	wg.Wait()
}

// The body walks on real block data: along stone, up a stair, onto a slab, without allocating.
func TestWalkOnIt(t *testing.T) {
	w := New(-64)
	w.SetColumn(0, 0, level.EmptyChunk(24))
	stone := find(t, "stone", nil)
	for x := range 16 {
		for z := range 16 {
			w.SetState(x, 63, z, stone)
		}
	}
	slab := find(t, "oak_slab", func(b block.Block) bool {
		v := BlockOf(int(block.ToStateID[b]))
		return len(v.Boxes) == 1 && v.Boxes[0].Max[1] == 0.5
	})
	for x := range 16 {
		w.SetState(x, 64, 6, slab)
		for z := 7; z < 16; z++ {
			w.SetState(x, 64, z, stone)
		}
	}
	m := body.Mover{Pos: [3]float64{8, 64, 2}}
	for range 50 {
		m.Tick(w, body.Input{Forward: 1})
	}
	if m.Pos[1] != 65 || m.Pos[2] < 8 || !m.OnGround {
		t.Errorf("ended at %v on ground %v, want up on y 65 past z 8", m.Pos, m.OnGround)
	}
	if n := testing.AllocsPerRun(100, func() { m.Tick(w, body.Input{Jump: true}) }); n > 0 {
		t.Errorf("%v allocations per tick, want 0", n)
	}
}

func TestShapesComeFromThePinnedSource(t *testing.T) {
	for _, s := range []string{"0472b895985a7be903a86dfd8ce814c1edb8d8d2", "fac384f740f14ab24b7c422a30a5fbb742e715433a07cae726ef8f9bfbde8036"} {
		if !strings.Contains(shapesSource, s) {
			t.Errorf("shapesSource does not name %s", s)
		}
	}
}
